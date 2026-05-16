<script lang="ts">
  import Card from './ui/Card.svelte';
  import ProgressBar from './ui/ProgressBar.svelte';
  import type { Market } from '$lib/api';

  let { market }: { market: Market } = $props();

  function formatVolume(v: number): string {
    if (v >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
    if (v >= 1_000) return `${(v / 1_000).toFixed(1)}K`;
    return String(v);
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
</script>

<a href={`/market/${market.id}`} class="block group">
  <Card class="p-5 hover:border-border transition-colors h-full flex flex-col group-hover:bg-card-hover">
    <div class="flex justify-between items-start mb-3 gap-4">
      <h3 class="font-heading font-semibold text-lg leading-tight text-foreground line-clamp-2">
        {market.title}
      </h3>
      <div class="flex-shrink-0 bg-background border border-border px-2 py-1 rounded-md text-xs font-medium text-muted flex items-center gap-1">
        <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-success"><path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/></svg>
        {formatVolume(market.total_volume)} ₲
      </div>
    </div>

    <div class="mt-auto">
      <div class="flex justify-between items-center text-sm font-medium mb-2">
        <span class="text-success">{market.yes_percentage}% Sí</span>
        <span class="text-danger">{market.no_percentage}% No</span>
      </div>
      <ProgressBar yesPercentage={market.yes_percentage} noPercentage={market.no_percentage} />

      <div class="flex justify-between items-center mt-4 text-xs text-muted">
        <span class="flex items-center gap-1">
          <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
          {timeRemaining(market.closes_at)}
        </span>
        <span class="px-2 py-0.5 rounded-full {market.status === 'open' ? 'bg-success/10 text-success' : 'bg-muted/10 text-muted'}">
          {statusText(market.status)}
        </span>
      </div>
    </div>
  </Card>
</a>
