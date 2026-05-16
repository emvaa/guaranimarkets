<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import Card from '$lib/components/ui/Card.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { login, onAuthChange, type AuthState } from '$lib/auth';

  let email = $state('');
  let password = $state('');
  let error = $state<string | null>(null);
  let loading = $state(false);

  onMount(() => {
    return onAuthChange((state: AuthState) => {
      if (state.user && !state.loading) {
        goto('/dashboard');
      }
    });
  });

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = null;
    loading = true;
    const ok = await login(email, password);
    loading = false;
    if (ok) {
      goto('/dashboard');
    } else {
      error = 'Email o contraseña incorrectos';
    }
  }
</script>

<div class="container mx-auto px-4 py-20 flex justify-center items-center min-h-[calc(100vh-200px)]">
  <Card class="w-full max-w-md p-8">
    <div class="text-center mb-8">
      <div class="w-12 h-12 rounded-full bg-success flex items-center justify-center text-background text-xl font-bold mx-auto mb-4">GM</div>
      <h1 class="text-2xl font-heading font-bold mb-2">Iniciar Sesión</h1>
      <p class="text-muted">Accedé a tu cuenta de Guarani Markets.</p>
    </div>

    {#if error}
      <div class="mb-4 p-3 rounded-md bg-danger/10 border border-danger/30 text-danger text-sm">{error}</div>
    {/if}

    <form class="space-y-5" onsubmit={handleSubmit}>
      <div>
        <label for="email" class="block text-sm font-medium text-foreground mb-1.5">Email</label>
        <input
          type="email"
          id="email"
          bind:value={email}
          class="w-full bg-background border border-border rounded-md py-2.5 px-3 text-foreground focus:outline-none focus:border-accent focus:ring-1 focus:ring-accent transition-all"
          placeholder="tucorreo@ejemplo.com"
          required
        />
      </div>

      <div>
        <label for="password" class="block text-sm font-medium text-foreground mb-1.5">Contraseña</label>
        <input
          type="password"
          id="password"
          bind:value={password}
          class="w-full bg-background border border-border rounded-md py-2.5 px-3 text-foreground focus:outline-none focus:border-accent focus:ring-1 focus:ring-accent transition-all"
          placeholder="••••••••"
          required
        />
      </div>

      <Button type="submit" variant="primary" class="w-full h-11 text-base" disabled={loading}>
        {loading ? 'Ingresando...' : 'Iniciar Sesión'}
      </Button>
    </form>

    <div class="mt-6 text-center text-sm text-muted">
      ¿No tenés cuenta? <a href="/register" class="text-foreground font-medium hover:underline">Registrate</a>
    </div>
  </Card>
</div>
