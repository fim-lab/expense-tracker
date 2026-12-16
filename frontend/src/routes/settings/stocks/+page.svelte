<script lang="ts">
	import { untrack } from 'svelte';
	import type { Stock } from '$lib/types';
	import SaveIcon from '$lib/components/icons/SaveIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import RefreshIcon from '$lib/components/icons/RefreshIcon.svelte';

	let { data } = $props();

	// An editable copy, taken once from the loaded data: untrack says so, and
	// keeps the compiler from warning about it.
	let stocks = $state<Stock[]>(
		untrack(() =>
			(data.stocks || []).map((s: Stock) => ({
				...s,
				newWkn: s.wkn,
				newTicker: s.ticker,
				newPriceEuros: s.priceInCents / 100
			}))
		)
	);

	let newStockWkn = $state('');
	let newStockTicker = $state('');
	let newStockPriceEuros = $state<number | undefined>(undefined);
	let refreshingStockId = $state<number | null>(null);

	function formatLastFetched(lastFetched: string | null) {
		if (!lastFetched) return 'never';
		const date = new Date(lastFetched);
		if (Number.isNaN(date.getTime()) || date.getFullYear() <= 1) return 'never';
		return date.toLocaleDateString();
	}

	async function updateStock(stock: Stock) {
		if (!stock.newWkn) {
			alert('Enter a WKN.');
			return;
		}
		const res = await fetch(`/api/stocks/${stock.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				...stock,
				wkn: stock.newWkn,
				ticker: stock.newTicker ?? '',
				priceInCents: Math.round((stock.newPriceEuros ?? 0) * 100)
			})
		});

		if (res.ok) {
			const updated = await res.json();
			stock.wkn = updated.wkn;
			stock.ticker = updated.ticker;
			stock.priceInCents = updated.priceInCents;
			stock.lastFetched = updated.lastFetched;
		} else {
			console.error('Failed to update stock');
			alert('Failed to update stock');
		}
	}

	async function refreshStockPrice(stock: Stock, confirmPriceInCents?: number) {
		refreshingStockId = stock.id;
		try {
			const res = await fetch(`/api/stocks/${stock.id}/refresh`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(confirmPriceInCents !== undefined ? { confirmPriceInCents } : {})
			});

			if (!res.ok) {
				const reason = await res.text();
				alert(reason || 'Could not fetch the current price for this stock.');
				return;
			}

			const result = await res.json();
			if (result.needsConfirmation) {
				const oldEuros = (result.oldPriceInCents / 100).toFixed(2);
				const newEuros = (result.newPriceInCents / 100).toFixed(2);
				if (
					confirm(
						`The fetched price (€${newEuros}) differs by more than 10% from the current price (€${oldEuros}). Update anyway?`
					)
				) {
					await refreshStockPrice(stock, result.newPriceInCents);
				}
				return;
			}

			stock.priceInCents = result.stock.priceInCents;
			stock.lastFetched = result.stock.lastFetched;
			stock.newPriceEuros = result.stock.priceInCents / 100;
		} catch (err) {
			console.error('Failed to refresh stock price', err);
			alert('Could not fetch the current price for this stock.');
		} finally {
			refreshingStockId = null;
		}
	}

	async function deleteStock(stockId: number) {
		if (confirm('Are you sure you want to delete this stock?')) {
			const res = await fetch(`/api/stocks/${stockId}`, {
				method: 'DELETE'
			});

			if (res.ok) {
				stocks = stocks.filter((s) => s.id !== stockId);
			} else {
				const reason = await res.text();
				console.error('Failed to delete stock', reason);
				alert(reason || 'Failed to delete stock');
			}
		}
	}

	async function createStock() {
		if (!newStockWkn) {
			alert('Enter a WKN.');
			return;
		}
		const res = await fetch('/api/stocks', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				wkn: newStockWkn,
				ticker: newStockTicker,
				priceInCents: Math.round((newStockPriceEuros ?? 0) * 100)
			})
		});

		if (res.ok) {
			const created = await res.json();
			stocks = [
				...stocks,
				{
					...created,
					newWkn: created.wkn,
					newTicker: created.ticker,
					newPriceEuros: created.priceInCents / 100
				}
			];
			newStockWkn = '';
			newStockTicker = '';
			newStockPriceEuros = undefined;
		} else {
			console.error('Failed to create stock');
			alert('Failed to create stock');
		}
	}
</script>

<h1>Stocks</h1>

<section>
	{#if stocks.length > 0}
		<table>
			<thead>
				<tr>
					<th>WKN</th>
					<th>Ticker</th>
					<th>Price</th>
					<th>Last Fetched</th>
					<th>Actions</th>
				</tr>
			</thead>
			<tbody>
				{#each stocks as stock (stock.id)}
					<tr>
						<td>
							<input type="text" bind:value={stock.newWkn} />
						</td>
						<td>
							<input type="text" bind:value={stock.newTicker} />
						</td>
						<td>
							<input type="number" step="0.01" bind:value={stock.newPriceEuros} />
						</td>
						<td>{formatLastFetched(stock.lastFetched)}</td>
						<td>
							<button
								type="button"
								class="icon-button refresh-button"
								onclick={() => refreshStockPrice(stock)}
								disabled={refreshingStockId === stock.id}
								aria-label="Refresh price"
								title="Refresh price"
							>
								<RefreshIcon />
							</button>
							<button
								type="button"
								class="icon-button save-button"
								onclick={() => updateStock(stock)}
								aria-label="Save stock"
								title="Save stock"
							>
								<SaveIcon />
							</button>
							<button
								type="button"
								class="icon-button delete-button"
								onclick={() => deleteStock(stock.id)}
								aria-label="Delete stock"
								title="Delete stock"
							>
								<DeleteIcon />
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p>No stocks found.</p>
	{/if}
	<table>
		<tbody>
			<tr>
				<td><input type="text" placeholder="WKN" bind:value={newStockWkn} /></td>
				<td><input type="text" placeholder="Ticker" bind:value={newStockTicker} /></td>
				<td>
					<input type="number" step="0.01" placeholder="Price" bind:value={newStockPriceEuros} />
				</td>
				<td></td>
				<td><button onclick={createStock}>Add Stock</button></td>
			</tr>
		</tbody>
	</table>
</section>

<style>
	table {
		width: 100%;
	}
	th,
	td {
		text-align: left;
		padding: 0.5rem;
	}
	th:last-child,
	td:last-child {
		text-align: right;
		white-space: nowrap;
	}
	input {
		margin-bottom: 0;
	}
	section {
		margin-bottom: 2rem;
	}
	.icon-button {
		width: auto;
		background: none;
		border: none;
		padding: 0.25rem;
		margin: 0 0.25rem;
		cursor: pointer;
		display: inline-flex;
		align-items: center;
		vertical-align: middle;
	}
	.save-button {
		color: var(--pico-color-green-500);
	}
	.refresh-button {
		color: var(--pico-color-blue-500);
	}
	.refresh-button:disabled {
		color: var(--pico-muted-color);
		cursor: not-allowed;
	}
	.delete-button {
		color: var(--pico-del-color);
	}
	:global(html[data-theme='dark']) .save-button {
		color: var(--pico-color-green-350);
	}
	:global(html[data-theme='dark']) .refresh-button {
		color: var(--pico-color-blue-350);
	}
</style>
