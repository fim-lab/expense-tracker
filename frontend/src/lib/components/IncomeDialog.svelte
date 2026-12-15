<script lang="ts">
	import { untrack } from 'svelte';
	import type { Budget, Frequency, Income, Wallet } from '$lib/types';
	import { FREQUENCIES, QUARTERLY_CYCLES, YEARLY_MONTHS, normalizeDueMonth } from '$lib/recurrence';
	import { formatCurrency } from '$lib/utils';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The income to edit, or null to add a new one. */
		income: Income | null;
		budgets: Budget[];
		wallets: Wallet[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Income, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), income, budgets, wallets, onsaved }: Props = $props();

	/** One row of the share list; key keeps rows stable while editing. */
	interface ShareRow {
		key: number;
		budgetId: number;
		amount: number | null;
	}

	let dialog: HTMLDialogElement | undefined = $state();

	let description = $state('');
	let amount: number | null = $state(null);
	let frequency = $state<Frequency>('MONTHLY');
	let dueDay: number | null = $state(null);
	let dueMonth = $state(0);
	let walletId = $state(0);
	let shares: ShareRow[] = $state([]);
	let errorMessage = $state('');
	let saving = $state(false);
	let nextKey = 0;

	const isNew = $derived(income === null);
	const monthOptions = $derived(
		frequency === 'QUARTERLY' ? QUARTERLY_CYCLES : frequency === 'YEARLY' ? YEARLY_MONTHS : []
	);

	const toCents = (euros: number | null) => Math.round((euros ?? 0) * 100);
	const totalInCents = $derived(toCents(amount));
	const assignedInCents = $derived(shares.reduce((sum, s) => sum + toCents(s.amount), 0));
	/** Positive: money still to assign; negative: more assigned than the total. */
	const unassignedInCents = $derived(totalInCents - assignedInCents);

	// Hidden budgets are not offered, except those the income already uses.
	const usedBefore = $derived(new Set(income?.shares.map((s) => s.budgetId) ?? []));
	const visibleBudgets = $derived(budgets.filter((b) => b.visible || usedBefore.has(b.id)));

	/**
	 * Whether another row already uses the budget. Such budgets are disabled
	 * rather than left out: removing options from a bound <select> makes the
	 * browser drop its selection while the state keeps the old value.
	 */
	function takenByOtherRow(row: ShareRow, budget: Budget): boolean {
		return shares.some((s) => s !== row && s.budgetId === budget.id);
	}

	const canAddShare = $derived(shares.length < visibleBudgets.length);

	function addShare() {
		// A new row starts with whatever is still unassigned.
		const rest = unassignedInCents > 0 ? unassignedInCents / 100 : null;
		shares.push({ key: nextKey++, budgetId: 0, amount: rest });
	}

	function removeShare(row: ShareRow) {
		shares = shares.filter((s) => s !== row);
	}

	/** Puts the unassigned rest into this row (or takes the excess out of it). */
	function assignRest(row: ShareRow) {
		row.amount = Math.max(0, toCents(row.amount) + unassignedInCents) / 100;
	}

	// Keep the chosen month when switching frequency, starting from the
	// current month if there is none yet.
	function handleFrequencyChange() {
		dueMonth = normalizeDueMonth(frequency, dueMonth || new Date().getMonth() + 1);
	}

	function reset() {
		description = income?.description ?? '';
		amount = income ? income.amountInCents / 100 : null;
		frequency = income?.frequency ?? 'MONTHLY';
		dueDay = income?.dueDay ?? null;
		dueMonth = income?.dueMonth ?? 0;
		walletId = income?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		shares = income
			? income.shares.map((s) => ({
					key: nextKey++,
					budgetId: s.budgetId,
					amount: s.amountInCents / 100
				}))
			: [{ key: nextKey++, budgetId: 0, amount: null }];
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

		if (totalInCents <= 0) {
			errorMessage = 'Amount must be greater than zero.';
			return;
		}
		if (!dueDay || !Number.isInteger(dueDay) || dueDay < 1 || dueDay > 31) {
			errorMessage = 'Due day must be a whole number between 1 and 31.';
			return;
		}
		if (frequency !== 'MONTHLY' && !dueMonth) {
			errorMessage = 'Please select the month the income is due in.';
			return;
		}
		if (!walletId) {
			errorMessage = 'Please select an account.';
			return;
		}
		if (shares.length === 0) {
			errorMessage = 'Please add at least one budget.';
			return;
		}
		if (shares.some((s) => !s.budgetId)) {
			errorMessage = 'Please select a budget for every share.';
			return;
		}
		if (shares.some((s) => toCents(s.amount) <= 0)) {
			errorMessage = 'Every share must be greater than zero.';
			return;
		}
		if (unassignedInCents !== 0) {
			errorMessage =
				unassignedInCents > 0
					? `${formatCurrency(unassignedInCents)} is not assigned to a budget yet.`
					: `The shares are ${formatCurrency(-unassignedInCents)} more than the amount.`;
			return;
		}

		// No nextDueDate: as for bills, the API derives or keeps it.
		const payload = {
			description: description.trim(),
			amountInCents: totalInCents,
			frequency,
			dueDay,
			dueMonth: normalizeDueMonth(frequency, dueMonth),
			walletId,
			shares: shares.map((s) => ({ budgetId: s.budgetId, amountInCents: toCents(s.amount) }))
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/incomes' : `/api/incomes/${income!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = `Could not save the income: ${await res.text()}`;
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="income-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="income-dialog-title">{isNew ? 'Add income' : 'Edit income'}</h3>
		</header>

		<form id="income-form" onsubmit={handleSubmit}>
			<label>
				Description
				<input
					type="text"
					bind:value={description}
					placeholder="Salary, rent received, ..."
					required
				/>
			</label>

			<div class="grid">
				<label>
					Amount (EUR)
					<input type="number" bind:value={amount} step="0.01" min="0.01" required />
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

			<div class="grid">
				<label>
					Frequency
					<select bind:value={frequency} onchange={handleFrequencyChange}>
						{#each FREQUENCIES as option (option.value)}
							<option value={option.value}>{option.label}</option>
						{/each}
					</select>
				</label>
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

			<fieldset class="shares">
				<legend>Split across budgets</legend>
				{#each shares as row, index (row.key)}
					<div class="share-row">
						<select bind:value={row.budgetId} aria-label={`Budget of share ${index + 1}`} required>
							<option value={0} disabled>Select budget</option>
							{#each visibleBudgets as budget (budget.id)}
								<option value={budget.id} disabled={takenByOtherRow(row, budget)}>
									{budget.name}
								</option>
							{/each}
						</select>
						<input
							type="number"
							bind:value={row.amount}
							step="0.01"
							min="0.01"
							placeholder="0,00"
							aria-label={`Amount of share ${index + 1}`}
							required
						/>
						<button
							type="button"
							class="secondary outline small"
							disabled={unassignedInCents === 0}
							title={unassignedInCents >= 0
								? 'Add the unassigned rest to this share'
								: 'Take the excess out of this share'}
							onclick={() => assignRest(row)}
						>
							Rest
						</button>
						<button
							type="button"
							class="icon-btn delete"
							aria-label={`Remove share ${index + 1}`}
							title="Remove"
							onclick={() => removeShare(row)}
						>
							<DeleteIcon />
						</button>
					</div>
				{/each}

				<div class="share-footer">
					<button
						type="button"
						class="secondary outline small"
						disabled={!canAddShare}
						onclick={addShare}
					>
						Add budget
					</button>
					<span
						class="unassigned"
						class:done={unassignedInCents === 0}
						class:over={unassignedInCents < 0}
						role="status"
					>
						{#if unassignedInCents === 0}
							All assigned
						{:else if unassignedInCents > 0}
							Unassigned <strong>{formatCurrency(unassignedInCents)}</strong>
						{:else}
							Over by <strong>{formatCurrency(-unassignedInCents)}</strong>
						{/if}
					</span>
				</div>
			</fieldset>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
			<button
				type="submit"
				form="income-form"
				disabled={saving || unassignedInCents !== 0}
				title={unassignedInCents !== 0 ? 'Assign the whole amount to budgets first' : undefined}
				aria-busy={saving}
			>
				Save
			</button>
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

	.shares {
		margin-bottom: var(--pico-spacing);
	}

	.share-row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 8rem auto auto;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.5rem;
	}

	.share-row select,
	.share-row input {
		margin: 0;
	}

	.share-row input {
		text-align: right;
	}

	button.small {
		width: auto;
		margin: 0;
		padding: 0.2rem 0.6rem;
		font-size: 0.8125rem;
	}

	.share-footer {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}

	.unassigned {
		color: var(--pico-del-color);
		font-variant-numeric: tabular-nums;
	}

	.unassigned.done {
		color: var(--pico-ins-color);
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

	.icon-btn.delete:hover {
		color: var(--pico-del-color);
	}

	.error-message {
		color: var(--pico-del-color);
		margin-bottom: 0;
	}

	@media (max-width: 576px) {
		.share-row {
			grid-template-columns: minmax(0, 1fr) 6.5rem auto;
		}

		/* The rest button is a convenience; keep the row on one line. */
		.share-row button.small {
			display: none;
		}
	}
</style>
