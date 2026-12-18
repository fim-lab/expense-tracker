<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';
	import TransferForm, { type TransferItem } from '$lib/components/TransferForm.svelte';
	import WalletIcon from '$lib/components/icons/WalletIcon.svelte';
	import { buildBudgetTree, flattenBudgetTree } from '$lib/budgets';

	let { data } = $props();

	const accounts: TransferItem[] = $derived(
		data.wallets.map((w) => ({
			id: w.id,
			name: w.name,
			balanceCents: w.balanceCents,
			color: w.color
		}))
	);

	// In tree order, children indented under their parent as on the budgets page.
	const budgetNodes = $derived(flattenBudgetTree(buildBudgetTree(data.budgets)));
	const budgets: TransferItem[] = $derived(
		budgetNodes.map(({ budget, depth }) => ({
			id: budget.id,
			name: budget.name,
			balanceCents: budget.balanceCents,
			color: budget.color,
			depth
		}))
	);
	const budgetIcons = $derived(new Map(data.budgets.map((b) => [b.id, b.icon])));
</script>

{#snippet accountBadge(item: TransferItem)}
	<span class="account-badge" style:--tone={item.color || undefined} aria-hidden="true">
		<WalletIcon />
	</span>
{/snippet}

{#snippet budgetBadge(item: TransferItem)}
	<BudgetIcon icon={budgetIcons.get(item.id)} color={item.color} size={1.875} />
{/snippet}

<h2>{t().nav.transfer}</h2>

<TransferForm
	id="account-transfer"
	title={t().transfer.accountsTitle}
	description={t().transfer.accountsDescription}
	kind="account"
	items={accounts}
	endpoint="/api/transactions/transfer"
	fromKey="fromWalletId"
	toKey="toWalletId"
	badge={accountBadge}
	ondone={invalidateAll}
/>

<TransferForm
	id="budget-transfer"
	title={t().transfer.budgetsTitle}
	description={t().transfer.budgetsDescription}
	kind="budget"
	items={budgets}
	endpoint="/api/budgets/transfer"
	fromKey="fromBudgetId"
	toKey="toBudgetId"
	badge={budgetBadge}
	ondone={invalidateAll}
/>

<style>
	.account-badge {
		--tone: var(--pico-primary);
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 1.875rem;
		height: 1.875rem;
		border-radius: var(--pico-border-radius);
		background: color-mix(in srgb, var(--tone) 14%, transparent);
		color: var(--tone);
	}

	.account-badge :global(svg) {
		width: 16px;
		height: 16px;
	}
</style>
