<script lang="ts">
	import { statusBadgeClass } from '$lib/utils';

	interface Props {
		status: string;
		label?: string;
		dot?: boolean;
	}

	let { status, label, dot = true }: Props = $props();

	const displayLabel = label ?? status.charAt(0).toUpperCase() + status.slice(1);

	const dotColors: Record<string, string> = {
		open: '#34d399',
		active: '#34d399',
		closed: '#f59e0b',
		suspended: '#f59e0b',
		resolved: '#8B99B4',
		disputed: '#fb7185',
		banned: '#fb7185'
	};
</script>

<span class="badge {statusBadgeClass(status)}">
	{#if dot}
		<span
			class="inline-block size-1.5 rounded-full"
			style="background-color: {dotColors[status] ?? '#8B99B4'}"
		></span>
	{/if}
	{displayLabel}
</span>
