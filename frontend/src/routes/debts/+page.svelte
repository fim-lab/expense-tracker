<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import ArrowDownLeftIcon from '$lib/components/icons/ArrowDownLeftIcon.svelte';
	import ArrowUpRightIcon from '$lib/components/icons/ArrowUpRightIcon.svelte';
	import ScaleIcon from '$lib/components/icons/ScaleIcon.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import DebtDialog from '$lib/components/DebtDialog.svelte';
	import { debtTotals } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import { formatDay as formatDate, localToday } from '$lib/recurrence';
	import type { Debt } from '$lib/types';

	let { data } = $props();

	// The API sorts: due date first, soonest first, then the rest.
	const debts: Debt[] = $derived(data.debts);
	const totals = $derived(debtTotals(debts));

	const walletNames = $derived(new Map(data.wallets.map((w) => [w.id, w.name])));

	const busy = new SvelteSet<number>();
	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedDebt is null when adding.
	let dialogOpen = $state(false);
	let editedDebt: Debt | null = $state(null);

	const today = localToday();

	function openDialog(debt: Debt | null) {
		message = '';
		errorMessage = '';
		editedDebt = debt;
		dialogOpen = true;
	}

	async function handleSaved(saved: Debt, isNew: boolean) {
		await invalidateAll();
		message = `${isNew ? 'Added' : 'Saved'} "${saved.description}".`;
	}

	function walletName(debt: Debt): string {
		return walletNames.get(debt.walletId) ?? 'its account';
	}

	/** Signed: a claim counts positive, a liability negative. */
	function netOf(debt: Debt): number {
		return debt.direction === 'OWED_TO_ME' ? debt.amountInCents : -debt.amountInCents;
	}

	async function settleDebt(debt: Debt) {
		const amount = formatCurrency(debt.amountInCents);
		const effect =
			debt.direction === 'OWED_TO_ME'
				? `${amount} goes back into ${walletName(debt)}.`
				: `${amount} is taken out of ${walletName(debt)}.`;
		if (!confirm(`Settle and remove "${debt.description}"? ${effect}`)) return;
		busy.add(debt.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/debts/${debt.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = `Could not settle "${debt.description}": ${await res.text()}`;
				return;
			}
			message = `Settled "${debt.description}".`;
			await invalidateAll();
		} finally {
			busy.delete(debt.id);
		}
	}
</script>

<h2>Debts</h2>

{#snippet owedToMeIcon()}<ArrowDownLeftIcon />{/snippet}
{#snippet owedByMeIcon()}<ArrowUpRightIcon />{/snippet}
{#snippet netIcon()}<ScaleIcon />{/snippet}

<StatRow>
	<StatTile
		label="Owed to me"
		amountInCents={totals.owedToMeInCents}
		icon={owedToMeIcon}
		tone="green"
	/>
	<StatTile label="I owe" amountInCents={totals.owedByMeInCents} icon={owedByMeIcon} tone="red" />
	<StatTile
		label="Net"
		amountInCents={totals.netInCents}
		icon={netIcon}
		tone={totals.netInCents > 0 ? 'green' : totals.netInCents < 0 ? 'red' : 'primary'}
		title="Owed to me minus what I owe: what the debts add to the total wealth"
	/>
</StatRow>

<article>
	<header class="toolbar">
		<span class="summary">
			{debts.length}
			{debts.length === 1 ? 'open debt' : 'open debts'}
		</span>
		<button
			type="button"
			class="add-btn"
			onclick={() => openDialog(null)}
			disabled={data.wallets.length === 0}
			title={data.wallets.length === 0 ? 'Add an account first' : undefined}
		>
			Add debt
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
						<th class="col-date">Due</th>
						<th class="col-description">Description</th>
						<th class="col-direction">Direction</th>
						<th class="col-account">Account</th>
						<th class="col-amount">Amount</th>
						<th class="col-actions"><span class="visually-hidden">Actions</span></th>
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
									? 'No due date'
									: day < today
										? 'Overdue'
										: day === today
											? 'Due today'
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
								{debt.direction === 'OWED_TO_ME' ? 'Owed to me' : 'I owe'}
							</td>
							<td class="col-account" title={walletNames.get(debt.walletId)}>
								{walletNames.get(debt.walletId) ?? '–'}
							</td>
							<td
								class="col-amount"
								class:positive={debt.direction === 'OWED_TO_ME'}
								class:negative={debt.direction === 'OWED_BY_ME'}
							>
								{formatCurrency(netOf(debt))}
							</td>
							<td class="col-actions">
								<div class="actions">
									<button
										type="button"
										class="icon-btn"
										disabled={busy.has(debt.id)}
										aria-label={`Edit ${debt.description}`}
										title="Edit"
										onclick={() => openDialog(debt)}
									>
										<EditIcon />
									</button>
									<button
										type="button"
										class="icon-btn delete"
										disabled={busy.has(debt.id)}
										aria-label={`Settle ${debt.description}`}
										title="Settle and remove"
										onclick={() => settleDebt(debt)}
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
		<p>No open debts.</p>
	{/if}
</article>

<DebtDialog bind:open={dialogOpen} debt={editedDebt} wallets={data.wallets} onsaved={handleSaved} />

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
		width: 5rem;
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
			width: 4.25rem;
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
