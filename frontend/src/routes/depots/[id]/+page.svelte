<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { SvelteURLSearchParams } from 'svelte/reactivity';
	import Pagination from '$lib/components/Pagination.svelte';
	import { formatCurrency, formatPercent } from '$lib/utils';
	import type { Lot, Position, TradeDTO, TradeType } from '$lib/types';

	let { data } = $props();

	const retirement = $derived(data.portfolio.retirement ?? null);
	const contributionInCents = $derived(data.depot.monthlyContributionInCents ?? 0);
	const growthBasisPoints = $derived(data.depot.expectedGrowthBasisPoints ?? 0);
	const planLabel = $derived(
		(contributionInCents > 0 ? `+${formatCurrency(contributionInCents)} / month · ` : '') +
			`${formatPercent(growthBasisPoints)} p.a.`
	);
	const projectionExplanation = $derived(
		retirement
			? `Today's value until 1 January ${retirement.retirementYear}: each year the monthly ` +
					`contributions are added and then the value grows once by the expected rate ` +
					`(${planLabel}). Set both on the Accounts page.`
			: ''
	);
	const incomeExplanation = $derived(
		retirement
			? `Rule of thumb: ${formatPercent(retirement.withdrawalRateBasisPoints)} of the value at ` +
					`retirement can be withdrawn per year without running out of money for about 30 ` +
					`years. Shown here divided by 12 months.`
			: ''
	);

	let tradeType = $state<TradeType>('BUY');
	let wkn = $state('');
	let quantity = $state<number | null>(null);
	let total = $state<number | null>(null);
	let date = $state(new Date().toISOString().split('T')[0]);
	let isSubmitting = $state(false);
	let errorMessage = $state('');

	const hasPositions = $derived(data.portfolio.positions.length > 0);
	const hasTrades = $derived(data.trades.length > 0);

	// The whole history is loaded anyway (realized gains need every trade), so
	// filtering and paging happen here. They live in the URL so Back and
	// reloads keep them; the server load ignores the query, so changing it
	// fetches nothing.
	const TRADES_PER_PAGE = 25;
	const tradeParams = $derived(page.url.searchParams);
	const typeFilter = $derived(tradeParams.get('type') ?? '');
	const wknFilter = $derived(tradeParams.get('wkn') ?? '');
	const tradedWKNs = $derived(
		[...new Set(data.trades.map((t: TradeDTO) => t.wkn))].sort() as string[]
	);
	const filteredTrades = $derived(
		data.trades.filter(
			(t: TradeDTO) => (!typeFilter || t.type === typeFilter) && (!wknFilter || t.wkn === wknFilter)
		) as TradeDTO[]
	);
	const totalTradePages = $derived(Math.max(1, Math.ceil(filteredTrades.length / TRADES_PER_PAGE)));
	// Clamped, so deleting the last trade of the last page does not leave an empty page.
	const tradePage = $derived(
		Math.min(Math.max(1, Number(tradeParams.get('page')) || 1), totalTradePages)
	);
	const visibleTrades = $derived(
		filteredTrades.slice((tradePage - 1) * TRADES_PER_PAGE, tradePage * TRADES_PER_PAGE)
	);

	function setTradeFilter(key: 'type' | 'wkn', value: string) {
		const params = new SvelteURLSearchParams(page.url.searchParams);
		if (value) params.set(key, value);
		else params.delete(key);
		params.delete('page');
		// Only the query of the current page changes; resolve() takes route paths.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(`?${params.toString()}`, { keepFocus: true, replaceState: true, noScroll: true });
	}

	const heldWKNs = $derived(data.portfolio.positions.map((p: Position) => p.wkn));
	let expandedWKNs = $state<string[]>([]);

	function isExpanded(wknToCheck: string) {
		return expandedWKNs.includes(wknToCheck);
	}

	function toggleLots(wknToToggle: string) {
		expandedWKNs = isExpanded(wknToToggle)
			? expandedWKNs.filter((w) => w !== wknToToggle)
			: [...expandedWKNs, wknToToggle];
	}

	function pricePerShare(totalInCents: number, shares: number) {
		return shares > 0 ? formatCurrency(Math.round(totalInCents / shares)) : '-';
	}

	function lotLabel(lot: Lot) {
		return lot.remaining === lot.quantity
			? `${lot.quantity}`
			: `${lot.remaining} of ${lot.quantity}`;
	}

	async function submitTrade(event: Event) {
		event.preventDefault();
		errorMessage = '';

		if (!quantity || !total) {
			errorMessage = 'Quantity and total are required.';
			return;
		}

		isSubmitting = true;
		const res = await fetch(`/api/depots/${data.depot.id}/trades`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				wkn,
				type: tradeType,
				quantity,
				totalInCents: Math.round(total * 100),
				timestamp: new Date(date).toISOString()
			})
		});
		isSubmitting = false;

		if (!res.ok) {
			errorMessage = (await res.text()) || 'Could not save the trade.';
			return;
		}

		wkn = '';
		quantity = null;
		total = null;
		await invalidateAll();
	}

	async function deleteTrade(id: number) {
		if (!confirm('Delete this trade? Its wallet transaction is removed as well.')) return;

		errorMessage = '';
		const res = await fetch(`/api/trades/${id}`, { method: 'DELETE' });
		if (!res.ok) {
			errorMessage = (await res.text()) || 'Could not delete the trade.';
			return;
		}
		await invalidateAll();
	}
