<script lang="ts">
  import { onMount } from 'svelte';
  import StatCard from '$lib/components/StatCard.svelte';
  import Sparkline from '$lib/components/Sparkline.svelte';
  import BarChart from '$lib/components/BarChart.svelte';
  import StatusBadge from '$lib/components/StatusBadge.svelte';
  import { dashboard, markets } from '$lib/api';
  import { formatCompact, formatDate } from '$lib/utils';
  import type { DashboardStats, Market } from '$lib/types';

  let stats = $state<DashboardStats | null>(null);
  let recentMarkets = $state<Market[]>([]);
  let loading = $state(true);

  onMount(async () => {
    const [statsRes, marketsRes] = await Promise.all([
      dashboard.getStats(),
      markets.list(1, 'open')
    ]);
    if (statsRes.ok) stats = statsRes.data;
    if (marketsRes.ok) recentMarkets = marketsRes.data.data.slice(0, 4);
    loading = false;
  });
</script>

<svelte:head>
  <title>Dashboard · Guarani Markets Admin</title>
</svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Dashboard</h1>
    <p class="page-subtitle">Vista general de la plataforma en tiempo real</p>
  </div>
  <div class="flex items-center gap-2">
    <span class="badge badge-open">
      <span class="inline-block size-1.5 rounded-full bg-[var(--color-emerald-400)]"></span>
      En vivo
    </span>
    <span class="text-xs text-[var(--color-text-muted)]">{new Date().toLocaleTimeString('es-PY')}</span>
  </div>
</div>

