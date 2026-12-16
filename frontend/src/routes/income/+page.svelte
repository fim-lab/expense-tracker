<script lang="ts">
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
	import type { Income } from '$lib/types';

	let { data } = $props();

	// The API already sorts by due date; sorting here too keeps the order right
	// for any later client-side change.
	const incomes: Income[] = $derived(byDueDate(data.incomes));
	const averageInCents = $derived(averagePerMonthInCents(incomes));

	const budgetNames = $derived(new Map(data.budgets.map((b) => [b.id, b.name])));
	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	function budgetsOf(income: Income): string {
		return income.shares.map((s) => budgetNames.get(s.budgetId) ?? '?').join(', ');
	}

	function sharesTitle(income: Income): string {
		return income.shares
			.map((s) => `${budgetNames.get(s.budgetId) ?? '?'}: ${formatCurrency(s.amountInCents)}`)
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
		message = `${isNew ? 'Added' : 'Saved'} "${saved.description}". Next due ${formatDay(dueDayOf(saved), 'numeric')}.`;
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
				errorMessage = `Could not ${action} "${income.description}": ${await res.text()}`;
				return;
			}
			const updated: Income = await res.json();
			const next = formatDay(dueDayOf(updated), 'numeric');
			const budgets = income.shares.length === 1 ? '1 budget' : `${income.shares.length} budgets`;
			message =
				action === 'earn'
					? `Earned "${income.description}" (${formatCurrency(income.amountInCents)}) into ${budgets}. Next due ${next}.`
					: `Skipped "${income.description}". Next due ${next}.`;
			await invalidateAll();
		} finally {
			busy.delete(income.id);
		}
	}

	async function deleteIncome(income: Income) {
		if (!confirm(`Delete the income "${income.description}"?`)) return;
		busy.add(income.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/incomes/${income.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = `Could not delete "${income.description}": ${await res.text()}`;
				return;
			}
			await invalidateAll();
		} finally {
			busy.delete(income.id);
		}
	}
</script>

<h2>Income</h2>

{#snippet countIcon()}<ListIcon />{/snippet}
{#snippet dueIcon()}<TrendUpIcon />{/snippet}
{#snippet averageIcon()}<CalendarIcon />{/snippet}

<StatRow>
	<StatTile
		label="Income sources"
		value={String(incomes.length)}
		icon={countIcon}
		tone="secondary"
	/>
	<StatTile
		label="Next month"
		amountInCents={dueSoonInCents}
		icon={dueIcon}
		tone="green"
		note="overdue included"
		title={`Income due before ${formatDay(monthFromToday, 'numeric')}, overdue ones included`}
	/>
	<StatTile
		label="Per month"
		amountInCents={averageInCents}
		icon={averageIcon}
		tone="green"
		note="on average"
		title="Monthly incomes, plus quarterly ones divided by 3 and yearly ones by 12"
	/>
</StatRow>

<article>
	<header class="toolbar">
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>Add income</button>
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
						<th class="col-date">Due</th>
						<th class="col-description">Description</th>
						<th class="col-budget">Budgets</th>
						<th class="col-account">Account</th>
						<th class="col-amount">Amount</th>
						<th class="col-actions"><span class="visually-hidden">Actions</span></th>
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
								title={day < today ? 'Overdue' : day === today ? 'Due today' : undefined}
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
										title="Move to the next due date without a transaction"
										aria-label={`Skip ${income.description}`}
										onclick={() => advance(income, 'skip')}
									>
										Skip
									</button>
									<button
										type="button"
										class="small"
										disabled={busy.has(income.id)}
										title="Book one transaction per budget and move to the next due date"
										aria-label={`Earn ${income.description}`}
										onclick={() => advance(income, 'earn')}
									>
										Earn
									</button>
									<button
										type="button"
										class="icon-btn"
										disabled={busy.has(income.id)}
										aria-label={`Edit ${income.description}`}
										title="Edit"
										onclick={() => openDialog(income)}
									>
										<EditIcon />
									</button>
									<button
										type="button"
										class="icon-btn delete"
										disabled={busy.has(income.id)}
										aria-label={`Delete ${income.description}`}
										title="Delete"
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
		<p>No incomes yet.</p>
	{/if}
</article>

<IncomeDialog
	bind:open={dialogOpen}
	income={editedIncome}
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

	@media (max-width: 768px) {
		.col-budget,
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
</style>
