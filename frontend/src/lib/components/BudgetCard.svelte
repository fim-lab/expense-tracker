<script lang="ts">
	import { computeBudgetProgress } from '$lib/budgetProgress';
	import { resolve } from '$app/paths';
	import { formatCurrency } from '$lib/utils';
	import { DEFAULT_BUDGET_COLOR } from '$lib/budgetIcons';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';

	let { budget } = $props();

	const progress = $derived(computeBudgetProgress(budget.balanceCents, budget.limitCents));

	// Opens the Transactions page filtered to this budget.
	const href = $derived(`${resolve('/transactions')}?budget_id=${String(budget.id)}`);
</script>

<!-- The path goes through resolve(); the rule rejects an appended query string. -->
<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
<a {href} class="card" style:--budget-color={budget.color || DEFAULT_BUDGET_COLOR}>
	<BudgetIcon icon={budget.icon} color={budget.color} size={2.25} />
	<div class="card-info">
		<p class="card-title">
			{budget.name}
			<span class="card-amount"
				>{formatCurrency(budget.balanceCents)} / {formatCurrency(budget.limitCents)}</span
			>
		</p>
		<div
			class="progress-track"
			role="progressbar"
			aria-valuenow={Math.round(progress.displayPercentage)}
			aria-valuemin="0"
			aria-valuemax="100"
		>
			{#if progress.isOverBudget}
				<div class="progress-fill within-limit" style="width: {progress.withinLimitWidth}%"></div>
				<div class="progress-fill overflow" style="width: {progress.overflowWidth}%"></div>
			{:else}
				<div class="progress-fill lower-limit" style="width: {progress.lowerLimitWidth}%"></div>
				{#if progress.isOverLowerLimit}
					<div
						class="progress-fill"
						style="width: {progress.displayPercentage - progress.lowerLimitWidth}%"
					></div>
				{/if}
			{/if}
		</div>
	</div>
</a>

<style>
	.card {
		display: flex;
		align-items: center;
		gap: 0.875rem;
		padding: 1rem;
		margin-bottom: 0.75rem;
		background: var(--pico-card-background-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-card-box-shadow);
		border-left: 4px solid var(--budget-color);
		color: inherit;
		text-decoration: none;

		p {
			color: inherit;
		}
	}

	.card:hover,
	.card:focus,
	.card:active {
		color: inherit;
		text-decoration: none;
	}

	.card-info {
		flex: 1;
		min-width: 0;
	}

	.card-title {
		font-weight: bold;
		margin-bottom: 0.5rem;
		display: flex;
		justify-content: space-between;
	}

	.card-amount {
		font-weight: normal;
		font-size: 0.9em;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.progress-track {
		display: flex;
		width: 100%;
		height: 0.75rem;
		border-radius: var(--pico-border-radius);
		background-color: var(--pico-progress-background-color);
		overflow: hidden;
	}

	.progress-fill {
		height: 100%;
		background-color: var(--pico-progress-color);
	}

	.progress-fill.within-limit {
		border-right: 2px solid #000;
	}

	.progress-fill.overflow {
		background-color: var(--pico-color-green-500);
	}

	.progress-fill.lower-limit {
		background-color: var(--pico-color-red-600);
	}

	:global(html[data-theme='dark']) .progress-fill.overflow {
		background-color: var(--pico-color-green-350);
	}
	:global(html[data-theme='dark']) .progress-fill.lower-limit {
		background-color: var(--pico-color-red-350);
	}
</style>
