<script lang="ts">
  import { onMount } from 'svelte';
  import StatusBadge from '$lib/components/StatusBadge.svelte';
  import Button from '$lib/components/Button.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import { users as usersApi, tokens as tokensApi } from '$lib/api';
  import { formatCurrency, formatRelative, avatarColor } from '$lib/utils';
  import type { User, UserStatus } from '$lib/types';

  let userList = $state<User[]>([]);
  let search = $state('');
  let filterStatus = $state<UserStatus | 'all'>('all');
  let loading = $state(true);

  let showBanModal = $state(false);
  let showTokenModal = $state(false);
  let banTarget = $state<User | null>(null);
  let tokenTarget = $state<User | null>(null);
  let banReason = $state('');
  let tokenAmount = $state(0);
  let tokenType = $state<'add' | 'remove'>('add');
  let tokenReason = $state('');
  let actionLoading = $state(false);

  const filtered = $derived(
    userList.filter((u) => {
      const matchSearch = !search || u.username.toLowerCase().includes(search.toLowerCase()) || u.email.toLowerCase().includes(search.toLowerCase());
      const matchStatus = filterStatus === 'all' || u.status === filterStatus;
      return matchSearch && matchStatus;
    })
  );

  async function loadUsers() {
    loading = true;
    const res = await usersApi.list(1);
    if (res.ok) userList = res.data.data;
    loading = false;
  }

  function openBan(user: User) {
    banTarget = user; banReason = ''; showBanModal = true;
  }

  function openToken(user: User, type: 'add' | 'remove') {
    tokenTarget = user; tokenType = type; tokenAmount = 0; tokenReason = ''; showTokenModal = true;
  }

  async function handleBan() {
    if (!banTarget) return;
    actionLoading = true;
    await usersApi.ban(banTarget.id, banReason);
    actionLoading = false; showBanModal = false; await loadUsers();
  }

  async function handleUnban(userId: string) {
    await usersApi.unban(userId);
    await loadUsers();
  }

  async function handleToken() {
    if (!tokenTarget) return;
    actionLoading = true;
    if (tokenType === 'add') await tokensApi.add(tokenTarget.id, tokenAmount, tokenReason);
    else await tokensApi.remove(tokenTarget.id, tokenAmount, tokenReason);
    actionLoading = false; showTokenModal = false; await loadUsers();
  }

  onMount(loadUsers);
</script>

<svelte:head><title>Usuarios · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Usuarios</h1>
    <p class="page-subtitle">Gestión de usuarios y moderación</p>
  </div>
</div>

<div class="flex flex-wrap gap-3 mb-4 items-center">
  <input class="input max-w-xs" placeholder="Buscar por usuario o email..." bind:value={search} />
  <div class="flex gap-2">
    {['all', 'active', 'suspended', 'banned'].map((s) => (
      <button class="btn btn-sm {filterStatus === s ? 'btn-primary' : 'btn-secondary'}" onclick={() => filterStatus = s as typeof filterStatus}>
        {s === 'all' ? 'Todos' : s}
      </button>
    ))}
  </div>
</div>

<div class="table-wrap">
  <table class="table">
    <thead><tr>
      <th>Usuario</th><th>Email</th><th>Rol</th><th>Balance</th><th>Ganado</th><th>Estado</th><th>Última actividad</th><th>Acciones</th>
    </tr></thead>
    <tbody>
      {#if loading}
        {#each Array(5) as _}<tr><td colspan="8" class="py-4"><div class="skeleton h-4 w-full"></div></td></tr>{/each}
      {:else if filtered.length === 0}
        <tr><td colspan="8" class="text-center text-text-muted py-8">No hay usuarios</td></tr>
      {:else}
        {#each filtered as u}
          <tr>
            <td>
              <div class="flex items-center gap-2">
                <div class="w-7 h-7 rounded-full {avatarColor(u.username)} flex items-center justify-center text-xs font-bold text-white">{u.username.charAt(0).toUpperCase()}</div>
                <span class="font-medium">{u.username}</span>
              </div>
            </td>
            <td class="text-xs text-text-secondary">{u.email}</td>
            <td><span class="badge badge-blue">{u.role}</span></td>
            <td class="font-mono text-xs">{formatCurrency(u.balance)}</td>
            <td class="font-mono text-xs">{formatCurrency(u.totalWon)}</td>
            <td><StatusBadge status={u.status} /></td>
            <td class="text-xs">{formatRelative(u.lastActiveAt)}</td>
            <td>
              <div class="flex gap-1">
                {#if u.status === 'active' || u.status === 'suspended'}
                  <button class="btn btn-sm btn-danger" onclick={() => openBan(u)}>Banear</button>
                {:else if u.status === 'banned'}
                  <button class="btn btn-sm btn-success" onclick={() => handleUnban(u.id)}>Desbanear</button>
                {/if}
                <button class="btn btn-sm btn-secondary" onclick={() => openToken(u, 'add')}>+₲</button>
                <button class="btn btn-sm btn-secondary" onclick={() => openToken(u, 'remove')}>-₲</button>
              </div>
            </td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

<Modal bind:open={showBanModal} title="Banear Usuario" description={banTarget?.username ?? ''}>
  <div class="space-y-4">
    <div><label class="label">Motivo</label><textarea class="input" bind:value={banReason} rows={3} placeholder="Razón del baneo"></textarea></div>
    <div class="flex justify-end gap-2">
      <Button variant="secondary" onclick={() => showBanModal = false}>Cancelar</Button>
      <Button variant="danger" onclick={handleBan} disabled={actionLoading}>Banear</Button>
    </div>
  </div>
</Modal>

<Modal bind:open={showTokenModal} title={tokenType === 'add' ? 'Agregar Fondos' : 'Quitar Fondos'} description={tokenTarget?.username ?? ''}>
  <div class="space-y-4">
    <div><label class="label">Monto (₲)</label><input class="input" type="number" bind:value={tokenAmount} min={1} /></div>
    <div><label class="label">Motivo</label><input class="input" bind:value={tokenReason} placeholder="Ej: Bono, ajuste" /></div>
    <div class="flex justify-end gap-2">
      <Button variant="secondary" onclick={() => showTokenModal = false}>Cancelar</Button>
      <Button variant={tokenType === 'add' ? 'success' : 'danger'} onclick={handleToken} disabled={actionLoading}>Confirmar</Button>
    </div>
  </div>
</Modal>