</script>

<article>
	<header>
		<strong>{data.depot.name}</strong>
		{#if data.wallet}
			<span class="muted"> settled via {data.wallet.name}</span>
		{/if}
		{#if data.budget}
			<span class="muted"> · budget {data.budget.name}</span>
		{/if}
	</header>
	<div class="totals">
		<div>
			<small>Invested</small>
			<strong>{formatCurrency(data.portfolio.investedInCents)}</strong>
		</div>
		<div>
			<small>Realized</small>
			<strong
				class:gain={data.portfolio.realizedGainInCents > 0}
				class:loss={data.portfolio.realizedGainInCents < 0}
			>
				{formatCurrency(data.portfolio.realizedGainInCents)}
			</strong>
		</div>
		{#if retirement}
			<div class="retirement">
				<small>
					At retirement ({retirement.retirementYear})
					<span class="info" data-tooltip={projectionExplanation} data-placement="bottom">ⓘ</span>
				</small>
				<strong>{formatCurrency(retirement.projectedValueInCents)}</strong>
			</div>
			<div>
				<small>
					Monthly payout
					<span class="info" data-tooltip={incomeExplanation} data-placement="bottom">ⓘ</span>
				</small>
				<strong>{formatCurrency(retirement.monthlyIncomeInCents)}</strong>
			</div>
		{/if}
	</div>
</article>

<article>
	<header><strong>{tradeType === 'BUY' ? 'Buy' : 'Sell'}</strong></header>
	<form onsubmit={submitTrade}>
		<div class="grid">
			<label>
				Type
				<select bind:value={tradeType}>
					<option value="BUY">Buy</option>
					<option value="SELL">Sell</option>
				</select>
			</label>
			<label>
				WKN
				<input type="text" list="wkn-options" bind:value={wkn} autocomplete="on" required />
				<datalist id="wkn-options">
					{#each heldWKNs as option (option)}
						<option value={option}></option>
					{/each}
				</datalist>
			</label>
		</div>
		<div class="grid">
			<label>
				Quantity
				<input type="number" step="0.000001" bind:value={quantity} required />
			</label>
			<label>
				Total (€)
				<input type="number" step="0.01" bind:value={total} required />
			</label>
			<label>
				Date
				<input type="date" bind:value={date} required />
			</label>
		</div>
		{#if errorMessage}
			<p style="color: var(--pico-del-color);">{errorMessage}</p>
		{/if}
		<button type="submit" aria-busy={isSubmitting}>
			{tradeType === 'BUY' ? 'Buy shares' : 'Sell shares'}
		</button>
	</form>
</article>

<article>
	<header><strong>Positions</strong></header>
	{#if hasPositions}
		<table>
			<thead>
				<tr>
					<th>Position</th>
					<th>Quantity</th>
					<th>Average price</th>
					<th>Invested</th>
					<th>Current Value</th>
					<th>+/-</th>
				</tr>
			</thead>
			<tbody>
				{#each data.portfolio.positions as position (position.wkn)}
					<tr>
						<td>
							<button
								class="toggle"
								aria-expanded={isExpanded(position.wkn)}
								onclick={() => toggleLots(position.wkn)}
							>
								<span class="caret">{isExpanded(position.wkn) ? '▾' : '▸'}</span>
								{position.wkn}
							</button>
						</td>
						<td>{position.quantity}</td>
						<td>{formatCurrency(position.avgPriceInCents)}</td>
						<td>{formatCurrency(position.investedInCents)}</td>
						<td>{formatCurrency(position.currentValueInCents ?? 0)}</td>
						<td
							class:gain={(position.unrealizedGainInCents ?? 0) > 0}
							class:loss={(position.unrealizedGainInCents ?? 0) < 0}
						>
							{formatCurrency(position.unrealizedGainInCents ?? 0)}
						</td>
					</tr>
					{#if isExpanded(position.wkn)}
						{#each position.lots as lot (lot.tradeId)}
							<tr class="lot">
								<td>{new Date(lot.dateOfPurchase).toLocaleDateString('de-DE')}</td>
								<td>{lotLabel(lot)}</td>
								<td>{pricePerShare(lot.totalInCents, lot.quantity)}</td>
								<td>{formatCurrency(lot.remainingCostInCents)}</td>
								<td></td>
								<td></td>
							</tr>
						{/each}
					{/if}
				{/each}
			</tbody>
		</table>
		<small class="muted">
			Click a position to show its lots, oldest first - that is the order a sale consumes them.
		</small>
	{:else}
		<p>No shares held in this depot.</p>
	{/if}
</article>

<article>
	<header><strong>Trades</strong></header>
	{#if hasTrades}
		<div class="grid filters">
			<label>
				Type
				<select value={typeFilter} onchange={(e) => setTradeFilter('type', e.currentTarget.value)}>
					<option value="">All</option>
					<option value="BUY">Buy</option>
					<option value="SELL">Sell</option>
				</select>
			</label>
			<label>
				WKN
				<select value={wknFilter} onchange={(e) => setTradeFilter('wkn', e.currentTarget.value)}>
					<option value="">All</option>
					{#each tradedWKNs as option (option)}
						<option value={option}>{option}</option>
					{/each}
				</select>
			</label>
		</div>
	{/if}
	{#if visibleTrades.length > 0}
		<table>
			<thead>
				<tr>
					<th>Date</th>
					<th>Type</th>
					<th>WKN</th>
					<th>Quantity</th>
					<th>Total</th>
					<th>Realized</th>
					<th></th>
				</tr>
			</thead>
			<tbody>
				{#each visibleTrades as trade (trade.id)}
					<tr>
						<td>{new Date(trade.timestamp).toLocaleDateString('de-DE')}</td>
						<td>{trade.type}</td>
						<td>{trade.wkn}</td>
						<td>{trade.quantity}</td>
						<td>{formatCurrency(trade.totalInCents)}</td>
						<td
							class:gain={trade.realizedGainInCents > 0}
							class:loss={trade.realizedGainInCents < 0}
						>
							{trade.type === 'SELL' ? formatCurrency(trade.realizedGainInCents) : '-'}
						</td>
						<td title={trade.canDelete ? '' : 'Shares from this buy have already been sold'}>
							<button
								class="secondary outline"
								disabled={!trade.canDelete}
								onclick={() => deleteTrade(trade.id)}
							>
								Delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if totalTradePages > 1}
			<Pagination page={tradePage} totalPages={totalTradePages} />
		{/if}
	{:else if hasTrades}
		<p>No trades match these filters.</p>
	{:else}
		<p>No trades yet.</p>
	{/if}
</article>

<style>
	.muted {
		color: var(--pico-muted-color);
		font-weight: normal;
	}

	.totals {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 2rem;
	}

	/* Separates the estimate from what has actually happened. */
	.retirement {
		padding-left: 2rem;
		border-left: 1px solid var(--pico-muted-border-color);
	}

	.info {
		cursor: help;
		border-bottom: none;
		color: var(--pico-muted-color);
	}

	/* Pico's tooltips are one line; the explanations need several. */
	.info[data-tooltip]::before {
		width: max-content;
		max-width: min(18rem, 80vw);
		white-space: normal;
		text-align: left;
		line-height: 1.4;
	}

	.totals div {
		display: flex;
		flex-direction: column;
	}

	.toggle {
		background: none;
		border: none;
		padding: 0;
		margin: 0;
		width: auto;
		color: inherit;
		font-weight: inherit;
		text-align: left;
	}

	.caret {
		color: var(--pico-muted-color);
		margin-right: 0.25rem;
	}

	.lot td {
		color: var(--pico-muted-color);
		padding-left: 1.5rem;
		font-size: 0.9em;
	}

	.filters {
		margin-bottom: var(--pico-spacing);
	}

	.filters select {
		margin-bottom: 0;
	}

	.gain {
		color: var(--pico-color-green-500);
	}

	.loss {
		color: var(--pico-del-color);
	}

	button {
		padding: 0.25rem 0.75rem;
		margin-bottom: 0;
	}
</style>
