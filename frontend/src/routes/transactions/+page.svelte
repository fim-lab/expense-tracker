<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { SvelteSet } from 'svelte/reactivity';
	import TransactionSearchForm from '$lib/components/TransactionSearchForm.svelte';
	import Pagination from '$lib/components/Pagination.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import { formatCurrency, updateParams } from '$lib/utils';
	import type { TransactionDTO } from '$lib/types';

	let { data } = $props();

	const transactions: TransactionDTO[] = $derived(data.transactions);
	const totalPages = $derived(Math.ceil(data.total / data.pageSize));

	// Selection for the upcoming bulk edit. It has no action yet.
	const selected = new SvelteSet<number>();
	const allSelected = $derived(
		transactions.length > 0 && transactions.every((tx) => selected.has(tx.id))
	);
	const someSelected = $derived(!allSelected && transactions.some((tx) => selected.has(tx.id)));

	// A new page or filter shows other rows: drop the selection.
	$effect(() => {
		void transactions;
		selected.clear();
	});

	function toggleAll() {
		if (allSelected) {
			selected.clear();
		} else {
			for (const tx of transactions) selected.add(tx.id);
		}
	}

	function toggle(id: number) {
		if (selected.has(id)) selected.delete(id);
		else selected.add(id);
	}

	function formatDate(date: string, year: 'numeric' | '2-digit') {
		return new Date(date).toLocaleDateString('de-DE', {
			day: '2-digit',
			month: '2-digit',
			year
		});
	}

	// Brings the edit page back here, with the current filters, after saving.
	const backParam = $derived(encodeURIComponent(`/transactions${page.url.search}`));

	async function deleteTransaction(id: number) {
		if (!confirm('Are you sure you want to delete this transaction?')) return;

		const res = await fetch(`/api/transactions/${id}`, { method: 'DELETE' });
		if (res.ok) {
			await invalidateAll();
		} else {
			alert('Failed to delete transaction');
		}
	}

	let filtersOpen = $state(false);
</script>

<h2>Transactions</h2>

<button
	type="button"
	class="mobile-toggle"
	aria-expanded={filtersOpen}
	onclick={() => (filtersOpen = !filtersOpen)}
>
	<span class="caret">{filtersOpen ? '▾' : '▸'}</span> Filters
</button>
<div class="collapsible" class:collapsed={!filtersOpen}>
	<article class="filters">
		<TransactionSearchForm budgets={data.budgets} wallets={data.wallets} />
	</article>
</div>

