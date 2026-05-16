<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		variant?: 'primary' | 'secondary' | 'danger' | 'success' | 'ghost';
		size?: 'sm' | 'md' | 'lg' | 'icon';
		type?: 'button' | 'submit' | 'reset';
		disabled?: boolean;
		loading?: boolean;
		class?: string;
		onclick?: () => void;
		children: Snippet;
	}

	let {
		variant = 'secondary',
		size = 'md',
		type = 'button',
		disabled = false,
		loading = false,
		class: extra = '',
		onclick,
		children
	}: Props = $props();

	const variantCls = {
		primary: 'btn-primary',
		secondary: 'btn-secondary',
		danger: 'btn-danger',
		success: 'btn-success',
		ghost: 'btn-ghost'
	}[variant];

	const sizeCls = {
		sm: 'btn-sm',
		md: '',
		lg: 'btn-lg',
		icon: 'btn-icon'
	}[size];
</script>

<button
	{type}
	disabled={disabled || loading}
	class="btn {variantCls} {sizeCls} {extra}"
	{onclick}
>
	{#if loading}
		<svg
			class="size-4 animate-spin"
			xmlns="http://www.w3.org/2000/svg"
			fill="none"
			viewBox="0 0 24 24"
		>
			<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
			<path
				class="opacity-75"
				fill="currentColor"
				d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
			/>
		</svg>
	{/if}
	{@render children()}
</button>
