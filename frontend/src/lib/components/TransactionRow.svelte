<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { formatCurrency } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import { DEFAULT_BUDGET_COLOR } from '$lib/budgetIcons';
	import TrendDownIcon from '$lib/components/icons/TrendDownIcon.svelte';
	import TrendUpIcon from '$lib/components/icons/TrendUpIcon.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import TagChip from '$lib/components/TagChip.svelte';
	import { tagsFor } from '$lib/tags';
	import { fullPriceInCents } from '$lib/debts';
	import type { Tag, TransactionDTO } from '$lib/types';

	let {
		transaction,
		budgetColor = '',
		tags = [],
		onedit,
		ondelete
	}: {
		transaction: TransactionDTO;
		/** The color of the transaction's budget, for the dot before its name. */
		budgetColor?: string;
		/** All of the user's tags; the transaction's own are picked by id. */
		tags?: Tag[];
		onedit: (id: number) => void;
		ondelete: (id: number) => void;
	} = $props();

	const isExpense = $derived(transaction.type === 'EXPENSE');
	const txTags = $derived(tagsFor(transaction.tagIds, tags));
	const amount = $derived(`${isExpense ? '−' : '+'}${formatCurrency(transaction.amountInCents)}`);
</script>

<li class="row" class:expense={isExpense}>
	<span class="badge" aria-hidden="true">
		{#if isExpense}<TrendDownIcon />{:else}<TrendUpIcon />{/if}
	</span>
	<span class="text">
		<span class="description">{transaction.description}</span>
		<span class="meta">
			<time datetime={transaction.date.slice(0, 10)}
				>{formatDay(transaction.date.slice(0, 10), 'numeric')}</time
			>
			{#if transaction.budgetName || transaction.goalName}
				<span class="budget">
					<span class="dot" style:background={budgetColor || DEFAULT_BUDGET_COLOR}></span>
					{transaction.budgetName || transaction.goalName}
				</span>
			{/if}
			{#if transaction.debtShareInCents < 0}
				<span title={transaction.debtName}>{t().transactions.partnerPaid}</span>
			{:else if transaction.walletName}
				<span>{transaction.walletName}</span>
			{/if}
			{#if transaction.debtShareInCents > 0}
				<span title={transaction.debtName}
					>{t().transactions.ofTotal(formatCurrency(fullPriceInCents(transaction)))}</span
				>
			{/if}
		</span>
		{#if txTags.length > 0}
			<span class="tags">
				{#each txTags as tag (tag.id)}
					<TagChip {tag} size="sm" />
				{/each}
			</span>
		{/if}
	</span>
	<span class="amount">{amount}</span>
	<span class="actions">
		<button
			type="button"
			class="action"
			onclick={() => onedit(transaction.id)}
			aria-label={t().common.editItem(transaction.description)}
			title={t().common.edit}
		>
			<EditIcon />
		</button>
		<button
			type="button"
			class="action delete"
			onclick={() => ondelete(transaction.id)}
			aria-label={t().common.deleteItem(transaction.description)}
			title={t().common.delete}
		>
			<DeleteIcon />
		</button>
	</span>
</li>

<style>
	.row {
		--tone: var(--pico-color-green-500);
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 0;
		list-style: none;
		margin: 0;
	}

	.row + :global(.row) {
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.row.expense {
		--tone: var(--pico-del-color);
	}

	.badge {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 2rem;
		height: 2rem;
		border-radius: 50%;
		background: color-mix(in srgb, var(--tone) 14%, transparent);
		color: var(--tone);
	}

	.badge :global(svg) {
		width: 15px;
		height: 15px;
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		line-height: 1.3;
	}

	.description {
		overflow: hidden;
		font-size: 0.875rem;
		font-weight: 600;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.meta {
		display: flex;
		flex-wrap: wrap;
		column-gap: 0.625rem;
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
		margin-top: 0.2rem;
	}

	.budget {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
	}

	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
	}

	.amount {
		flex-shrink: 0;
		color: var(--tone);
		font-size: 0.875rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.actions {
		display: flex;
		flex-shrink: 0;
		gap: 0.125rem;
	}

	.action {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 1.75rem;
		height: 1.75rem;
		margin: 0;
		padding: 0;
		border: none;
		border-radius: var(--pico-border-radius);
		background: transparent;
		color: var(--pico-muted-color);
	}

	.action :global(svg) {
		width: 15px;
		height: 15px;
	}

	.action:hover {
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
	}

	.action.delete:hover {
		background: color-mix(in srgb, var(--pico-del-color) 14%, transparent);
		color: var(--pico-del-color);
	}
</style>
