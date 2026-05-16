<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import StatusBadge from '$lib/components/StatusBadge.svelte';
  import ProgressBar from '$lib/components/ProgressBar.svelte';
  import Button from '$lib/components/Button.svelte';
  import { markets as marketsApi } from '$lib/api';
  import { formatCurrency, formatCompact, formatDateTime } from '$lib/utils';
  import type { Market } from '$lib/types';

  const id = $page.params.id;
  let market = $state<Market | null>(null);
  let loading = $state(true);

  onMount(async () => {
    const res = await marketsApi.get(id);
    if (res.ok) market = res.data;
    loading = false;
  });
</script>

<svelte:head>
  <title>{market?.title ?? 'Mercado'} · Guarani Markets Admin</title>
</svelte:head>

{#if loading}
  <div class="card p-8 space-y-4">
    <div class="skeleton h-6 w-3/4"></div>
    <div class="skeleton h-4 w-1/2"></div>
    <div class="skeleton h-32 w-full"></div>
  </div>
{:else if !market}
  <div class="card text-center py-16">
    <p class="text-[var(--color-text-muted)]">Mercado no encontrado.</p>
    <a href="/markets" class="btn btn-secondary btn-sm mt-4">← Volver</a>
  </div>
{:else}
  <div class="page-header">
    <div>
      <a href="/markets" class="text-xs text-[var(--color-text-muted)] hover:text-[var(--color-brand-300)]">← Mercados</a>
      <h1 class="page-title mt-1">{market.title}</h1>
      <div class="flex items-center gap-2 mt-1">
        <StatusBadge status={market.status} />
        <span class="badge badge-blue">{market.category}</span>
      </div>
    </div>
  </div>

  <div class="grid gap-4 lg:grid-cols-3">
    <div class="space-y-4 lg:col-span-2">
      <div class="card">
        <h2 class="text-sm font-semibold text-[var(--color-text-secondary)] uppercase tracking-wide mb-3">Descripción</h2>
        <p class="text-sm text-[var(--color-text-primary)]">{market.description}</p>
      </div>

      <div class="card">
        <h2 class="text-sm font-semibold text-[var(--color-text-secondary)] uppercase tracking-wide mb-4">Resultados posibles</h2>
        <div class="space-y-4">
          {#each market.outcomes as outcome}
            <div>
              <div class="flex items-center justify-between mb-1.5">
                <span class="text-sm font-medium text-[var(--color-text-primary)]">
                  {outcome.label}
                  {#if market.resolvedOutcome === outcome.label}
                    <span class="ml-2 text-[var(--color-emerald-400)] text-xs">✓ Ganador</span>
                  {/if}
                </span>
                <span class="text-sm font-semibold tabular-nums text-[var(--color-text-primary)]">{outcome.probability}%</span>
              </div>
              <ProgressBar value={outcome.probability} color={market.resolvedOutcome === outcome.label ? 'emerald' : 'brand'} />
            </div>
          {/each}
        </div>
      </div>
    </div>

    <div class="space-y-4">
      <div class="card">
        <h2 class="text-sm font-semibold text-[var(--color-text-secondary)] uppercase tracking-wide mb-3">Estadísticas</h2>
        <dl class="space-y-3">
          <div class="flex justify-between text-sm">
            <dt class="text-[var(--color-text-muted)]">Volumen total</dt>
            <dd class="font-semibold tabular-nums">{formatCompact(market.totalVolume)} ₲</dd>
          </div>
          <div class="flex justify-between text-sm">
            <dt class="text-[var(--color-text-muted)]">Participantes</dt>
            <dd class="font-semibold tabular-nums">{market.participantCount.toLocaleString('es-PY')}</dd>
          </div>
          <div class="flex justify-between text-sm">
            <dt class="text-[var(--color-text-muted)]">Creado</dt>
            <dd class="text-xs text-right">{formatDateTime(market.createdAt)}</dd>
          </div>
          <div class="flex justify-between text-sm">
            <dt class="text-[var(--color-text-muted)]">Cierra</dt>
            <dd class="text-xs text-right">{formatDateTime(market.closesAt)}</dd>
          </div>
          {#if market.resolvedAt}
            <div class="flex justify-between text-sm">
              <dt class="text-[var(--color-text-muted)]">Resuelto</dt>
              <dd class="text-xs text-right">{formatDateTime(market.resolvedAt)}</dd>
            </div>
          {/if}
        </dl>
      </div>

      {#if market.status === 'open'}
        <div class="space-y-2">
          <Button variant="danger" class="w-full">Cerrar mercado</Button>
          <Button variant="success" class="w-full">Resolver mercado</Button>
        </div>
      {/if}
    </div>
  </div>
{/if}
