<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import CalendarIcon from '$lib/components/icons/CalendarIcon.svelte';
	import ListIcon from '$lib/components/icons/ListIcon.svelte';
	import TrendDownIcon from '$lib/components/icons/TrendDownIcon.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import BillDialog from '$lib/components/BillDialog.svelte';
	import { loanBills, type LoanBill } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import {
		addMonths,
		averagePerMonthInCents,
		byDueDate,
		dueBeforeInCents,
		dueDayOf as dueDay,
		formatDay as formatDate,
		frequencyLabel,
		localToday
	} from '$lib/recurrence';
	import type { Bill, Debt } from '$lib/types';

	let { data } = $props();

	// The API already sorts by due date; sorting here too keeps the order right
	// for any later client-side change.
	const bills: Bill[] = $derived(byDueDate(data.bills));
	const loans: LoanBill[] = $derived(loanBills(data.debts));
	const averageInCents = $derived(averagePerMonthInCents([...bills, ...loans]));

	// Bills and the monthly payments of loans in one list. Ids are only unique
	// within each kind.
	type Row = { key: string; item: Bill | LoanBill; bill: Bill | null; loan: LoanBill | null };
	const rows: Row[] = $derived(
		[
			...bills.map((b): Row => ({ key: `b${b.id}`, item: b, bill: b, loan: null })),
			...loans.map((l): Row => ({ key: `l${l.id}`, item: l, bill: null, loan: l }))
		].sort((a, b) => dueDay(a.item).localeCompare(dueDay(b.item)))
	);

	const budgetNames = $derived(new Map(data.budgets.map((b) => [b.id, b.name])));
	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	// Keys of the rows with a request in flight: their buttons are disabled so a double
	// click cannot pay a bill twice.
	const busy = new SvelteSet<string>();
	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedBill is null when adding.
	let dialogOpen = $state(false);
	let editedBill: Bill | null = $state(null);

	function openDialog(bill: Bill | null) {
		message = '';
		errorMessage = '';
		editedBill = bill;
		dialogOpen = true;
	}

	async function handleSaved(saved: Bill, isNew: boolean) {
		await invalidateAll();
		message =
			(isNew ? t().messages.added(saved.description) : t().messages.saved(saved.description)) +
			' ' +
			t().common.nextDue(formatDate(dueDay(saved), 'numeric'));
	}

	const today = localToday();

	// Rolling month: everything due before the same day next month, overdue
	// bills included.
	const monthFromToday = addMonths(today, 1);
	const dueSoonInCents = $derived(dueBeforeInCents([...bills, ...loans], monthFromToday));

	async function advance(bill: Bill, action: 'pay' | 'skip') {
		const key = `b${bill.id}`;
		if (busy.has(key)) return;
		busy.add(key);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/bills/${bill.id}/${action}`, { method: 'POST' });
			if (!res.ok) {
				errorMessage = (action === 'pay' ? t().bills.payFailed : t().bills.skipFailed)(
					bill.description,
					await res.text()
				);
				return;
			}
			const updated: Bill = await res.json();
			const next = formatDate(dueDay(updated), 'numeric');
			message =
				action === 'pay'
					? t().bills.paid(bill.description, formatCurrency(bill.amountInCents), next)
					: t().bills.skipped(bill.description, next);
			await invalidateAll();
		} finally {
			busy.delete(key);
		}
	}

	async function payLoan(loan: LoanBill) {
		const key = `l${loan.id}`;
		if (busy.has(key)) return;
		busy.add(key);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/debts/${loan.id}/pay`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ description: t().loans.rateName(loan.description) })
			});
			if (!res.ok) {
				errorMessage = t().bills.payFailed(loan.description, await res.text());
				return;
			}
			const updated: Debt = await res.json();
			message = t().loans.paid(
				loan.description,
				splitText(loan),
				formatCurrency(updated.amountInCents)
			);
			await invalidateAll();
		} finally {
			busy.delete(key);
		}
	}

	/** The budgets of the interest and the repayment: "Interest, House". */
	function loanBudgets(loan: LoanBill): string | undefined {
		const names = [loan.budgetId, loan.repaymentBudgetId]
			.map((id) => budgetNames.get(id ?? 0))
			.filter(Boolean);
		return [...new Set(names)].join(', ') || undefined;
	}

	function splitText(loan: LoanBill): string {
		return t().loans.split(
			formatCurrency(loan.interestInCents),
			formatCurrency(loan.repaymentInCents)
		);
	}

	async function deleteBill(bill: Bill) {
		if (!confirm(t().bills.deleteConfirm(bill.description))) return;
		const key = `b${bill.id}`;
		busy.add(key);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/bills/${bill.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().budgets.deleteFailed(bill.description, await res.text());
				return;
			}
			await invalidateAll();
		} finally {
			busy.delete(key);
		}
	}
</script>

<h2>{t().nav.bills}</h2>

