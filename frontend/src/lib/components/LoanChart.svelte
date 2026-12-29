<script lang="ts">
	import { formatCurrency, formatEuros } from '$lib/utils';
	import { axisFormat, niceScale } from '$lib/chart';
	import { formatDay } from '$lib/recurrence';
	import { locale, t } from '$lib/i18n.svelte';
	import type { LoanProjection } from '$lib/types';

	interface Props {
		name: string;
		/** With at least two points. */
		projection: LoanProjection;
	}

	let { name, projection }: Props = $props();

	// Drawn in real pixels, so the labels keep their size at any width. The
	// server does not know the width; the viewBox scales its guess until then.
	let measured = $state(0);
	const width = $derived(measured || 640);
	const height = 220;
	// The right side is for the label of the end point.
	const pad = { top: 12, right: 76, bottom: 24, left: 66 };
	const plotW = $derived(Math.max(width - pad.left - pad.right, 40));
	const plotH = height - pad.top - pad.bottom;
	const baseline = pad.top + plotH;

	const points = $derived(
		projection.points.map((p) => ({
			day: p.date.slice(0, 10),
			time: Date.parse(p.date),
			balance: p.balanceInCents
		}))
	);
	const first = $derived(points[0]);
	const last = $derived(points[points.length - 1]);
	const scale = $derived(niceScale(Math.max(...points.map((p) => p.balance))));

	const x = (time: number) =>
		pad.left + ((time - first.time) / Math.max(last.time - first.time, 1)) * plotW;
	const y = (cents: number) => baseline - (cents / scale.max) * plotH;

	const line = $derived(
		points.map((p) => `${x(p.time).toFixed(1)},${y(p.balance).toFixed(1)}`).join(' L')
	);

	const monthIndex = (time: number) => {
		const d = new Date(time);
		return d.getUTCFullYear() * 12 + d.getUTCMonth();
	};

	// Whole years, or months for a short loan, as many as there is room for.
	const dateTicks = $derived.by(() => {
		const from = monthIndex(first.time);
		const until = monthIndex(last.time);
		const room = Math.max(Math.floor(plotW / 64), 1);
		const steps = [1, 2, 3, 6, 12, 24, 60, 120, 240, 600];
		const step = steps.find((s) => (until - from) / s <= room) ?? 600;
		const ticks: { x: number; label: string }[] = [];
		for (let m = Math.ceil((from + 1) / step) * step; m <= until; m += step) {
			const time = Date.UTC(Math.floor(m / 12), m % 12, 1);
			const label =
				step >= 12
					? String(m / 12)
					: new Date(time).toLocaleDateString(locale(), {
							month: 'short',
							year: '2-digit',
							timeZone: 'UTC'
						});
			ticks.push({ x: x(time), label });
		}
		return ticks;
	});

	const payoff = $derived(projection.payoffDate !== null);
	const endMonth = $derived(
		new Date(last.time).toLocaleDateString(locale(), {
			month: 'short',
			year: 'numeric',
			timeZone: 'UTC'
		})
	);
	// Two lines beside the end point that stay above the dates.
	const endLabelY = $derived(Math.min(Math.max(y(last.balance), pad.top + 6), baseline - 14));

	// The end of every year, for the table.
	const yearly = $derived(
		points.filter((p, i) => p.day.slice(0, 4) !== points[i + 1]?.day.slice(0, 4))
	);

	let activeIndex: number | null = $state(null);
	const active = $derived(activeIndex === null ? null : (points[activeIndex] ?? null));

	function pick(e: PointerEvent & { currentTarget: SVGSVGElement }) {
		const box = e.currentTarget.getBoundingClientRect();
		const px = ((e.clientX - box.left) / box.width) * width;
		let nearest = 0;
		for (let i = 1; i < points.length; i++) {
			if (Math.abs(x(points[i].time) - px) <= Math.abs(x(points[nearest].time) - px)) nearest = i;
		}
		activeIndex = nearest;
	}
</script>

