<script lang="ts">
  import { onMount } from 'svelte';
  import NavItem from './ui/NavItem.svelte';
  import { page } from '$app/stores';
  import { onAuthChange, logout, type AuthState } from '$lib/auth';
  import { ensureConfig } from '$lib/runtime';

  let currentPath = $derived($page.url.pathname);
  let user = $state<AuthState['user']>(null);
  let profile = $state<AuthState['profile']>(null);
  let mobileOpen = $state(false);
  let adminUrl = $state('/admin');

  let navItems = [
    { name: 'Mercados', path: '/' },
    { name: 'Dashboard', path: '/dashboard' },
    { name: 'Leaderboard', path: '/leaderboard' },
  ];

  onMount(async () => {
    const cfg = await ensureConfig();
    adminUrl = cfg.admin_base_url;
    return onAuthChange((state: AuthState) => {
      user = state.user;
      profile = state.profile;
    });
  });
</script>

<header class="sticky top-0 z-50 w-full border-b border-border bg-background/80 backdrop-blur">
  <div class="container mx-auto px-4 h-16 flex items-center justify-between">
    <div class="flex items-center gap-8">
      <a href="/" class="font-heading font-bold text-xl tracking-tight text-foreground flex items-center gap-2">
        <span class="w-8 h-8 rounded-full bg-success flex items-center justify-center text-background text-sm">GM</span>
        Guarani
      </a>

      <nav class="hidden md:flex items-center gap-1">
        {#each navItems as item}
          <NavItem href={item.path} active={currentPath === item.path || currentPath.startsWith(item.path + '/')}>
            {item.name}
          </NavItem>
        {/each}
      </nav>
    </div>

    <div class="flex items-center gap-4">
      {#if user}
        <a href="/dashboard" class="text-sm text-muted hover:text-foreground transition-colors hidden sm:block">
          ₲ {profile?.balance.toLocaleString('es-PY') ?? '0'}
        </a>
        {#if profile?.is_admin}
          <a href={adminUrl} class="text-sm font-medium text-accent hover:underline hidden sm:block">
            Admin
          </a>
        {/if}
        <button onclick={logout} class="text-sm font-medium text-muted hover:text-danger transition-colors hidden sm:block">
          Cerrar Sesión
        </button>
      {:else}
        <a href="/login" class="text-sm font-medium text-muted hover:text-foreground transition-colors hidden sm:block">Iniciar Sesión</a>
        <a href="/register" class="bg-success text-background hover:bg-success/90 px-4 py-2 rounded-md text-sm font-semibold transition-colors">
          Registrarse
        </a>
      {/if}

      <button class="md:hidden p-2 text-muted hover:text-foreground" onclick={() => mobileOpen = !mobileOpen}>
        <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="18" y2="18"/></svg>
      </button>
    </div>
  </div>

  {#if mobileOpen}
    <div class="md:hidden border-t border-border bg-background/95 backdrop-blur">
      <div class="container mx-auto px-4 py-4 space-y-2">
        {#each navItems as item}
          <a href={item.path} class="block py-2 text-sm text-muted hover:text-foreground">{item.name}</a>
        {/each}
        {#if user}
          <button onclick={logout} class="block py-2 text-sm text-danger">Cerrar Sesión</button>
        {:else}
          <a href="/login" class="block py-2 text-sm text-muted hover:text-foreground">Iniciar Sesión</a>
          <a href="/register" class="block py-2 text-sm text-success font-semibold">Registrarse</a>
        {/if}
      </div>
    </div>
  {/if}
</header>
