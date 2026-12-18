<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { tick, untrack } from 'svelte';
	import type { Bill, Budget, Frequency, Wallet } from '$lib/types';
	import {
		FREQUENCIES,
		frequencyLabel,
		normalizeDueMonth,
		quarterlyCycles,
		yearlyMonths
	} from '$lib/recurrence';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The bill to edit, or null to add a new one. */
		bill: Bill | null;
		budgets: Budget[];
		wallets: Wallet[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Bill, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), bill, budgets, wallets, onsaved }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let amountInput: HTMLInputElement | undefined = $state();

	let description = $state('');
	let amount: number | null = $state(null);
	let frequency = $state<Frequency>('MONTHLY');
	let dueDay: number | null = $state(null);
	let dueMonth = $state(0);
	let budgetId = $state(0);
	let walletId = $state(0);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(bill === null);
	const monthOptions = $derived(
		frequency === 'QUARTERLY' ? quarterlyCycles() : frequency === 'YEARLY' ? yearlyMonths() : []
	);

	// Keep the chosen month when switching frequency, starting from the
	// current month if there is none yet.
	function handleFrequencyChange() {
		dueMonth = normalizeDueMonth(frequency, dueMonth || new Date().getMonth() + 1);
	}

	// Hidden budgets are not offered, except the one the bill already uses.
	const budgetOptions = $derived(budgets.filter((b) => b.visible || b.id === bill?.budgetId));

	function reset() {
		description = bill?.description ?? '';
		amount = bill ? bill.amountInCents / 100 : null;
		frequency = bill?.frequency ?? 'MONTHLY';
		dueDay = bill?.dueDay ?? null;
		dueMonth = bill?.dueMonth ?? 0;
		budgetId = bill?.budgetId ?? 0;
		walletId = bill?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		errorMessage = '';
		saving = false;
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(reset);
			dialog.showModal();
			// Amounts change from month to month: when editing, select the amount
			// so a new one can be typed right away.
			if (bill) {
				tick().then(() => {
					amountInput?.focus();
					amountInput?.select();
				});
			}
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

		const amountInCents = Math.round((amount ?? 0) * 100);
		if (amountInCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}
		if (!dueDay || !Number.isInteger(dueDay) || dueDay < 1 || dueDay > 31) {
			errorMessage = t().common.dueDayInvalid;
			return;
		}
		if (frequency !== 'MONTHLY' && !dueMonth) {
			errorMessage = t().bills.selectMonthError;
			return;
		}
		if (!budgetId || !walletId) {
			errorMessage = t().common.selectBudgetAndAccount;
			return;
		}

		// No nextDueDate: a new bill starts at its next due date from today, an
		// edited one stays in the month it is due in or moves to the next month
		// that fits a changed frequency or due month.
		const payload = {
			description: description.trim(),
			amountInCents,
			frequency,
			dueDay,
			dueMonth: normalizeDueMonth(frequency, dueMonth),
			budgetId,
			walletId
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/bills' : `/api/bills/${bill!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().bills.saveFailed(await res.text());
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="bill-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="bill-dialog-title">{isNew ? t().bills.add : t().bills.edit}</h3>
		</header>

		<form id="bill-form" onsubmit={handleSubmit}>
			<label>
				{t().common.description}
				<input
					type="text"
					bind:value={description}
					placeholder={t().bills.descriptionPlaceholder}
					required
				/>
			</label>

			<div class="grid">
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
				<label>
					{t().common.frequency}
					<select bind:value={frequency} onchange={handleFrequencyChange}>
						{#each FREQUENCIES as option (option.value)}
							<option value={option.value}>{frequencyLabel(option.value)}</option>
						{/each}
					</select>
				</label>
			</div>

			<div class="grid">
				{#if frequency !== 'MONTHLY'}
					<label>
						{frequency === 'QUARTERLY' ? t().common.dueIn : t().common.dueMonth}
						<select bind:value={dueMonth} required>
							<option value={0} disabled>{t().common.selectMonth}</option>
							{#each monthOptions as option (option.value)}
								<option value={option.value}>{option.label}</option>
							{/each}
						</select>
					</label>
				{/if}
				<label>
					{t().common.dueDay}
					<input type="number" bind:value={dueDay} min="1" max="31" step="1" required />
				</label>
			</div>

			<div class="grid">
				<label>
					{t().common.budget}
					<select bind:value={budgetId} required>
						<option value={0} disabled>{t().common.selectBudget}</option>
						{#each budgetOptions as budget (budget.id)}
							<option value={budget.id}>{budget.name}</option>
						{/each}
					</select>
				</label>
				<label>
					{t().common.account}
					<select bind:value={walletId} required>
						<option value={0} disabled>{t().common.selectAccount}</option>
						{#each wallets as wallet (wallet.id)}
							<option value={wallet.id}>{wallet.name}</option>
						{/each}
					</select>
				</label>
			</div>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="bill-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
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
		margin-bottom: 0;
	}
</style>
