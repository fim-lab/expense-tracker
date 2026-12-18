<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import type { Budget, Frequency, Goal, Income, Wallet } from '$lib/types';
	import { budgetKey, goalKey, parseTargetKey, targetKey, type TargetKey } from '$lib/goals';
	import {
		FREQUENCIES,
		frequencyLabel,
		normalizeDueMonth,
		quarterlyCycles,
		yearlyMonths
	} from '$lib/recurrence';
	import { formatCurrency } from '$lib/utils';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The income to edit, or null to add a new one. */
		income: Income | null;
		budgets: Budget[];
		/** Savings goals a share can pay into instead of a budget. */
		goals?: Goal[];
		wallets: Wallet[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Income, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), income, budgets, goals = [], wallets, onsaved }: Props = $props();

	/** One row of the share list; key keeps rows stable while editing. */
	interface ShareRow {
		key: number;
		/** The budget or goal, "b:<id>" / "g:<id>", or "" before one is chosen. */
		target: TargetKey;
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
		frequency === 'QUARTERLY' ? quarterlyCycles() : frequency === 'YEARLY' ? yearlyMonths() : []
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
	 * Whether another row already uses the budget or goal. Such options are
	 * disabled rather than left out: removing options from a bound <select>
	 * makes the browser drop its selection while the state keeps the old value.
	 */
	function takenByOtherRow(row: ShareRow, key: TargetKey): boolean {
		return shares.some((s) => s !== row && s.target === key);
	}

	const canAddShare = $derived(shares.length < visibleBudgets.length + goals.length);

	function addShare() {
		// A new row starts with whatever is still unassigned.
		const rest = unassignedInCents > 0 ? unassignedInCents / 100 : null;
		shares.push({ key: nextKey++, target: '', amount: rest });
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
					target: targetKey(s.budgetId, s.goalId),
					amount: s.amountInCents / 100
				}))
			: [{ key: nextKey++, target: '', amount: null }];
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
			errorMessage = t().common.amountPositive;
			return;
		}
		if (!dueDay || !Number.isInteger(dueDay) || dueDay < 1 || dueDay > 31) {
			errorMessage = t().common.dueDayInvalid;
			return;
		}
		if (frequency !== 'MONTHLY' && !dueMonth) {
			errorMessage = t().income.selectMonthError;
			return;
		}
		if (!walletId) {
			errorMessage = t().common.selectAccountError;
			return;
		}
		if (shares.length === 0) {
			errorMessage = t().income.noShares;
			return;
		}
		if (shares.some((s) => !s.target)) {
			errorMessage = t().income.shareBudgetMissing;
			return;
		}
		if (shares.some((s) => toCents(s.amount) <= 0)) {
			errorMessage = t().income.sharePositive;
			return;
		}
		if (unassignedInCents !== 0) {
			errorMessage =
				unassignedInCents > 0
					? t().income.unassignedError(formatCurrency(unassignedInCents))
					: t().income.overError(formatCurrency(-unassignedInCents));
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
			shares: shares.map((s) => {
				const { budgetId, goalId } = parseTargetKey(s.target);
				return { budgetId: budgetId ?? 0, goalId: goalId ?? 0, amountInCents: toCents(s.amount) };
			})
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/incomes' : `/api/incomes/${income!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().income.saveFailed(await res.text());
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
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="income-dialog-title">{isNew ? t().income.add : t().income.edit}</h3>
		</header>

		<form id="income-form" onsubmit={handleSubmit}>
			<label>
				{t().common.description}
				<input
					type="text"
					bind:value={description}
					placeholder={t().income.descriptionPlaceholder}
					required
				/>
			</label>

			<div class="grid">
				<label>
					{t().common.amountEur}
					<input type="number" bind:value={amount} step="0.01" min="0.01" required />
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

			<div class="grid">
				<label>
					{t().common.frequency}
					<select bind:value={frequency} onchange={handleFrequencyChange}>
						{#each FREQUENCIES as option (option.value)}
							<option value={option.value}>{frequencyLabel(option.value)}</option>
						{/each}
					</select>
				</label>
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

			<fieldset class="shares">
				<legend>{t().income.split}</legend>
				{#each shares as row, index (row.key)}
					<div class="share-row">
						<select bind:value={row.target} aria-label={t().income.shareBudget(index + 1)} required>
							<option value="" disabled>
								{goals.length > 0 ? t().income.selectTarget : t().common.selectBudget}
							</option>
							{#snippet budgetOptions()}
								{#each visibleBudgets as budget (budget.id)}
									<option
										value={budgetKey(budget.id)}
										disabled={takenByOtherRow(row, budgetKey(budget.id))}
									>
										{budget.name}
									</option>
								{/each}
							{/snippet}
							{#if goals.length > 0}
								<optgroup label={t().transfer.budgetsGroup}>
									{@render budgetOptions()}
								</optgroup>
								<optgroup label={t().transfer.goalsGroup}>
									{#each goals as goal (goal.id)}
										<option
											value={goalKey(goal.id)}
											disabled={takenByOtherRow(row, goalKey(goal.id))}
										>
											{goal.name}
										</option>
									{/each}
								</optgroup>
							{:else}
								{@render budgetOptions()}
							{/if}
						</select>
						<input
							type="number"
							bind:value={row.amount}
							step="0.01"
							min="0.01"
							placeholder="0,00"
							aria-label={t().income.shareAmount(index + 1)}
							required
						/>
						<button
							type="button"
							class="secondary outline small"
							disabled={unassignedInCents === 0}
							title={unassignedInCents >= 0 ? t().income.restAdd : t().income.restTake}
							onclick={() => assignRest(row)}
						>
							{t().income.rest}
						</button>
						<button
							type="button"
							class="icon-btn delete"
							aria-label={t().income.removeShare(index + 1)}
							title={t().income.remove}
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
						{t().income.addShare}
					</button>
					<span
						class="unassigned"
						class:done={unassignedInCents === 0}
						class:over={unassignedInCents < 0}
						role="status"
					>
						{#if unassignedInCents === 0}
							{t().income.allAssigned}
						{:else if unassignedInCents > 0}
							{t().income.unassigned} <strong>{formatCurrency(unassignedInCents)}</strong>
						{:else}
							{t().income.overBy} <strong>{formatCurrency(-unassignedInCents)}</strong>
						{/if}
					</span>
				</div>
			</fieldset>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button
				type="submit"
				form="income-form"
				disabled={saving || unassignedInCents !== 0}
				title={unassignedInCents !== 0 ? t().income.assignFirst : undefined}
				aria-busy={saving}
			>
				{t().common.save}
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
