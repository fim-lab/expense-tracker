<script lang="ts">
	import LoanChart from '$lib/components/LoanChart.svelte';
	import { formatCurrency, formatEuros, formatPercent } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import { locale, t } from '$lib/i18n.svelte';
	import type { Debt, LoanProjection } from '$lib/types';

	interface Props {
		debt: Debt;
		/** Null when it could not be loaded. */
		projection: LoanProjection | null;
	}

	let { debt, projection }: Props = $props();

	const hasCourse = $derived(projection !== null && projection.points.length > 1);

	/** How it ends, the one thing to take away from the chart. */
	const outcome = $derived.by(() => {
		if (!projection) return '';
		if (!hasCourse) {
			return debt.installmentInCents > 0 && !debt.dueDate
				? t().loans.neverPaidOff
				: t().loans.noCourse;
		}
		if (projection.payoffDate) {
			return t().loans.paidOffIn(
				new Date(projection.payoffDate).toLocaleDateString(locale(), {
					month: 'long',
					year: 'numeric',
					timeZone: 'UTC'
				})
			);
		}
		const end = projection.points[projection.points.length - 1].date.slice(0, 10);
		return t().loans.leftOn(formatEuros(projection.remainingInCents), formatDay(end, 'numeric'));
	});
</script>

<article class="loan">
	<span id={`loan-${debt.id}`} class="anchor"></span>
	<header>
		<h3>{debt.description}</h3>
		<p>{outcome}</p>
	</header>
	<div class="body">
		<dl>
			<div>
				<dt>{t().loans.stillOwed}</dt>
				<dd>{formatCurrency(debt.amountInCents)}</dd>
			</div>
			{#if debt.interestRateBasisPoints > 0}
				<div>
					<dt>{t().loans.rate}</dt>
					<dd>{t().loans.perYear(formatPercent(debt.interestRateBasisPoints))}</dd>
				</div>
			{/if}
			{#if debt.nextPayment}
				<div>
					<dt>{t().loans.nextPayment(formatDay(debt.nextPayment.date.slice(0, 10), 'numeric'))}</dt>
					<dd>
						{formatCurrency(debt.nextPayment.amountInCents)}
						<small>
							{t().loans.split(
								formatCurrency(debt.nextPayment.interestInCents),
								formatCurrency(debt.nextPayment.repaymentInCents)
							)}
						</small>
					</dd>
				</div>
			{/if}
			{#if projection && hasCourse && projection.interestInCents > 0}
				<div>
					<dt>{t().loans.interestUntilThen}</dt>
					<dd>{formatEuros(projection.interestInCents)}</dd>
				</div>
			{/if}
		</dl>
		{#if projection && hasCourse}
			<LoanChart name={debt.description} {projection} />
		{/if}
	</div>
</article>

<style>
	.loan {
		position: relative;
	}

	/* What links to the card scroll to: high enough to clear the sticky header.
	   SvelteKit loses a scroll-margin when it resets the focus. */
	.anchor {
		position: absolute;
		top: -5rem;
	}

	h3 {
		margin: 0;
		font-size: 1.125rem;
	}

	header p {
		margin: 0;
		color: var(--pico-muted-color);
	}

	.body {
		display: grid;
		grid-template-columns: 15rem minmax(0, 1fr);
		gap: 1rem 2rem;
		align-items: start;
	}

	dl {
		display: grid;
		gap: 0.75rem;
		margin: 0;
	}

	dt {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
		font-weight: 400;
	}

	dd {
		margin: 0;
		font-weight: 600;
	}

	dd small {
		display: block;
		color: var(--pico-muted-color);
		font-weight: 400;
	}

	@media (max-width: 768px) {
		.body {
			grid-template-columns: minmax(0, 1fr);
		}

		dl {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
