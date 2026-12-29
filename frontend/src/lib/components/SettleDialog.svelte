<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { tick, untrack } from 'svelte';
	import { balanceLabel } from '$lib/balanceLabel';
	import { debtNet } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import type { Debt } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The shared debt to settle, with an open balance. */
		debt: Debt | null;
		/** The account the money moves on. */
		walletName: string;
		/** Called after the amount was settled, before the dialog closes. */
		onsettled: (debt: Debt, amountInCents: number) => Promise<void> | void;
	}

	let { open = $bindable(), debt, walletName, onsettled }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let amountInput: HTMLInputElement | undefined = $state();

	let amount: number | null = $state(null);
	let errorMessage = $state('');
	let saving = $state(false);

	const amountInCents = $derived(Math.round((amount ?? 0) * 100));
	const owedToMe = $derived(debt?.direction === 'OWED_TO_ME');
	const before = $derived(debt ? debtNet(debt) : 0);
	const after = $derived(owedToMe ? before - amountInCents : before + amountInCents);

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(() => {
				amount = debt ? debt.amountInCents / 100 : null;
				errorMessage = '';
				saving = false;
			});
			dialog.showModal();
			// Selected, so another amount can be typed right away.
			tick().then(() => {
				amountInput?.focus();
				amountInput?.select();
			});
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	function close() {
		open = false;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';
		if (!debt) return;
		if (amountInCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}

		saving = true;
		try {
			const res = await fetch(`/api/debts/${debt.id}/settle`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ amountInCents })
			});
			if (!res.ok) {
				errorMessage = t().debts.settleFailed(debt.description, await res.text());
				return;
			}
			await onsettled(debt, amountInCents);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="settle-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="settle-dialog-title">{t().debts.settleUpName(debt?.description ?? '')}</h3>
		</header>

		<form id="settle-form" onsubmit={handleSubmit}>
			<label>
				{owedToMe ? t().debts.amountReceived : t().debts.amountPaidBack}
				<input
					type="number"
					bind:this={amountInput}
					bind:value={amount}
					step="0.01"
					min="0.01"
					required
				/>
			</label>
			{#if amountInCents > 0}
				<p class="preview">
					{owedToMe
						? t().debts.goesBack(formatCurrency(amountInCents), walletName)
						: t().debts.takenOut(formatCurrency(amountInCents), walletName)}
					<br />
					{balanceLabel(before)} → {balanceLabel(after)}
				</p>
			{/if}

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="settle-form" disabled={saving} aria-busy={saving}
				>{t().debts.settleUpTitle}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.preview {
		margin-bottom: 0;
		color: var(--pico-muted-color);
		font-size: 0.875rem;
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
		margin: 0.5rem 0 0;
		color: var(--pico-del-color);
	}
</style>
