<script lang="ts">
	import { resolve } from '$app/paths';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import CloseIcon from '$lib/components/icons/CloseIcon.svelte';
	import EyeIcon from '$lib/components/icons/EyeIcon.svelte';
	import EyeOffIcon from '$lib/components/icons/EyeOffIcon.svelte';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';
	import BudgetSpendingChart from '$lib/components/BudgetSpendingChart.svelte';
	import { formatCurrency } from '$lib/utils';
	import type { BudgetNode } from '$lib/budgets';
	import type { BudgetInsights } from '$lib/types';
	import { locale, t } from '$lib/i18n.svelte';

	interface Props {
		node: BudgetNode;
		/** Names from the top-level budget down to the parent. */
		path: string[];
		/** Changes whenever the insights should be fetched again (after a save). */
		refreshKey: number;
		busy: boolean;
		deleteTitle: string;
		onedit: () => void;
		ondelete: () => void;
		ontogglevisibility: () => void;
		onclose: () => void;
	}

	let {
		node,
		path,
		refreshKey,
		busy,
		deleteTitle,
		onedit,
		ondelete,
		ontogglevisibility,
		onclose
	}: Props = $props();

	const budget = $derived(node.budget);

	let insights = $state<BudgetInsights | null>(null);
	let loadError = $state('');

	$effect(() => {
		const id = budget.id;
		void refreshKey;
		const controller = new AbortController();
		loadError = '';
		fetch(`/api/budgets/${id}/insights`, { signal: controller.signal })
			.then(async (res) => {
				if (!res.ok) throw new Error(await res.text());
				const data: BudgetInsights = await res.json();
				if (data.budgetId === id) insights = data;
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted) return;
				insights = null;
				loadError = err instanceof Error ? err.message : String(err);
			});
		return () => controller.abort();
	});

	// Hide the previous budget's numbers while the next ones load.
	const current = $derived(insights?.budgetId === budget.id ? insights : null);

	// The average starts at the first transaction or the oldest charted month,
	// whichever is later ("2026-03" strings sort chronologically).
	const averageSince = $derived.by(() => {
		if (!current?.firstMonth) return null;
		const oldest = current.months[0].month;
		return current.firstMonth > oldest ? current.firstMonth : oldest;
	});

	function formatMonth(month: string): string {
		const [y, m] = month.split('-').map(Number);
		return new Date(Date.UTC(y, m - 1, 1)).toLocaleDateString(locale(), {
			month: 'short',
			year: 'numeric',
			timeZone: 'UTC'
		});
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString('de-DE', {
			day: '2-digit',
			month: '2-digit',
			year: 'numeric',
			timeZone: 'UTC'
		});
	}
</script>

