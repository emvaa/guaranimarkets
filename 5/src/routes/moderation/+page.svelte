<script lang="ts">
  import { onMount } from 'svelte';
  import { moderation as moderationApi } from '$lib/api';
  import { formatRelative } from '$lib/utils';
  import type { ModerationAction } from '$lib/types';

  let actions = $state<ModerationAction[]>([]);
  let loading = $state(true);

  async function loadModeration() {
    loading = true;
    const res = await moderationApi.history(1);
    if (res.ok) actions = res.data.data;
    loading = false;
  }

  function actionBadge(action: string): string {
    const map: Record<string, string> = { ban: 'badge-disputed', unban: 'badge-open', suspend: 'badge-closed', warn: 'badge-blue', token_add: 'badge-open', token_remove: 'badge-closed' };
    return map[action] ?? 'badge';
  }

  function actionLabel(action: string): string {
    const map: Record<string, string> = { ban: 'Baneo', unban: 'Desbaneo', suspend: 'Suspensión', warn: 'Advertencia', token_add: '+ Fondos', token_remove: '- Fondos' };
    return map[action] ?? action;
  }

  onMount(loadModeration);
</script>

<svelte:head><title>Moderación · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Moderación</h1>
    <p class="page-subtitle">Historial de acciones de moderación</p>
  </div>
</div>

<div class="table-wrap">
  <table class="table">
    <thead><tr>
      <th>Acción</th><th>Usuario</th><th>Admin</th><th>Motivo</th><th>Fecha</th>
    </tr></thead>
    <tbody>
      {#if loading}
        {#each Array(3) as _}<tr><td colspan="5" class="py-4"><div class="skeleton h-4 w-full"></div></td></tr>{/each}
      {:else if actions.length === 0}
        <tr><td colspan="5" class="text-center text-text-muted py-8">Sin acciones de moderación</td></tr>
      {:else}
        {#each actions as a}
          <tr>
            <td><span class="badge {actionBadge(a.action)}">{actionLabel(a.action)}</span></td>
            <td class="font-medium">{a.targetUsername}</td>
            <td class="text-text-secondary">{a.adminUsername}</td>
            <td class="text-xs text-text-muted max-w-[200px] truncate">{a.reason}</td>
            <td class="text-xs text-text-muted">{formatRelative(a.createdAt)}</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>
