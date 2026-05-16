<script lang="ts">
  import { onMount } from 'svelte';
  import './layout.css';
  import Navigation from '$lib/components/Navigation.svelte';
  import { initAuth } from '$lib/auth';
  import { ensureConfig } from '$lib/runtime';

  let { children } = $props();

  onMount(async () => {
    await ensureConfig();
    initAuth();
  });
</script>

<div class="flex flex-col min-h-screen">
  <Navigation />

  <main class="flex-grow">
    {@render children()}
  </main>

  <footer class="border-t border-border mt-12 py-8 bg-background">
    <div class="container mx-auto px-4 text-center text-sm text-muted">
      &copy; {new Date().getTime() ? new Date().getFullYear() : 2026} Guarani Markets. Todos los derechos reservados.
    </div>
  </footer>
</div>
