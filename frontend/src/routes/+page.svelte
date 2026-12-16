<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import BudgetCard from '$lib/components/BudgetCard.svelte';
	import TransactionCard from '$lib/components/TransactionCard.svelte';
	import TransactionDialog from '$lib/components/TransactionDialog.svelte';
	import WealthGroupCard from '$lib/components/WealthGroupCard.svelte';
	import { debtTotals } from '$lib/debts';
	import { buildBudgetTree } from '$lib/budgets';
	import type { Budget, Debt, Depot, Wallet } from '$lib/types';

	const hasWallets = $derived(page.data?.wallets?.length > 0);
	const hasDepots = $derived(page.data?.depots?.length > 0);
	const debts: Debt[] = $derived(page.data?.debts ?? []);
	const hasDebts = $derived(debts.length > 0);
	// Wallet balances already hold the money a debt moved; adding the net of
	// the open debts counts what is still to come back, minus what is still
	// to pay back.
	const debtNetInCents = $derived(debtTotals(debts).netInCents);
	// Pensions count with their last known balance.
	const hasPensions: boolean = $derived(page.data?.hasPensions ?? false);
	const pensionTotalInCents: number = $derived(page.data?.pensionTotalInCents ?? 0);

	const visibleBudgets = $derived((page.data?.budgets ?? []).filter((b: Budget) => b.visible));
	const hasBudgets = $derived(visibleBudgets.length > 0);
	// Top-level budgets first; each one expands to its sub-budgets. A visible
	// budget under a hidden parent is shown at the top level.
	const budgetTree = $derived(buildBudgetTree(visibleBudgets));

	const totalWealth = $derived(
		(page.data?.wallets ?? []).reduce((sum: number, w: Wallet) => sum + w.balanceCents, 0) +
			(page.data?.depots ?? []).reduce(
				(sum: number, d: Depot) => sum + (d.currentValueInCents ?? d.investedInCents ?? 0),
				0
			) +
			debtNetInCents +
			pensionTotalInCents
	);

	async function deleteTransaction(id: number) {
		if (!confirm('Are you sure you want to delete this transaction?')) return;

		const res = await fetch(`/api/transactions/${id}`, {
			method: 'DELETE'
		});

		if (res && res.ok) {
			await invalidateAll();
		} else {
			alert('Failed to delete transaction');
		}
	}

	async function importTestData() {
		const res = await fetch('/api/transactions/import/testdata', {
			method: 'POST'
		});

		if (res && res.ok) {
			await invalidateAll();
		} else {
			alert('Failed to import test data');
		}
	}

	function walletName(walletId: number) {
		return page.data.wallets?.find((w: Wallet) => w.id === walletId)?.name ?? '';
	}

	onMount(() => {
		if (hasDepots) {
			fetch('/api/portfolio/refresh-stale-prices', { method: 'POST' }).catch((err) => {
				console.error('Failed to refresh stale stock prices', err);
			});
		}
	});

	let widgetsOpen = $state(false);

	let dialogOpen = $state(false);
	let editedId: number | null = $state(null);

	function editTransaction(id: number) {
		editedId = id;
		dialogOpen = true;
	}
</script>

<div class="grid">
	<aside>
		{#if hasWallets || hasDepots || hasDebts || hasPensions}
			<WealthGroupCard
				totalWealthCents={totalWealth}
				wallets={page.data.wallets}
				depots={page.data.depots}
				{hasDebts}
				{debtNetInCents}
				{hasPensions}
				{pensionTotalInCents}
				{walletName}
			/>
		{/if}
		{#if hasBudgets || hasWallets || hasDepots || hasDebts}
			<button
				type="button"
				class="mobile-toggle"
				aria-expanded={widgetsOpen}
				onclick={() => (widgetsOpen = !widgetsOpen)}
			>
				<span class="caret">{widgetsOpen ? '▾' : '▸'}</span> Budgets
			</button>
			<div class="collapsible" class:collapsed={!widgetsOpen}>
				<article>
					{#if hasBudgets}
						{#each budgetTree as node (node.budget.id)}
							<BudgetCard {node} />
						{/each}
					{/if}
				</article>
			</div>
		{/if}
	</aside>

	<article>
		<div class="transaction-list">
			{#if page.data.transactions?.length > 0}
				{#each page.data.transactions as tx (tx.id)}
					<TransactionCard transaction={tx} onedit={editTransaction} ondelete={deleteTransaction} />
				{/each}
			{:else}
				<p>No transactions yet.</p>
				<button onclick={importTestData}>Import Test Data</button>
			{/if}
		</div>
		{#if page.data.total > page.data.transactions?.length}
			<a class="all-link" href={resolve('/transactions')}>All transactions →</a>
		{/if}
	</article>
</div>

<TransactionDialog
	bind:open={dialogOpen}
	transactionId={editedId}
	budgets={page.data.budgets ?? []}
	wallets={page.data.wallets ?? []}
	onsaved={invalidateAll}
/>

<style>
	.all-link {
		font-size: 0.875rem;
	}

	.mobile-toggle {
		display: none;
	}

	@media (max-width: 768px) {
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
