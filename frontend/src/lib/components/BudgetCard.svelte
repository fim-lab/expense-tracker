<script lang="ts">
	import { resolve } from '$app/paths';
	import { formatCurrency } from '$lib/utils';
	import { DEFAULT_BUDGET_COLOR } from '$lib/budgetIcons';
	import type { BudgetNode } from '$lib/budgets';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';
	import BudgetCard from '$lib/components/BudgetCard.svelte';

	let { node }: { node: BudgetNode } = $props();

	const budget = $derived(node.budget);
	const hasChildren = $derived(node.children.length > 0);
	// A parent's figures include its sub-budgets, as on the Budgets page.
	const balance = $derived(node.totalBalanceCents);
	const limit = $derived(node.totalLimitCents);

	let expanded = $state(false);

	// Up to the limit the bar fills in the budget color. Beyond it the bar is
	// rescaled so the whole track is the balance: the first part is the limit,
	// the rest, in a shade of the budget color, is how far it is exceeded.
	const bar = $derived.by(() => {
		const ratio = limit > 0 ? Math.max(0, balance) / limit : 0;
		if (ratio <= 1) return { fill: ratio * 100, over: 0 };
		return { fill: 100 / ratio, over: 100 - 100 / ratio };
	});

	const percent = $derived(limit > 0 ? Math.round((balance / limit) * 100) : 0);

	const amountTitle = $derived(
		bar.over > 0
			? `${percent}% of the budget: ${formatCurrency(balance - limit)} above it`
			: `${percent}% of the budget left`
	);
</script>

<div class="budget">
	<div class="card" style:--budget-color={budget.color || DEFAULT_BUDGET_COLOR}>
		<BudgetIcon icon={budget.icon} color={budget.color} size={1.75} />
		<div class="card-info">
			<p class="card-title">
				<!-- The path goes through resolve(); the rule rejects an appended query string. -->
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a class="card-link" href={`${resolve('/transactions')}?budget_id=${String(budget.id)}`}>
					{budget.name}
				</a>
				<span class="card-amount" class:negative={balance < 0} title={amountTitle}
					>{formatCurrency(balance)} / {formatCurrency(limit)}</span
				>
			</p>
			<div
				class="progress-track"
				role="progressbar"
				aria-label={`${budget.name}: ${amountTitle}`}
				aria-valuenow={Math.max(0, percent)}
				aria-valuemin="0"
				aria-valuemax="100"
			>
				<div class="progress-fill" style:width={`${bar.fill}%`}></div>
				{#if bar.over > 0}
					<div class="progress-fill over" style:width={`${bar.over}%`}></div>
				{/if}
			</div>
		</div>
		{#if hasChildren}
			<button
				type="button"
				class="toggle"
				class:expanded
				aria-expanded={expanded}
				aria-label={`${expanded ? 'Hide' : 'Show'} the sub-budgets of ${budget.name}`}
				onclick={() => (expanded = !expanded)}
			>
				<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
					<path d="M7 10l5 5 5-5z" fill="currentColor" />
				</svg>
			</button>
		{/if}
	</div>

	{#if hasChildren && expanded}
		<div class="children">
			{#each node.children as child (child.budget.id)}
				<BudgetCard node={child} />
			{/each}
		</div>
	{/if}
</div>

<style>
	.card {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.5rem 0.75rem;
		margin-bottom: 0.5rem;
		background: var(--pico-card-background-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-card-box-shadow);
		border-left: 4px solid var(--budget-color);
		/* The part of the bar above the limit: the budget color, darker on a
		   light surface and lighter on a dark one. */
		--over-color: color-mix(in srgb, var(--budget-color) 60%, #000);
	}

	:global(html[data-theme='dark']) .card {
		--over-color: color-mix(in srgb, var(--budget-color) 55%, #fff);
	}

	.card-info {
		flex: 1;
		min-width: 0;
	}

	.card-title {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.5rem;
		margin-bottom: 0.3rem;
		font-size: 0.9375rem;
		font-weight: 600;
	}

	/* The whole card is the link's target; the toggle sits above it. */
	.card-link {
		overflow: hidden;
		color: inherit;
		text-decoration: none;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.card-link::after {
		content: '';
		position: absolute;
		inset: 0;
	}

	.card-link:focus-visible {
		outline: none;
	}

	.card:has(.card-link:focus-visible) {
		outline: 2px solid var(--pico-primary);
		outline-offset: 2px;
	}

	.card-amount {
		flex-shrink: 0;
		font-weight: normal;
		font-size: 0.8125rem;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.card-amount.negative {
		color: var(--pico-del-color);
	}

	.progress-track {
		display: flex;
		gap: 2px;
		width: 100%;
		height: 0.375rem;
		border-radius: 999px;
		background-color: var(--pico-progress-background-color);
		overflow: hidden;
	}

	.progress-fill {
		height: 100%;
		background-color: var(--budget-color);
	}

	.progress-fill.over {
		background-color: var(--over-color);
	}

	.toggle {
		position: relative;
		z-index: 1;
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 1.75rem;
		height: 1.75rem;
		margin: 0 -0.25rem 0 0;
		padding: 0;
		border: none;
		border-radius: var(--pico-border-radius);
		background: transparent;
		color: var(--pico-muted-color);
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
		margin: -0.125rem 0 0.5rem 0.75rem;
		padding-left: 0.5rem;
		border-left: 1px solid var(--pico-muted-border-color);
	}
</style>
