<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import ArrowDownLeftIcon from '$lib/components/icons/ArrowDownLeftIcon.svelte';
	import ArrowUpRightIcon from '$lib/components/icons/ArrowUpRightIcon.svelte';
	import ScaleIcon from '$lib/components/icons/ScaleIcon.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import CheckIcon from '$lib/components/icons/CheckIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import DebtDialog from '$lib/components/DebtDialog.svelte';
	import LoanCard from '$lib/components/LoanCard.svelte';
	import SettleDialog from '$lib/components/SettleDialog.svelte';
	import { debtNet, debtTotals } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import { formatDay as formatDate, localToday } from '$lib/recurrence';
	import type { Debt } from '$lib/types';

	let { data } = $props();

	// The API sorts: due date first, soonest first, then the rest.
	const debts: Debt[] = $derived(data.debts);
	const openCount = $derived(debts.filter((d) => !d.isLoan || d.amountInCents > 0).length);
	const totals = $derived(debtTotals(debts));

	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	const busy = new SvelteSet<number>();
	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedDebt is null when adding.
	let dialogOpen = $state(false);
	let editedDebt: Debt | null = $state(null);

	let settleOpen = $state(false);
	let settlingDebt: Debt | null = $state(null);

	const today = localToday();

	function openDialog(debt: Debt | null) {
		message = '';
		errorMessage = '';
		editedDebt = debt;
		dialogOpen = true;
	}

	async function handleSaved(saved: Debt, isNew: boolean) {
		await invalidateAll();
		message = isNew ? t().messages.added(saved.description) : t().messages.saved(saved.description);
	}

	function walletName(debt: Debt): string {
		return walletNames.get(debt.walletId) ?? t().debts.itsAccount;
	}

	/** A loan can go while nothing was paid back on it, e.g. after a typo. */
	function canDelete(debt: Debt): boolean {
		return debt.linkedCount === 0 && (debt.isLoan || !staysOpen(debt));
	}

	/** The shared debt stays when it is settled, for the next shared expense. */
	function staysOpen(debt: Debt): boolean {
		return debt.isLoan || debt.linkedCount > 0 || (debt.isShared && debt.amountInCents > 0);
	}

	function openSettle(debt: Debt) {
		message = '';
		errorMessage = '';
		settlingDebt = debt;
		settleOpen = true;
	}

	async function handleSettled(debt: Debt, amountInCents: number, raised: boolean) {
		await invalidateAll();
		const amount = formatCurrency(amountInCents);
		message = raised
			? t().debts.addedAmount(amount, debt.description)
			: t().debts.settledAmount(amount, debt.description);
	}

	async function settleAndRemove(debt: Debt) {
		const amount = formatCurrency(debt.amountInCents);
		const effect =
			debt.direction === 'OWED_TO_ME'
				? t().debts.goesBack(amount, walletName(debt))
				: t().debts.takenOut(amount, walletName(debt));
		const question = t().debts.settleConfirm(debt.description);
		const text = debt.outsideWallet
			? t().loans.deleteConfirm(debt.description)
			: debt.amountInCents > 0
				? `${question} ${effect}`
				: question;
		if (!confirm(text)) return;
		busy.add(debt.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/debts/${debt.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().debts.settleFailed(debt.description, await res.text());
				return;
			}
			message = debt.outsideWallet
				? t().loans.deleted(debt.description)
				: t().debts.settled(debt.description);
			await invalidateAll();
		} finally {
			busy.delete(debt.id);
		}
	}
</script>

<h2>{t().nav.debts}</h2>

