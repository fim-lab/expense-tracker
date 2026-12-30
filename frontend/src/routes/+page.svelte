<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { onMount } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import AccountRow from '$lib/components/AccountRow.svelte';
	import BudgetRow from '$lib/components/BudgetRow.svelte';
	import DashboardPanel from '$lib/components/DashboardPanel.svelte';
	import { toLines } from '$lib/transactionLines';
	import TransactionDialog from '$lib/components/TransactionDialog.svelte';
	import TransactionGroupRow from '$lib/components/TransactionGroupRow.svelte';
	import TransactionRow from '$lib/components/TransactionRow.svelte';
	import ShortfallBanner from '$lib/components/ShortfallBanner.svelte';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import WealthMenu from '$lib/components/WealthMenu.svelte';
	import BanknoteIcon from '$lib/components/icons/BanknoteIcon.svelte';
	import BarChartIcon from '$lib/components/icons/BarChartIcon.svelte';
	import HourglassIcon from '$lib/components/icons/HourglassIcon.svelte';
	import LandmarkIcon from '$lib/components/icons/LandmarkIcon.svelte';
	import ScaleIcon from '$lib/components/icons/ScaleIcon.svelte';
	import TrendDownIcon from '$lib/components/icons/TrendDownIcon.svelte';
	import TrendUpIcon from '$lib/components/icons/TrendUpIcon.svelte';
	import WalletIcon from '$lib/components/icons/WalletIcon.svelte';
	import { debtTotals, loanBills } from '$lib/debts';
	import { buildBudgetTree } from '$lib/budgets';
	import { forecastBalances } from '$lib/forecast';
	import { formatCurrency } from '$lib/utils';
	import { WEALTH_PARTS, saveWealthExcluded, type WealthPart } from '$lib/wealth';
	import { addMonths, dueBeforeInCents, dueDayOf, formatDay, localToday } from '$lib/recurrence';
	import type {
		Bill,
		Budget,
		Debt,
		Depot,
		Goal,
		Income,
		Tag,
		TransactionDTO,
		Wallet
	} from '$lib/types';

	const wallets: Wallet[] = $derived(page.data?.wallets ?? []);
	const tags: Tag[] = $derived(page.data?.tags ?? []);
	const depots: Depot[] = $derived(page.data?.depots ?? []);
	const budgets: Budget[] = $derived(page.data?.budgets ?? []);
	const transactions: TransactionDTO[] = $derived(page.data?.transactions ?? []);
	const debts: Debt[] = $derived(page.data?.debts ?? []);
	const incomes: Income[] = $derived(page.data?.incomes ?? []);
	const bills: Bill[] = $derived(page.data?.bills ?? []);

	const hasDebts = $derived(debts.length > 0);
	// Wallet balances already hold the money a debt moved; adding the net of
	// the open debts counts what is still to come back, minus what is still
	// to pay back.
	const debtNetInCents = $derived(debtTotals(debts).netInCents);
	// Pensions count with their last known balance.
	const hasPensions: boolean = $derived(page.data?.hasPensions ?? false);
	const pensionTotalInCents: number = $derived(page.data?.pensionTotalInCents ?? 0);
	const hasAccounts = $derived(wallets.length > 0 || depots.length > 0 || hasDebts || hasPensions);

	const visibleBudgets = $derived(budgets.filter((b) => b.visible));
	// Top-level budgets first; each one expands to its sub-budgets. A visible
	// budget under a hidden parent is shown at the top level.
	const budgetTree = $derived(buildBudgetTree(visibleBudgets));

	const cashInCents = $derived(wallets.reduce((sum, w) => sum + w.balanceCents, 0));
	const depotsInCents = $derived(
		depots.reduce((sum, d) => sum + (d.currentValueInCents ?? d.investedInCents ?? 0), 0)
	);
	// Assets (a flat, a car) count with their last valuation, without a row.
	const assetTotalInCents: number = $derived(page.data?.assetTotalInCents ?? 0);

	// What the user left out in the wealth tile's menu, kept in a cookie.
	let wealthExcluded: WealthPart[] = $derived(page.data?.wealthExcluded ?? []);
	const wealthParts = $derived.by(() => {
		const all: Record<WealthPart, [label: string, amountInCents: number]> = {
			wallets: [t().accounts.wallets, cashInCents],
			depots: [t().accounts.depots, depotsInCents],
			debts: [t().dashboard.debtsNet, debtNetInCents],
			pensions: [t().nav.pensions, pensionTotalInCents],
			assets: [t().nav.assets, assetTotalInCents]
		};
		return WEALTH_PARTS.map((part) => ({
			part,
			label: all[part][0],
			amountInCents: all[part][1],
			counted: !wealthExcluded.includes(part)
		}));
	});
	const countedParts = $derived(wealthParts.filter((p) => p.counted));
	const wealthInCents = $derived(countedParts.reduce((sum, p) => sum + p.amountInCents, 0));
	// The tooltip of the wealth tile: one line per part that is not 0.
	const wealthBreakdown = $derived(
		countedParts
			.filter((p) => p.amountInCents !== 0)
			.map((p) => `${p.label}: ${formatCurrency(p.amountInCents)}`)
			.join('\n')
	);

	function toggleWealthPart(part: WealthPart, counted: boolean) {
		wealthExcluded = WEALTH_PARTS.filter((p) =>
			p === part ? !counted : wealthExcluded.includes(p)
		);
		saveWealthExcluded(wealthExcluded);
	}

	// Rolling month, overdue items included: the same figures as on the
	// Income and Bills pages.
	const today = localToday();
	const monthFromToday = addMonths(today, 1);
	const dueUntil = $derived(t().dashboard.dueUntil(formatDay(monthFromToday, 'numeric')));
	const incomingInCents = $derived(dueBeforeInCents(incomes, monthFromToday));
	// The monthly payments of loans are bills too.
	const loans = $derived(loanBills(debts));
	const outgoingInCents = $derived(dueBeforeInCents([...bills, ...loans], monthFromToday));

	const forecast = $derived(forecastBalances(wallets, [...bills, ...loans], incomes, today));

	// The next due date of every bill, loan and income in that month, soonest first.
	const COMING_UP = 6;
	const comingUp = $derived(
		[
			...bills.map((b) => ({ key: `b${b.id}`, kind: 'bill' as const, item: b })),
			...loans.map((l) => ({ key: `l${l.id}`, kind: 'bill' as const, item: l })),
			...incomes.map((i) => ({ key: `i${i.id}`, kind: 'income' as const, item: i }))
		]
			.map((e) => ({ ...e, day: dueDayOf(e.item) }))
			.filter((e) => e.day < monthFromToday)
			.sort((a, b) => a.day.localeCompare(b.day) || a.key.localeCompare(b.key))
	);

	const budgetColors = $derived(new Map(budgets.map((b) => [b.name, b.color])));
	const goalColors = $derived(
		new Map(((page.data?.goals ?? []) as Goal[]).map((g) => [g.name, g.color]))
	);

	function walletName(walletId: number) {
		return wallets.find((w) => w.id === walletId)?.name ?? '';
	}

	async function deleteTransaction(id: number) {
		if (!confirm(t().transactions.deleteConfirm)) return;

		const res = await fetch(`/api/transactions/${id}`, {
			method: 'DELETE'
		});

		if (res && res.ok) {
			await invalidateAll();
		} else {
			alert(t().transactions.deleteFailed);
		}
	}

	async function importTestData() {
		const res = await fetch('/api/transactions/import/testdata', {
			method: 'POST'
		});

		if (res && res.ok) {
			await invalidateAll();
		} else {
			alert(t().dashboard.importFailed);
		}
	}

	onMount(() => {
		if (depots.length > 0) {
			fetch('/api/portfolio/refresh-stale-prices', { method: 'POST' }).catch((err) => {
				console.error('Failed to refresh stale stock prices', err);
			});
		}
	});

	let dialogOpen = $state(false);
	let editedId: number | null = $state(null);

	function editTransaction(id: number) {
		editedId = id;
		dialogOpen = true;
	}
