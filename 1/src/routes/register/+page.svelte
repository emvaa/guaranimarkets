<script lang="ts">
  import { goto } from '$app/navigation';
  import Card from '$lib/components/ui/Card.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { register } from '$lib/auth';

  let username = $state('');
  let email = $state('');
  let password = $state('');
  let error = $state<string | null>(null);
  let success = $state(false);
  let loading = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = null;
    loading = true;
    const ok = await register(email, password, username);
    loading = false;
    if (ok) {
      success = true;
    }
  }
</script>

<div class="container mx-auto px-4 py-20 flex justify-center items-center min-h-[calc(100vh-200px)]">
  <Card class="w-full max-w-md p-8">
    <div class="text-center mb-8">
      <div class="w-12 h-12 rounded-full bg-success flex items-center justify-center text-background text-xl font-bold mx-auto mb-4">GM</div>
      <h1 class="text-2xl font-heading font-bold mb-2">Crear Cuenta</h1>
      <p class="text-muted">Empezá a operar en los eventos más importantes del Paraguay y el mundo.</p>
    </div>

    {#if error}
      <div class="mb-4 p-3 rounded-md bg-danger/10 border border-danger/30 text-danger text-sm">{error}</div>
    {/if}

    {#if success}
      <div class="mb-4 p-3 rounded-md bg-success/10 border border-success/30 text-success text-sm">
        Cuenta creada con éxito. Revisá tu email para verificar la cuenta.
      </div>
      <Button variant="primary" class="w-full" onclick={() => goto('/login')}>
        Ir a Iniciar Sesión
      </Button>
    {:else}
      <form class="space-y-5" onsubmit={handleSubmit}>
        <div>
          <label for="username" class="block text-sm font-medium text-foreground mb-1.5">Nombre de usuario</label>
          <input
            type="text"
            id="username"
            bind:value={username}
            class="w-full bg-background border border-border rounded-md py-2.5 px-3 text-foreground focus:outline-none focus:border-accent focus:ring-1 focus:ring-accent transition-all"
            placeholder="usuario_py"
            required
          />
        </div>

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
            minlength={8}
          />
        </div>

        <Button type="submit" variant="primary" class="w-full h-11 text-base" disabled={loading}>
          {loading ? 'Creando cuenta...' : 'Crear Cuenta'}
        </Button>
      </form>
    {/if}

    <div class="mt-6 text-center text-sm text-muted">
      ¿Ya tenés cuenta? <a href="/login" class="text-foreground font-medium hover:underline">Iniciá sesión</a>
    </div>
  </Card>
</div>
