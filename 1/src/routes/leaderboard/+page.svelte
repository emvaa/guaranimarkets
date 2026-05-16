<script lang="ts">
  import { onMount } from 'svelte';
  import Card from '$lib/components/ui/Card.svelte';
  import Skeleton from '$lib/components/ui/Skeleton.svelte';
  import { supabase } from '$lib/supabase';

  let entries = $state<any[]>([]);
  let loading = $state(true);

  function avatarColor(name: string): string {
    const colors = ['bg-indigo-500', 'bg-purple-500', 'bg-emerald-500', 'bg-amber-500', 'bg-rose-500', 'bg-cyan-500'];
    let hash = 0;
    for (const c of name) hash = ((hash << 5) - hash + c.charCodeAt(0)) | 0;
    return colors[Math.abs(hash) % colors.length];
  }

  onMount(async () => {
    try {
      const { data } = await supabase
        .from('leaderboard')
        .select('*')
        .limit(50);
      if (data) entries = data;
    } catch {
      // fallback vacío
    }
    loading = false;
  });
</script>

<div class="container mx-auto px-4 py-12 max-w-4xl">
  <div class="mb-10 flex flex-col md:flex-row items-center justify-between gap-4">
    <div>
      <h1 class="text-3xl md:text-4xl font-heading font-bold mb-2">Leaderboard</h1>
      <p class="text-muted">Los mejores traders de Guarani Markets.</p>
    </div>
  </div>

  <Card class="overflow-hidden">
    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead>
          <tr class="border-b border-border bg-card-hover text-muted text-sm uppercase tracking-wider">
            <th class="px-6 py-4 font-medium">#</th>
            <th class="px-6 py-4 font-medium">Trader</th>
            <th class="px-6 py-4 font-medium text-right">Score</th>
            <th class="px-6 py-4 font-medium text-right">Victorias</th>
            <th class="px-6 py-4 font-medium text-right">Trades</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          {#if loading}
            {#each Array(8) as _}
              <tr>
                <td class="px-6 py-4"><Skeleton class="h-8 w-8 rounded-full" /></td>
                <td class="px-6 py-4"><Skeleton class="h-4 w-32" /></td>
                <td class="px-6 py-4"><Skeleton class="h-4 w-20 ml-auto" /></td>
                <td class="px-6 py-4"><Skeleton class="h-4 w-16 ml-auto" /></td>
                <td class="px-6 py-4"><Skeleton class="h-4 w-16 ml-auto" /></td>
              </tr>
            {/each}
          {:else if entries.length === 0}
            <tr>
              <td colspan="5" class="px-6 py-12 text-center text-muted">
                No hay traders en el leaderboard todavía.
              </td>
            </tr>
          {:else}
            {#each entries as entry, i}
              <tr class="hover:bg-card-hover/50 transition-colors group">
                <td class="px-6 py-4">
                  <span class="inline-flex items-center justify-center w-8 h-8 rounded-full {i < 3 ? 'bg-accent/10 text-accent font-bold' : 'text-muted font-medium'}">
                    {entry.position ?? i + 1}
                  </span>
                </td>
                <td class="px-6 py-4">
                  <div class="flex items-center gap-3">
                    <div class="w-8 h-8 rounded-full {avatarColor(entry.username)} flex items-center justify-center text-xs font-bold text-white shadow-sm">
                      {entry.username?.charAt(0)?.toUpperCase() ?? '?'}
                    </div>
                    <span class="font-medium text-foreground group-hover:text-accent transition-colors">
                      {entry.username}
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 text-right font-semibold text-foreground">
                  {entry.rank_score?.toLocaleString('es-PY') ?? '0'}
                </td>
                <td class="px-6 py-4 text-right text-success font-medium">
                  {entry.wins ?? 0}
                </td>
                <td class="px-6 py-4 text-right text-muted">
                  {entry.total_trades ?? 0}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </Card>
</div>
