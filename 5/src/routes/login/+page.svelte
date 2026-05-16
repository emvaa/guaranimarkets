<script lang="ts">
  import { goto } from '$app/navigation';
  import { auth } from '$lib/api';

  let email = $state('');
  let password = $state('');
  let error = $state<string | null>(null);
  let loading = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = null;
    loading = true;

    const result = await auth.login(email, password);
    loading = false;

    if (result.ok) {
      localStorage.setItem('gm_admin', 'true');
      goto('/');
    } else {
      error = result.error;
    }
  }
</script>

<div class="min-h-screen bg-surface-0 flex items-center justify-center px-4">
  <div class="w-full max-w-sm">
    <div class="text-center mb-8">
      <div class="w-14 h-14 rounded-2xl bg-brand-500 flex items-center justify-center text-2xl font-bold text-white mx-auto mb-4 shadow-lg shadow-brand-500/20">
        G
      </div>
      <h1 class="text-xl font-bold text-text-primary">Panel de Administración</h1>
      <p class="text-sm text-text-secondary mt-1">Guarani Markets</p>
    </div>

    <div class="card">
      {#if error}
        <div class="alert alert-error mb-4">{error}</div>
      {/if}

      <form onsubmit={handleSubmit} class="space-y-4">
        <div>
          <label class="label" for="email">Email</label>
          <input
            id="email"
            type="email"
            bind:value={email}
            class="input"
            placeholder="admin@guaranimarkets.com"
            required
          />
        </div>
        <div>
          <label class="label" for="password">Contraseña</label>
          <input
            id="password"
            type="password"
            bind:value={password}
            class="input"
            placeholder="••••••••"
            required
          />
        </div>
        <button type="submit" class="btn btn-primary w-full" disabled={loading}>
          {loading ? 'Ingresando...' : 'Iniciar Sesión'}
        </button>
      </form>
    </div>

    <p class="text-center text-xs text-text-muted mt-6">
      Solo para administradores autorizados
    </p>
  </div>
</div>
