<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { monthlyInterest } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import type { Budget, Debt, DebtDirection, Wallet } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The debt to edit, or null to add a new one. */
		debt: Debt | null;
		wallets: Wallet[];
		/** Interest and repayments of a loan are booked on them. */
		budgets: Budget[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Debt, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), debt, wallets, budgets, onsaved }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let description = $state('');
	let amount: number | null = $state(null);
	let direction = $state<DebtDirection>('OWED_TO_ME');
	let walletId = $state(0);
	let dueDate = $state('');
	let isShared = $state(false);
	let hasTerms = $state(false);
	let rate: number | null = $state(null);
	let installment: number | null = $state(null);
	let nextPaymentDate = $state('');
	let budgetId = $state(0);
	let repaymentBudgetId = $state(0);
	let outsideWallet = $state(true);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(debt === null);
	// Only the running balance of shared expenses can be even.
	const canBeZero = $derived(isShared || (debt?.linkedCount ?? 0) > 0);

	// Only money the user borrowed can have loan terms.
	const isLoan = $derived(hasTerms && direction === 'OWED_BY_ME' && !isShared);
	// Its payments could not be told from shared expenses otherwise.
	const mustStayLoan = $derived(debt !== null && debt.isLoan && debt.linkedCount > 0);
	const budgetOptions = $derived(
		budgets.filter((b) => b.visible || b.id === debt?.budgetId || b.id === debt?.repaymentBudgetId)
	);
	const amountInCents = $derived(Math.round((amount ?? 0) * 100));
	const rateBasisPoints = $derived(Math.round((rate ?? 0) * 100));
	const installmentInCents = $derived(Math.round((installment ?? 0) * 100));
	const firstInterest = $derived(monthlyInterest(amountInCents, rateBasisPoints));

	function reset() {
		description = debt?.description ?? '';
		amount = debt ? debt.amountInCents / 100 : null;
		direction = debt?.direction ?? 'OWED_TO_ME';
		walletId = debt?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		dueDate = debt?.dueDate ? debt.dueDate.slice(0, 10) : '';
		isShared = debt?.isShared ?? false;
		hasTerms = debt?.isLoan ?? false;
		rate = debt?.interestRateBasisPoints ? debt.interestRateBasisPoints / 100 : null;
		installment = debt?.installmentInCents ? debt.installmentInCents / 100 : null;
		nextPaymentDate = debt?.nextPaymentDate?.slice(0, 10) ?? '';
		budgetId = debt?.budgetId ?? 0;
		repaymentBudgetId = debt?.repaymentBudgetId ?? 0;
		// Most loans that are entered are already running, or paid a seller.
		outsideWallet = debt?.isLoan ? debt.outsideWallet : true;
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

		if (amountInCents < 0 || (amountInCents === 0 && !canBeZero)) {
			errorMessage = t().common.amountPositive;
			return;
		}
		if (!walletId) {
			errorMessage = t().common.selectAccountError;
			return;
		}

		if (isLoan && installmentInCents > 0 && installmentInCents < firstInterest) {
			errorMessage = t().loans.installmentTooLow(formatCurrency(firstInterest));
			return;
		}

		const paysMonthly = isLoan && installmentInCents > 0;
		// A payment due on the 31st may be next on the 28th: it only moves to
		// another day when the date was changed.
		const dateKept = nextPaymentDate === debt?.nextPaymentDate?.slice(0, 10);
		const payload = {
			description: description.trim(),
			amountInCents,
			direction,
			walletId,
			isShared,
			// A calendar date: the API pins it to 12:00 UTC.
			dueDate: dueDate ? `${dueDate}T12:00:00Z` : null,
			interestRateBasisPoints: isLoan ? rateBasisPoints : 0,
			installmentInCents: paysMonthly ? installmentInCents : 0,
			nextPaymentDate: paysMonthly ? `${nextPaymentDate}T12:00:00Z` : null,
			paymentDay: paysMonthly
				? dateKept
					? debt!.paymentDay
					: Number(nextPaymentDate.slice(8, 10))
				: 0,
			budgetId: paysMonthly && budgetId ? budgetId : null,
			repaymentBudgetId: paysMonthly && repaymentBudgetId ? repaymentBudgetId : null,
			outsideWallet: isLoan && outsideWallet
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/debts' : `/api/debts/${debt!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().debts.saveFailed(await res.text());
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
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="debt-dialog-title">{isNew ? t().debts.add : t().debts.edit}</h3>
		</header>

		<form id="debt-form" onsubmit={handleSubmit}>
			<fieldset class="direction">
				<legend>{t().debts.direction}</legend>
				<label>
					<input type="radio" bind:group={direction} value="OWED_TO_ME" disabled={mustStayLoan} />
					{t().debts.lent} <span class="hint">{t().debts.lentHint}</span>
				</label>
				<label>
					<input type="radio" bind:group={direction} value="OWED_BY_ME" />
					{t().debts.borrowed} <span class="hint">{t().debts.borrowedHint}</span>
				</label>
			</fieldset>

			<label>
				{t().common.description}
				<input
					type="text"
					bind:value={description}
					placeholder={t().debts.descriptionPlaceholder}
					required
				/>
			</label>

			<div class="grid">
				<label>
					{isLoan ? t().loans.amountOwed : t().common.amountEur}
					<input
						type="number"
						bind:value={amount}
						step="0.01"
						min={canBeZero ? 0 : 0.01}
						required
					/>
				</label>
				<label>
					{isLoan ? t().loans.runsUntil : t().common.dueDate}
					<small>{t().common.optional}</small>
					<input type="date" bind:value={dueDate} />
					{#if isLoan}<small>{t().loans.runsUntilHint}</small>{/if}
				</label>
			</div>

			{#if direction === 'OWED_BY_ME' && !isShared}
				<label>
					<input
						type="checkbox"
						bind:checked={hasTerms}
						disabled={mustStayLoan}
						aria-describedby="debt-loan-hint"
					/>
					{t().loans.toggle}
				</label>
				<small id="debt-loan-hint" class="checkbox-hint"
					>{mustStayLoan ? t().loans.hasPayments : t().loans.toggleHint}</small
				>
			{/if}

			{#if isLoan}
				<div class="grid">
					<label>
						{t().loans.rateInput}
						<input type="number" bind:value={rate} step="0.01" min="0" max="100" placeholder="0" />
					</label>
					<label>
						{t().loans.installment} <small>{t().common.optional}</small>
						<input type="number" bind:value={installment} step="0.01" min="0" />
						{#if installmentInCents > 0 && firstInterest > 0}
							<small>{t().loans.installmentHint(formatCurrency(firstInterest))}</small>
						{/if}
					</label>
				</div>
				{#if installmentInCents > 0}
					<label>
						{t().loans.nextPaymentDate}
						<input type="date" bind:value={nextPaymentDate} required />
					</label>
					<div class="grid">
						{#if rateBasisPoints > 0}
							<label>
								{t().loans.budget}
								<!-- '' instead of 0 lets the browser ask for a choice. -->
								<select bind:value={() => budgetId || '', (id) => (budgetId = Number(id))} required>
									<option value="" disabled>{t().common.selectBudget}</option>
									{#each budgetOptions as budget (budget.id)}
										<option value={budget.id}>{budget.name}</option>
									{/each}
								</select>
							</label>
						{/if}
						<label>
							{t().loans.repaymentBudget}
							<select
								bind:value={() => repaymentBudgetId || '', (id) => (repaymentBudgetId = Number(id))}
								required
							>
								<option value="" disabled>{t().common.selectBudget}</option>
								{#each budgetOptions as budget (budget.id)}
									<option value={budget.id}>{budget.name}</option>
								{/each}
							</select>
						</label>
					</div>
				{/if}
			{/if}

			<label>
				{isShared || isLoan
					? t().common.account
					: direction === 'OWED_TO_ME'
						? t().debts.paidFrom
						: t().debts.paidInto}
				<select bind:value={walletId} required>
					<option value={0} disabled>{t().common.selectAccount}</option>
					{#each wallets as wallet (wallet.id)}
						<option value={wallet.id}>{wallet.name}</option>
					{/each}
				</select>
				<small>
					{isShared
						? t().debts.sharedAccountHint
						: isLoan
							? t().loans.paidFromHint
							: direction === 'OWED_TO_ME'
								? t().debts.paidFromHint
								: t().debts.paidIntoHint}
				</small>
			</label>

			{#if isLoan}
				<label>
					<input
						type="checkbox"
						bind:checked={outsideWallet}
						aria-describedby="debt-outside-hint"
					/>
					{t().loans.outside}
				</label>
				<small id="debt-outside-hint">{t().loans.outsideHint}</small>
			{:else}
				<label>
					<input type="checkbox" bind:checked={isShared} aria-describedby="debt-shared-hint" />
					{t().debts.shared}
				</label>
				<small id="debt-shared-hint">{t().debts.sharedHint}</small>
			{/if}

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="debt-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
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

	.checkbox-hint {
		display: block;
		margin-bottom: var(--pico-spacing);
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
