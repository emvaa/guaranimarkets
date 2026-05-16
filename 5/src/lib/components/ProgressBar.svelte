<script lang="ts">
	interface Props {
		value: number;
		max?: number;
		color?: 'brand' | 'emerald' | 'amber' | 'rose';
	}

	let { value, max = 100, color = 'brand' }: Props = $props();

	const pct = Math.min((value / max) * 100, 100);

	const colors = {
		brand: 'var(--color-brand-500)',
		emerald: 'var(--color-emerald-500)',
		amber: 'var(--color-amber-500)',
		rose: 'var(--color-rose-500)'
	};
</script>

<div class="progress-bar">
	<div
		class="progress-fill"
		style="width: {pct}%; background-color: {colors[color]}"
		role="progressbar"
		aria-valuenow={value}
		aria-valuemin={0}
		aria-valuemax={max}
	></div>
</div>