{#snippet owedToMeIcon()}<ArrowDownLeftIcon />{/snippet}
{#snippet owedByMeIcon()}<ArrowUpRightIcon />{/snippet}
{#snippet netIcon()}<ScaleIcon />{/snippet}

<StatRow>
	<StatTile
		label={t().debts.credit}
		amountInCents={totals.owedToMeInCents}
		icon={owedToMeIcon}
		tone="green"
	/>
	<StatTile
		label={t().debts.debt}
		amountInCents={totals.owedByMeInCents}
		icon={owedByMeIcon}
		tone="red"
	/>
	<StatTile
		label={t().debts.net}
		amountInCents={totals.netInCents}
		icon={netIcon}
		tone={totals.netInCents > 0 ? 'green' : totals.netInCents < 0 ? 'red' : 'primary'}
		title={t().debts.netTitle}
	/>
</StatRow>

<article>
	<header class="toolbar">
		<span class="summary">
			{t().debts.count(openCount)}
		</span>
		<button
			type="button"
			class="add-btn"
			onclick={() => openDialog(null)}
			disabled={data.wallets.length === 0}
			title={data.wallets.length === 0 ? t().debts.accountFirst : undefined}
		>
			{t().debts.add}
		</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if debts.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-date">{t().common.due}</th>
						<th class="col-description">{t().common.descriptionShort}</th>
						<th class="col-direction">{t().debts.direction}</th>
						<th class="col-account">{t().common.account}</th>
						<th class="col-amount">{t().common.amount}</th>
						<th class="col-actions"><span class="visually-hidden">{t().common.actions}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each debts as debt (debt.id)}
						{@const day = debt.dueDate?.slice(0, 10) ?? null}
						<tr>
							<td
								class="col-date"
								class:overdue={day !== null && day < today}
								class:due-today={day === today}
								title={day === null
									? t().debts.noDueDate
									: day < today
										? t().dashboard.overdue
										: day === today
											? t().common.dueToday
											: undefined}
							>
								{#if day}
									<span class="date-long">{formatDate(day, 'numeric')}</span>
									<span class="date-short">{formatDate(day, '2-digit')}</span>
								{:else}
									<span class="muted">–</span>
								{/if}
							</td>
							<td class="col-description" title={debt.description}>
								{debt.description}
							</td>
							<td class="col-direction">
								{#if debt.amountInCents === 0}
									<span class="muted">{debt.isLoan ? t().loans.paidOff : '–'}</span>
								{:else}
									{debt.direction === 'OWED_TO_ME' ? t().debts.owedToMe : t().debts.iOwe}
								{/if}
							</td>
							<td class="col-account" title={walletNames.get(debt.walletId)}>
								{walletNames.get(debt.walletId) ?? '–'}
							</td>
							<td
								class="col-amount"
								class:positive={debtNet(debt) > 0}
								class:negative={debtNet(debt) < 0}
							>
								{formatCurrency(debtNet(debt))}
							</td>
							<td class="col-actions">
								<div class="actions">
									<button
										type="button"
										class="icon-btn"
										disabled={busy.has(debt.id)}
										aria-label={t().common.editItem(debt.description)}
										title={t().common.edit}
										onclick={() => openDialog(debt)}
									>
										<EditIcon />
									</button>
									{#if staysOpen(debt)}
										<button
											type="button"
											class="icon-btn"
											disabled={busy.has(debt.id) || debt.amountInCents === 0}
											aria-label={debt.isLoan
												? t().loans.extraRepaymentFor(debt.description)
												: t().debts.settleItem(debt.description)}
											title={debt.isLoan
												? debt.amountInCents === 0
													? t().loans.paidOff
													: t().loans.extraRepayment
												: debt.amountInCents === 0
													? t().debts.settledUp
													: t().debts.settleUpTitle}
											onclick={() => openSettle(debt)}
										>
											<CheckIcon />
										</button>
									{/if}
									{#if canDelete(debt)}
										<button
											type="button"
											class="icon-btn delete"
											disabled={busy.has(debt.id)}
											aria-label={debt.outsideWallet
												? t().common.deleteItem(debt.description)
												: t().debts.settleItem(debt.description)}
											title={debt.outsideWallet ? t().common.delete : t().debts.settleTitle}
											onclick={() => settleAndRemove(debt)}
										>
											<DeleteIcon />
										</button>
									{/if}
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p>{t().debts.none}</p>
	{/if}
</article>

{#each data.loans as loan (loan.debt.id)}
	<LoanCard debt={loan.debt} projection={loan.projection} />
{/each}

<DebtDialog
	bind:open={dialogOpen}
	debt={editedDebt}
	wallets={data.wallets}
	budgets={data.budgets}
	onsaved={handleSaved}
/>
<SettleDialog
	bind:open={settleOpen}
	debt={settlingDebt}
	walletName={settlingDebt ? walletName(settlingDebt) : ''}
	onsettled={handleSettled}
/>

<style>
	.positive {
		color: var(--pico-ins-color);
	}

	.negative {
		color: var(--pico-del-color);
	}

	.muted {
		color: var(--pico-muted-color);
	}

	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}

	.summary {
		color: var(--pico-muted-color);
	}

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.message {
		color: var(--pico-ins-color);
	}

	.error-message {
		color: var(--pico-del-color);
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		margin-bottom: 0;
		table-layout: fixed;
	}

	th,
	td {
		white-space: nowrap;
		vertical-align: middle;
		padding-left: 0.5rem;
		padding-right: 0.5rem;
	}

	.col-description,
	.col-account {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.col-date {
		width: 7rem;
	}

	.col-direction {
		width: 8rem;
	}

	.col-account {
		width: 15%;
	}

	.col-amount {
		width: 7.5rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.col-actions {
		width: 7.5rem;
	}

	.actions {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.25rem;
	}

	td.col-date.overdue {
		color: var(--pico-del-color);
		font-weight: bold;
	}

	td.col-date.due-today {
		color: var(--pico-primary);
		font-weight: bold;
	}

	.icon-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2rem;
		height: 2rem;
		margin: 0;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--pico-muted-color);
	}

	.icon-btn:hover:not(:disabled) {
		color: var(--pico-primary);
	}

	.icon-btn.delete:hover:not(:disabled) {
		color: var(--pico-del-color);
	}

	.date-short {
		display: none;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

	@media (max-width: 768px) {
		.col-direction,
		.col-account {
			display: none;
		}

		.table-wrap {
			margin-left: calc(var(--pico-block-spacing-horizontal) * -1);
			margin-right: calc(var(--pico-block-spacing-horizontal) * -1);
		}

		table {
			font-size: 0.8125rem;
		}

		th,
		td {
			padding-left: 0.375rem;
			padding-right: 0.375rem;
		}

		.col-date {
			width: 4.5rem;
		}

		.col-amount {
			width: 5.75rem;
		}

		.col-actions {
			width: 6.25rem;
		}

		.icon-btn {
			width: 1.75rem;
		}

		.date-long {
			display: none;
		}

		.date-short {
			display: inline;
		}
	}
</style>
