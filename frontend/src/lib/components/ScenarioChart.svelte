<script lang="ts">
	import { formatCurrency, formatEuros } from '$lib/utils';
	import { axisFormat, signedScale } from '$lib/chart';
	import { formatDay } from '$lib/recurrence';
	import { locale, t } from '$lib/i18n.svelte';

	interface Point {
		/** "2030-01-01" */
		day: string;
		cents: number;
	}

	interface Props {
		current: Point[];
		/** Null while nothing is changed: there is only one course then. */
		changed: Point[] | null;
	}

	let { current, changed }: Props = $props();

	// Drawn in real pixels like LoanChart, so the labels keep their size.
	let measured = $state(0);
	const width = $derived(measured || 640);
	const height = 280;
	const pad = { top: 12, right: 24, bottom: 24, left: 80 };
	const plotW = $derived(Math.max(width - pad.left - pad.right, 40));
	const plotH = height - pad.top - pad.bottom;

	const all = $derived([...current, ...(changed ?? [])]);
	const days = $derived([...new Set(all.map((p) => p.day))].sort());
	const firstTime = $derived(Date.parse(days[0]));
	const lastTime = $derived(Date.parse(days[days.length - 1]));
	const scale = $derived(
		signedScale(Math.min(...all.map((p) => p.cents)), Math.max(...all.map((p) => p.cents)))
	);

	const x = (day: string | number) =>
		pad.left +
		(((typeof day === 'number' ? day : Date.parse(day)) - firstTime) /
			Math.max(lastTime - firstTime, 1)) *
			plotW;
	const y = (cents: number) => pad.top + ((scale.max - cents) / (scale.max - scale.min)) * plotH;
	const line = (points: Point[]) =>
		'M' + points.map((p) => `${x(p.day).toFixed(1)},${y(p.cents).toFixed(1)}`).join(' L');

	// Whole years, or months when it ends soon, as many as there is room for.
	const dateTicks = $derived.by(() => {
		const month = (time: number) =>
			new Date(time).getUTCFullYear() * 12 + new Date(time).getUTCMonth();
		const from = month(firstTime);
		const until = month(lastTime);
		const room = Math.max(Math.floor(plotW / 64), 1);
		const steps = [1, 3, 6, 12, 24, 60, 120, 240];
		const step = steps.find((s) => (until - from) / s <= room) ?? 240;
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

	const valueOn = (points: Point[] | null, day: string) =>
		points?.find((p) => p.day === day)?.cents ?? null;

	const rows = $derived(
		days.map((day) => ({ day, current: valueOn(current, day), changed: valueOn(changed, day) }))
	);

	let activeIndex: number | null = $state(null);
	const active = $derived(activeIndex === null ? null : (rows[activeIndex] ?? null));

	const describe = (row: (typeof rows)[number]) =>
		[
			formatDay(row.day, 'numeric'),
			row.current !== null && `${t().scenarios.current}: ${formatCurrency(row.current)}`,
			row.changed !== null && `${t().scenarios.changed}: ${formatCurrency(row.changed)}`
		]
			.filter(Boolean)
			.join(', ');

	function pick(e: PointerEvent & { currentTarget: SVGSVGElement }) {
		const box = e.currentTarget.getBoundingClientRect();
		const px = ((e.clientX - box.left) / box.width) * width;
		let nearest = 0;
		for (let i = 1; i < days.length; i++) {
			if (Math.abs(x(days[i]) - px) <= Math.abs(x(days[nearest]) - px)) nearest = i;
		}
		activeIndex = nearest;
	}
</script>

{#if changed}
	<ul class="legend">
		<li><span class="key current"></span>{t().scenarios.current}</li>
		<li><span class="key changed"></span>{t().scenarios.changed}</li>
	</ul>
{/if}

<div class="chart" bind:clientWidth={measured}>
	<svg
		viewBox={`0 0 ${width} ${height}`}
		role="img"
		aria-label={t().scenarios.chartLabel}
		onpointermove={pick}
		onpointerdown={pick}
		onpointerleave={() => (activeIndex = null)}
	>
		{#each scale.ticks as tick (tick)}
			<line
				class="grid"
				class:zero={tick === 0 && scale.min < 0}
				x1={pad.left}
				x2={pad.left + plotW}
				y1={y(tick)}
				y2={y(tick)}
			/>
			<text class="axis" x={pad.left - 8} y={y(tick)} text-anchor="end" dominant-baseline="middle">
				{axisFormat.format(tick / 100)}
			</text>
		{/each}
		{#each dateTicks as tick (tick.label)}
			<text class="axis" x={tick.x} y={height - 6} text-anchor="middle">{tick.label}</text>
		{/each}

		<path class="line current" d={line(current)} />
		{#if changed}<path class="line changed" d={line(changed)} />{/if}

		{#if active}
			<line
				class="crosshair"
				x1={x(active.day)}
				x2={x(active.day)}
				y1={pad.top}
				y2={pad.top + plotH}
			/>
			{#if active.current !== null}
				<circle class="dot current" cx={x(active.day)} cy={y(active.current)} r="5" />
			{/if}
			{#if active.changed !== null}
				<circle class="dot changed" cx={x(active.day)} cy={y(active.changed)} r="5" />
			{/if}
		{/if}
	</svg>

	<!-- The same readout for the keyboard. -->
	<input
		class="visually-hidden"
		type="range"
		min="0"
		max={rows.length - 1}
		value={activeIndex ?? 0}
		aria-label={t().scenarios.chartDate}
		aria-valuetext={describe(active ?? rows[0])}
		oninput={(e) => (activeIndex = Number(e.currentTarget.value))}
		onfocus={() => (activeIndex ??= 0)}
		onblur={() => (activeIndex = null)}
	/>

	{#if active}
		<div
			class="tooltip"
			class:flip={x(active.day) > width / 2}
			style:left={`${(x(active.day) / width) * 100}%`}
		>
			<span>{formatDay(active.day, 'numeric')}</span>
			{#if active.current !== null}
				<span class="value">
					<span class="key current"></span>{t().scenarios.current}
					<strong>{formatEuros(active.current)}</strong>
				</span>
			{/if}
			{#if active.changed !== null}
				<span class="value">
					<span class="key changed"></span>{t().scenarios.changed}
					<strong>{formatEuros(active.changed)}</strong>
				</span>
			{/if}
		</div>
	{/if}

	<!-- A table cannot be narrower than its content, so a box hides it. -->
	<div class="visually-hidden">
		<table>
			<caption>{t().scenarios.chartLabel}</caption>
			<thead>
				<tr>
					<th>{t().common.date}</th>
					<th>{t().scenarios.current}</th>
					{#if changed}<th>{t().scenarios.changed}</th>{/if}
				</tr>
			</thead>
			<tbody>
				{#each rows as row (row.day)}
					<tr>
						<td>{formatDay(row.day, 'numeric')}</td>
						<td>{row.current === null ? '–' : formatCurrency(row.current)}</td>
						{#if changed}
							<td>{row.changed === null ? '–' : formatCurrency(row.changed)}</td>
						{/if}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>

<style>
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 1rem;
		margin: 0 0 0.5rem;
		padding: 0;
		font-size: 0.8125rem;
	}

	.legend li {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		margin: 0;
		list-style: none;
	}

	.key {
		flex-shrink: 0;
		width: 1rem;
		height: 3px;
		border-radius: 2px;
	}

	.key.current {
		background: var(--pico-muted-color);
	}

	.key.changed {
		background: var(--pico-primary);
	}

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
		/* A finger moving along the lines reads them; up and down still scrolls. */
		touch-action: pan-y;
	}

	.grid {
		stroke: var(--pico-muted-border-color);
		stroke-width: 1;
	}

	.grid.zero {
		stroke: var(--pico-muted-color);
	}

	.axis {
		fill: var(--pico-muted-color);
		font-size: 11px;
		font-variant-numeric: tabular-nums;
	}

	.line {
		fill: none;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.line.current {
		stroke: var(--pico-muted-color);
	}

	.line.changed {
		stroke: var(--pico-primary);
	}

	.dot {
		stroke: var(--pico-card-background-color);
		stroke-width: 2;
	}

	.dot.current {
		fill: var(--pico-muted-color);
	}

	.dot.changed {
		fill: var(--pico-primary);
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
		line-height: 1.5;
		white-space: nowrap;
		pointer-events: none;
	}

	.tooltip.flip {
		transform: translateX(calc(-100% - 10px));
	}

	.tooltip .value {
		display: flex;
		align-items: center;
		gap: 0.4rem;
	}

	.tooltip strong {
		margin-left: auto;
		padding-left: 0.5rem;
		color: var(--pico-color);
		font-variant-numeric: tabular-nums;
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