{#snippet countIcon()}<ListIcon />{/snippet}
{#snippet dueIcon()}<TrendDownIcon />{/snippet}
{#snippet averageIcon()}<CalendarIcon />{/snippet}

<StatRow>
	<StatTile label={t().nav.bills} value={String(rows.length)} icon={countIcon} tone="secondary" />
	<StatTile
		label={t().common.nextMonth}
		amountInCents={dueSoonInCents}
		icon={dueIcon}
		tone="red"
		note={t().common.overdueIncluded}
		title={t().bills.dueSoonTitle(formatDate(monthFromToday, 'numeric'))}
	/>
	<StatTile
		label={t().common.perMonth}
		amountInCents={averageInCents}
		icon={averageIcon}
		tone="red"
		note={t().common.onAverage}
		title={t().bills.averageTitle}
	/>
</StatRow>

<article>
	<header class="toolbar">
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>{t().bills.add}</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if rows.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-date">{t().common.due}</th>
						<th class="col-description">{t().common.descriptionShort}</th>
						<th class="col-budget">{t().common.budget}</th>
						<th class="col-account">{t().common.account}</th>
						<th class="col-amount">{t().common.amount}</th>
						<th class="col-actions"><span class="visually-hidden">{t().common.actions}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each rows as { key, item, bill, loan } (key)}
						{@const day = dueDay(item)}
						{@const budgetName = loan ? loanBudgets(loan) : budgetNames.get(item.budgetId ?? 0)}
						<tr>
							<td
								class="col-date"
								class:overdue={day < today}
								class:due-today={day === today}
								title={day < today
									? t().dashboard.overdue
									: day === today
										? t().common.dueToday
										: undefined}
							>
								<span class="date-long">{formatDate(day, 'numeric')}</span>
								<span class="date-short">{formatDate(day, '2-digit')}</span>
							</td>
							<td class="col-description" title={item.description}>
								{#if loan}
									<a href={resolve('/debts/[id]', { id: String(loan.id) })}>{loan.description}</a>
									<small class="split" title={splitText(loan)}>{splitText(loan)}</small>
								{:else}
									{item.description}
								{/if}
							</td>
							<td class="col-budget" title={budgetName}>
								{budgetName ?? '–'}
							</td>
							<td class="col-account" title={walletNames.get(item.walletId)}>
								{walletNames.get(item.walletId) ?? '–'}
							</td>
							<td class="col-amount">
								{formatCurrency(item.amountInCents)}
								<small class="frequency">{frequencyLabel(item.frequency).toLowerCase()}</small>
							</td>
							<td class="col-actions">
								<div class="actions">
									{#if loan}
										<button
											type="button"
											class="small"
											disabled={busy.has(key)}
											title={t().loans.payTitle}
											aria-label={t().bills.payItem(loan.description)}
											onclick={() => payLoan(loan)}
										>
											{t().bills.pay}
										</button>
									{:else if bill}
										<button
											type="button"
											class="secondary outline small"
											disabled={busy.has(key)}
											title={t().bills.skipTitle}
											aria-label={t().bills.skipItem(bill.description)}
											onclick={() => advance(bill, 'skip')}
										>
											{t().common.skip}
										</button>
										<button
											type="button"
											class="small"
											disabled={busy.has(key)}
											title={t().bills.payTitle}
											aria-label={t().bills.payItem(bill.description)}
											onclick={() => advance(bill, 'pay')}
										>
											{t().bills.pay}
										</button>
										<button
											type="button"
											class="icon-btn"
											disabled={busy.has(key)}
											aria-label={t().common.editItem(bill.description)}
											title={t().common.edit}
											onclick={() => openDialog(bill)}
										>
											<EditIcon />
										</button>
										<button
											type="button"
											class="icon-btn delete"
											disabled={busy.has(key)}
											aria-label={t().common.deleteItem(bill.description)}
											title={t().common.delete}
											onclick={() => deleteBill(bill)}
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
		<p>{t().bills.none}</p>
	{/if}
</article>

<BillDialog
	bind:open={dialogOpen}
	bill={editedBill}
	budgets={data.budgets}
	wallets={data.wallets}
	onsaved={handleSaved}
/>

<style>
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: 0.5rem 1rem;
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
	.col-budget,
	.col-account {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.col-date {
		width: 7rem;
	}

	.col-budget,
	.col-account {
		width: 15%;
	}

	.col-amount {
		width: 7.5rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	td.col-amount {
		color: var(--pico-del-color);
	}

	.split {
		display: block;
		overflow: hidden;
		color: var(--pico-muted-color);
		line-height: 1.2;
		text-overflow: ellipsis;
	}

	.frequency {
		display: block;
		color: var(--pico-muted-color);
		font-size: 0.75em;
		line-height: 1.2;
	}

	.col-actions {
		width: 13rem;
	}

	.actions {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.25rem;
	}

	.actions button.small {
		width: auto;
		margin: 0;
		padding: 0.2rem 0.6rem;
		font-size: 0.8125rem;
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

	/* Below this the fixed columns would squeeze the description to nothing. */
	@media (max-width: 1279px) {
		.col-budget,
		.col-account {
			display: none;
		}
	}

	@media (max-width: 768px) {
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
			width: 5.25rem;
		}

		.col-actions {
			width: 10.5rem;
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

	/* On a phone the buttons leave no room for the description, so each row
	   takes two lines: what and how much, then when and the buttons. */
	@media (max-width: 576px) {
		table,
		tbody {
			display: block;
		}

		thead {
			display: none;
		}

		tbody tr {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr) auto;
			grid-template-areas:
				'description description amount'
				'date actions actions';
		}

		td.col-description,
		td.col-amount {
			border-bottom: none;
			padding-bottom: 0;
		}

		td.col-description {
			grid-area: description;
			font-size: 0.9375rem;
		}

		td.col-amount {
			grid-area: amount;
			width: auto;
		}

		td.col-date {
			grid-area: date;
			display: flex;
			align-items: center;
			width: auto;
		}

		td.col-actions {
			grid-area: actions;
			width: auto;
		}
	}
</style>
