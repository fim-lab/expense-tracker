<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import RefreshIcon from '$lib/components/icons/RefreshIcon.svelte';
	import { formatDay } from '$lib/recurrence';
	import { formatCurrency } from '$lib/utils';
	import type { Stock } from '$lib/types';

	interface Props {
		stock: Stock;
		/** Columns of the table the row sits in. */
		colspan: number;
		onclose: () => void;
		/** Called after the ticker or price changed, e.g. to reload the portfolio. */
		onchanged: (message: string) => Promise<void> | void;
	}

	let { stock, colspan, onclose, onchanged }: Props = $props();

	// Editable copies, taken once when the row opens.
	let ticker = $state(untrack(() => stock.ticker));
	let manualPrice = $state<number | null>(null);
	let showManualPrice = $state(false);
	let busy = $state(false);
	let errorMessage = $state('');
	let tickerInput: HTMLInputElement | undefined = $state();

	// The row opens on a click: put the cursor where the typing goes.
	onMount(() => tickerInput?.focus());

	const tickerChanged = $derived(ticker.trim().toUpperCase() !== stock.ticker.toUpperCase());

	function asOf(lastFetched: string | null): string {
		if (!lastFetched || lastFetched.startsWith('0001')) return 'never fetched';
		return `as of ${formatDay(lastFetched.slice(0, 10), 'numeric')}`;
	}

	async function put(changes: Partial<Stock>): Promise<Stock | null> {
		const res = await fetch(`/api/stocks/${stock.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				wkn: stock.wkn,
				ticker: stock.ticker,
				priceInCents: stock.priceInCents,
				lastFetched: stock.lastFetched,
				...changes
			})
		});
		if (!res.ok) {
			errorMessage = `Could not save ${stock.wkn}: ${await res.text()}`;
			return null;
		}
		return res.json();
	}

	/** Fetches the current price; asks before taking a jump of more than 10 %. */
	async function refresh(confirmPriceInCents?: number): Promise<boolean> {
		const res = await fetch(`/api/stocks/${stock.id}/refresh`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(confirmPriceInCents !== undefined ? { confirmPriceInCents } : {})
		});
		if (!res.ok) {
			errorMessage = `Could not fetch a price for ${stock.wkn}: ${await res.text()}`;
			return false;
		}
		const result = await res.json();
		if (result.needsConfirmation) {
			const ok = confirm(
				`The fetched price (${formatCurrency(result.newPriceInCents)}) differs by more than 10 % ` +
					`from the current one (${formatCurrency(result.oldPriceInCents)}). Use it anyway?`
			);
			return ok ? refresh(result.newPriceInCents) : false;
		}
		return true;
	}

	async function handleRefresh() {
		errorMessage = '';
		busy = true;
		try {
			if (await refresh()) await onchanged(`Fetched the current price of ${stock.wkn}.`);
		} finally {
			busy = false;
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';
		const newTicker = ticker.trim().toUpperCase();
		const priceInCents =
			showManualPrice && manualPrice !== null ? Math.round(manualPrice * 100) : null;
		if (priceInCents !== null && priceInCents <= 0) {
			errorMessage = 'The price must be greater than zero.';
			return;
		}
		if (!tickerChanged && priceInCents === null) {
			onclose();
			return;
		}

		busy = true;
		try {
			const saved = await put({
				ticker: newTicker,
				...(priceInCents !== null ? { priceInCents, lastFetched: new Date().toISOString() } : {})
			});
			if (!saved) return;
			// A new ticker is only useful with its price, so fetch it right away.
			let message =
				priceInCents !== null
					? `Set the price of ${stock.wkn} to ${formatCurrency(priceInCents)}.`
					: `Saved ${stock.wkn}.`;
			if (tickerChanged && newTicker && priceInCents === null) {
				message = (await refresh())
					? `Saved ticker ${newTicker} and fetched its price.`
					: `Saved ticker ${newTicker}.`;
			}
			await onchanged(message);
			if (!errorMessage) onclose();
		} finally {
			busy = false;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') onclose();
	}
</script>

<tr class="editor">
	<td {colspan}>
		<form onsubmit={handleSubmit} aria-label={`Stock ${stock.wkn}`}>
			<label class="field-ticker">
				Ticker
				<input
					type="text"
					bind:value={ticker}
					placeholder="EUNL.DE"
					autocomplete="off"
					spellcheck="false"
					onkeydown={handleKeydown}
					bind:this={tickerInput}
				/>
			</label>

			<div class="price">
				<span class="price-amount">{formatCurrency(stock.priceInCents)}</span>
				<span class="price-meta">per share, {asOf(stock.lastFetched)}</span>
			</div>

			<button
				type="button"
				class="icon-btn"
				title={stock.ticker ? 'Fetch the current price' : 'Save a ticker first'}
				aria-label="Fetch the current price"
				disabled={busy || !stock.ticker}
				onclick={handleRefresh}
			>
				<RefreshIcon />
			</button>

			{#if showManualPrice}
				<label class="field-price">
					Price per share (€)
					<input
						type="number"
						step="0.01"
						min="0.01"
						bind:value={manualPrice}
						onkeydown={handleKeydown}
					/>
				</label>
			{/if}

			<span class="spacer"></span>

			{#if !showManualPrice}
				<button
					type="button"
					class="link-btn"
					onclick={() => {
						showManualPrice = true;
						manualPrice = stock.priceInCents / 100;
					}}
				>
					Set price manually
				</button>
			{/if}
			<button type="button" class="secondary outline" disabled={busy} onclick={onclose}
				>Cancel</button
			>
			<button type="submit" disabled={busy} aria-busy={busy}>Save</button>
		</form>
		{#if errorMessage}
			<p class="error-message" role="alert">{errorMessage}</p>
		{/if}
	</td>
</tr>

<style>
	.editor td {
		padding: 0.75rem;
		white-space: normal;
		background: color-mix(in srgb, var(--pico-primary) 6%, var(--pico-card-background-color));
	}

	form {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.5rem 0.75rem;
		margin: 0;
	}

	label {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		margin: 0;
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	input,
	button {
		margin: 0;
		height: 2.25rem;
		font-size: 0.875rem;
	}

	button {
		width: auto;
		padding: 0 1rem;
	}

	.field-ticker {
		flex: 0 1 9rem;
	}

	.field-ticker input {
		text-transform: uppercase;
	}

	.field-price {
		flex: 0 1 9rem;
	}

	.price {
		display: flex;
		flex-direction: column;
		justify-content: center;
		min-height: 2.25rem;
		line-height: 1.25;
	}

	.price-amount {
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.price-meta {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.spacer {
		flex: 1;
	}

	.icon-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2.25rem;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--pico-muted-color);
	}

	.icon-btn:hover:not(:disabled) {
		color: var(--pico-primary);
	}

	.link-btn {
		padding: 0 0.25rem;
		border: none;
		background: transparent;
		color: var(--pico-muted-color);
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	.link-btn:hover {
		color: var(--pico-primary);
	}

	.error-message {
		margin: 0.5rem 0 0;
		color: var(--pico-del-color);
		font-size: 0.875rem;
	}
</style>
