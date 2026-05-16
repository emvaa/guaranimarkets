<script lang="ts">
  import { onMount } from 'svelte';
  import { leaderboard as leaderboardApi } from '$lib/api';
  import { formatCurrency, avatarColor } from '$lib/utils';
  import type { LeaderboardEntry } from '$lib/types';

  let entries = $state<LeaderboardEntry[]>([]);
  let period = $state<'all' | '7d' | '30d'>('all');
  let loading = $state(true);

  async function loadLeaderboard() {
    loading = true;
    const res = await leaderboardApi.get(period);
    if (res.ok) entries = res.data;
    loading = false;
  }

  function rankClass(rank: number): string {
    if (rank === 1) return 'text-amber-400';
    if (rank === 2) return 'text-slate-300';
    if (rank === 3) return 'text-amber-600';
    return 'text-text-muted';
  }

  function rankBg(rank: number): string {
    if (rank === 1) return 'bg-amber-400/10 border-amber-400/20';
    if (rank === 2) return 'bg-slate-300/10 border-slate-300/20';
    if (rank === 3) return 'bg-amber-600/10 border-amber-600/20';
    return '';
  }

  onMount(loadLeaderboard);
</script>

<svelte:head><title>Leaderboard · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Leaderboard</h1>
    <p class="page-subtitle">Top traders de la plataforma</p>
  </div>
  <div class="flex gap-2">
    {['all', '7d', '30d'].map((p) => (
      <button class="btn btn-sm {period === p ? 'btn-primary' : 'btn-secondary'}" onclick={() => { period = p as typeof period; loadLeaderboard(); }}>
        {p === 'all' ? 'Todo' : p === '7d' ? '7 días' : '30 días'}
      </button>
    ))}
  </div>
</div>

<div class="table-wrap">
  <table class="table">
    <thead><tr>
      <th>#</th><th>Trader</th><th>Ganado</th><th>Apostado</th><th>Win Rate</th><th>Mercados</th>
    </tr></thead>
    <tbody>
      {#if loading}
        {#each Array(8) as _}<tr><td colspan="6" class="py-4"><div class="skeleton h-4 w-full"></div></td></tr>{/each}
      {:else if entries.length === 0}
        <tr><td colspan="6" class="text-center text-text-muted py-8">Sin datos</td></tr>
      {:else}
        {#each entries as e, i}
          <tr class={rankBg(e.rank)}>
            <td><span class="font-bold text-lg {rankClass(e.rank)}">#{e.rank}</span></td>
            <td>
              <div class="flex items-center gap-2">
                <div class="w-8 h-8 rounded-full {avatarColor(e.username)} flex items-center justify-center text-sm font-bold text-white">{e.username.charAt(0).toUpperCase()}</div>
                <span class="font-medium">{e.username}</span>
              </div>
            </td>
            <td class="font-semibold text-emerald-400">{formatCurrency(e.totalWon)}</td>
            <td class="text-text-secondary">{formatCurrency(e.totalWagered)}</td>
            <td><span class="font-mono text-sm {e.winRate >= 60 ? 'text-emerald-400' : 'text-text-secondary'}">{e.winRate.toFixed(1)}%</span></td>
            <td>{e.marketsPlayed}</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>
