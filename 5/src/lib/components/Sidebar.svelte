<script lang="ts">
	import { page } from '$app/stores';

	interface NavItem {
		href: string;
		label: string;
		emoji: string;
	}

	const nav: NavItem[] = [
		{ href: '/', label: 'Dashboard', emoji: '📊' },
		{ href: '/markets', label: 'Mercados', emoji: '🏛️' },
		{ href: '/users', label: 'Usuarios', emoji: '👥' },
		{ href: '/tokens', label: 'Fichas', emoji: '🪙' },
		{ href: '/leaderboard', label: 'Leaderboard', emoji: '🏆' },
		{ href: '/logs', label: 'Logs Financieros', emoji: '📋' },
		{ href: '/moderation', label: 'Moderación', emoji: '🛡️' }
	];

	let sidebarOpen = $state(false);

	function toggle() {
		sidebarOpen = !sidebarOpen;
	}
</script>

<!-- Mobile topbar -->
<div
	class="flex items-center justify-between border-b border-[var(--color-border-subtle)] bg-[var(--color-surface-1)] px-4 py-3 md:hidden"
>
	<div class="flex items-center gap-2">
		<div class="flex size-7 items-center justify-center rounded-lg bg-[var(--color-brand-500)] text-sm font-bold text-white">
			G
		</div>
		<span class="text-sm font-semibold text-[var(--color-text-primary)]">Guarani Markets</span>
	</div>
	<button
		onclick={toggle}
		class="btn btn-ghost btn-icon"
		aria-label={sidebarOpen ? 'Cerrar menú' : 'Abrir menú'}
	>
		{#if sidebarOpen}
			<svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
				<path d="M18 6 6 18M6 6l12 12" stroke-linecap="round" />
			</svg>
		{:else}
			<svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
				<path d="M3 12h18M3 6h18M3 18h18" stroke-linecap="round" />
			</svg>
		{/if}
	</button>
</div>

<!-- Sidebar -->
<aside
	class="
		fixed inset-y-0 left-0 z-40 flex w-64 flex-col border-r border-[var(--color-border-subtle)]
		bg-[var(--color-surface-1)] transition-transform duration-200
		md:static md:translate-x-0
		{sidebarOpen ? 'translate-x-0' : '-translate-x-full'}
	"
>
	<!-- Logo -->
	<div class="flex h-16 items-center gap-3 border-b border-[var(--color-border-subtle)] px-5">
		<div class="flex size-9 items-center justify-center rounded-xl bg-[var(--color-brand-500)] text-lg font-bold text-white shadow-lg shadow-blue-500/20">
			G
		</div>
		<div>
			<div class="text-sm font-semibold leading-none text-[var(--color-text-primary)]">
				Guarani Markets
			</div>
			<div class="mt-0.5 text-xs text-[var(--color-text-muted)]">Panel Admin</div>
		</div>
	</div>

	<!-- Nav -->
	<nav class="flex-1 overflow-y-auto px-3 py-4 space-y-0.5">
		{#each nav as item}
			{@const active = $page.url.pathname === item.href || ($page.url.pathname.startsWith(item.href) && item.href !== '/')}
			<a
				href={item.href}
				class="nav-item {active ? 'active' : ''}"
				onclick={() => (sidebarOpen = false)}
			>
				<span class="text-base leading-none">{item.emoji}</span>
				<span>{item.label}</span>
			</a>
		{/each}
	</nav>

	<!-- Footer -->
	<div class="border-t border-[var(--color-border-subtle)] px-3 py-3">
		<div class="flex items-center gap-3 rounded-lg px-2 py-2">
			<div
				class="flex size-8 shrink-0 items-center justify-center rounded-full bg-[var(--color-brand-500)] text-xs font-bold text-white"
			>
				A
			</div>
			<div class="min-w-0 flex-1">
				<div class="truncate text-sm font-medium text-[var(--color-text-primary)]">Admin</div>
				<div class="text-xs text-[var(--color-text-muted)]">Super Admin</div>
			</div>
		</div>
	</div>
</aside>

<!-- Mobile overlay -->
{#if sidebarOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
	<div
		class="fixed inset-0 z-30 bg-black/60 backdrop-blur-sm md:hidden"
		onclick={toggle}
	></div>
{/if}
