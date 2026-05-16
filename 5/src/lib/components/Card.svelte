<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		variant?: 'default' | 'sm' | 'ghost';
		class?: string;
		children: Snippet;
	}

	let { variant = 'default', class: extra = '', children }: Props = $props();

	const cls = {
		default: 'card',
		sm: 'card-sm',
		ghost: 'bg-transparent'
	}[variant];
</script>

<div class="{cls} {extra}">
	{@render children()}
</div>