{#if loading}
  <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
    {#each Array(4) as _}
      <div class="card-sm h-24 skeleton"></div>
    {/each}
  </div>
  <div class="mt-6 grid gap-4 lg:grid-cols-3">
    <div class="card lg:col-span-2 h-64 skeleton"></div>
    <div class="card h-64 skeleton"></div>
  </div>
{:else if stats}
  <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
    <StatCard label="Mercados activos" value={stats.activeMarkets} icon="🏛️" color="brand" sublabel="en este momento" />
    <StatCard label="Volumen total" value={formatCompact(stats.totalVolume) + ' ₲'} icon="💰" color="emerald" sublabel="acumulado" />
    <StatCard label="Usuarios totales" value={stats.totalUsers.toLocaleString('es-PY')} icon="👥" color="brand" sublabel="registrados" />
    <StatCard label="Activos 24h" value={stats.activeUsers24h} icon="⚡" color="amber" sublabel="últimas 24 horas" />
  </div>

  <div class="mt-6 grid gap-4 lg:grid-cols-3">
    <div class="card lg:col-span-2">
      <div class="flex items-start justify-between mb-4">
        <div>
          <h2 class="text-sm font-semibold text-[var(--color-text-primary)]">Volumen acumulado</h2>
          <p class="text-xs text-[var(--color-text-muted)] mt-0.5">En guaraníes (₲)</p>
        </div>
        <div class="text-right">
          <div class="text-lg font-bold text-[var(--color-text-primary)]">
            {formatCompact(stats.totalVolume)} ₲
          </div>
        </div>
      </div>
      {#if stats.volumeHistory.length > 0}
        <div class="w-full">
          <svg viewBox="0 0 400 80" width="100%" height="80" xmlns="http://www.w3.org/2000/svg" class="overflow-visible">
            <defs>
              <linearGradient id="vol-grad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="var(--color-brand-500)" stop-opacity="0.3" />
                <stop offset="100%" stop-color="var(--color-brand-500)" stop-opacity="0" />
              </linearGradient>
            </defs>
            {@const vals = stats.volumeHistory.map(h => h.volume)}
            {@const min = Math.min(...vals)}
            {@const max = Math.max(...vals)}
            {@const range = max - min || 1}
            {@const step = 400 / (vals.length - 1)}
            {@const pts = vals.map((v, i) => ({ x: i * step, y: 72 - ((v - min) / range) * 64 }))}
            {@const linePath = pts.map((p, i) => (i === 0 ? `M ${p.x},${p.y}` : `L ${p.x},${p.y}`)).join(' ')}
            <path d="{linePath} L {pts[pts.length - 1].x},80 L 0,80 Z" fill="url(#vol-grad)" />
            <path d={linePath} fill="none" stroke="var(--color-brand-500)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
            {#each pts as p}
              <circle cx={p.x} cy={p.y} r="3" fill="var(--color-brand-500)" />
            {/each}
          </svg>
        </div>
      {:else}
        <div class="h-20 flex items-center justify-center text-xs text-text-muted">Sin datos históricos</div>
      {/if}
    </div>

    <div class="card">
      <h2 class="text-sm font-semibold text-[var(--color-text-primary)] mb-4">Volumen por categoría</h2>
      {#if stats.categoryBreakdown.length > 0}
        <BarChart
          bars={stats.categoryBreakdown.map(c => ({ label: c.category, value: c.volume }))}
          color="var(--color-brand-500)"
          height={120}
          formatValue={(v) => formatCompact(v) + ' ₲'}
        />
        <div class="mt-4 space-y-2">
          {#each stats.categoryBreakdown as cat}
            <div class="flex items-center justify-between text-xs">
              <span class="text-[var(--color-text-secondary)]">{cat.category}</span>
              <span class="font-medium text-[var(--color-text-primary)]">{formatCompact(cat.volume)} ₲</span>
            </div>
          {/each}
        </div>
      {:else}
        <div class="h-20 flex items-center justify-center text-xs text-text-muted">Sin datos</div>
      {/if}
    </div>
  </div>

  <div class="mt-6 grid gap-4 lg:grid-cols-3">
    <div class="space-y-4">
      <div class="card-sm flex items-center justify-between">
        <div>
          <div class="text-xs text-[var(--color-text-muted)] uppercase tracking-wide font-semibold">Mercados esta semana</div>
          <div class="text-xl font-bold text-[var(--color-text-primary)] mt-0.5">{stats.marketsCreatedThisWeek}</div>
        </div>
        <span class="text-2xl">🏛️</span>
      </div>
      <div class="card-sm flex items-center justify-between">
        <div>
          <div class="text-xs text-[var(--color-text-muted)] uppercase tracking-wide font-semibold">Revenue esta semana</div>
          <div class="text-xl font-bold text-[var(--color-text-primary)] mt-0.5">{formatCompact(stats.revenueThisWeek)} ₲</div>
        </div>
        <span class="text-2xl">💹</span>
      </div>
      <div class="card-sm">
        <div class="text-xs text-[var(--color-text-muted)] uppercase tracking-wide font-semibold mb-2">Crecimiento de usuarios</div>
        {#if stats.userGrowth.length > 0}
          <Sparkline data={stats.userGrowth.map(u => u.users)} color="var(--color-emerald-500)" height={36} />
        {/if}
      </div>
    </div>

    <div class="card lg:col-span-2">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-sm font-semibold text-[var(--color-text-primary)]">Mercados recientes</h2>
        <a href="/markets" class="text-xs text-[var(--color-brand-300)] hover:underline">Ver todos →</a>
      </div>
      {#if recentMarkets.length === 0}
        <p class="text-xs text-text-muted py-4 text-center">No hay mercados activos</p>
      {:else}
        <div class="space-y-3">
          {#each recentMarkets as m}
            <a href="/markets/{m.id}" class="flex items-start justify-between gap-3 rounded-lg p-3 transition-colors hover:bg-[var(--color-surface-2)]">
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium text-[var(--color-text-primary)]">{m.title}</div>
                <div class="mt-0.5 flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
                  <span>{m.category}</span>
                  <span>·</span>
                  <span>{m.participantCount} participantes</span>
                </div>
              </div>
              <div class="shrink-0 flex flex-col items-end gap-1">
                <StatusBadge status={m.status} />
                <span class="text-xs font-medium text-[var(--color-text-secondary)]">{formatCompact(m.totalVolume)} ₲</span>
              </div>
            </a>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{/if}
