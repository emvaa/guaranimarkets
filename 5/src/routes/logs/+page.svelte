<script lang="ts">
  import { onMount } from 'svelte';
  import { financialLogs } from '$lib/api';
  import { formatCompact, formatDateTime } from '$lib/utils';
  import type { FinancialLogType, FinancialLog } from '$lib/types';

  let logs = $state<FinancialLog[]>([]);
  let filterType = $state<FinancialLogType | 'all'>('all');
  let search = $state('');
  let loading = $state(true);

  const types: { value: FinancialLogType | 'all'; label: string; emoji: string }[] = [
    { value: 'all', label: 'Todos', emoji: '📋' },
    { value: 'bet', label: 'Apuestas', emoji: '🎯' },
    { value: 'payout', label: 'Pagos', emoji: '💸' },
    { value: 'token_add', label: 'Recarga', emoji: '➕' },
    { value: 'token_remove', label: 'Retiro', emoji: '➖' },
    { value: 'market_fee', label: 'Comisión', emoji: '🏦' },
    { value: 'refund', label: 'Reembolso', emoji: '↩️' }
  ];

  const filtered = $derived(
    logs.filter((l) => {
      const matchType = filterType === 'all' || l.type === filterType;
      const matchSearch = !search || l.username.toLowerCase().includes(search.toLowerCase()) || l.marketTitle?.toLowerCase().includes(search.toLowerCase());
      return matchType && matchSearch;
    })
  );

  const typeEmoji: Record<string, string> = {
    bet: '🎯', payout: '💸', token_add: '➕', token_remove: '➖', market_fee: '🏦', refund: '↩️'
  };

  const typeLabel: Record<string, string> = {
    bet: 'Apuesta', payout: 'Pago', token_add: 'Recarga', token_remove: 'Retiro', market_fee: 'Comisión', refund: 'Reembolso'
  };

  async function loadLogs() {
    loading = true;
    const res = await financialLogs.list(1);
    if (res.ok) logs = res.data.data;
    loading = false;
  }

  function amountClass(amount: number): string {
    if (amount > 0) return 'text-emerald-400';
    if (amount < 0) return 'text-rose-400';
    return '';
  }

  onMount(loadLogs);
</script>

<svelte:head><title>Logs Financieros · Guarani Markets Admin</title></svelte:head>

<div class="page-header">
  <div>
    <h1 class="page-title">Logs Financieros</h1>
    <p class="page-subtitle">Registro de transacciones y movimientos</p>
  </div>
</div>

<div class="flex flex-wrap gap-3 mb-4 items-center">
  <div class="flex gap-2 flex-wrap">
    {#each types as t}
      <button class="btn btn-sm {filterType === t.value ? 'btn-primary' : 'btn-secondary'}" onclick={() => filterType = t.value}>
        {t.emoji} {t.label}
      </button>
    {/each}
  </div>
  <input class="input max-w-xs ml-auto" placeholder="Buscar..." bind:value={search} />
</div>

<div class="table-wrap">
  <table class="table">
    <thead><tr>
      <th>Tipo</th><th>Usuario</th><th>Mercado</th><th>Monto</th><th>Balance</th><th>Nota</th><th>Fecha</th>
    </tr></thead>
    <tbody>
      {#if loading}
        {#each Array(5) as _}<tr><td colspan="7" class="py-4"><div class="skeleton h-4 w-full"></div></td></tr>{/each}
      {:else if filtered.length === 0}
        <tr><td colspan="7" class="text-center text-text-muted py-8">No hay movimientos</td></tr>
      {:else}
        {#each filtered as l}
          <tr>
            <td><span class="text-base">{typeEmoji[l.type] ?? '📄'}</span> <span class="text-xs text-text-secondary">{typeLabel[l.type] ?? l.type}</span></td>
            <td class="text-sm font-medium">{l.username}</td>
            <td class="text-xs text-text-secondary max-w-xs truncate">{l.marketTitle ?? '—'}</td>
            <td class="font-mono text-sm font-semibold {amountClass(l.amount)}">{l.amount > 0 ? '+' : ''}{formatCompact(l.amount)} ₲</td>
            <td class="font-mono text-xs text-text-secondary">{formatCompact(l.balanceAfter)} ₲</td>
            <td class="text-xs text-text-muted max-w-[120px] truncate">{l.note}</td>
            <td class="text-xs text-text-muted">{formatDateTime(l.createdAt)}</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>
