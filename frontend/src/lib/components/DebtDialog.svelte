<script lang="ts">
	import { untrack } from 'svelte';
	import type { Debt, DebtDirection, Wallet } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The debt to edit, or null to add a new one. */
		debt: Debt | null;
		wallets: Wallet[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Debt, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), debt, wallets, onsaved }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let description = $state('');
	let amount: number | null = $state(null);
	let direction = $state<DebtDirection>('OWED_TO_ME');
	let walletId = $state(0);
	let dueDate = $state('');
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(debt === null);

	function reset() {
		description = debt?.description ?? '';
		amount = debt ? debt.amountInCents / 100 : null;
		direction = debt?.direction ?? 'OWED_TO_ME';
		walletId = debt?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		dueDate = debt?.dueDate ? debt.dueDate.slice(0, 10) : '';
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
		if (!walletId) {
			errorMessage = 'Please select an account.';
			return;
		}

		const payload = {
			description: description.trim(),
			amountInCents,
			direction,
			walletId,
			// A calendar date: the API pins it to 12:00 UTC.
			dueDate: dueDate ? `${dueDate}T12:00:00Z` : null
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/debts' : `/api/debts/${debt!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = `Could not save the debt: ${await res.text()}`;
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="debt-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="debt-dialog-title">{isNew ? 'Add debt' : 'Edit debt'}</h3>
		</header>

		<form id="debt-form" onsubmit={handleSubmit}>
			<fieldset class="direction">
				<legend>Direction</legend>
				<label>
					<input type="radio" bind:group={direction} value="OWED_TO_ME" />
					I lent money <span class="hint">(owed to me)</span>
				</label>
				<label>
					<input type="radio" bind:group={direction} value="OWED_BY_ME" />
					I borrowed money <span class="hint">(I owe)</span>
				</label>
			</fieldset>

			<label>
				Description
				<input
					type="text"
					bind:value={description}
					placeholder="Who and what for, e.g. Julia, concert tickets"
					required
				/>
			</label>

			<div class="grid">
				<label>
					Amount (EUR)
					<input type="number" bind:value={amount} step="0.01" min="0.01" required />
				</label>
				<label>
					Due date <small>(optional)</small>
					<input type="date" bind:value={dueDate} />
				</label>
			</div>

			<label>
				{direction === 'OWED_TO_ME' ? 'Paid from account' : 'Paid into account'}
				<select bind:value={walletId} required>
					<option value={0} disabled>Select account</option>
					{#each wallets as wallet (wallet.id)}
						<option value={wallet.id}>{wallet.name}</option>
					{/each}
				</select>
				<small>
					{direction === 'OWED_TO_ME'
						? 'The amount is taken from this account until the debt is settled.'
						: 'The amount is added to this account until the debt is settled.'}
				</small>
			</label>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
			<button type="submit" form="debt-form" disabled={saving} aria-busy={saving}>Save</button>
		</footer>
	</article>
</dialog>

<style>
	.direction {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 1.5rem;
	}

	.direction legend {
		width: 100%;
	}

	.direction label {
		margin: 0;
	}

	.direction .hint {
		color: var(--pico-muted-color);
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
