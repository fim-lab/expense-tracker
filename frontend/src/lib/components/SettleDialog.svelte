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
		/** The shared debt to settle, or a loan to pay back early, with an open balance. */
		debt: Debt | null;
		/** The account the money moves on. */
		walletName: string;
		/** Called after the amount was booked, before the dialog closes; raised
		 * tells that it was added to the balance instead of settling it. */
		onsettled: (debt: Debt, amountInCents: number, raised: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), debt, walletName, onsettled }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let amountInput: HTMLInputElement | undefined = $state();

	let paidBy = $state<'ME' | 'PARTNER'>('PARTNER');
	let amount: number | null = $state(null);
	let errorMessage = $state('');
	let saving = $state(false);

	const amountInCents = $derived(Math.round((amount ?? 0) * 100));
	const paidByMe = $derived(paidBy === 'ME');
	/** Whoever is owed the balance pays: more is lent instead of settled. */
	const raises = $derived(paidByMe === (debt?.direction === 'OWED_TO_ME'));
	const isLoan = $derived(debt?.isLoan ?? false);
	const before = $derived(debt ? debtNet(debt) : 0);
	const after = $derived(paidByMe ? before + amountInCents : before - amountInCents);

	/** The whole balance when settling; new money and extra repayments have no default. */
	function presetAmount() {
		amount = debt && !raises && !debt.isLoan ? debt.amountInCents / 100 : null;
		// Selected, so another amount can be typed right away.
		tick().then(() => {
			amountInput?.focus();
			amountInput?.select();
		});
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(() => {
				paidBy = debt?.direction === 'OWED_BY_ME' ? 'ME' : 'PARTNER';
				presetAmount();
				errorMessage = '';
				saving = false;
			});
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
		errorMessage = '';
		if (!debt) return;
		if (amountInCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}

		if (isLoan && amountInCents > debt.amountInCents) {
			errorMessage = t().loans.extraRepaymentTooHigh(formatCurrency(debt.amountInCents));
			return;
		}

		saving = true;
		try {
			const res = await fetch(`/api/debts/${debt.id}/settle`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ amountInCents, paidByMe })
			});
			if (!res.ok) {
				errorMessage = t().debts.settleFailed(debt.description, await res.text());
				return;
			}
			await onsettled(debt, amountInCents, raises);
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
			<h3 id="settle-dialog-title">
				{isLoan
					? t().loans.extraRepaymentFor(debt?.description ?? '')
					: t().debts.settleUpName(debt?.description ?? '')}
			</h3>
		</header>

		<form id="settle-form" onsubmit={handleSubmit}>
			{#if !isLoan}
				<fieldset class="paid-by">
					<legend class="visually-hidden">{t().debts.whoPaid}</legend>
					<label>
						<input
							type="radio"
							name="settle-paid-by"
							bind:group={paidBy}
							value="ME"
							onchange={presetAmount}
						/>
						{t().debts.iPaid}
					</label>
					<label>
						<input
							type="radio"
							name="settle-paid-by"
							bind:group={paidBy}
							value="PARTNER"
							onchange={presetAmount}
						/>
						{t().debts.iReceived}
					</label>
				</fieldset>
			{/if}
			<label>
				{t().common.amountEur}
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
					{paidByMe
						? t().debts.takenOut(formatCurrency(amountInCents), walletName)
						: t().debts.goesInto(formatCurrency(amountInCents), walletName)}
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
				>{raises || isLoan ? t().common.save : t().debts.settleUpTitle}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.paid-by {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 1.5rem;
	}

	.paid-by label {
		margin: 0;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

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
