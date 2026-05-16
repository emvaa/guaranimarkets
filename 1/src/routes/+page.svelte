<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import MarketCard from '$lib/components/MarketCard.svelte';
  import Skeleton from '$lib/components/ui/Skeleton.svelte';
  import { fetchMarkets, type Market } from '$lib/api';

  let markets = $state<Market[]>([]);
  let loading = $state(true);
  let pollInterval: ReturnType<typeof setInterval>;

  async function loadData() {
    try {
      markets = await fetchMarkets('open');
    } catch {
      console.warn('Error al cargar mercados');
    }
    loading = false;
  }

  onMount(() => {
    loadData();
    pollInterval = setInterval(loadData, 10000);
  });

  onDestroy(() => {
    if (pollInterval) clearInterval(pollInterval);
  });
</script>

<div class="container mx-auto px-4 py-12">
  <section class="mb-16 text-center max-w-3xl mx-auto">
    <h1 class="text-4xl md:text-6xl font-heading font-extrabold tracking-tight mb-6 leading-tight">
      La verdad está en el <span class="text-transparent bg-clip-text bg-gradient-to-r from-success to-accent">Mercado</span>
    </h1>
    <p class="text-lg md:text-xl text-muted mb-8">
      Guarani Markets es la plataforma premium de mercados de predicción del Paraguay.
      Liquidez inigualable, velocidad optimizada en el borde.
    </p>
    <div class="flex justify-center gap-4">
      <a href="/register" class="bg-foreground text-background font-semibold px-6 py-3 rounded-md hover:bg-muted transition-colors">Empezar a Operar</a>
      <a href="/leaderboard" class="border border-border text-foreground hover:bg-card px-6 py-3 rounded-md font-medium transition-colors">Ver Leaderboard</a>
    </div>
  </section>

  <section>
    <div class="flex justify-between items-end mb-6 border-b border-border pb-4">
      <h2 class="text-2xl font-heading font-bold">Mercados Destacados</h2>
      <div class="text-sm text-muted flex items-center gap-2">
        <span class="relative flex h-2 w-2">
          <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-success opacity-75"></span>
          <span class="relative inline-flex rounded-full h-2 w-2 bg-success"></span>
        </span>
        Actualizaciones en Vivo
      </div>
    </div>

    {#if loading}
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        {#each Array(4) as _}
          <div class="bg-card rounded-xl p-5 border border-border h-48 flex flex-col justify-between">
            <div>
              <Skeleton class="h-6 w-3/4 mb-2" />
              <Skeleton class="h-6 w-1/2" />
            </div>
            <div>
              <Skeleton class="h-2 w-full mb-3" />
              <div class="flex justify-between">
                <Skeleton class="h-4 w-12" />
                <Skeleton class="h-4 w-12" />
              </div>
            </div>
          </div>
        {/each}
      </div>
    {:else}
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        {#each markets as market (market.id)}
          <MarketCard {market} />
        {/each}
      </div>
    {/if}
  </section>
</div>
