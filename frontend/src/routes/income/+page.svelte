<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import CalendarIcon from '$lib/components/icons/CalendarIcon.svelte';
	import ListIcon from '$lib/components/icons/ListIcon.svelte';
	import TrendUpIcon from '$lib/components/icons/TrendUpIcon.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import IncomeDialog from '$lib/components/IncomeDialog.svelte';
	import { formatCurrency } from '$lib/utils';
	import {
		addMonths,
		averagePerMonthInCents,
		byDueDate,
		dueBeforeInCents,
		dueDayOf,
		formatDay,
		frequencyLabel,
		localToday
	} from '$lib/recurrence';
	import type { Income, IncomeShare } from '$lib/types';

	let { data } = $props();

	// The API already sorts by due date; sorting here too keeps the order right
	// for any later client-side change.
	const incomes: Income[] = $derived(byDueDate(data.incomes));
	const averageInCents = $derived(averagePerMonthInCents(incomes));

	const budgetNames = $derived(new Map(data.budgets.map((b) => [b.id, b.name])));
	const goalNames = $derived(new Map(data.goals.map((g) => [g.id, g.name])));
	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	function shareName(share: IncomeShare): string {
		return (share.goalId ? goalNames.get(share.goalId) : budgetNames.get(share.budgetId)) ?? '?';
	}

	function budgetsOf(income: Income): string {
		return income.shares.map(shareName).join(', ');
	}

	function sharesTitle(income: Income): string {
		return income.shares
			.map((s) => `${shareName(s)}: ${formatCurrency(s.amountInCents)}`)
			.join('\n');
	}

	// Incomes with a request in flight: their buttons are disabled so a double
	// click cannot book an income twice.
	const busy = new SvelteSet<number>();
	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedIncome is null when adding.
	let dialogOpen = $state(false);
	let editedIncome: Income | null = $state(null);

	function openDialog(income: Income | null) {
		message = '';
		errorMessage = '';
		editedIncome = income;
		dialogOpen = true;
	}

	async function handleSaved(saved: Income, isNew: boolean) {
		await invalidateAll();
		message =
			(isNew ? t().messages.added(saved.description) : t().messages.saved(saved.description)) +
			' ' +
			t().common.nextDue(formatDay(dueDayOf(saved), 'numeric'));
	}

	const today = localToday();

	// Rolling month: everything due before the same day next month, overdue
	// incomes included.
	const monthFromToday = addMonths(today, 1);
	const dueSoonInCents = $derived(dueBeforeInCents(incomes, monthFromToday));

	async function advance(income: Income, action: 'earn' | 'skip') {
		if (busy.has(income.id)) return;
		busy.add(income.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/incomes/${income.id}/${action}`, { method: 'POST' });
			if (!res.ok) {
				errorMessage = (action === 'earn' ? t().income.earnFailed : t().bills.skipFailed)(
					income.description,
					await res.text()
				);
				return;
			}
			const updated: Income = await res.json();
			const next = formatDay(dueDayOf(updated), 'numeric');
			message =
				action === 'earn'
					? t().income.earned(
							income.description,
							formatCurrency(income.amountInCents),
							income.shares.length,
							next
						)
					: t().bills.skipped(income.description, next);
			await invalidateAll();
		} finally {
			busy.delete(income.id);
		}
	}

	async function deleteIncome(income: Income) {
		if (!confirm(t().income.deleteConfirm(income.description))) return;
		busy.add(income.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/incomes/${income.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().budgets.deleteFailed(income.description, await res.text());
				return;
			}
			await invalidateAll();
		} finally {
			busy.delete(income.id);
		}
	}
</script>

<h2>{t().nav.income}</h2>

{#snippet countIcon()}<ListIcon />{/snippet}
{#snippet dueIcon()}<TrendUpIcon />{/snippet}
{#snippet averageIcon()}<CalendarIcon />{/snippet}

<StatRow>
	<StatTile
		label={t().income.sources}
		value={String(incomes.length)}
		icon={countIcon}
		tone="secondary"
	/>
	<StatTile
		label={t().common.nextMonth}
		amountInCents={dueSoonInCents}
		icon={dueIcon}
		tone="green"
		note={t().common.overdueIncluded}
		title={t().income.dueSoonTitle(formatDay(monthFromToday, 'numeric'))}
	/>
	<StatTile
		label={t().common.perMonth}
		amountInCents={averageInCents}
		icon={averageIcon}
		tone="green"
		note={t().common.onAverage}
		title={t().income.averageTitle}
	/>
</StatRow>

<article>
	<header class="toolbar">
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>{t().income.add}</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if incomes.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-date">{t().common.due}</th>
						<th class="col-description">{t().common.descriptionShort}</th>
						<th class="col-budget">{t().nav.budgets}</th>
						<th class="col-account">{t().common.account}</th>
						<th class="col-amount">{t().common.amount}</th>
						<th class="col-actions"><span class="visually-hidden">{t().common.actions}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each incomes as income (income.id)}
						{@const day = dueDayOf(income)}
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
								<span class="date-long">{formatDay(day, 'numeric')}</span>
								<span class="date-short">{formatDay(day, '2-digit')}</span>
							</td>
							<td class="col-description" title={income.description}>
								{income.description}
							</td>
							<td class="col-budget" title={sharesTitle(income)}>
								{budgetsOf(income)}
							</td>
							<td class="col-account" title={walletNames.get(income.walletId)}>
								{walletNames.get(income.walletId) ?? '–'}
							</td>
							<td class="col-amount">
								{formatCurrency(income.amountInCents)}
								<small class="frequency">{frequencyLabel(income.frequency).toLowerCase()}</small>
							</td>
							<td class="col-actions">
								<div class="actions">
									<button
										type="button"
										class="secondary outline small"
										disabled={busy.has(income.id)}
										title={t().income.skipTitle}
										aria-label={t().bills.skipItem(income.description)}
										onclick={() => advance(income, 'skip')}
									>
										{t().common.skip}
									</button>
									<button
										type="button"
										class="small"
										disabled={busy.has(income.id)}
										title={t().income.earnTitle}
										aria-label={t().income.earnItem(income.description)}
										onclick={() => advance(income, 'earn')}
									>
										{t().income.earn}
									</button>
									<button
										type="button"
										class="icon-btn"
										disabled={busy.has(income.id)}
										aria-label={t().common.editItem(income.description)}
										title={t().common.edit}
										onclick={() => openDialog(income)}
									>
										<EditIcon />
									</button>
									<button
										type="button"
										class="icon-btn delete"
										disabled={busy.has(income.id)}
										aria-label={t().common.deleteItem(income.description)}
										title={t().common.delete}
										onclick={() => deleteIncome(income)}
									>
										<DeleteIcon />
									</button>
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p>{t().income.none}</p>
	{/if}
</article>

<IncomeDialog
	bind:open={dialogOpen}
	income={editedIncome}
	budgets={data.budgets}
	goals={data.goals}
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

	.col-budget {
		width: 20%;
	}

	.col-account {
		width: 13%;
	}

	.col-amount {
		width: 7.5rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	td.col-amount {
		color: var(--pico-ins-color);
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