<article>
	<header class="toolbar">
		<span class="summary">
			{data.total}
			{data.total === 1 ? 'transaction' : 'transactions'} · Sum
			<strong>{formatCurrency(data.sumInCents)}</strong>
		</span>
		<label class="page-size">
			Per page
			<select
				value={data.pageSize}
				onchange={(e) => updateParams({ pageSize: Number(e.currentTarget.value) })}
			>
				{#each data.pageSizes as size (size)}
					<option value={size}>{size}</option>
				{/each}
			</select>
		</label>
	</header>

	{#if transactions.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-select">
							<input
								type="checkbox"
								aria-label="Select all transactions on this page"
								checked={allSelected}
								indeterminate={someSelected}
								onchange={toggleAll}
							/>
						</th>
						<th class="col-date">Date</th>
						<th class="col-description">Description</th>
						<th class="col-budget">Budget</th>
						<th class="col-account">Account</th>
						<th class="col-amount">Amount</th>
						<th class="col-action"><span class="visually-hidden">Edit</span></th>
						<th class="col-action"><span class="visually-hidden">Delete</span></th>
					</tr>
				</thead>
				<tbody>
					{#each transactions as tx (tx.id)}
						<tr class:selected={selected.has(tx.id)}>
							<td class="col-select">
								<input
									type="checkbox"
									aria-label={`Select ${tx.description}`}
									checked={selected.has(tx.id)}
									onchange={() => toggle(tx.id)}
								/>
							</td>
							<td class="col-date">
								<span class="date-long">{formatDate(tx.date, 'numeric')}</span>
								<span class="date-short">{formatDate(tx.date, '2-digit')}</span>
							</td>
							<td class="col-description" title={tx.description}>
								{tx.description}
								{#if tx.isPending}<small class="badge">pending</small>{/if}
								{#if tx.isDebt}<small class="badge">debt</small>{/if}
							</td>
							<td class="col-budget" title={tx.budgetName}>{tx.budgetName}</td>
							<td class="col-account" title={tx.walletName}>{tx.walletName}</td>
							<td class="col-amount" class:expense={tx.type === 'EXPENSE'}>
								{tx.type === 'EXPENSE' ? '−' : '+'}{formatCurrency(tx.amountInCents)}
							</td>
							<td class="col-action">
								<!-- The path goes through resolve(); the rule rejects any appended query string. -->
								<!-- eslint-disable svelte/no-navigation-without-resolve -->
								<a
									href={`${resolve('/transactions/update/[id]', { id: String(tx.id) })}?redirect=${backParam}`}
									class="icon-btn"
									aria-label={`Edit ${tx.description}`}
									title="Edit"
								>
									<EditIcon />
								</a>
								<!-- eslint-enable svelte/no-navigation-without-resolve -->
							</td>
							<td class="col-action">
								<button
									type="button"
									class="icon-btn delete"
									aria-label={`Delete ${tx.description}`}
									title="Delete"
									onclick={() => deleteTransaction(tx.id)}
								>
									<DeleteIcon />
								</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p>No transactions found.</p>
	{/if}

	{#if totalPages > 1}
		<footer>
			<Pagination page={data.page} {totalPages} />
		</footer>
	{/if}
</article>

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

	.page-size {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0;
		white-space: nowrap;
	}

	.page-size select {
		width: auto;
		margin: 0;
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		margin-bottom: 0;
	}

	th,
	td {
		white-space: nowrap;
		vertical-align: middle;
	}

	/* Fixed layout: the narrow columns get set widths and the description takes
	   the rest. Overlong text in any column is cut off with an ellipsis. */
	table {
		table-layout: fixed;
	}

	/* Widths include the padding (Pico uses border-box). */
	th,
	td {
		padding-left: 0.5rem;
		padding-right: 0.5rem;
	}

	.col-description,
	.col-budget,
	.col-account {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.col-select {
		width: 2.5rem;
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
	}

	.col-action {
		width: 2.5rem;
	}

	.col-select input {
		margin: 0;
	}

	.col-amount {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	td.col-amount {
		color: var(--pico-ins-color);
	}

	td.col-amount.expense {
		color: var(--pico-del-color);
	}

	th.col-action,
	td.col-action {
		padding-left: 0.25rem;
		padding-right: 0.25rem;
	}

	tr.selected td {
		background: var(--pico-primary-focus);
	}

	.badge {
		margin-left: 0.5rem;
		padding: 0 0.4rem;
		border-radius: var(--pico-border-radius);
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
		font-size: 0.7rem;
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

	.icon-btn:hover {
		color: var(--pico-primary);
	}

	.icon-btn.delete:hover {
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

	.mobile-toggle {
		display: none;
	}

	@media (max-width: 768px) {
		.col-budget,
		.col-account {
			display: none;
		}

		/* Use the card's full width and tighten everything so the description
		   keeps some room next to the fixed columns. */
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

		.col-select {
			width: 2rem;
		}

		.col-date {
			width: 4.5rem;
		}

		.col-amount {
			width: 5.25rem;
		}

		.col-action {
			width: 2rem;
		}

		th.col-action,
		td.col-action {
			padding-left: 0;
			padding-right: 0;
		}

		.date-long {
			display: none;
		}

		.date-short {
			display: inline;
		}

		.mobile-toggle {
			display: flex;
			align-items: center;
			gap: 0.25rem;
			width: auto;
			margin: 0 0 0.5rem;
			padding: 0;
			background: none;
			border: none;
			color: inherit;
			font-weight: 600;
			cursor: pointer;
		}

		.caret {
			color: var(--pico-muted-color);
		}

		.collapsible.collapsed {
			display: none;
		}
	}
</style>
