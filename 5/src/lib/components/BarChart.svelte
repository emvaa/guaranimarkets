<script lang="ts">
	/**
	 * Lightweight bar chart using inline SVG.
	 */
	interface Bar {
		label: string;
		value: number;
	}

	interface Props {
		bars: Bar[];
		color?: string;
		height?: number;
		formatValue?: (v: number) => string;
	}

	let {
		bars,
		color = 'var(--color-brand-500)',
		height = 120,
		formatValue = (v) => String(v)
	}: Props = $props();

	const BAR_GAP = 6;
	const LABEL_HEIGHT = 20;
	const chartHeight = height - LABEL_HEIGHT;

	const max = $derived(Math.max(...bars.map((b) => b.value), 1));
	const barWidth = $derived(bars.length > 0 ? (200 - BAR_GAP * (bars.length - 1)) / bars.length : 20);
</script>

<div class="w-full overflow-x-auto">
	<svg
		width="100%"
		viewBox="0 0 200 {height}"
		xmlns="http://www.w3.org/2000/svg"
		aria-label="Gráfico de barras"
	>
		{#each bars as bar, i}
			{@const x = i * (barWidth + BAR_GAP)}
			{@const barH = (bar.value / max) * chartHeight}
			{@const y = chartHeight - barH}
			<g>
				<!-- Background bar -->
				<rect
					{x}
					y={0}
					width={barWidth}
					height={chartHeight}
					rx="3"
					fill="var(--color-surface-3)"
				/>
				<!-- Value bar -->
				<rect
					{x}
					{y}
					width={barWidth}
					height={barH}
					rx="3"
					fill={color}
					opacity="0.85"
				>
					<title>{bar.label}: {formatValue(bar.value)}</title>
				</rect>
				<!-- Label -->
				<text
					x={x + barWidth / 2}
					y={height - 4}
					text-anchor="middle"
					font-size="9"
					fill="var(--color-text-muted)"
					font-family="Inter, sans-serif"
				>
					{bar.label.slice(0, 6)}
				</text>
			</g>
		{/each}
	</svg>
</div>
