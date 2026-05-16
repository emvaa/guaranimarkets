<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { page } from '$app/stores';
  import { fetchMarketById, fetchMarketSnapshot, type Market, type MarketSnapshot } from '$lib/api';
  import Card from '$lib/components/ui/Card.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import ProgressBar from '$lib/components/ui/ProgressBar.svelte';
  import Skeleton from '$lib/components/ui/Skeleton.svelte';

  let market = $state<Market | null>(null);
  let snapshot = $state<MarketSnapshot | null>(null);
  let loading = $state(true);
  let pollInterval: ReturnType<typeof setInterval>;
  let id = $derived($page.params.id);
  let amount = $state(10_000);
  let showAuthModal = $state(false);

  async function loadData() {
    try {
      market = await fetchMarketById(id);
      snapshot = await fetchMarketSnapshot(id);
    } catch {
      // mantener datos anteriores
    }
    loading = false;
  }

  function timeRemaining(closesAt: string): string {
    const diff = new Date(closesAt).getTime() - Date.now();
    if (diff <= 0) return 'Cerrado';
    const days = Math.floor(diff / 86400000);
    const hours = Math.floor((diff % 86400000) / 3600000);
    if (days > 0) return `${days}d ${hours}h`;
    const mins = Math.floor((diff % 3600000) / 60000);
    return `${hours}h ${mins}m`;
  }

  function statusText(status: string): string {
    const map: Record<string, string> = {
      open: 'Activo', paused: 'Pausado', resolving: 'Resolviendo',
      resolved: 'Resuelto', cancelled: 'Cancelado',
    };
    return map[status] ?? status;
  }

  function formatVolume(v: number): string {
    if (v >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
    if (v >= 1_000) return `${(v / 1_000).toFixed(1)}K`;
    return String(v);
  }

  onMount(() => {
    loadData();
    pollInterval = setInterval(loadData, 5000);
  });

  onDestroy(() => {
    if (pollInterval) clearInterval(pollInterval);
  });
</script>

<div class="container mx-auto px-4 py-8">
  {#if loading}
    <div class="max-w-4xl mx-auto">
      <Skeleton class="h-10 w-3/4 mb-6" />
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2">
          <Skeleton class="h-64 w-full mb-8" />
          <Skeleton class="h-32 w-full" />
        </div>
        <div class="lg:col-span-1">
          <Skeleton class="h-80 w-full" />
        </div>
      </div>
    </div>
  {:else if !market}
    <div class="text-center py-20 text-muted">Mercado no encontrado.</div>
  {:else}
    {@const oddsYes = (snapshot?.odds_yes_bps ?? market.odds_yes_bps ?? 5000) / 100}
    {@const oddsNo = (snapshot?.odds_no_bps ?? market.odds_no_bps ?? 5000) / 100}
    {@const poolTotal = snapshot?.total_volume ?? market.total_volume}
    <div class="max-w-5xl mx-auto">
      <div class="mb-4 flex items-center gap-3 text-sm text-muted">
        <a href="/" class="hover:text-foreground transition-colors">Mercados</a>
        <span>/</span>
        <span>{market.category}</span>
      </div>

      <h1 class="text-3xl md:text-4xl font-heading font-bold mb-8 text-foreground leading-tight">
        {market.title}
      </h1>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2 space-y-6">
          <Card class="p-6">
            <div class="flex justify-between items-center mb-6">
              <div class="flex items-center gap-4">
                <div class="flex flex-col">
                  <span class="text-3xl font-bold text-success">{oddsYes.toFixed(1)}%</span>
                  <span class="text-sm font-medium text-muted uppercase tracking-wider">Sí</span>
                </div>
                <div class="flex flex-col">
                  <span class="text-3xl font-bold text-danger">{oddsNo.toFixed(1)}%</span>
                  <span class="text-sm font-medium text-muted uppercase tracking-wider">No</span>
                </div>
              </div>
              <div class="text-right">
                <div class="text-lg font-semibold">{formatVolume(poolTotal)} ₲</div>
                <div class="text-xs text-muted">Volumen</div>
              </div>
            </div>

            <div class="h-64 border border-border rounded-lg flex items-center justify-center bg-background/50 mb-6 relative overflow-hidden">
              <div class="absolute inset-0 bg-gradient-to-t from-success-dim/20 to-transparent"></div>
              <span class="text-muted/50 text-sm font-medium z-10 flex items-center gap-2">
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3v18h18"/><path d="m19 9-5 5-4-4-3 3"/></svg>
                Datos del gráfico
              </span>
            </div>

            <ProgressBar yesPercentage={oddsYes} noPercentage={oddsNo} class="h-3" />
          </Card>

          <Card class="p-6">
            <h3 class="font-semibold text-lg mb-2">{market.title}</h3>
            <p class="text-sm text-muted leading-relaxed mb-4">{market.description}</p>
            <div class="mt-6 grid grid-cols-2 gap-4 text-sm">
              <div class="bg-background rounded-md p-3 border border-border">
                <span class="text-muted block mb-1">Tiempo Restante</span>
                <span class="font-medium">{timeRemaining(market.closes_at)}</span>
              </div>
              <div class="bg-background rounded-md p-3 border border-border">
                <span class="text-muted block mb-1">Estado</span>
                <span class="font-medium">{statusText(market.status)}</span>
              </div>
            </div>
          </Card>
        </div>

        <div class="lg:col-span-1">
          <Card class="p-6 sticky top-24">
            <h3 class="font-semibold text-lg mb-6">Operar</h3>

            <div class="space-y-4 mb-6">
              <div class="grid grid-cols-2 gap-3">
                <Button variant="outline" class="w-full text-lg py-6 border-success text-success hover:bg-success hover:text-background transition-colors">
                  Comprar Sí<br /><span class="text-sm opacity-80">{oddsYes.toFixed(1)}¢</span>
                </Button>
                <Button variant="outline" class="w-full text-lg py-6 border-danger text-danger hover:bg-danger hover:text-background transition-colors">
                  Comprar No<br /><span class="text-sm opacity-80">{oddsNo.toFixed(1)}¢</span>
                </Button>
              </div>
            </div>

            <div class="mb-6">
              <label class="block text-sm font-medium text-muted mb-2">Monto (₲)</label>
              <div class="relative">
                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-muted">₲</span>
                <input
                  type="number"
                  bind:value={amount}
                  class="w-full bg-background border border-border rounded-md py-2 pl-8 pr-4 text-foreground focus:outline-none focus:border-accent focus:ring-1 focus:ring-accent transition-all"
                />
              </div>
            </div>

            <div class="bg-background rounded-md p-4 mb-6 border border-border space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-muted">Retorno Est.</span>
                <span class="font-medium text-success">₲ {((amount * 100) / oddsYes).toFixed(0)}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-muted">ROI Est.</span>
                <span class="font-medium text-success">+{(((100 / oddsYes) - 1) * 100).toFixed(1)}%</span>
              </div>
            </div>

            <Button variant="primary" class="w-full text-base font-semibold py-3 h-12" onclick={() => showAuthModal = true}>
              Iniciar sesión para operar
            </Button>
          </Card>
        </div>
      </div>
    </div>
  {/if}
</div>