<article class="details" aria-labelledby="budget-details-title">
	<header class="head">
		<BudgetIcon icon={budget.icon} color={budget.color} size={3} />
		<div class="title">
			<h3 id="budget-details-title">{budget.name}</h3>
			<small class="path">
				{path.length > 0 ? path.join(' › ') : t().budgets.topLevel}
				{#if node.children.length > 0}
					· {t().budgets.includesChildren(node.children.length)}
				{/if}
			</small>
		</div>
		<div class="head-actions">
			<button
				type="button"
				class="icon-btn"
				title={t().common.edit}
				aria-label={t().common.edit}
				onclick={onedit}
			>
				<EditIcon />
			</button>
			<button
				type="button"
				class="icon-btn"
				title={budget.visible ? t().budgets.hideTitle : t().budgets.hiddenTitle}
				aria-label={budget.visible ? t().budgets.hide : t().budgets.show}
				aria-pressed={!budget.visible}
				disabled={busy}
				onclick={ontogglevisibility}
			>
				{#if budget.visible}
					<EyeIcon />
				{:else}
					<EyeOffIcon />
				{/if}
			</button>
			<button
				type="button"
				class="icon-btn delete"
				title={deleteTitle}
				aria-label={t().common.delete}
				disabled={busy || !budget.canDelete}
				onclick={ondelete}
			>
				<DeleteIcon />
			</button>
			<button
				type="button"
				class="icon-btn"
				title={t().common.close}
				aria-label={t().common.close}
				onclick={onclose}
			>
				<CloseIcon />
			</button>
		</div>
	</header>

	{#if loadError}
		<p class="error-message" role="alert">{t().budgets.detailsFailed(loadError)}</p>
	{:else}
		<div class="tiles" aria-busy={current === null}>
			<div class="tile">
				<span class="tile-value">{current ? current.transactionCount : '–'}</span>
				<span class="tile-label">{t().nav.transactions}</span>
			</div>
			<div class="tile">
				<span class="tile-value">{current ? formatCurrency(current.totalSpentInCents) : '–'}</span>
				<span class="tile-label">{t().budgets.totalSpent}</span>
			</div>
			<div
				class="tile"
				title={averageSince ? t().budgets.averageTitle(formatMonth(averageSince)) : undefined}
			>
				<span class="tile-value">
					{current ? formatCurrency(current.averagePerMonthInCents) : '–'}
				</span>
				<span class="tile-label">
					{t().budgets.averagePerMonth}
					{#if averageSince}<br /><small>{t().budgets.since(formatMonth(averageSince))}</small>{/if}
				</span>
			</div>
		</div>

		<section>
			<h4>{t().budgets.lastMonths}</h4>
			{#if current}
				<BudgetSpendingChart
					months={current.months}
					limitCents={current.limitCents}
					color={budget.color}
				/>
			{:else}
				<div class="chart-placeholder" aria-busy="true"></div>
			{/if}
		</section>

		<section>
			<h4>{t().budgets.recent}</h4>
			{#if current && current.recent.length > 0}
				<ul class="recent">
					{#each current.recent as tx (tx.id)}
						<li>
							<span class="tx-date">{formatDate(tx.date)}</span>
							<span class="tx-description" title={tx.description}>
								{tx.description}
								{#if node.children.length > 0 && tx.budgetName !== budget.name}
									<small>{tx.budgetName}</small>
								{/if}
							</span>
							<span class="tx-amount" class:expense={tx.type === 'EXPENSE'}>
								{tx.type === 'EXPENSE' ? '−' : '+'}{formatCurrency(tx.amountInCents)}
							</span>
						</li>
					{/each}
				</ul>
				<!-- The path goes through resolve(); the rule rejects an appended query string. -->
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={`${resolve('/transactions')}?budget_id=${String(budget.id)}`}
					>{t().budgets.viewAll} →</a
				>
			{:else if current}
				<p class="muted">{t().budgets.noTransactions}</p>
			{/if}
		</section>
	{/if}
</article>

<style>
	.details {
		margin: 0;
	}

	.head {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	.title {
		flex: 1;
		min-width: 0;
	}

	.title h3 {
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.path {
		color: var(--pico-muted-color);
	}

	.head-actions {
		display: flex;
		gap: 0.125rem;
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

	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.75rem;
		margin-bottom: 1.5rem;
	}

	.tile {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 0.25rem;
		padding: 0.75rem 0.5rem;
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		text-align: center;
	}

	.tile-value {
		font-size: 1.25rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.tile-label {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		line-height: 1.3;
	}

	.tile-label small {
		text-transform: none;
		letter-spacing: 0;
	}

	h4 {
		margin-bottom: 0.5rem;
		font-size: 0.875rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	section + section {
		margin-top: 1.5rem;
	}

	.chart-placeholder {
		height: 12rem;
	}

	.recent {
		margin: 0 0 0.75rem;
		padding: 0;
	}

	.recent li {
		display: flex;
		align-items: baseline;
		gap: 0.75rem;
		padding: 0.4rem 0;
		border-bottom: 1px solid var(--pico-muted-border-color);
		list-style: none;
	}

	.tx-date {
		flex-shrink: 0;
		color: var(--pico-muted-color);
		font-variant-numeric: tabular-nums;
	}

	.tx-description {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.tx-description small {
		margin-left: 0.375rem;
		color: var(--pico-muted-color);
	}

	.tx-amount {
		flex-shrink: 0;
		color: var(--pico-ins-color);
		font-variant-numeric: tabular-nums;
	}

	.tx-amount.expense {
		color: var(--pico-del-color);
	}

	.muted {
		color: var(--pico-muted-color);
	}

	.error-message {
		color: var(--pico-del-color);
	}

	@media (max-width: 576px) {
		.tiles {
			gap: 0.375rem;
		}

		.tile-value {
			font-size: 1rem;
		}
	}
</style>
