<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title?: string;
		subtitle?: string;
		actions?: Snippet;
		children: Snippet;
	}

	let { title, subtitle, actions, children }: Props = $props();
</script>

<div class="page-header">
	{#if title}
		<div>
			<h1 class="page-title">{title}</h1>
			{#if subtitle}
				<p class="page-subtitle">{subtitle}</p>
			{/if}
		</div>
	{/if}

	{#if actions}
		<div class="flex items-center gap-2 flex-wrap">
			{@render actions()}
		</div>
	{/if}
</div>

{@render children()}
