<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { SvelteSet } from 'svelte/reactivity';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import BillDialog from '$lib/components/BillDialog.svelte';
	import { formatCurrency } from '$lib/utils';
	import { addMonths, averagePerMonthInCents, dueBeforeInCents, frequencyLabel } from '$lib/bills';
	import type { Bill } from '$lib/types';

	let { data } = $props();

	// The API already sorts by due date; sorting here too keeps the order right
	// for any later client-side change.
	const bills: Bill[] = $derived(
		[...data.bills].sort((a, b) => a.nextDueDate.localeCompare(b.nextDueDate) || a.id - b.id)
	);
	const averageInCents = $derived(averagePerMonthInCents(bills));

	const budgetNames = $derived(new Map(data.budgets.map((b) => [b.id, b.name])));
	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	// Bills with a request in flight: their buttons are disabled so a double
	// click cannot pay a bill twice.
	const busy = new SvelteSet<number>();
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
		message = `${isNew ? 'Added' : 'Saved'} "${saved.description}". Next due ${formatDate(dueDay(saved), 'numeric')}.`;
	}

	// Due dates are calendar dates (pinned to 12:00 UTC by the API): compare the
	// date part only, against the local calendar day.
	function dueDay(bill: Bill): string {
		return bill.nextDueDate.slice(0, 10);
	}

	function localToday(): string {
		const now = new Date();
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
	}

	const today = localToday();

	// Rolling month: everything due before the same day next month, overdue
	// bills included.
	const monthFromToday = addMonths(today, 1);
	const dueSoonInCents = $derived(dueBeforeInCents(bills, monthFromToday));

	function formatDate(isoDay: string, year: 'numeric' | '2-digit') {
		const [y, m, d] = isoDay.split('-').map(Number);
		return new Date(y, m - 1, d).toLocaleDateString('de-DE', {
			day: '2-digit',
			month: '2-digit',
			year
		});
	}

	async function advance(bill: Bill, action: 'pay' | 'skip') {
		if (busy.has(bill.id)) return;
		busy.add(bill.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/bills/${bill.id}/${action}`, { method: 'POST' });
			if (!res.ok) {
				errorMessage = `Could not ${action} "${bill.description}": ${await res.text()}`;
				return;
			}
			const updated: Bill = await res.json();
			const next = formatDate(dueDay(updated), 'numeric');
			message =
				action === 'pay'
					? `Paid "${bill.description}" (${formatCurrency(bill.amountInCents)}). Next due ${next}.`
					: `Skipped "${bill.description}". Next due ${next}.`;
			await invalidateAll();
		} finally {
			busy.delete(bill.id);
		}
	}

	async function deleteBill(bill: Bill) {
		if (!confirm(`Delete the bill "${bill.description}"?`)) return;
		busy.add(bill.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/bills/${bill.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = `Could not delete "${bill.description}": ${await res.text()}`;
				return;
			}
			await invalidateAll();
		} finally {
			busy.delete(bill.id);
		}
	}
</script>

<h2>Bills</h2>

<article>
	<header class="toolbar">
		<span class="summary">
			{bills.length}
			{bills.length === 1 ? 'bill' : 'bills'} ·
			<span
				title={`Payments due before ${formatDate(monthFromToday, 'numeric')}, overdue ones included`}
			>
				Due within a month <strong>{formatCurrency(dueSoonInCents)}</strong>
			</span>
			·
			<span title="Monthly bills, plus quarterly ones divided by 3 and yearly ones by 12">
				Average per month <strong>{formatCurrency(averageInCents)}</strong>
			</span>
		</span>
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>Add bill</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if bills.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-date">Due</th>
						<th class="col-description">Description</th>
						<th class="col-budget">Budget</th>
						<th class="col-account">Account</th>
						<th class="col-amount">Amount</th>
						<th class="col-actions"><span class="visually-hidden">Actions</span></th>
					</tr>
				</thead>
				<tbody>
					{#each bills as bill (bill.id)}
						{@const day = dueDay(bill)}
						<tr>
							<td
								class="col-date"
								class:overdue={day < today}
								class:due-today={day === today}
								title={day < today ? 'Overdue' : day === today ? 'Due today' : undefined}
							>
								<span class="date-long">{formatDate(day, 'numeric')}</span>
								<span class="date-short">{formatDate(day, '2-digit')}</span>
							</td>
							<td class="col-description" title={bill.description}>
								{bill.description}
							</td>
							<td class="col-budget" title={budgetNames.get(bill.budgetId)}>
								{budgetNames.get(bill.budgetId) ?? '–'}
							</td>
							<td class="col-account" title={walletNames.get(bill.walletId)}>
								{walletNames.get(bill.walletId) ?? '–'}
							</td>
							<td class="col-amount">
								{formatCurrency(bill.amountInCents)}
								<small class="frequency">{frequencyLabel(bill.frequency).toLowerCase()}</small>
							</td>
							<td class="col-actions">
								<div class="actions">
									<button
										type="button"
										class="secondary outline small"
										disabled={busy.has(bill.id)}
										title="Move to next month without a transaction"
										aria-label={`Skip ${bill.description}`}
										onclick={() => advance(bill, 'skip')}
									>
										Skip
									</button>
									<button
										type="button"
										class="small"
										disabled={busy.has(bill.id)}
										title="Book the transaction and move to next month"
										aria-label={`Pay ${bill.description}`}
										onclick={() => advance(bill, 'pay')}
									>
										Pay
									</button>
									<button
										type="button"
										class="icon-btn"
										disabled={busy.has(bill.id)}
										aria-label={`Edit ${bill.description}`}
										title="Edit"
										onclick={() => openDialog(bill)}
									>
										<EditIcon />
									</button>
									<button
										type="button"
										class="icon-btn delete"
										disabled={busy.has(bill.id)}
										aria-label={`Delete ${bill.description}`}
										title="Delete"
										onclick={() => deleteBill(bill)}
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
		<p>No bills yet.</p>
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
