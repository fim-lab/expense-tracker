<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '$lib/i18n.svelte';
	import { formatCurrency } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import { lineAmount, lineTargets } from '$lib/transactionLines';
	import TrendDownIcon from '$lib/components/icons/TrendDownIcon.svelte';
	import TrendUpIcon from '$lib/components/icons/TrendUpIcon.svelte';
	import type { TransactionDTO } from '$lib/types';

	let {
		transactions,
		children
	}: {
		/** The transactions of one group, at least two; all incomes or all expenses. */
		transactions: TransactionDTO[];
		/** The rows of the single transactions, shown when expanded. */
		children: Snippet;
	} = $props();

	let expanded = $state(false);

	const first = $derived(transactions[0]);
	const isExpense = $derived(first.type === 'EXPENSE');
</script>

<li class="row" class:expense={isExpense}>
	<span class="badge" aria-hidden="true">
		{#if isExpense}<TrendDownIcon />{:else}<TrendUpIcon />{/if}
	</span>
	<span class="text">
		<span class="description">{first.description}</span>
		<span class="meta">
			<time datetime={first.date.slice(0, 10)}>{formatDay(first.date.slice(0, 10), 'numeric')}</time
			>
			<span title={lineTargets(transactions)}>{t().transactions.count(transactions.length)}</span>
			{#if first.walletName}<span>{first.walletName}</span>{/if}
		</span>
	</span>
	<span class="amount">{isExpense ? '−' : '+'}{formatCurrency(lineAmount(transactions))}</span>
	<span class="actions">
		<button
			type="button"
			class="toggle"
			class:expanded
			aria-expanded={expanded}
			aria-label={expanded
				? t().transactions.collapse(first.description)
				: t().transactions.expand(first.description)}
			onclick={() => (expanded = !expanded)}
		>
			<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
				<path d="M7 10l5 5 5-5z" fill="currentColor" />
			</svg>
		</button>
	</span>
</li>
{#if expanded}
	<li class="children">
		<ul>{@render children()}</ul>
	</li>
{/if}

<style>
	/* Laid out like TransactionRow, which it is listed with. */
	.row {
		--tone: var(--pico-color-green-500);
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin: 0;
		padding: 0.5rem 0;
		list-style: none;
	}

	.row.expense {
		--tone: var(--pico-del-color);
	}

	:global(.row) + .row,
	.children + :global(.row) {
		border-top: 1px solid var(--pico-muted-border-color);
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

	.amount {
		flex-shrink: 0;
		color: var(--tone);
		font-size: 0.875rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	/* As wide as the two buttons of a TransactionRow, so the amounts line up. */
	.actions {
		display: flex;
		flex-shrink: 0;
		justify-content: flex-end;
		width: 3.625rem;
	}

	.toggle {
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

	/* The whole row toggles. */
	.toggle::after {
		content: '';
		position: absolute;
		inset: 0;
	}

	.toggle:hover {
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
	}

	.toggle svg {
		transform: rotate(-90deg);
		transition: transform 0.15s ease;
	}

	.toggle.expanded svg {
		transform: none;
	}

	.children {
		margin: 0 0 0.25rem 1rem;
		padding-left: 0.75rem;
		border-left: 1px solid var(--pico-muted-border-color);
		list-style: none;
	}

	.children ul {
		margin: 0;
		padding: 0;
	}
</style>
