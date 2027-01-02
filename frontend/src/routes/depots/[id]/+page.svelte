<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { SvelteURLSearchParams } from 'svelte/reactivity';
	import Combobox from '$lib/components/Combobox.svelte';
	import Pagination from '$lib/components/Pagination.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import StockEditorRow from '$lib/components/StockEditorRow.svelte';
	import PrepaidTaxDialog from '$lib/components/PrepaidTaxDialog.svelte';
	import StockSplitDialog from '$lib/components/StockSplitDialog.svelte';
	import { formatDay } from '$lib/recurrence';
	import { formatCurrency, formatPercent, formatShares } from '$lib/utils';
	import type { Lot, Position, Stock, TradeDTO, TradeType } from '$lib/types';

	let { data } = $props();

	const retirement = $derived(data.portfolio.retirement ?? null);
	const contributionInCents = $derived(data.depot.monthlyContributionInCents ?? 0);
	const growthBasisPoints = $derived(data.depot.expectedGrowthBasisPoints ?? 0);
	const planLabel = $derived(
		(contributionInCents > 0
			? `+${formatCurrency(contributionInCents)} / ${t().pensions.month} · `
			: '') + `${formatPercent(growthBasisPoints)} ${t().pensions.perYear}`
	);
	const projectionExplanation = $derived(
		retirement ? t().depot.projectionExplanation(retirement.retirementYear, planLabel) : ''
	);
	const incomeExplanation = $derived(
		retirement
			? t().pensions.incomeExplanation(formatPercent(retirement.withdrawalRateBasisPoints))
			: ''
	);

	let tradeType = $state<TradeType>('BUY');
	let wkn = $state('');
	let newTicker = $state('');
	let quantity = $state<number | null>(null);
	let total = $state<number | null>(null);
	let date = $state(new Date().toISOString().split('T')[0]);
	let isSubmitting = $state(false);
	let errorMessage = $state('');
	let deleteError = $state('');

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
		[...new Set(data.trades.map((trade: TradeDTO) => trade.wkn))].sort() as string[]
	);
	const filteredTrades = $derived(
		data.trades.filter(
			(trade: TradeDTO) =>
				(!typeFilter || trade.type === typeFilter) && (!wknFilter || trade.wkn === wknFilter)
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

	// Stocks are created by their first trade. Their ticker (for live prices) is
	// asked for there, and edited later right on the position.
	const stocksById = $derived(new Map(data.stocks.map((s: Stock) => [s.id, s])));
	const knownWKNs = $derived(new Set(data.stocks.map((s: Stock) => s.wkn.toUpperCase())));
	const isNewStock = $derived(
		tradeType === 'BUY' && wkn.trim() !== '' && !knownWKNs.has(wkn.trim().toUpperCase())
	);
	const heldStocks = $derived(
		data.portfolio.positions.map((p: Position) => ({
			value: p.wkn,
			detail: stocksById.get(p.stockId)?.ticker,
			hint: t().depot.shares(Number(formatShares(p.quantity)))
		}))
	);
	let editingStockId = $state<number | null>(null);
	let stockMessage = $state('');

	function editStock(stockId: number) {
		stockMessage = '';
		editingStockId = editingStockId === stockId ? null : stockId;
	}

	async function handleStockChanged(message: string) {
		await invalidateAll();
		stockMessage = message;
	}

	/** Gives a stock just created by a buy its ticker and fetches its price. */
	async function saveTickerOfNewStock(stockWKN: string, ticker: string): Promise<string> {
		const res = await fetch('/api/stocks');
		const stock = res.ok
			? ((await res.json()) as Stock[]).find((s) => s.wkn === stockWKN.toUpperCase())
			: undefined;
		if (!stock) return t().depot.stockNotFound(stockWKN);
		const put = await fetch(`/api/stocks/${stock.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ ...stock, ticker })
		});
		if (!put.ok) return t().depot.tickerNotSaved(await put.text());
		const refresh = await fetch(`/api/stocks/${stock.id}/refresh`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: '{}'
		});
		return refresh.ok ? '' : t().depot.priceNotFetched(ticker);
	}
	// The dialog follows the position by stock, so it shows the new paid
	// total after a reload instead of the object it was opened with.
	let taxDialogOpen = $state(false);
	let taxStockId = $state<number | null>(null);
	const taxPosition = $derived(
		(data.portfolio.positions.find((p: Position) => p.stockId === taxStockId) ??
			null) as Position | null
	);

	function openTaxDialog(stockId: number) {
		taxStockId = stockId;
		taxDialogOpen = true;
	}

	let splitDialogOpen = $state(false);
	let splitStockId = $state<number | null>(null);
	const splitPosition = $derived(
		(data.portfolio.positions.find((p: Position) => p.stockId === splitStockId) ??
			null) as Position | null
	);

	function openSplitDialog(stockId: number) {
		stockMessage = '';
		splitStockId = stockId;
		splitDialogOpen = true;
	}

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
			? formatShares(lot.quantity)
			: t().depot.lotOf(Number(formatShares(lot.remaining)), Number(formatShares(lot.quantity)));
	}

	async function submitTrade(event: Event) {
		event.preventDefault();
		errorMessage = '';

		if (!quantity || !total) {
			errorMessage = t().depot.quantityTotalRequired;
			return;
		}

		const tickerForNewStock = isNewStock ? newTicker.trim().toUpperCase() : '';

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
		if (res.ok && tickerForNewStock) {
			errorMessage = await saveTickerOfNewStock(wkn.trim(), tickerForNewStock);
		}
		isSubmitting = false;

		if (!res.ok) {
			errorMessage = (await res.text()) || t().depot.saveFailed;
			return;
		}

		wkn = '';
		newTicker = '';
		quantity = null;
		total = null;
		await invalidateAll();
	}

	async function deleteTrade(id: number) {
		if (!confirm(t().depot.deleteConfirm)) return;

		deleteError = '';
		const res = await fetch(`/api/trades/${id}`, { method: 'DELETE' });
		if (!res.ok) {
			deleteError = (await res.text()) || t().depot.deleteFailed;
			return;
		}
		await invalidateAll();
	}
</script>

<h2 class="title">
	{data.depot.name}
	<small class="muted">
		{#if data.wallet}{t().depot.settledVia(data.wallet.name)}{/if}
		{#if data.budget}· {t().depot.budget(data.budget.name)}{/if}
	</small>
</h2>

<div class="totals">
	<div class="total">
		<span class="total-label">{t().depot.invested}</span>
		<span class="total-amount">{formatCurrency(data.portfolio.investedInCents)}</span>
	</div>
	<div class="total">
		<span class="total-label">{t().depot.realized}</span>
		<span
			class="total-amount"
			class:gain={data.portfolio.realizedGainInCents > 0}
			class:loss={data.portfolio.realizedGainInCents < 0}
		>
			{formatCurrency(data.portfolio.realizedGainInCents)}
		</span>
	</div>
	{#if retirement}
		<div class="total estimate">
			<span class="total-label">
				{t().pensions.atRetirement} ({retirement.retirementYear})
				<span class="info" data-tooltip={projectionExplanation} data-placement="bottom">ⓘ</span>
			</span>
			<span class="total-amount">{formatCurrency(retirement.projectedValueInCents)}</span>
		</div>
		<div class="total estimate">
			<span class="total-label">
				{t().pensions.monthlyPayout}
				<span class="info" data-tooltip={incomeExplanation} data-placement="bottom">ⓘ</span>
			</span>
			<span class="total-amount">{formatCurrency(retirement.monthlyIncomeInCents)}</span>
		</div>
	{/if}
</div>

<article>
	<header><strong>{t().depot.newTrade}</strong></header>
	<form class="trade-form" onsubmit={submitTrade}>
		<label class="field-type">
			{t().transactions.type}
			<select bind:value={tradeType}>
				<option value="BUY">{t().depot.buy}</option>
				<option value="SELL">{t().depot.sell}</option>
			</select>
		</label>
		<div class="field-wkn">
			<label for="trade-wkn">WKN</label>
			<Combobox
				id="trade-wkn"
				bind:value={wkn}
				options={heldStocks}
				newLabel={tradeType === 'BUY' ? t().depot.newPosition : undefined}
				required
			/>
		</div>
		{#if isNewStock}
			<label class="field-ticker">
				<span title={t().depot.newStockTitle}
					>{t().stocks.ticker} <small>{t().common.optional}</small></span
				>
				<input
					type="text"
					bind:value={newTicker}
					placeholder="EUNL.DE"
					autocomplete="off"
					spellcheck="false"
				/>
			</label>
		{/if}
		<label class="field-number">
			{t().depot.quantity}
			<input type="number" step="0.000001" bind:value={quantity} required />
		</label>
		<label class="field-number">
			{t().depot.totalEur}
			<input type="number" step="0.01" bind:value={total} required />
		</label>
		<label class="field-date">
			{t().common.date}
			<input type="date" bind:value={date} required />
		</label>
		<button type="submit" class="submit-btn" aria-busy={isSubmitting}>
			{tradeType === 'BUY' ? t().depot.buy : t().depot.sell}
		</button>
	</form>
	{#if errorMessage}
		<p class="error-message">{errorMessage}</p>
	{/if}
</article>

<article class="positions">
	<header class="toolbar">
		<span class="summary">
			<strong>{t().depot.positions}</strong>
			{#if hasPositions}
				· {t().depot.positionCount(data.portfolio.positions.length)}
			{/if}
		</span>
	</header>
	{#if stockMessage}
		<p class="message" role="status">{stockMessage}</p>
	{/if}
	{#if hasPositions}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th title={t().depot.positionTitle}>
							{t().depot.position}
						</th>
						<th class="num">{t().depot.quantity}</th>
						<th class="num">{t().depot.avgPrice}</th>
						<th class="num">{t().depot.invested}</th>
						<th class="num">{t().depot.value}</th>
						<th class="num">+/-</th>
						<th class="num" title={t().depot.paidTaxTitle}>{t().depot.paidTax}</th>
						<th class="num">
							{t().depot.taxEstimate}
							<span
								class="info"
								data-tooltip={t().depot.taxEstimateExplanation(
									formatPercent(data.depot.taxRateBasisPoints ?? 0),
									data.depot.taxOnFullValue ?? false
								)}
								data-placement="left">ⓘ</span
							>
						</th>
					</tr>
				</thead>
				<tbody>
					{#each data.portfolio.positions as position (position.wkn)}
						{@const stock = stocksById.get(position.stockId)}
						<tr>
							<td>
								<button
									type="button"
									class="toggle"
									aria-expanded={isExpanded(position.wkn)}
									onclick={() => toggleLots(position.wkn)}
								>
									<span class="caret">{isExpanded(position.wkn) ? '▾' : '▸'}</span>
									{position.wkn}
								</button>
								{#if stock}
									<button
										type="button"
										class="ticker"
										class:missing={!stock.ticker}
										class:active={editingStockId === stock.id}
										aria-expanded={editingStockId === stock.id}
										title={stock.ticker ? t().depot.editTicker : t().depot.addTickerTitle}
										onclick={() => editStock(stock.id)}
									>
										{stock.ticker || t().depot.addTicker}
									</button>
								{/if}
							</td>
							<td class="num">
								{formatShares(position.quantity)}
								<button
									type="button"
									class="split"
									aria-label={t().depot.bookSplit(position.wkn)}
									title={t().depot.bookSplit(position.wkn)}
									onclick={() => openSplitDialog(position.stockId)}
								>
									{t().depot.split}
								</button>
							</td>
							<td class="num">{formatCurrency(position.avgPriceInCents)}</td>
							<td class="num">{formatCurrency(position.investedInCents)}</td>
							<td class="num">{formatCurrency(position.currentValueInCents ?? 0)}</td>
							<td
								class="num"
								class:gain={(position.unrealizedGainInCents ?? 0) > 0}
								class:loss={(position.unrealizedGainInCents ?? 0) < 0}
							>
								{formatCurrency(position.unrealizedGainInCents ?? 0)}
							</td>
							<td class="num">
								<button
									type="button"
									class="paid-tax"
									aria-label={t().depot.addPaidTax(position.wkn)}
									title={t().depot.paidTaxTitle}
									onclick={() => openTaxDialog(position.stockId)}
								>
									{formatCurrency(position.paidTaxInCents)}
									<span class="plus" aria-hidden="true">+</span>
								</button>
							</td>
							<td class="num">{formatCurrency(position.estimatedTaxInCents)}</td>
						</tr>
						{#if stock && editingStockId === stock.id}
							<StockEditorRow
								{stock}
								colspan={8}
								onclose={() => (editingStockId = null)}
								onchanged={handleStockChanged}
							/>
						{/if}
						{#if isExpanded(position.wkn)}
							{#each position.lots as lot (lot.tradeId)}
								<tr class="lot">
									<td>{formatDay(lot.dateOfPurchase.slice(0, 10), 'numeric')}</td>
									<td class="num">{lotLabel(lot)}</td>
									<td class="num">{pricePerShare(lot.totalInCents, lot.quantity)}</td>
									<td class="num">{formatCurrency(lot.remainingCostInCents)}</td>
									<td></td>
									<td></td>
									<td></td>
									<td></td>
								</tr>
							{/each}
						{/if}
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p>{t().depot.noPositions}</p>
	{/if}
</article>

<PrepaidTaxDialog
	bind:open={taxDialogOpen}
	depotId={data.depot.id}
	position={taxPosition}
	walletName={data.wallet?.name ?? ''}
	budgetName={data.budget?.name ?? ''}
	onchanged={invalidateAll}
/>

<StockSplitDialog
	bind:open={splitDialogOpen}
	depotId={data.depot.id}
	position={splitPosition}
	stock={stocksById.get(splitStockId ?? 0) ?? null}
	trades={data.trades}
	onchanged={handleStockChanged}
/>

<article>
	<header class="toolbar">
		<span class="summary">
			<strong>{t().depot.trades}</strong>
			{#if hasTrades}
				· {t().depot.tradeCount(filteredTrades.length)}
			{/if}
		</span>
		{#if hasTrades}
			<div class="filters">
				<select
					aria-label={t().depot.filterType}
					value={typeFilter}
					onchange={(e) => setTradeFilter('type', e.currentTarget.value)}
				>
					<option value="">{t().filters.allTypes}</option>
					<option value="BUY">{t().depot.buy}</option>
					<option value="SELL">{t().depot.sell}</option>
				</select>
				<select
					aria-label={t().depot.filterWkn}
					value={wknFilter}
					onchange={(e) => setTradeFilter('wkn', e.currentTarget.value)}
				>
					<option value="">{t().depot.allWkns}</option>
					{#each tradedWKNs as option (option)}
						<option value={option}>{option}</option>
					{/each}
				</select>
			</div>
		{/if}
	</header>
	{#if deleteError}
		<p class="error-message">{deleteError}</p>
	{/if}
	{#if visibleTrades.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th>{t().common.date}</th>
						<th>{t().transactions.type}</th>
						<th>WKN</th>
						<th class="num">{t().depot.quantity}</th>
						<th class="num">{t().common.total}</th>
						<th class="num">{t().depot.realized}</th>
						<th class="col-action"><span class="visually-hidden">{t().common.delete}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each visibleTrades as trade (trade.id)}
						<tr>
							<td>{formatDay(trade.timestamp.slice(0, 10), 'numeric')}</td>
							<td>{trade.type === 'BUY' ? t().depot.buy : t().depot.sell}</td>
							<td>{trade.wkn}</td>
							<td class="num">{trade.quantity}</td>
							<td class="num">{formatCurrency(trade.totalInCents)}</td>
							<td
								class="num"
								class:gain={trade.type === 'SELL' && trade.realizedGainInCents > 0}
								class:loss={trade.type === 'SELL' && trade.realizedGainInCents < 0}
							>
								{trade.type === 'SELL' ? formatCurrency(trade.realizedGainInCents) : '-'}
							</td>
							<td class="col-action">
								<button
									type="button"
									class="icon-btn delete"
									aria-label={trade.type === 'BUY'
										? t().depot.deleteBuy(trade.wkn)
										: t().depot.deleteSell(trade.wkn)}
									title={trade.canDelete ? t().common.delete : t().depot.cannotDelete}
									disabled={!trade.canDelete}
									onclick={() => deleteTrade(trade.id)}
								>
									<DeleteIcon />
								</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else if hasTrades}
		<p>{t().depot.noMatch}</p>
	{:else}
		<p>{t().depot.none}</p>
	{/if}
	{#if totalTradePages > 1}
		<footer>
			<Pagination page={tradePage} totalPages={totalTradePages} />
		</footer>
	{/if}
</article>

<style>
	.title {
		margin-bottom: 1rem;
	}

	.muted,
	.summary {
		color: var(--pico-muted-color);
		font-weight: normal;
	}

	.title small {
		font-size: 0.875rem;
	}

	.summary strong {
		color: var(--pico-color);
	}

	.totals {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: 0.75rem;
		margin-bottom: var(--pico-block-spacing-vertical);
	}

	.total {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		padding: 0.5rem 0.75rem;
		background: var(--pico-card-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
	}

	/* The estimate is set apart from what has actually happened. */
	.total.estimate {
		background: color-mix(in srgb, var(--pico-primary) 8%, var(--pico-card-background-color));
		border-color: color-mix(in srgb, var(--pico-primary) 30%, transparent);
	}

	.total-label {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.total-amount {
		font-size: 1.125rem;
		font-weight: 700;
		font-family: ui-monospace, SFMono-Regular, monospace;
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

	/* On the estimate tiles the explanation hangs below the tile, as wide as
	   it: centered on the icon it reached past the edge of the page. */
	.total.estimate {
		position: relative;
	}

	/* The one in the table hangs from the card instead: inside the scrolling
	   table it was cut off and gave the table a scrollbar. */
	.positions {
		position: relative;
	}

	.estimate .info[data-tooltip],
	.positions .info[data-tooltip] {
		position: static;
	}

	/* Pico slides a tooltip in from transform to --pico-tooltip-slide-to. */
	.estimate .info[data-tooltip]::before,
	.positions .info[data-tooltip]::before {
		--pico-tooltip-slide-to: translateY(0.25rem);
		transform: translateY(0.25rem);
	}

	.estimate .info[data-tooltip]::before {
		left: 0;
		width: 100%;
		max-width: none;
	}

	.positions .info[data-tooltip]::before {
		top: auto;
		right: 0.5rem;
		max-width: min(22rem, calc(100% - 1rem));
	}

	/* Pico's arrow would not point at the icon. */
	.estimate .info[data-tooltip]::after,
	.positions .info[data-tooltip]::after {
		display: none;
	}

	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}

	/* One row of small fields that wraps on narrow screens. */
	.trade-form {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.5rem;
		margin: 0;
		font-size: 0.875rem;
	}

	.trade-form label {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		margin: 0;
		color: var(--pico-muted-color);
	}

	.trade-form :global(input),
	.trade-form select,
	.trade-form button {
		margin: 0;
		font-size: inherit;
		/* Pico sizes inputs in rem, selects by their font: one height for all. */
		height: 2.25rem;
	}

	.field-type {
		flex: 0 0 6rem;
	}

	.field-wkn {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		flex: 1 1 7rem;
	}

	.field-number {
		flex: 1 1 6rem;
	}

	.field-ticker {
		flex: 1 1 6rem;
	}

	.field-ticker small {
		font-size: 0.75rem;
	}

	.field-ticker input {
		text-transform: uppercase;
		border-color: var(--pico-primary-border);
	}

	.message {
		color: var(--pico-ins-color);
		margin: 0 0 0.5rem;
		font-size: 0.875rem;
	}

	/* The ticker sits quietly under the WKN; a missing one asks to be added. */
	.ticker {
		display: block;
		width: auto;
		margin: 0.125rem 0 0 1rem;
		padding: 0;
		border: none;
		background: none;
		color: var(--pico-muted-color);
		font-size: 0.75rem;
		letter-spacing: 0.02em;
	}

	/* As quiet under the quantity as the ticker is under the WKN. */
	.split {
		display: block;
		width: auto;
		margin: 0.125rem 0 0 auto;
		padding: 0;
		border: none;
		background: none;
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.split:hover,
	.ticker:hover,
	.ticker.active {
		color: var(--pico-primary);
	}

	.ticker.missing {
		padding: 0.0625rem 0.5rem;
		border: 1px dashed var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		letter-spacing: normal;
	}

	.ticker.missing:hover {
		border-color: var(--pico-primary);
	}

	.field-date {
		flex: 0 0 9.5rem;
	}

	.submit-btn {
		width: auto;
		padding: 0.25rem 1.25rem;
	}

	.error-message {
		color: var(--pico-del-color);
		margin: 0.5rem 0 0;
	}

	.filters {
		display: flex;
		gap: 0.5rem;
		font-size: 0.875rem;
	}

	.filters select {
		width: auto;
		margin: 0;
		font-size: inherit;
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		margin-bottom: 0;
		font-size: 0.875rem;
	}

	th,
	td {
		padding: 0.375rem 0.5rem;
		white-space: nowrap;
		vertical-align: middle;
	}

	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	/* The paid tax opens the dialog to add a payment; the plus says so. */
	.paid-tax {
		width: auto;
		margin: 0;
		padding: 0.0625rem 0.375rem;
		border: 1px dashed transparent;
		border-radius: var(--pico-border-radius);
		background: none;
		color: inherit;
		font-size: inherit;
		font-variant-numeric: tabular-nums;
	}

	.paid-tax .plus {
		margin-left: 0.25rem;
		color: var(--pico-muted-color);
	}

	.paid-tax:hover {
		border-color: var(--pico-primary);
		color: var(--pico-primary);
	}

	.paid-tax:hover .plus {
		color: var(--pico-primary);
	}

	.toggle {
		background: none;
		border: none;
		padding: 0;
		margin: 0;
		width: auto;
		color: inherit;
		font-size: inherit;
		font-weight: inherit;
		text-align: left;
	}

	.caret {
		color: var(--pico-muted-color);
		margin-right: 0.25rem;
	}

	.lot td {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.lot td:first-child {
		padding-left: 1.5rem;
	}

	.gain {
		color: var(--pico-color-green-500);
	}

	.loss {
		color: var(--pico-del-color);
	}

	/* Positioned, so the visually hidden label scrolls with the table instead
	   of widening the page. */
	.col-action {
		position: relative;
		width: 2.5rem;
		padding-left: 0.25rem;
		padding-right: 0.25rem;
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

	.icon-btn.delete:hover:not(:disabled) {
		color: var(--pico-del-color);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

	@media (max-width: 768px) {
		/* Use the card's full width, as on the Transactions page. */
		.table-wrap {
			margin-left: calc(var(--pico-block-spacing-horizontal) * -1);
			margin-right: calc(var(--pico-block-spacing-horizontal) * -1);
		}

		table {
			font-size: 0.8125rem;
		}
	}
</style>
