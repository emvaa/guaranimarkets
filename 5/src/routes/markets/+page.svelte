<script lang="ts">
  import { onMount } from 'svelte';
  import StatusBadge from '$lib/components/StatusBadge.svelte';
  import Button from '$lib/components/Button.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import { markets as marketsApi } from '$lib/api';
  import { formatCompact, formatDate } from '$lib/utils';
  import type { Market, MarketStatus, CreateMarketPayload } from '$lib/types';

  let marketList = $state<Market[]>([]);
  let filter = $state<MarketStatus | 'all'>('all');
  let showCreateModal = $state(false);
  let showResolveModal = $state(false);
  let resolveTarget = $state<Market | null>(null);
  let resolveOutcome = $state('');
  let createLoading = $state(false);
  let loading = $state(true);

  const filtered = $derived(
    filter === 'all' ? marketList : marketList.filter((m) => m.status === filter)
  );

  let form = $state<CreateMarketPayload>({
    title: '', description: '', category: 'Deportes', closesAt: '',
    outcomes: [{ label: '' }, { label: '' }]
  });

  const categories = ['Deportes', 'Economía', 'Política', 'Infraestructura', 'Entretenimiento', 'Tecnología'];

  async function loadMarkets() {
    loading = true;
    const res = await marketsApi.list(1);
    if (res.ok) marketList = res.data.data;
    loading = false;
  }

  function openResolve(market: Market) {
    resolveTarget = market;
    resolveOutcome = market.outcomes[0]?.id ?? '';
    showResolveModal = true;
  }

  async function closeMarket(id: string) {
    await marketsApi.close(id);
    await loadMarkets();
  }

  async function resolveMarketFn() {
    if (!resolveTarget || !resolveOutcome) return;
    await marketsApi.resolve(resolveTarget.id, { outcomeId: resolveOutcome });
    showResolveModal = false;
    resolveTarget = null;
    await loadMarkets();
  }

  async function deleteMarket(id: string) {
    if (!confirm('¿Cancelar este mercado? Se reembolsarán todas las apuestas.')) return;
    await marketsApi.delete(id);
    await loadMarkets();
  }

  async function handleCreate(e: Event) {
    e.preventDefault();
    createLoading = true;
    const res = await marketsApi.create(form);
    createLoading = false;
    if (res.ok) {
      showCreateModal = false;
      form = { title: '', description: '', category: 'Deportes', closesAt: '', outcomes: [{ label: '' }, { label: '' }] };
      await loadMarkets();
    }
  }

  onMount(loadMarkets);
</script>

<svelte:head><title>Mercados · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Mercados</h1>
    <p class="page-subtitle">Gestión de mercados de predicción</p>
  </div>
  <Button variant="primary" onclick={() => showCreateModal = true}>+ Crear Mercado</Button>
</div>

<div class="flex gap-2 mb-4 flex-wrap">
  {['all', 'open', 'closed', 'resolved', 'disputed'].map((s) => (
    <button
      class="btn btn-sm {filter === s ? 'btn-primary' : 'btn-secondary'}"
      onclick={() => filter = s as typeof filter}
    >{s === 'all' ? 'Todos' : s}</button>
  ))}
</div>

<div class="table-wrap">
  <table class="table">
    <thead>
      <tr>
        <th>Título</th>
        <th>Categoría</th>
        <th>Volumen</th>
        <th>Participantes</th>
        <th>Estado</th>
        <th>Cierre</th>
        <th>Acciones</th>
      </tr>
    </thead>
    <tbody>
      {#if loading}
        {#each Array(5) as _}
          <tr>
            <td colspan="7" class="py-4"><div class="skeleton h-4 w-full"></div></td>
          </tr>
        {/each}
      {:else if filtered.length === 0}
        <tr><td colspan="7" class="text-center text-text-muted py-8">No hay mercados</td></tr>
      {:else}
        {#each filtered as m}
          <tr>
            <td class="max-w-xs truncate font-medium">{m.title}</td>
            <td><span class="badge badge-blue">{m.category}</span></td>
            <td>{formatCompact(m.totalVolume)} ₲</td>
            <td>{m.participantCount}</td>
            <td><StatusBadge status={m.status} /></td>
            <td class="text-xs">{formatDate(m.closesAt)}</td>
            <td>
              <div class="flex gap-1">
                {#if m.status === 'open'}
                  <button class="btn btn-sm btn-secondary" onclick={() => closeMarket(m.id)}>Cerrar</button>
                  <button class="btn btn-sm btn-success" onclick={() => openResolve(m)}>Resolver</button>
                  <button class="btn btn-sm btn-danger" onclick={() => deleteMarket(m.id)}>Cancelar</button>
                {:else if m.status === 'resolved'}
                  <StatusBadge status="resolved" />
                {:else}
                  <span class="text-xs text-text-muted">—</span>
                {/if}
              </div>
            </td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

<Modal bind:open={showCreateModal} title="Crear Mercado" description="Ingresá los detalles del nuevo mercado de predicción">
  <form onsubmit={handleCreate} class="space-y-4">
    <div>
      <label class="label">Título</label>
      <input class="input" bind:value={form.title} placeholder="Ej: ¿Subirá el dólar sobre 8.000 ₲?" required />
    </div>
    <div>
      <label class="label">Descripción</label>
      <textarea class="input" bind:value={form.description} rows={3} placeholder="Descripción detallada del mercado" required></textarea>
    </div>
    <div class="grid grid-cols-2 gap-4">
      <div>
        <label class="label">Categoría</label>
        <select class="select" bind:value={form.category}>
          {#each categories as c}<option>{c}</option>{/each}
        </select>
      </div>
      <div>
        <label class="label">Cierre</label>
        <input class="input" type="datetime-local" bind:value={form.closesAt} required />
      </div>
    </div>
    {#each form.outcomes as outcome, i}
      <div>
        <label class="label">Resultado {i + 1}</label>
        <input class="input" bind:value={outcome.label} placeholder="Ej: Sí supera / No supera" required />
      </div>
    {/each}
    <div class="flex justify-end gap-2 pt-2">
      <Button variant="secondary" onclick={() => showCreateModal = false}>Cancelar</Button>
      <Button type="submit" variant="primary" disabled={createLoading}>{createLoading ? 'Creando...' : 'Crear'}</Button>
    </div>
  </form>
</Modal>

<Modal bind:open={showResolveModal} title="Resolver Mercado" description={resolveTarget?.title ?? ''}>
  <div class="space-y-4">
    <label class="label">Resultado ganador</label>
    <select class="select" bind:value={resolveOutcome}>
      {#each resolveTarget?.outcomes ?? [] as o}
        <option value={o.id}>{o.label}</option>
      {/each}
    </select>
    <div class="flex justify-end gap-2 pt-2">
      <Button variant="secondary" onclick={() => showResolveModal = false}>Cancelar</Button>
      <Button variant="primary" onclick={resolveMarketFn}>Confirmar Resolución</Button>
    </div>
  </div>
</Modal>
