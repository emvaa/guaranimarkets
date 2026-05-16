<script lang="ts">
	interface Props {
		label: string;
		value: string | number;
		delta?: number; // % change, positive = up, negative = down
		icon?: string; // emoji or svg path name
		color?: 'brand' | 'emerald' | 'amber' | 'rose';
		sublabel?: string;
	}

	let { label, value, delta, icon, color = 'brand', sublabel }: Props = $props();

	const borderColors = {
		brand: 'hover:border-[var(--color-brand-600)]',
		emerald: 'hover:border-emerald-600',
		amber: 'hover:border-amber-600',
		rose: 'hover:border-rose-600'
	};

	const iconBg = {
		brand: 'bg-blue-500/10 text-blue-400',
		emerald: 'bg-emerald-500/10 text-emerald-400',
		amber: 'bg-amber-500/10 text-amber-400',
		rose: 'bg-rose-500/10 text-rose-400'
	};
</script>

<div class="stat-card {borderColors[color]}">
	<div class="flex items-start justify-between">
		<span class="text-xs font-semibold uppercase tracking-wider text-[var(--color-text-muted)]">
			{label}
		</span>
		{#if icon}
			<span class="flex size-8 items-center justify-center rounded-lg text-base {iconBg[color]}">
				{icon}
			</span>
		{/if}
	</div>

	<div>
		<div class="text-2xl font-bold text-[var(--color-text-primary)]">{value}</div>

		{#if delta !== undefined || sublabel}
			<div class="flex items-center gap-2 mt-1">
				{#if delta !== undefined}
					<span
						class="text-xs font-medium {delta >= 0
							? 'text-[var(--color-emerald-400)]'
							: 'text-[var(--color-rose-400)]'}"
					>
						{delta >= 0 ? '↑' : '↓'} {Math.abs(delta)}%
					</span>
				{/if}
				{#if sublabel}
					<span class="text-xs text-[var(--color-text-muted)]">{sublabel}</span>
				{/if}
			</div>
		{/if}
	</div>
</div>
