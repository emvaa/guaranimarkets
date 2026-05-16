<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title?: string;
		description?: string;
		onclose?: () => void;
		children: Snippet;
		footer?: Snippet;
	}

	let { title, description, onclose, children, footer }: Props = $props();

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') onclose?.();
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-backdrop" onclick={(e) => e.target === e.currentTarget && onclose?.()}>
	<div
		class="modal"
		role="dialog"
		aria-modal="true"
		aria-labelledby={title ? 'modal-title' : undefined}
	>
		{#if title || onclose}
			<div class="flex items-start justify-between gap-4 mb-4">
				<div>
					{#if title}
						<h2 id="modal-title" class="text-base font-semibold text-[var(--color-text-primary)]">
							{title}
						</h2>
					{/if}
					{#if description}
						<p class="text-sm text-[var(--color-text-secondary)] mt-0.5">{description}</p>
					{/if}
				</div>
				{#if onclose}
					<button
						class="btn btn-ghost btn-icon shrink-0 -mt-1 -mr-1"
						onclick={onclose}
						aria-label="Cerrar"
					>
						<svg
							class="size-4"
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<path d="M18 6 6 18M6 6l12 12" />
						</svg>
					</button>
				{/if}
			</div>
		{/if}

		{@render children()}

		{#if footer}
			<div class="flex items-center justify-end gap-2 mt-5 pt-4 border-t border-[var(--color-border-subtle)]">
				{@render footer()}
			</div>
		{/if}
	</div>
</div>
