<script lang="ts">
	import { untrack } from 'svelte';
	import type { Budget, Transaction, TransactionType, Wallet } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The id of the transaction to edit, or null to add a new one. */
		transactionId: number | null;
		budgets: Budget[];
		wallets: Wallet[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), transactionId, budgets, wallets, onsaved }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	// The transaction being edited, loaded when the dialog opens: the list rows
	// only carry wallet and budget names, not their ids.
	let existing: Transaction | null = $state(null);

	let date = $state('');
	let type = $state<TransactionType>('EXPENSE');
	let description = $state('');
	let amount: number | null = $state(null);
	let budgetId = $state(0);
	let walletId = $state(0);
	let isDebt = $state(false);
	let isShared = $state(false);
	let shareAmount: number | null = $state(null);
	let errorMessage = $state('');
	let loading = $state(false);
	let saving = $state(false);

	const isNew = $derived(transactionId === null);

	// Hidden budgets are not offered, except the one the transaction already uses.
	const budgetOptions = $derived(
		budgets.filter((b) => b.visible || (existing !== null && b.id === existing.budgetId))
	);

	function localToday(): string {
		const now = new Date();
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
	}

	function fill(tx: Transaction | null) {
		existing = tx;
		date = tx ? new Date(tx.date).toISOString().split('T')[0] : localToday();
		type = tx?.type ?? 'EXPENSE';
		description = tx?.description ?? '';
		amount = tx ? tx.amountInCents / 100 : null;
		budgetId = tx?.budgetId ?? 0;
		walletId = tx?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		isDebt = tx?.isDebt ?? false;
		isShared = false;
		shareAmount = null;
	}

	async function reset() {
		errorMessage = '';
		saving = false;
		fill(null);
		if (transactionId === null) return;

		const id = transactionId;
		loading = true;
		try {
			const res = await fetch(`/api/transactions/${id}`);
			if (!res.ok) {
				errorMessage = `Could not load the transaction: ${await res.text()}`;
				return;
			}
			// The dialog may have been closed or reopened for another row meanwhile.
			if (open && transactionId === id) fill(await res.json());
		} finally {
			loading = false;
		}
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

	function toggleShared() {
		// Splitting an expense means the other person owes their part back.
		if (isShared && shareAmount === null && amount) shareAmount = -amount;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';

		const amountInCents = Math.round((amount ?? 0) * 100);
		const shareInCents = isShared ? Math.round((shareAmount ?? 0) * 100) : null;

		if (amountInCents <= 0) {
			errorMessage = 'Amount must be greater than zero.';
			return;
		}
		if (!walletId) {
			errorMessage = 'Please select an account.';
			return;
		}
		if (!isDebt && !budgetId) {
			errorMessage = 'Please select a budget.';
			return;
		}
		if (isShared && shareInCents === 0) {
			errorMessage = 'Share cannot be zero.';
			return;
		}

		const common = {
			date: new Date(date).toISOString(),
			description: description.trim(),
			amountInCents,
			walletId,
			budgetId: isDebt ? null : budgetId,
			type
		};
		// Debt, pending and tags are kept by the backend when left out of an update.
		const payload = isNew
			? { ...common, isPending: false, isDebt, tags: [], shareInCents }
			: common;

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/transactions' : `/api/transactions/${transactionId}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = `Could not save the transaction: ${await res.text()}`;
				return;
			}
			await onsaved(isNew);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="transaction-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="transaction-dialog-title">{isNew ? 'Add transaction' : 'Edit transaction'}</h3>
		</header>

		<form id="transaction-form" onsubmit={handleSubmit} aria-busy={loading}>
			<fieldset disabled={loading}>
				<label>
					Description
					<input type="text" bind:value={description} placeholder="Grocery shopping..." required />
				</label>

				<div class="grid">
					<label>
						Amount (EUR)
						<input type="number" bind:value={amount} step="0.01" min="0.01" required />
					</label>
					<label>
						Type
						<select bind:value={type}>
							<option value="EXPENSE">Expense</option>
							<option value="INCOME">Income</option>
						</select>
					</label>
					<label>
						Date
						<input type="date" bind:value={date} required />
					</label>
				</div>

				<div class="grid">
					<label>
						Budget
						<select bind:value={budgetId} disabled={isDebt} required={!isDebt}>
							<option value={0} disabled>{isDebt ? 'None (debt)' : 'Select budget'}</option>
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

				<div class="toggle-row">
					<label title={isNew ? undefined : 'Cannot be changed after saving'}>
						<input type="checkbox" bind:checked={isDebt} disabled={!isNew} />
						Debt
					</label>
					{#if isNew}
						<label>
							<input type="checkbox" bind:checked={isShared} onchange={toggleShared} />
							Shared
						</label>
						{#if isShared}
							<div class="share-input">
								<input
									type="number"
									step="0.01"
									bind:value={shareAmount}
									aria-label="Share (EUR)"
									placeholder="Share (EUR)"
								/>
								<button
									type="button"
									class="secondary outline"
									title="Switch sign"
									aria-label="Switch sign"
									onclick={() => (shareAmount = -(shareAmount ?? 0))}
								>
									±
								</button>
							</div>
						{/if}
					{/if}
				</div>
			</fieldset>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
			<button type="submit" form="transaction-form" disabled={saving || loading} aria-busy={saving}>
				Save
			</button>
		</footer>
	</article>
</dialog>

<style>
	fieldset {
		margin: 0;
		padding: 0;
		border: none;
	}

	.toggle-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1.5rem;
		min-height: 2.75rem;
	}

	.toggle-row label {
		margin: 0;
		white-space: nowrap;
	}

	.share-input {
		display: flex;
		gap: 0.5rem;
		flex: 1 1 10rem;
		max-width: 14rem;
	}

	.share-input input,
	.share-input button {
		margin: 0;
	}

	.share-input button {
		flex-shrink: 0;
		width: 2.5rem;
		padding: 0;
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
		margin-bottom: 0;
	}
</style>
