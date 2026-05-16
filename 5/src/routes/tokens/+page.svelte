<script lang="ts">
  import { onMount } from 'svelte';
  import Button from '$lib/components/Button.svelte';
  import { tokens as tokensApi, users as usersApi } from '$lib/api';
  import { formatCompact, formatDateTime, avatarColor } from '$lib/utils';
  import type { TokenOperation, User } from '$lib/types';

  let ops = $state<TokenOperation[]>([]);
  let users = $state<User[]>([]);
  let selectedUserId = $state('');
  let amount = $state(0);
  let reason = $state('');
  let opType = $state<'add' | 'remove'>('add');
  let loading = $state(false);
  let loadingPage = $state(true);
  let successMsg = $state('');

  const selectedUser = $derived(users.find((u) => u.id === selectedUserId));

  async function loadData() {
    loadingPage = true;
    const [uRes, oRes] = await Promise.all([
      usersApi.list(1),
      tokensApi.history(undefined, 1)
    ]);
    if (uRes.ok) users = uRes.data.data;
    if (oRes.ok) ops = oRes.data.data;
    loadingPage = false;
  }

  async function submit() {
    if (!selectedUserId || amount <= 0) return;
    loading = true;
    if (opType === 'add') await tokensApi.add(selectedUserId, amount, reason);
    else await tokensApi.remove(selectedUserId, amount, reason);
    successMsg = `${opType === 'add' ? 'Agregadas' : 'Quitadas'} ${amount.toLocaleString()} ₲ a ${selectedUser?.username}`;
    loading = false;
    amount = 0; reason = '';
    await loadData();
    setTimeout(() => (successMsg = ''), 3000);
  }

  onMount(loadData);
</script>

<svelte:head><title>Fichas · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Fichas</h1>
    <p class="page-subtitle">Gestión de fichas (tokens) de usuarios</p>
  </div>
</div>

{#if successMsg}
  <div class="alert alert-success mb-4">{successMsg}</div>
{/if}

<div class="card mb-6">
  <h2 class="text-sm font-semibold text-text-primary mb-4">
    {opType === 'add' ? 'Agregar Fondos' : 'Quitar Fondos'}
  </h2>
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 items-end">
    <div>
      <label class="label">Usuario</label>
      <select class="select" bind:value={selectedUserId}>
        <option value="">Seleccionar...</option>
        {#each users as u}
          <option value={u.id}>{u.username}</option>
        {/each}
      </select>
    </div>
    <div>
      <label class="label">Tipo</label>
      <div class="flex gap-2">
        <button class="btn btn-sm {opType === 'add' ? 'btn-success' : 'btn-secondary'}" onclick={() => opType = 'add'}>Agregar</button>
        <button class="btn btn-sm {opType === 'remove' ? 'btn-danger' : 'btn-secondary'}" onclick={() => opType = 'remove'}>Quitar</button>
      </div>
    </div>
    <div>
      <label class="label">Monto (₲)</label>
      <input class="input" type="number" bind:value={amount} min={1} placeholder="10000" />
    </div>
    <div>
      <label class="label">Motivo</label>
      <input class="input" bind:value={reason} placeholder="Ej: Bono de bienvenida" />
    </div>
  </div>
  <div class="mt-4 flex justify-end">
    <Button variant="primary" onclick={submit} disabled={loading || !selectedUserId || amount <= 0}>
      {loading ? 'Procesando...' : `${opType === 'add' ? 'Agregar' : 'Quitar'} Fondos`}
    </Button>
  </div>
</div>

<div class="table-wrap">
  <table class="table">
    <thead><tr>
      <th>Usuario</th><th>Tipo</th><th>Monto</th><th>Motivo</th><th>Fecha</th>
    </tr></thead>
    <tbody>
      {#if loadingPage}
        {#each Array(3) as _}<tr><td colspan="5" class="py-4"><div class="skeleton h-4 w-full"></div></td></tr>{/each}
      {:else if ops.length === 0}
        <tr><td colspan="5" class="text-center text-text-muted py-8">Sin movimientos de fichas</td></tr>
      {:else}
        {#each ops as o}
          <tr>
            <td class="font-medium">{o.username}</td>
            <td>
              <span class="badge {o.type === 'add' ? 'badge-open' : 'badge-closed'}">
                {o.type === 'add' ? '➕ Recarga' : '➖ Retiro'}
              </span>
            </td>
            <td class="font-mono font-semibold {o.type === 'add' ? 'text-emerald-400' : 'text-rose-400'}">
              {o.type === 'add' ? '+' : '-'}{formatCompact(o.amount)} ₲
            </td>
            <td class="text-xs text-text-muted max-w-[200px] truncate">{o.reason}</td>
            <td class="text-xs text-text-muted">{formatDateTime(o.createdAt)}</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>
