<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import BudgetCard from '$lib/components/BudgetCard.svelte';
	import TransactionCard from '$lib/components/TransactionCard.svelte';
	import TransactionDialog from '$lib/components/TransactionDialog.svelte';
	import DebtCard from '$lib/components/DebtCard.svelte';
	import DepotCard from '$lib/components/DepotCard.svelte';
	import PensionCard from '$lib/components/PensionCard.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import WalletCard from '$lib/components/WalletCard.svelte';
	import BanknoteIcon from '$lib/components/icons/BanknoteIcon.svelte';
	import LandmarkIcon from '$lib/components/icons/LandmarkIcon.svelte';
	import TrendDownIcon from '$lib/components/icons/TrendDownIcon.svelte';
	import TrendUpIcon from '$lib/components/icons/TrendUpIcon.svelte';
	import WalletIcon from '$lib/components/icons/WalletIcon.svelte';
	import { debtTotals } from '$lib/debts';
	import { buildBudgetTree } from '$lib/budgets';
	import { addMonths, dueBeforeInCents, formatDay, localToday } from '$lib/recurrence';
	import type { Bill, Budget, Debt, Depot, Income, Wallet } from '$lib/types';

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

	const cashInCents = $derived(
		(page.data?.wallets ?? []).reduce((sum: number, w: Wallet) => sum + w.balanceCents, 0)
	);
	const depotsInCents = $derived(
		(page.data?.depots ?? []).reduce(
			(sum: number, d: Depot) => sum + (d.currentValueInCents ?? d.investedInCents ?? 0),
			0
		)
	);
	const accountsInCents = $derived(cashInCents + depotsInCents);
	const totalWealth = $derived(accountsInCents + debtNetInCents + pensionTotalInCents);

	// Rolling month, overdue items included: the same figures as on the
	// Income and Bills pages.
	const monthFromToday = addMonths(localToday(), 1);
	const dueUntil = `until ${formatDay(monthFromToday, 'numeric')}, overdue included`;
	const incomingInCents = $derived(
		dueBeforeInCents((page.data?.incomes ?? []) as Income[], monthFromToday)
	);
	const outgoingInCents = $derived(
		dueBeforeInCents((page.data?.bills ?? []) as Bill[], monthFromToday)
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
	let accountsOpen = $state(false);

	let dialogOpen = $state(false);
	let editedId: number | null = $state(null);

	function editTransaction(id: number) {
		editedId = id;
		dialogOpen = true;
	}
</script>

{#snippet wealthIcon()}<LandmarkIcon />{/snippet}
{#snippet accountsIcon()}<WalletIcon />{/snippet}
{#snippet cashIcon()}<BanknoteIcon />{/snippet}
{#snippet incomingIcon()}<TrendUpIcon />{/snippet}
{#snippet outgoingIcon()}<TrendDownIcon />{/snippet}

<section class="stats">
	<StatTile
		label="Wealth"
		amountInCents={totalWealth}
		icon={wealthIcon}
		title="Accounts, open debts and pensions"
	/>
	<StatTile
		label="Accounts"
		amountInCents={accountsInCents}
		icon={accountsIcon}
		tone="secondary"
		href={resolve('/accounts')}
		title="Wallets and depots"
	/>
	<StatTile
		label="Cash"
		amountInCents={cashInCents}
		icon={cashIcon}
		tone="secondary"
		href={resolve('/accounts')}
		title="All wallets"
	/>
	<StatTile
		label="Incoming"
		amountInCents={incomingInCents}
		icon={incomingIcon}
		tone="green"
		note="next month"
		href={resolve('/income')}
		title={`Income due ${dueUntil}`}
	/>
	<StatTile
		label="Outgoing"
		amountInCents={outgoingInCents}
		icon={outgoingIcon}
		tone="red"
		note="next month"
		href={resolve('/bills')}
		title={`Bills due ${dueUntil}`}
	/>
</section>

<div class="grid">
	<aside>
		{#if hasWallets || hasDepots || hasDebts || hasPensions}
			<button
				type="button"
				class="mobile-toggle"
				aria-expanded={accountsOpen}
				onclick={() => (accountsOpen = !accountsOpen)}
			>
				<span class="caret">{accountsOpen ? '▾' : '▸'}</span> Accounts
			</button>
			<div class="collapsible" class:collapsed={!accountsOpen}>
				{#each page.data.wallets as wallet (wallet.id)}
					<WalletCard {wallet} />
				{/each}
				{#each page.data.depots as depot (depot.id)}
					<DepotCard
						{depot}
						href={resolve('/depots/[id]', { id: String(depot.id) })}
						subtitle={walletName(depot.walletId)}
					/>
				{/each}
				{#if hasDebts}
					<DebtCard amountInCents={debtNetInCents} />
				{/if}
				{#if hasPensions}
					<PensionCard amountInCents={pensionTotalInCents} />
				{/if}
			</div>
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
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: 0.75rem;
		margin-bottom: var(--pico-block-spacing-vertical);
	}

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

		.stats {
			grid-template-columns: 1fr 1fr;
			gap: 0.5rem;
		}

		/* Wealth on its own line, the other four in pairs below it. */
		.stats > :global(:first-child) {
			grid-column: 1 / -1;
		}
	}
</style>
