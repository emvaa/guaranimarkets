<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import Card from '$lib/components/ui/Card.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import Skeleton from '$lib/components/ui/Skeleton.svelte';
  import { onAuthChange, type AuthState } from '$lib/auth';
  import { fetchAccount, fetchAccountBets, type Account, type Bet } from '$lib/api';
  import { getSupabase } from '$lib/supabase';

  let loading = $state(true);
  let user = $state<AuthState['user']>(null);
  let profile = $state<AuthState['profile']>(null);
  let account: Account | null = $state(null);
  let bets: Bet[] = $state([]);

  onMount(() => {
    return onAuthChange(async (state: AuthState) => {
      user = state.user;
      profile = state.profile;
      if (!state.loading && !state.user) {
        goto('/login');
      }
      if (state.user && state.profile) {
        try {
          account = await fetchAccount(state.user.id);
          bets = await fetchAccountBets(state.user.id);
        } catch {
          const sb = await getSupabase();
          const { data: betsData } = await sb
            .from('bets')
            .select('*')
            .eq('account_id', state.user.id);
          if (betsData) bets = betsData as unknown as Bet[];
        }
        loading = false;
      }
    });
  });
</script>

<div class="container mx-auto px-4 py-12">
  <div class="flex justify-between items-end mb-8 border-b border-border pb-4">
    <div>
      <h1 class="text-3xl font-heading font-bold">Dashboard</h1>
      <p class="text-muted mt-1">Bienvenido de vuelta, {profile?.display_name ?? profile?.username ?? 'Trader'}</p>
    </div>
  </div>

  {#if loading}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      {#each Array(3) as _}
        <Card class="p-6">
          <Skeleton class="h-4 w-24 mb-3" />
          <Skeleton class="h-8 w-36 mb-2" />
          <Skeleton class="h-3 w-20" />
        </Card>
      {/each}
    </div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <Card class="p-6">
        <p class="text-sm text-muted mb-1">Balance</p>
        <p class="text-3xl font-heading font-bold text-success">
          ₲ {account?.balance.toLocaleString('es-PY') ?? profile?.balance.toLocaleString('es-PY') ?? '0'}
        </p>
        <p class="text-xs text-muted mt-2">Disponible para operar</p>
      </Card>
      <Card class="p-6">
        <p class="text-sm text-muted mb-1">Ganado Total</p>
        <p class="text-3xl font-heading font-bold text-foreground">
          ₲ {(profile?.total_earned ?? 0).toLocaleString('es-PY')}
        </p>
        <p class="text-xs text-muted mt-2">{profile?.wins ?? 0} victorias</p>
      </Card>
      <Card class="p-6">
        <p class="text-sm text-muted mb-1">Ranking</p>
        <p class="text-3xl font-heading font-bold text-accent">
          {profile?.rank_score ?? 0}
        </p>
        <p class="text-xs text-muted mt-2">Score global</p>
      </Card>
    </div>

    <Card class="p-6 mb-8">
      <h2 class="text-lg font-heading font-bold mb-4">Tus Apuestas Recientes</h2>
      {#if bets.length === 0}
        <p class="text-muted text-sm">Todavía no hiciste ninguna apuesta.</p>
        <a href="/" class="text-accent text-sm hover:underline mt-2 inline-block">Explorar mercados</a>
      {:else}
        <div class="space-y-3">
          {#each bets.slice(0, 10) as bet}
            <div class="flex justify-between items-center py-2 border-b border-border last:border-0">
              <div>
                <p class="text-sm font-medium">{bet.side === 'yes' ? 'SÍ' : 'NO'} — {bet.market_id.slice(0, 8)}</p>
                <p class="text-xs text-muted">{new Date(bet.created_at).toLocaleDateString('es-PY')}</p>
              </div>
              <div class="text-right">
                <p class="text-sm font-medium">₲ {bet.amount_in.toLocaleString('es-PY')}</p>
                <p class="text-xs {bet.status === 'won' ? 'text-success' : bet.status === 'lost' ? 'text-danger' : 'text-muted'}">{bet.status}</p>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </Card>
  {/if}
</div>
