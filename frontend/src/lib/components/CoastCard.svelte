<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import type { CoastEstimate } from '$lib/types';
	import { INFLATION_BASIS_POINTS, todaysValueInCents } from '$lib/retirement';
	import { formatEuros, formatPercent } from '$lib/utils';

	interface Props {
		coast: CoastEstimate;
		/** The target income at retirement. */
		targetInCents: number;
		retirementYear: number;
		withdrawalRateBasisPoints: number;
	}

	let { coast, targetInCents, retirementYear, withdrawalRateBasisPoints }: Props = $props();

	const reached = $derived(coast.coastPercent >= 100);
	const shown = $derived(Math.max(0, Math.min(100, coast.coastPercent)));
	const explanation = $derived(
		t().coast.explanation(
			formatPercent(INFLATION_BASIS_POINTS),
			formatPercent(withdrawalRateBasisPoints)
		)
	);
</script>

<section class="coast" class:reached aria-labelledby="coast-title">
	<div class="head">
		<h3 id="coast-title">{t().coast.title}</h3>
		<!-- A button, so the explanation also opens on touch and by keyboard. -->
		<button
			type="button"
			class="info"
			aria-label={`${t().coast.explanationLabel} ${explanation}`}
			data-tooltip={explanation}
			data-placement="bottom">ⓘ</button
		>
		<span class="percent">{coast.coastPercent} %</span>
	</div>

	<div
		class="bar"
		role="progressbar"
		aria-labelledby="coast-title"
		aria-valuemin="0"
		aria-valuemax="100"
		aria-valuenow={shown}
	>
		<div class="fill" style:width={`${shown}%`}></div>
	</div>

	<p>
		{#if reached}
			{t().coast.reached}
		{:else}
			{t().coast.now(coast.coastPercent)}
			{#if coast.coastYear !== null}
				<strong>{t().coast.from(coast.coastYear)}</strong>
			{:else}
				{t().coast.never(coast.planPercent, retirementYear)}
			{/if}
		{/if}
	</p>
	<small
		>{t().coast.target(
			formatEuros(targetInCents),
			formatEuros(todaysValueInCents(targetInCents, retirementYear) ?? targetInCents)
		)}</small
	>
</section>

<style>
	.coast {
		--tone: var(--pico-primary);
		margin-bottom: var(--pico-block-spacing-vertical);
		padding: 0.75rem 1rem;
		background: var(--pico-card-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-card-box-shadow);
	}

	.coast.reached {
		--tone: var(--pico-color-green-500);
	}

	/* The tooltip is placed against the whole line, not the small button. */
	.head {
		position: relative;
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
	}

	h3 {
		margin: 0;
		font-size: 1rem;
	}

	.percent {
		margin-left: auto;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}

	.info {
		position: static;
		width: auto;
		margin: 0;
		padding: 0;
		border: none;
		background: none;
		color: var(--pico-muted-color);
		line-height: 1;
		cursor: help;
	}

	.info[data-tooltip]::before {
		left: 0;
		width: max-content;
		max-width: min(30rem, 100%);
		white-space: normal;
		text-align: left;
		line-height: 1.4;
		transform: none;
		animation: none;
	}

	/* With a mouse, Pico shows tooltips through the animation switched off
	   above. */
	.info[data-tooltip]:hover::before,
	.info[data-tooltip]:focus::before {
		opacity: 1;
	}

	.info[data-tooltip]::after {
		display: none;
	}

	.bar {
		height: 0.5rem;
		margin: 0.5rem 0 0.75rem;
		border-radius: 999px;
		background: var(--pico-muted-border-color);
		overflow: hidden;
	}

	.fill {
		height: 100%;
		border-radius: inherit;
		background: var(--tone);
	}

	p {
		margin: 0;
	}

	small {
		color: var(--pico-muted-color);
	}
</style>