<div class="chart" bind:clientWidth={measured}>
	<svg
		viewBox={`0 0 ${width} ${height}`}
		role="img"
		aria-label={t().loans.chartLabel(name)}
		onpointermove={pick}
		onpointerdown={pick}
		onpointerleave={() => (activeIndex = null)}
	>
		{#each scale.ticks as tick (tick)}
			<line class="grid" x1={pad.left} x2={pad.left + plotW} y1={y(tick)} y2={y(tick)} />
			<text class="axis" x={pad.left - 8} y={y(tick)} text-anchor="end" dominant-baseline="middle">
				{axisFormat.format(tick / 100)}
			</text>
		{/each}
		{#each dateTicks as tick (tick.label)}
			<text class="axis" x={tick.x} y={height - 6} text-anchor="middle">{tick.label}</text>
		{/each}

		<path
			class="area"
			d={`M${line} L${x(last.time)},${baseline} L${x(first.time)},${baseline} Z`}
		/>
		<path class="line" d={`M${line}`} />
		{#if !payoff}
			<!-- What is left at the end, as a length. -->
			<line
				class="left-over"
				x1={x(last.time)}
				x2={x(last.time)}
				y1={y(last.balance)}
				y2={baseline}
			/>
		{/if}
		<circle class="dot" cx={x(last.time)} cy={y(last.balance)} r="5" />
		<text class="end" x={x(last.time) + 12} y={endLabelY}>
			<tspan class="end-value">{payoff ? t().loans.paidOff : formatEuros(last.balance)}</tspan>
			<tspan x={x(last.time) + 12} dy="14">{endMonth}</tspan>
		</text>

		{#if active}
			<line class="crosshair" x1={x(active.time)} x2={x(active.time)} y1={pad.top} y2={baseline} />
			<circle class="dot" cx={x(active.time)} cy={y(active.balance)} r="5" />
		{/if}
	</svg>

	<!-- The same readout for the keyboard. -->
	<input
		class="visually-hidden"
		type="range"
		min="0"
		max={points.length - 1}
		value={activeIndex ?? 0}
		aria-label={t().loans.chartDate}
		aria-valuetext={`${formatDay((active ?? first).day, 'numeric')}: ${formatCurrency((active ?? first).balance)}`}
		oninput={(e) => (activeIndex = Number(e.currentTarget.value))}
		onfocus={() => (activeIndex ??= 0)}
		onblur={() => (activeIndex = null)}
	/>

	{#if active}
		{@const change = active.balance - first.balance}
		<div
			class="tooltip"
			class:flip={x(active.time) > width / 2}
			style:left={`${(x(active.time) / width) * 100}%`}
		>
			<strong>{formatCurrency(active.balance)}</strong>
			<span>{formatDay(active.day, 'numeric')}</span>
			{#if change < 0}
				<span>{t().loans.repaidSoFar(formatCurrency(-change))}</span>
			{:else if change > 0}
				<span>{t().loans.interestSoFar(formatCurrency(change))}</span>
			{/if}
		</div>
	{/if}

	<table class="visually-hidden">
		<caption>{t().loans.chartLabel(name)}</caption>
		<thead><tr><th>{t().common.date}</th><th>{t().loans.stillOwed}</th></tr></thead>
		<tbody>
			{#each yearly as p (p.day)}
				<tr><td>{formatDay(p.day, 'numeric')}</td><td>{formatCurrency(p.balance)}</td></tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.chart {
		position: relative;
		min-width: 0;
		border-radius: var(--pico-border-radius);
	}

	.chart:has(input:focus-visible) {
		outline: 2px solid var(--pico-primary);
		outline-offset: 4px;
	}

	svg {
		display: block;
		width: 100%;
		height: auto;
		/* A finger moving along the line reads it; up and down still scrolls. */
		touch-action: pan-y;
	}

	.grid {
		stroke: var(--pico-muted-border-color);
		stroke-width: 1;
	}

	.axis,
	.end {
		fill: var(--pico-muted-color);
		font-size: 11px;
		font-variant-numeric: tabular-nums;
	}

	.end-value {
		fill: var(--pico-color);
		font-size: 12px;
		font-weight: 600;
	}

	.area {
		fill: var(--pico-primary);
		opacity: 0.1;
	}

	.line,
	.left-over {
		fill: none;
		stroke: var(--pico-primary);
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.dot {
		fill: var(--pico-primary);
		stroke: var(--pico-card-background-color);
		stroke-width: 2;
	}

	.crosshair {
		stroke: var(--pico-muted-color);
		stroke-width: 1;
	}

	.tooltip {
		position: absolute;
		top: 0;
		z-index: 2;
		display: flex;
		flex-direction: column;
		padding: 0.4rem 0.6rem;
		transform: translateX(10px);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		background: var(--pico-card-background-color);
		box-shadow: var(--pico-card-box-shadow);
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
		line-height: 1.4;
		white-space: nowrap;
		pointer-events: none;
	}

	.tooltip.flip {
		transform: translateX(calc(-100% - 10px));
	}

	.tooltip strong {
		color: var(--pico-color);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: 0;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
