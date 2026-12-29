<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import DebtDialog from '$lib/components/DebtDialog.svelte';
	import LoanChart from '$lib/components/LoanChart.svelte';
	import RepayDialog from '$lib/components/RepayDialog.svelte';
	import { outcomeLabel } from '$lib/loanOutcome';
	import { formatCurrency, formatEuros, formatPercent } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import type { Debt } from '$lib/types';

	let { data } = $props();

	const debt = $derived(data.debt);
	const walletName = $derived(
		data.wallets.find((w) => w.id === debt.walletId)?.name ?? t().debts.itsAccount
	);

	let editOpen = $state(false);
	let repayOpen = $state(false);
	let message = $state('');

	async function handleSaved(saved: Debt) {
		await invalidateAll();
		message = t().messages.saved(saved.description);
	}

	async function handleRepaid(amountInCents: number) {
		await invalidateAll();
		message = t().debts.settledAmount(formatCurrency(amountInCents), debt.description);
	}
</script>

<div class="top">
	<h2>{debt.description}</h2>
	<div class="actions">
		<button type="button" class="secondary outline" onclick={() => (editOpen = true)}>
			{t().common.edit}
		</button>
		{#if debt.amountInCents > 0}
			<button type="button" onclick={() => (repayOpen = true)}>{t().loans.extraRepayment}</button>
		{/if}
	</div>
</div>

{#if message}
	<p class="message" role="status">{message}</p>
{/if}

<article>
	<h3>{outcomeLabel(debt)}</h3>

	{#if data.projection && data.projection.points.length > 1}
		<LoanChart name={debt.description} projection={data.projection} />
	{/if}

	<dl>
		<div>
			<dt>{t().loans.stillOwed}</dt>
			<dd>{formatCurrency(debt.amountInCents)}</dd>
		</div>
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
		{#if debt.interestRateBasisPoints > 0}
			<div>
				<dt>{t().loans.rate}</dt>
				<dd>{t().loans.perYear(formatPercent(debt.interestRateBasisPoints))}</dd>
			</div>
		{/if}
		{#if debt.outcome?.endDate && debt.outcome.interestInCents > 0}
			<div>
				<dt>{t().loans.interestUntilThen}</dt>
				<dd>{formatEuros(debt.outcome.interestInCents)}</dd>
			</div>
		{/if}
		<div>
			<dt>{t().common.account}</dt>
			<dd>{walletName}</dd>
		</div>
	</dl>
</article>

<DebtDialog
	bind:open={editOpen}
	{debt}
	wallets={data.wallets}
	budgets={data.budgets}
	onsaved={handleSaved}
/>
<RepayDialog
	bind:open={repayOpen}
	{debt}
	budgets={data.budgets}
	{walletName}
	onrepaid={handleRepaid}
/>

<style>
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
		margin-bottom: 1rem;
	}

	h2 {
		min-width: 0;
		margin: 0;
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		gap: 0.5rem;
	}

	.actions button {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.message {
		color: var(--pico-ins-color);
	}

	h3 {
		margin-bottom: 1.5rem;
	}

	dl {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
		gap: 1rem 1.5rem;
		margin: 1.5rem 0 0;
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
</style>
