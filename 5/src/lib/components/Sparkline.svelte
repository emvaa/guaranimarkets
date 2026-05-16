<script lang="ts">
	/**
	 * Lightweight sparkline chart using inline SVG – zero JS dependencies.
	 * Renders a line chart from an array of numbers.
	 */
	interface Props {
		data: number[];
		color?: string;
		height?: number;
		fill?: boolean;
	}

	let { data, color = 'var(--color-brand-500)', height = 48, fill = true }: Props = $props();

	const width = 160;

	function buildPath(points: number[]): { line: string; area: string } {
		if (points.length < 2) return { line: '', area: '' };

		const min = Math.min(...points);
		const max = Math.max(...points);
		const range = max - min || 1;
		const step = width / (points.length - 1);

		const coords = points.map((v, i) => ({
			x: i * step,
			y: height - ((v - min) / range) * (height - 8) - 4
		}));

		const line = coords
			.map((c, i) => (i === 0 ? `M ${c.x},${c.y}` : `L ${c.x},${c.y}`))
			.join(' ');

		const area = `${line} L ${coords[coords.length - 1].x},${height} L 0,${height} Z`;

		return { line, area };
	}

	const { line, area } = $derived(buildPath(data));
	const gradientId = $derived(`sg-${Math.random().toString(36).slice(2, 7)}`);
</script>

<svg
	{width}
	{height}
	viewBox="0 0 {width} {height}"
	xmlns="http://www.w3.org/2000/svg"
	aria-hidden="true"
	class="overflow-visible"
>
	{#if fill}
		<defs>
			<linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
				<stop offset="0%" stop-color={color} stop-opacity="0.25" />
				<stop offset="100%" stop-color={color} stop-opacity="0" />
			</linearGradient>
		</defs>
		<path d={area} fill="url(#{gradientId})" />
	{/if}
	<path d={line} fill="none" stroke={color} stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
</svg>
