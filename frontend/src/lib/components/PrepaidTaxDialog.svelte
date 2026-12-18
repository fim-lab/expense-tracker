<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { formatDay, localToday } from '$lib/recurrence';
	import { formatCurrency } from '$lib/utils';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import type { Position } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		depotId: number;
		/** The position the tax was paid on; kept current by the page after reloads. */
		position: Position | null;
		walletName: string;
		budgetName: string;
		/** Called after a payment was added or deleted, to reload the portfolio. */
		onchanged: () => Promise<void> | void;
	}

	let {
		open = $bindable(),
		depotId,
		position,
		walletName,
		budgetName,
		onchanged
	}: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let amount: number | null = $state(null);
	let date = $state('');
	let errorMessage = $state('');
	let saving = $state(false);

	const paidSoFar = $derived(position?.paidTaxInCents ?? 0);
	const amountInCents = $derived(
		amount === null || String(amount) === '' ? 0 : Math.round(Number(amount) * 100)
	);
	const payments = $derived(position?.prepaidTaxes ?? []);
	const paymentSum = $derived(payments.reduce((sum, p) => sum + p.amountInCents, 0));

	function reset() {
		amount = null;
		date = localToday();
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

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!position) return;
		errorMessage = '';
		if (amountInCents <= 0) {
			errorMessage = t().depot.taxAmountInvalid;
			return;
		}

		saving = true;
		try {
			const res = await fetch(`/api/depots/${depotId}/prepaid-taxes`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					stockId: position.stockId,
					amountInCents,
					date: `${date}T12:00:00Z`
				})
			});
			if (!res.ok) {
				errorMessage = t().depot.taxSaveFailed(await res.text());
				return;
			}
			await onchanged();
			close();
		} finally {
			saving = false;
		}
	}

	async function deletePayment(id: number) {
		if (!confirm(t().depot.taxDeleteConfirm)) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/prepaid-taxes/${id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().depot.taxDeleteFailed(await res.text());
				return;
			}
			await onchanged();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="prepaid-tax-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="prepaid-tax-dialog-title">{t().depot.prepaidTaxTitle(position?.wkn ?? '')}</h3>
		</header>

		<p class="muted">{t().depot.prepaidTaxIntro}</p>

		<form id="prepaid-tax-form" onsubmit={handleSubmit}>
			<div class="grid">
				<label>
					{t().depot.additionalTax}
					<!-- svelte-ignore a11y_autofocus -->
					<input type="number" bind:value={amount} step="0.01" min="0.01" required autofocus />
				</label>
				<label>
					{t().common.date}
					<input type="date" bind:value={date} required />
				</label>
			</div>

			<dl class="sum">
				<dt>{t().depot.paidSoFar}</dt>
				<dd>{formatCurrency(paidSoFar)}</dd>
				<dt>+ {t().depot.additional}</dt>
				<dd>{formatCurrency(amountInCents)}</dd>
				<dt class="total">{t().depot.newPaidTotal}</dt>
				<dd class="total">{formatCurrency(paidSoFar + amountInCents)}</dd>
			</dl>
			<small class="muted">{t().depot.bookedOn(walletName, budgetName)}</small>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		{#if payments.length > 0}
			<details>
				<summary>{t().depot.paymentHistory} ({payments.length})</summary>
				<table>
					<tbody>
						{#each payments as payment (payment.id)}
							{@const day = formatDay(payment.date.slice(0, 10), 'numeric')}
							<tr>
								<td>{day}</td>
								<td class="num">{formatCurrency(payment.amountInCents)}</td>
								<td class="col-action">
									<button
										type="button"
										class="icon-btn"
										aria-label={t().depot.deletePayment(day)}
										title={t().common.delete}
										disabled={saving}
										onclick={() => deletePayment(payment.id)}
									>
										<DeleteIcon />
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
				{#if paymentSum !== paidSoFar}
					<small class="muted">{t().depot.partlyUsedBySells}</small>
				{/if}
			</details>
		{/if}

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="prepaid-tax-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.muted {
		color: var(--pico-muted-color);
	}

	.sum {
		display: grid;
		grid-template-columns: 1fr auto;
		/* No column gap, so the line above the total runs through. */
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

	.sum .total {
		padding-top: 0.25rem;
		border-top: 1px solid var(--pico-muted-border-color);
		color: var(--pico-color);
		font-weight: 700;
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
