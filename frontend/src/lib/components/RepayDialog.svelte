<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { balanceLabel } from '$lib/balanceLabel';
	import { debtNet } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import type { Budget, Debt } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The loan to pay back early. */
		debt: Debt;
		budgets: Budget[];
		/** The account the money is taken from. */
		walletName: string;
		/** Called after the repayment was booked, before the dialog closes. */
		onrepaid: (amountInCents: number) => Promise<void> | void;
	}

	let { open = $bindable(), debt, budgets, walletName, onrepaid }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let amount: number | null = $state(null);
	let budgetId = $state(0);
	let errorMessage = $state('');
	let saving = $state(false);

	const amountInCents = $derived(Math.round((amount ?? 0) * 100));
	const budgetOptions = $derived(
		budgets.filter((b) => b.visible || b.id === debt.repaymentBudgetId)
	);

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(() => {
				amount = null;
				budgetId = debt.repaymentBudgetId ?? 0;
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
		if (amountInCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}
		if (amountInCents > debt.amountInCents) {
			errorMessage = t().loans.extraRepaymentTooHigh(formatCurrency(debt.amountInCents));
			return;
		}

		saving = true;
		try {
			const res = await fetch(`/api/debts/${debt.id}/repay`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					amountInCents,
					budgetId,
					description: t().loans.repaymentName(debt.description)
				})
			});
			if (!res.ok) {
				errorMessage = t().debts.saveFailed(await res.text());
				return;
			}
			await onrepaid(amountInCents);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="repay-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="repay-dialog-title">{t().loans.extraRepaymentFor(debt.description)}</h3>
		</header>

		<form id="repay-form" onsubmit={handleSubmit}>
			<label>
				{t().common.amountEur}
				<input type="number" bind:value={amount} step="0.01" min="0.01" required />
			</label>
			<label>
				{t().common.budget}
				<!-- '' instead of 0 lets the browser ask for a choice. -->
				<select bind:value={() => budgetId || '', (id) => (budgetId = Number(id))} required>
					<option value="" disabled>{t().common.selectBudget}</option>
					{#each budgetOptions as budget (budget.id)}
						<option value={budget.id}>{budget.name}</option>
					{/each}
				</select>
			</label>
			{#if amountInCents > 0}
				<p class="preview">
					{t().debts.takenOut(formatCurrency(amountInCents), walletName)}
					<br />
					{balanceLabel(debtNet(debt))} → {balanceLabel(debtNet(debt) + amountInCents)}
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
			<button type="submit" form="repay-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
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
