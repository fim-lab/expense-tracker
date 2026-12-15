<script lang="ts">
	import { untrack } from 'svelte';
	import type { Bill, BillFrequency, Budget, Wallet } from '$lib/types';
	import { FREQUENCIES, QUARTERLY_CYCLES, YEARLY_MONTHS, normalizeDueMonth } from '$lib/bills';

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

	let description = $state('');
	let amount: number | null = $state(null);
	let frequency = $state<BillFrequency>('MONTHLY');
	let dueDay: number | null = $state(null);
	let dueMonth = $state(0);
	let budgetId = $state(0);
	let walletId = $state(0);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(bill === null);
	const monthOptions = $derived(
		frequency === 'QUARTERLY' ? QUARTERLY_CYCLES : frequency === 'YEARLY' ? YEARLY_MONTHS : []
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
			errorMessage = 'Amount must be greater than zero.';
			return;
		}
		if (!dueDay || !Number.isInteger(dueDay) || dueDay < 1 || dueDay > 31) {
			errorMessage = 'Due day must be a whole number between 1 and 31.';
			return;
		}
		if (frequency !== 'MONTHLY' && !dueMonth) {
			errorMessage = 'Please select the month the bill is due in.';
			return;
		}
		if (!budgetId || !walletId) {
			errorMessage = 'Please select a budget and an account.';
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
				errorMessage = `Could not save the bill: ${await res.text()}`;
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
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="bill-dialog-title">{isNew ? 'Add bill' : 'Edit bill'}</h3>
		</header>

		<form id="bill-form" onsubmit={handleSubmit}>
			<label>
				Description
				<input type="text" bind:value={description} placeholder="Rent, phone, ..." required />
			</label>

			<div class="grid">
				<label>
					Amount (EUR)
					<input type="number" bind:value={amount} step="0.01" min="0.01" required />
				</label>
				<label>
					Frequency
					<select bind:value={frequency} onchange={handleFrequencyChange}>
						{#each FREQUENCIES as option (option.value)}
							<option value={option.value}>{option.label}</option>
						{/each}
					</select>
				</label>
			</div>

			<div class="grid">
				{#if frequency !== 'MONTHLY'}
					<label>
						{frequency === 'QUARTERLY' ? 'Due in' : 'Due month'}
						<select bind:value={dueMonth} required>
							<option value={0} disabled>Select month</option>
							{#each monthOptions as option (option.value)}
								<option value={option.value}>{option.label}</option>
							{/each}
						</select>
					</label>
				{/if}
				<label>
					Due day
					<input type="number" bind:value={dueDay} min="1" max="31" step="1" required />
				</label>
			</div>

			<div class="grid">
				<label>
					Budget
					<select bind:value={budgetId} required>
						<option value={0} disabled>Select budget</option>
						{#each budgetOptions as budget (budget.id)}
							<option value={budget.id}>{budget.name}</option>
						{/each}
					</select>
				</label>
				<label>
					Account
					<select bind:value={walletId} required>
						<option value={0} disabled>Select account</option>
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
			<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
			<button type="submit" form="bill-form" disabled={saving} aria-busy={saving}>Save</button>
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