</script>

{#snippet wealthIcon()}<LandmarkIcon />{/snippet}
{#snippet wealthMenu()}<WealthMenu parts={wealthParts} ontoggle={toggleWealthPart} />{/snippet}
{#snippet accountsIcon()}<WalletIcon />{/snippet}
{#snippet cashIcon()}<BanknoteIcon />{/snippet}
{#snippet incomingIcon()}<TrendUpIcon />{/snippet}
{#snippet outgoingIcon()}<TrendDownIcon />{/snippet}
{#snippet depotIcon()}<BarChartIcon />{/snippet}
{#snippet debtIcon()}<ScaleIcon />{/snippet}
{#snippet pensionIcon()}<HourglassIcon />{/snippet}

<ShortfallBanner kind="warning" shortfalls={forecast.expected} />
<ShortfallBanner kind="info" shortfalls={forecast.worstCase} />

<StatRow>
	<StatTile
		label={t().dashboard.wealth}
		amountInCents={wealthInCents}
		icon={wealthIcon}
		title={wealthBreakdown}
		menu={wealthMenu}
	/>
	<StatTile
		label={t().dashboard.cash}
		amountInCents={cashInCents}
		icon={cashIcon}
		tone="secondary"
		href={resolve('/accounts')}
		title={t().dashboard.cashTitle}
	/>
	<StatTile
		label={t().dashboard.incoming}
		amountInCents={incomingInCents}
		icon={incomingIcon}
		tone="green"
		note={t().dashboard.nextMonth}
		href={resolve('/income')}
		title={t().dashboard.incomeDue(dueUntil)}
	/>
	<StatTile
		label={t().dashboard.outgoing}
		amountInCents={outgoingInCents}
		icon={outgoingIcon}
		tone="red"
		note={t().dashboard.nextMonth}
		href={resolve('/bills')}
		title={t().dashboard.billsDue(dueUntil)}
	/>
</StatRow>

<div class="panels">
	<div class="column wide">
		<div class="budgets">
			<DashboardPanel
				title={t().nav.budgets}
				links={[{ href: resolve('/budgets'), label: t().dashboard.details }]}
			>
				{#if budgetTree.length > 0}
					<div class="budget-grid">
						{#each budgetTree as node (node.budget.id)}
							<BudgetRow {node} />
						{/each}
					</div>
				{:else}
					<p class="empty">
						{t().dashboard.noBudgets} <a href={resolve('/budgets')}>{t().dashboard.setOneUp}</a>.
					</p>
				{/if}
			</DashboardPanel>
		</div>

		<div class="transactions">
			<DashboardPanel
				title={t().budgets.recent}
				links={[{ href: resolve('/transactions'), label: t().dashboard.viewAll }]}
			>
				{#if transactions.length > 0}
					<ul class="list">
						{#each toLines(transactions) as line (line.key)}
							{#if line.transactions.length > 1}
								<TransactionGroupRow transactions={line.transactions}>
									{#each line.transactions as tx (tx.id)}
										{@render transactionRow(tx)}
									{/each}
								</TransactionGroupRow>
							{:else}
								{@render transactionRow(line.transactions[0])}
							{/if}
						{/each}
					</ul>
				{:else}
					<p class="empty">{t().dashboard.noTransactions}</p>
					<button type="button" class="secondary outline small" onclick={importTestData}
						>{t().dashboard.importTestData}</button
					>
				{/if}
			</DashboardPanel>
		</div>
	</div>

	<div class="column narrow">
		<div class="accounts">
			<DashboardPanel
				title={t().nav.accounts}
				links={[{ href: resolve('/accounts'), label: t().dashboard.manage }]}
			>
				{#if hasAccounts}
					{#each wallets as wallet (wallet.id)}
						<AccountRow
							name={wallet.name}
							subtitle={t().accounts.wallet}
							color={wallet.color}
							amountInCents={wallet.balanceCents}
							icon={accountsIcon}
							href={`${resolve('/transactions')}?wallet_id=${String(wallet.id)}`}
						/>
					{/each}
					{#each depots as depot (depot.id)}
						<AccountRow
							name={depot.name}
							subtitle={t().dashboard.depotOn(walletName(depot.walletId))}
							color={depot.color}
							amountInCents={depot.currentValueInCents ?? depot.investedInCents ?? 0}
							icon={depotIcon}
							tone="secondary"
							href={resolve('/depots/[id]', { id: String(depot.id) })}
						/>
					{/each}
					{#if hasDebts}
						<AccountRow
							name={t().nav.debts}
							subtitle={t().dashboard.debtsSubtitle}
							amountInCents={debtNetInCents}
							icon={debtIcon}
							tone="secondary"
							href={resolve('/debts')}
						/>
					{/if}
					{#if hasPensions}
						<AccountRow
							name={t().nav.pensions}
							subtitle={t().dashboard.pensionsSubtitle}
							amountInCents={pensionTotalInCents}
							icon={pensionIcon}
							tone="green"
							href={resolve('/pensions')}
						/>
					{/if}
				{:else}
					<p class="empty">
						{t().dashboard.noAccounts}
						<a href={resolve('/accounts')}>{t().dashboard.addWallet}</a>
						{t().dashboard.toStart}
					</p>
				{/if}
			</DashboardPanel>
		</div>

		<div class="coming-up">
			<DashboardPanel
				title={t().dashboard.comingUp}
				links={[
					{ href: resolve('/income'), label: t().nav.income },
					{ href: resolve('/bills'), label: t().nav.bills }
				]}
			>
				{#if comingUp.length > 0}
					<ul class="list">
						{#each comingUp.slice(0, COMING_UP) as entry (entry.key)}
							{@const overdue = entry.day < today}
							<li class="due" class:income={entry.kind === 'income'}>
								<time
									class="date"
									class:overdue
									datetime={entry.day}
									title={overdue ? t().dashboard.overdue : undefined}
									>{formatDay(entry.day, '2-digit')}{#if overdue}<span class="visually-hidden"
											>, {t().dashboard.overdueLower}</span
										>{/if}</time
								>
								<span class="due-name">{entry.item.description}</span>
								<span class="due-amount"
									>{entry.kind === 'income' ? '+' : '−'}{formatCurrency(
										entry.item.amountInCents
									)}</span
								>
							</li>
						{/each}
					</ul>
					{#if comingUp.length > COMING_UP}
						<p class="more">{t().dashboard.moreDue(comingUp.length - COMING_UP)}</p>
					{/if}
				{:else}
					<p class="empty">{t().dashboard.nothingDue(formatDay(monthFromToday, 'numeric'))}</p>
				{/if}
			</DashboardPanel>
		</div>
	</div>
</div>

{#snippet transactionRow(tx: TransactionDTO)}
	<TransactionRow
		transaction={tx}
		budgetColor={(tx.budgetName ? budgetColors.get(tx.budgetName) : goalColors.get(tx.goalName)) ??
			''}
		{tags}
		onedit={editTransaction}
		ondelete={deleteTransaction}
	/>
{/snippet}

<TransactionDialog
	bind:open={dialogOpen}
	transactionId={editedId}
	budgets={page.data.budgets ?? []}
	goals={page.data.goals ?? []}
	wallets={page.data.wallets ?? []}
	{tags}
	{debts}
	onsaved={invalidateAll}
/>

<style>
	/* Two independent columns, so a long panel on one side never stretches
	   the panel beside it. */
	.panels {
		display: grid;
		grid-template-columns: minmax(0, 5fr) minmax(0, 3fr);
		gap: 1rem;
		align-items: start;
	}

	.column {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		min-width: 0;
	}

	.list {
		margin: 0;
		padding: 0;
	}

	.empty {
		margin-bottom: 0.5rem;
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.small {
		width: auto;
		padding: 0.25rem 0.75rem;
		font-size: 0.8125rem;
	}

	.more {
		margin: 0.5rem 0 0;
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.due {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin: 0;
		padding: 0.5rem 0;
		list-style: none;
	}

	.due + .due {
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.date {
		flex-shrink: 0;
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}

	.date.overdue {
		color: var(--pico-del-color);
		font-weight: 600;
	}

	.due-name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		font-size: 0.875rem;
		font-weight: 600;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	/* Budgets get the wide column: side by side once there is room for two. */
	.budget-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
		column-gap: 2rem;
		align-items: start;
	}

	.due-amount {
		flex-shrink: 0;
		color: var(--pico-del-color);
		font-size: 0.875rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.due.income .due-amount {
		color: var(--pico-color-green-500);
	}

	/* One column: the columns dissolve so the panels can be reordered, the
	   accounts first and the budgets right after them. */
	@media (max-width: 900px) {
		.panels {
			display: flex;
			flex-direction: column;
			align-items: stretch;
			gap: 0.75rem;
		}

		.column {
			display: contents;
		}

		.accounts {
			order: 1;
		}

		.budgets {
			order: 2;
		}

		.transactions {
			order: 3;
		}

		.coming-up {
			order: 4;
		}
	}
</style>
