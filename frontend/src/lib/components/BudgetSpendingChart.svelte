<script lang="ts">
	import { formatCurrency } from '$lib/utils';
	import { locale, t } from '$lib/i18n.svelte';

	interface Props {
		/** Oldest first. */
		months: { month: string; spentInCents: number }[];
		limitCents: number;
		color: string;
	}

	let { months, limitCents, color }: Props = $props();

	// SVG user units; the chart scales to the panel width.
	const width = 560;
	const height = 200;
	const pad = { top: 12, right: 8, bottom: 24, left: 56 };
	const plotW = width - pad.left - pad.right;
	const plotH = height - pad.top - pad.bottom;

	const axisFormat = new Intl.NumberFormat('de-DE', {
		style: 'currency',
		currency: 'EUR',
		maximumFractionDigits: 0
	});

	function monthLabel(month: string, long = false): string {
		const [y, m] = month.split('-').map(Number);
		return new Date(Date.UTC(y, m - 1, 1)).toLocaleDateString(locale(), {
			month: long ? 'long' : 'short',
			year: long ? 'numeric' : undefined,
			timeZone: 'UTC'
		});
	}

	// A 1-2-5 step that gives about four gridlines above the larger of the
	// highest month and the limit.
	const scale = $derived.by(() => {
		const peak = Math.max(limitCents, ...months.map((m) => m.spentInCents), 100);
		const raw = peak / 4;
		const magnitude = 10 ** Math.floor(Math.log10(raw));
		const step = [1, 2, 5, 10].map((f) => f * magnitude).find((s) => s >= raw) ?? raw;
		const max = Math.ceil(peak / step) * step;
		const ticks = Array.from({ length: Math.round(max / step) + 1 }, (_, i) => i * step);
		return { max, ticks };
	});

	const y = (cents: number) => pad.top + plotH - (cents / scale.max) * plotH;

	const slot = $derived(plotW / Math.max(months.length, 1));
	const barW = $derived(Math.min(slot * 0.6, 48));
	const barX = (i: number) => pad.left + i * slot + (slot - barW) / 2;

	// Bar with 4px rounded top corners, square at the baseline.
	function barPath(i: number, cents: number): string {
		const x = barX(i);
		const top = y(cents);
		const base = y(0);
		const r = Math.min(4, barW / 2, base - top);
		return `M${x},${base} V${top + r} Q${x},${top} ${x + r},${top} H${x + barW - r} Q${x + barW},${top} ${x + barW},${top + r} V${base} Z`;
	}

	let hovered: number | null = $state(null);
</script>

<div class="chart">
	<svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={t().chart.label}>
		{#each scale.ticks as tick (tick)}
			<line class="grid" x1={pad.left} x2={width - pad.right} y1={y(tick)} y2={y(tick)} />
			<text class="axis" x={pad.left - 6} y={y(tick)} text-anchor="end" dominant-baseline="middle">
				{axisFormat.format(tick / 100)}
			</text>
		{/each}

		{#each months as m, i (m.month)}
			{#if m.spentInCents > 0}
				<path
					d={barPath(i, m.spentInCents)}
					fill={color}
					class="bar"
					class:dimmed={hovered !== null && hovered !== i}
				/>
			{/if}
			<text class="axis" x={pad.left + i * slot + slot / 2} y={height - 6} text-anchor="middle">
				{monthLabel(m.month)}
			</text>
			<!-- Hit target covers the whole column, larger than the bar. -->
			<rect
				role="presentation"
				class="hit"
				x={pad.left + i * slot}
				y={pad.top}
				width={slot}
				height={plotH}
				onmouseenter={() => (hovered = i)}
				onmouseleave={() => (hovered = null)}
			/>
		{/each}

		<line
			class="limit"
			x1={pad.left}
			x2={width - pad.right}
			y1={y(limitCents)}
			y2={y(limitCents)}
		/>
	</svg>

	{#if hovered !== null}
		{@const m = months[hovered]}
		{@const over = m.spentInCents - limitCents}
		<div
			class="tooltip"
			style:left={`${((pad.left + hovered * slot + slot / 2) / width) * 100}%`}
			style:top={`${(Math.min(y(m.spentInCents), y(limitCents)) / height) * 100}%`}
		>
			<strong>{monthLabel(m.month, true)}</strong>
			<span>{t().chart.spent} {formatCurrency(m.spentInCents)}</span>
			<span>{t().chart.limit} {formatCurrency(limitCents)}</span>
			{#if over > 0}
				<span class="over">{t().chart.overBy} {formatCurrency(over)}</span>
			{:else}
				<span class="muted">{t().chart.left(formatCurrency(-over))}</span>
			{/if}
		</div>
	{/if}

	<p class="legend">
		<span class="key bar-key" style:background={color}></span>
		{t().chart.spent}
		<span class="key limit-key"></span>
		{t().chart.limit}
		{formatCurrency(limitCents)}
	</p>

	<table class="visually-hidden">
		<caption>{t().chart.caption}</caption>
		<thead
			><tr><th>{t().chart.month}</th><th>{t().chart.spent}</th><th>{t().chart.limit}</th></tr
			></thead
		>
		<tbody>
			{#each months as m (m.month)}
				<tr>
					<td>{monthLabel(m.month, true)}</td>
					<td>{formatCurrency(m.spentInCents)}</td>
					<td>{formatCurrency(limitCents)}</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.chart {
		position: relative;
	}

	svg {
		display: block;
		width: 100%;
		height: auto;
		overflow: visible;
	}

	.grid {
		stroke: var(--pico-muted-border-color);
		stroke-width: 1;
	}

	.axis {
		fill: var(--pico-muted-color);
		font-size: 11px;
		font-variant-numeric: tabular-nums;
	}

	.bar {
		transition: opacity 0.15s ease;
	}

	.bar.dimmed {
		opacity: 0.45;
	}

	.limit {
		stroke: var(--pico-color);
		stroke-width: 2;
		stroke-dasharray: 6 4;
		pointer-events: none;
	}

	.hit {
		fill: transparent;
	}

	.tooltip {
		position: absolute;
		z-index: 2;
		display: flex;
		flex-direction: column;
		gap: 0.1rem;
		padding: 0.4rem 0.6rem;
		transform: translate(-50%, calc(-100% - 8px));
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		background: var(--pico-card-background-color);
		box-shadow: var(--pico-card-box-shadow);
		font-size: 0.8125rem;
		white-space: nowrap;
		pointer-events: none;
	}

	.tooltip .over {
		color: var(--pico-del-color);
	}

	.tooltip .muted {
		color: var(--pico-muted-color);
	}

	.legend {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		margin: 0.25rem 0 0;
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.key {
		display: inline-block;
		width: 0.75rem;
	}

	.bar-key {
		height: 0.75rem;
		border-radius: 2px;
	}

	.limit-key {
		margin-left: 0.75rem;
		border-top: 2px dashed var(--pico-color);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
