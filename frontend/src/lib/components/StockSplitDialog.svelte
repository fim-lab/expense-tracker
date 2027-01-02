<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { formatDay, localToday } from '$lib/recurrence';
	import { formatCurrency, formatShares } from '$lib/utils';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import type { Position, Stock, TradeDTO } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		depotId: number;
		/** The position that was split; kept current by the page after reloads. */
		position: Position | null;
		stock: Stock | null;
		/** The trades of the depot, to tell whether the preview is exact. */
		trades: TradeDTO[];
		/** Called after a split was added or deleted, to reload the portfolio. */
		onchanged: (message: string) => Promise<void> | void;
	}

	let { open = $bindable(), depotId, position, stock, trades, onchanged }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let sharesBefore: number | null = $state(1);
	let sharesAfter: number | null = $state(null);
	let date = $state('');
	// Null until the user decides; then the default no longer applies.
	let convertPriceChoice: boolean | null = $state(null);
	let errorMessage = $state('');
	let saving = $state(false);

	const before = $derived(Number(sharesBefore) || 0);
	const after = $derived(Number(sharesAfter) || 0);
	const isValidRatio = $derived(before > 0 && after > 0 && before !== after);
	const factor = $derived(isValidRatio ? after / before : 1);

	const splits = $derived(position?.splits ?? []);
	const hasLaterTrades = $derived(
		trades.some(
			(trade) => trade.stockId === position?.stockId && trade.timestamp.slice(0, 10) >= date
		)
	);

	const priceInCents = $derived(stock?.priceInCents ?? 0);
	const splitPriceInCents = $derived(Math.round(priceInCents / factor));
	// With a ticker the real price is fetched. One set by hand can only be
	// converted, which makes sense when it is older than the split.
	const asksForPrice = $derived(!stock?.ticker && isValidRatio && splitPriceInCents > 0);
	const convertPrice = $derived(
		convertPriceChoice ?? (stock?.lastFetched ?? '').slice(0, 10) < date
	);

	function reset() {
		sharesBefore = 1;
		sharesAfter = null;
		date = localToday();
		convertPriceChoice = null;
		errorMessage = '';
		saving = false;
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(reset);
			dialog.showModal();
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	function close() {
		open = false;
	}

	/**
	 * Fetches the price after the split. The server asks before taking a jump
	 * of more than 10 %; one that fits the ratio is what a split looks like.
	 */
	async function fetchPrice(splitStock: Stock): Promise<number | null> {
		const refresh = (body: object) =>
			fetch(`/api/stocks/${splitStock.id}/refresh`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(body)
			});
		const res = await refresh({});
		if (!res.ok) return null;
		const result = await res.json();
		if (!result.needsConfirmation) return result.stock.priceInCents;

		const fetched: number = result.newPriceInCents;
		const distance = (price: number) => Math.abs(Math.log(fetched / price));
		if (distance(result.oldPriceInCents / factor) >= distance(result.oldPriceInCents)) return null;
		return (await refresh({ confirmPriceInCents: fetched })).ok ? fetched : null;
	}

	async function savePrice(splitStock: Stock): Promise<number | null> {
		const res = await fetch(`/api/stocks/${splitStock.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				wkn: splitStock.wkn,
				ticker: splitStock.ticker,
				priceInCents: splitPriceInCents,
				lastFetched: new Date().toISOString()
			})
		});
		return res.ok ? splitPriceInCents : null;
	}

	async function updatePrice(splitStock: Stock): Promise<string> {
		let price: number | null = splitStock.priceInCents;
		try {
			if (splitStock.ticker) price = await fetchPrice(splitStock);
			else if (asksForPrice && convertPrice) price = await savePrice(splitStock);
		} catch {
			// The split is saved either way; the message says to check the price.
			price = null;
		}
		return price === null
			? t().depot.splitSavedCheckPrice(splitStock.wkn, formatCurrency(splitStock.priceInCents))
			: t().depot.splitSaved(splitStock.wkn, formatCurrency(price));
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!position || !stock) return;
		errorMessage = '';
		if (!isValidRatio) {
			errorMessage = t().depot.splitRatioInvalid;
			return;
		}

		saving = true;
		try {
			const res = await fetch(`/api/depots/${depotId}/splits`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					stockId: position.stockId,
					sharesBefore: before,
					sharesAfter: after,
					date: `${date}T12:00:00Z`
				})
			});
			if (!res.ok) {
				errorMessage = t().depot.splitSaveFailed(await res.text());
				return;
			}
			await onchanged(await updatePrice(stock));
			close();
		} finally {
			saving = false;
		}
	}

	async function deleteSplit(id: number) {
		if (!confirm(t().depot.splitDeleteConfirm)) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/splits/${id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().depot.splitDeleteFailed(await res.text());
				return;
			}
			await onchanged('');
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="stock-split-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="stock-split-dialog-title">{t().depot.splitTitle(position?.wkn ?? '')}</h3>
		</header>

		<p class="muted">{t().depot.splitIntro}</p>

		<form id="stock-split-form" onsubmit={handleSubmit}>
			<div class="grid">
				<label>
					{t().depot.sharesBefore}
					<input type="number" bind:value={sharesBefore} step="any" min="0" required />
				</label>
				<label>
					{t().depot.sharesAfter}
					<!-- svelte-ignore a11y_autofocus -->
					<input type="number" bind:value={sharesAfter} step="any" min="0" required autofocus />
				</label>
				<label>
					{t().common.date}
					<input type="date" bind:value={date} max={localToday()} required />
				</label>
			</div>
			<p class="hint"><small class="muted">{t().depot.splitRatioHint}</small></p>

			{#if position && isValidRatio}
				{#if hasLaterTrades}
					<p class="hint"><small class="muted">{t().depot.splitPreviewUnknown}</small></p>
				{:else}
					<dl class="sum">
						<dt>{t().depot.quantity}</dt>
						<dd>{formatShares(position.quantity)} → {formatShares(position.quantity * factor)}</dd>
						<dt>{t().depot.avgPrice}</dt>
						<dd>
							{formatCurrency(position.avgPriceInCents)} → {formatCurrency(
								Math.round(position.avgPriceInCents / factor)
							)}
						</dd>
					</dl>
				{/if}
			{/if}

			{#if stock?.ticker}
				<small class="muted">{t().depot.priceFetchedAfterSplit}</small>
			{:else if asksForPrice}
				<label>
					<input
						type="checkbox"
						checked={convertPrice}
						onchange={(e) => (convertPriceChoice = e.currentTarget.checked)}
					/>
					{t().depot.convertPrice(formatCurrency(priceInCents), formatCurrency(splitPriceInCents))}
				</label>
			{/if}

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		{#if splits.length > 0}
			<details>
				<summary>{t().depot.splitHistory} ({splits.length})</summary>
				<table>
					<tbody>
						{#each splits as split (split.id)}
							{@const day = formatDay(split.date.slice(0, 10), 'numeric')}
							<tr>
								<td>{day}</td>
								<td class="num"
									>{t().depot.splitRatio(`${split.sharesBefore}`, `${split.sharesAfter}`)}</td
								>
								<td class="col-action">
									<button
										type="button"
										class="icon-btn"
										aria-label={t().depot.deleteSplit(day)}
										title={split.canDelete ? t().common.delete : t().depot.splitCannotDelete}
										disabled={saving || !split.canDelete}
										onclick={() => deleteSplit(split.id)}
									>
										<DeleteIcon />
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</details>
		{/if}

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="stock-split-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.muted {
		color: var(--pico-muted-color);
	}

	.hint {
		margin: 0 0 0.5rem;
	}

	.sum {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 0.25rem 0;
		margin: 0 0 0.5rem;
		font-size: 0.875rem;
	}

	.sum dt,
	.sum dd {
		margin: 0;
	}

	.sum dt {
		color: var(--pico-muted-color);
	}

	.sum dd {
		padding-left: 1rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	details {
		margin: 1rem 0 0;
		font-size: 0.875rem;
	}

	table {
		margin: 0.5rem 0 0;
	}

	td {
		padding: 0.25rem 0.5rem;
		vertical-align: middle;
	}

	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.col-action {
		width: 2.5rem;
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
		color: var(--pico-del-color);
	}

	footer {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
	}

	/* Pico stretches submit buttons to full width. */
	footer button {
		width: auto;
		margin: 0;
	}

	.error-message {
		color: var(--pico-del-color);
		margin: 0.5rem 0 0;
	}
</style>
