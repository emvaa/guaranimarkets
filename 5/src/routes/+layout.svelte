<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/stores';
  import '../app.css';
  import Sidebar from '$lib/components/Sidebar.svelte';
  import { ensureConfig } from '$lib/runtime';
  import type { Snippet } from 'svelte';

  interface Props { children: Snippet; }
  let { children }: Props = $props();

  let isLoginPage = $derived($page.url.pathname === '/login');

  onMount(async () => {
    await ensureConfig();
    const token = localStorage.getItem('gm_token');
    const isAdmin = localStorage.getItem('gm_admin');
    if (!token || !isAdmin) {
      if ($page.url.pathname !== '/login') {
        goto('/login');
      }
    }
  });
</script>

{#if isLoginPage}
  {@render children()}
{:else}
  <div class="flex min-h-screen flex-col md:flex-row">
    <Sidebar />
    <main class="flex-1 overflow-y-auto">
      <div class="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
        {@render children()}
      </div>
    </main>
  </div>
{/if}
