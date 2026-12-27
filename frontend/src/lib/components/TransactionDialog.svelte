<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import TagChip from '$lib/components/TagChip.svelte';
	import { budgetKey, goalKey, parseTargetKey, targetKey, type TargetKey } from '$lib/goals';
	import { debtNet, isCentFlipped, splitShared } from '$lib/debts';
	import { formatCurrency } from '$lib/utils';
	import type { Budget, Debt, Goal, Tag, Transaction, TransactionType, Wallet } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The id of the transaction to edit, or null to add a new one. */
		transactionId: number | null;
		budgets: Budget[];
		/** Savings goals a transaction can be booked on instead of a budget. */
		goals?: Goal[];
		wallets: Wallet[];
		/** All tags of the user, offered as chips to pick from. */
		tags?: Tag[];
		/** The user's debts; one marked as shared offers the "Shared" checkbox. */
		debts?: Debt[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (isNew: boolean) => Promise<void> | void;
	}

	let {
		open = $bindable(),
		transactionId,
		budgets,
		goals = [],
		wallets,
		tags = [],
		debts = [],
		onsaved
	}: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	// The transaction being edited, loaded when the dialog opens: the list rows
	// only carry wallet and budget names, not their ids.
	let existing: Transaction | null = $state(null);

	let date = $state('');
	let type = $state<TransactionType>('EXPENSE');
	let description = $state('');
	/** The full price: of a shared expense, only a half is the user's. */
	let amount: number | null = $state(null);
	let shared = $state(false);
	let paidBy = $state<'ME' | 'PARTNER'>('ME');
	/** The odd cent of an uneven amount goes to the payer, not to the other person. */
	let flipCent = $state(false);
	/** The budget or goal, "b:<id>" / "g:<id>", or "" before one is chosen. */
	let target: TargetKey = $state('');
	let walletId = $state(0);
	let tagIds: number[] = $state([]);
	let errorMessage = $state('');
	let loading = $state(false);
	let saving = $state(false);

	const isNew = $derived(transactionId === null);

	// Hidden budgets are not offered, except the one the transaction already uses.
	const budgetOptions = $derived(
		budgets.filter((b) => b.visible || (existing !== null && b.id === existing.budgetId))
	);

	// An already linked expense keeps its debt, even if another one is shared now.
	const sharedDebt = $derived(
		debts.find((d) => (existing?.debtId ? d.id === existing.debtId : d.isShared)) ?? null
	);
	const isShared = $derived(shared && type === 'EXPENSE' && sharedDebt !== null);
	const partnerPaid = $derived(isShared && paidBy === 'PARTNER');
	const fullPrice = $derived(Math.round((amount ?? 0) * 100));
	const split = $derived(splitShared(fullPrice, paidBy === 'ME', flipCent));
	const centIsMine = $derived(split.amountInCents * 2 > fullPrice);
	/** The debt's balance without this expense, and with it as entered. */
	const debtBefore = $derived.by(() =>
		sharedDebt ? debtNet(sharedDebt) - (existing?.debtShareInCents ?? 0) : 0
	);

	function balanceLabel(net: number): string {
		if (net === 0) return t().transactions.even;
		const text = formatCurrency(Math.abs(net));
		return net > 0 ? t().transactions.owedToYou(text) : t().transactions.youOwe(text);
	}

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
		amount = tx ? (tx.fullPriceInCents || tx.amountInCents) / 100 : null;
		shared = tx !== null && tx.debtId !== null;
		paidBy = tx && tx.debtShareInCents < 0 ? 'PARTNER' : 'ME';
		flipCent = tx !== null && tx.debtId !== null && isCentFlipped(tx);
		target = targetKey(tx?.budgetId, tx?.goalId);
		walletId = tx?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		tagIds = [...(tx?.tagIds ?? [])];
	}

	function toggleTag(id: number) {
		tagIds = tagIds.includes(id) ? tagIds.filter((t) => t !== id) : [...tagIds, id];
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
				errorMessage = t().transactions.loadFailed(await res.text());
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

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';

		const amountInCents = Math.round((amount ?? 0) * 100);

		if (amountInCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}
		if (isShared && fullPrice < 2) {
			errorMessage = t().transactions.sharedTooSmall;
			return;
		}
		if (!walletId && !partnerPaid) {
			errorMessage = t().common.selectAccountError;
			return;
		}
		if (!target) {
			errorMessage = t().transactions.selectBudgetError;
			return;
		}
		const { budgetId, goalId } = parseTargetKey(target);

		const common = {
			date: new Date(date).toISOString(),
			description: description.trim(),
			amountInCents: isShared ? split.amountInCents : amountInCents,
			debtId: isShared ? sharedDebt!.id : null,
			debtShareInCents: isShared ? split.debtShareInCents : 0,
			fullPriceInCents: isShared ? fullPrice : 0,
			// Every transaction has an account; one the partner paid moves nothing on it.
			walletId: partnerPaid ? sharedDebt!.walletId : walletId,
			budgetId,
			goalId,
			type,
			// Ids of deleted tags are dropped by the backend anyway.
			tagIds: tagIds.filter((id) => tags.some((t) => t.id === id))
		};
		// Pending is kept by the backend when left out of an update.
		const payload = isNew ? { ...common, isPending: false } : common;

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/transactions' : `/api/transactions/${transactionId}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().transactions.saveFailed(await res.text());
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
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="transaction-dialog-title">{isNew ? t().transactions.add : t().transactions.edit}</h3>
		</header>

		<form id="transaction-form" onsubmit={handleSubmit} aria-busy={loading}>
			<fieldset disabled={loading}>
				<label>
					{t().common.description}
					<input
						type="text"
						bind:value={description}
						placeholder={t().transactions.descriptionPlaceholder}
						required
					/>
				</label>

				<div class="grid">
					<label>
						{t().common.amountEur}
						<input type="number" bind:value={amount} step="0.01" min="0.01" required />
					</label>
					<label>
						{t().transactions.type}
						<select bind:value={type}>
							<option value="EXPENSE">{t().transactions.expense}</option>
							<option value="INCOME">{t().transactions.income}</option>
						</select>
					</label>
					<label>
						{t().common.date}
						<input type="date" bind:value={date} required />
					</label>
				</div>

				{#if sharedDebt && type === 'EXPENSE'}
					<div class="shared">
						<div class="shared-controls">
							<label>
								<input type="checkbox" bind:checked={shared} />
								{t().transactions.shared}
							</label>
							{#if shared}
								<div class="paid-by" role="radiogroup" aria-label={t().transactions.paidBy}>
									<span>{t().transactions.paidBy}</span>
									<label>
										<input type="radio" name="paid-by" bind:group={paidBy} value="ME" />
										{t().transactions.paidByMe}
									</label>
									<label>
										<input type="radio" name="paid-by" bind:group={paidBy} value="PARTNER" />
										{t().transactions.paidByPartner}
									</label>
								</div>
							{/if}
						</div>
						{#if shared && fullPrice >= 2}
							<small>
								{t().transactions.yourShare(formatCurrency(split.amountInCents))}
								{#if fullPrice % 2 === 1}
									<button
										type="button"
										class="flip-cent"
										title={centIsMine ? t().transactions.centToPartner : t().transactions.centToMe}
										aria-label={centIsMine
											? t().transactions.centToPartner
											: t().transactions.centToMe}
										onclick={() => (flipCent = !flipCent)}>⇄</button
									>
								{/if}
								·
								{sharedDebt.description}: {balanceLabel(debtBefore)} → {balanceLabel(
									debtBefore + split.debtShareInCents
								)}
							</small>
						{/if}
					</div>
				{/if}

				<div class="grid">
					<label>
						{goals.length > 0 ? t().transactions.budgetOrGoal : t().common.budget}
						<select bind:value={target} required>
							<option value="" disabled>
								{goals.length > 0 ? t().transactions.selectBudgetOrGoal : t().common.selectBudget}
							</option>
							{#if goals.length > 0}
								<optgroup label={t().transfer.budgetsGroup}>
									{#each budgetOptions as budget (budget.id)}
										<option value={budgetKey(budget.id)}>{budget.name}</option>
									{/each}
								</optgroup>
								<optgroup label={t().transfer.goalsGroup}>
									{#each goals as goal (goal.id)}
										<option value={goalKey(goal.id)}>{goal.name}</option>
									{/each}
								</optgroup>
							{:else}
								{#each budgetOptions as budget (budget.id)}
									<option value={budgetKey(budget.id)}>{budget.name}</option>
								{/each}
							{/if}
						</select>
					</label>
					{#if !partnerPaid}
						<label>
							{t().common.account}
							<select bind:value={walletId} required>
								<option value={0} disabled>{t().common.selectAccount}</option>
								{#each wallets as wallet (wallet.id)}
									<option value={wallet.id}>{wallet.name}</option>
								{/each}
							</select>
						</label>
					{/if}
				</div>

				<fieldset class="tags">
					<legend>{t().common.tags}</legend>
					{#if tags.length > 0}
						<div class="tag-chips">
							{#each tags as tag (tag.id)}
								<TagChip
									{tag}
									size="sm"
									selected={tagIds.includes(tag.id)}
									title={tagIds.includes(tag.id)
										? t().transactions.removeTag(tag.name)
										: t().transactions.addTag(tag.name)}
									onclick={() => toggleTag(tag.id)}
								/>
							{/each}
						</div>
					{:else}
						<small
							>{t().transactions.noTagsBefore}
							<a href={resolve('/tags')}>{t().transactions.noTagsLink}</a>.</small
						>
					{/if}
				</fieldset>
			</fieldset>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="transaction-form" disabled={saving || loading} aria-busy={saving}>
				{t().common.save}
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

	.shared {
		margin-bottom: var(--pico-spacing);
	}

	.shared-controls,
	.paid-by {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.25rem 1rem;
	}

	.shared-controls {
		column-gap: 2rem;
	}

	.shared label {
		width: auto;
		margin: 0;
	}

	.shared small {
		display: block;
		margin-top: 0.25rem;
		color: var(--pico-muted-color);
	}

	.flip-cent {
		display: inline;
		width: auto;
		margin: 0;
		padding: 0 0.4rem;
		border: none;
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
		font-size: inherit;
		line-height: 1.4;
	}

	.tags {
		margin-bottom: var(--pico-spacing);
	}

	.tag-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
	}

	/* Chips in the dialog are tap targets, a bit larger than in the lists. */
	.tag-chips :global(.chip.sm) {
		padding: 0.15rem 0.6rem;
		font-size: 0.8rem;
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
