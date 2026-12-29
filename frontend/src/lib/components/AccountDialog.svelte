<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import ColorSwatches from '$lib/components/ColorSwatches.svelte';
	import { untrack } from 'svelte';
	import type { Account, AccountType, Budget, Wallet } from '$lib/types';

	/** 18.5 %: capital gains tax on an equity ETF with 30 % Teilfreistellung. */
	const DEFAULT_TAX_RATE_BASIS_POINTS = 1850;

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The account to edit, or null to add a new one. */
		account: Account | null;
		wallets: Wallet[];
		budgets: Budget[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (name: string, isNew: boolean) => Promise<void> | void;
		/** Called after a successful delete, before the dialog closes. */
		ondeleted: (name: string) => Promise<void> | void;
	}

	let { open = $bindable(), account, wallets, budgets, onsaved, ondeleted }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let type = $state<AccountType>('WALLET');
	let name = $state('');
	let walletId = $state(0);
	let budgetId = $state(0);
	let contribution: number | null = $state(null);
	let growth: number | null = $state(null);
	let countsTowardsRetirement = $state(false);
	let taxRate: number | null = $state(null);
	let taxOnFullValue = $state(false);
	let color = $state('');
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(account === null);
	const editedDepot = $derived(account?.type === 'DEPOT' ? account.depot : null);
	const editedWallet = $derived(account?.type === 'WALLET' ? account.wallet : null);

	// Hidden budgets are not offered, except the one the depot already uses.
	const budgetOptions = $derived(
		budgets.filter((b) => b.visible || b.id === editedDepot?.budgetId)
	);

	// The API refuses deleting a wallet that still has money, transactions or an
	// income; for depots it refuses while trades exist and says so.
	const canDelete = $derived(editedWallet ? editedWallet.canDelete : editedDepot !== null);

	function reset() {
		type = account?.type ?? 'WALLET';
		name = account ? (account.type === 'WALLET' ? account.wallet.name : account.depot.name) : '';
		walletId = editedDepot?.walletId ?? (wallets.length === 1 ? wallets[0].id : 0);
		budgetId = editedDepot?.budgetId ?? 0;
		contribution = editedDepot?.monthlyContributionInCents
			? editedDepot.monthlyContributionInCents / 100
			: null;
		growth = editedDepot ? (editedDepot.expectedGrowthBasisPoints ?? 0) / 100 : null;
		countsTowardsRetirement = editedDepot?.countsTowardsRetirement ?? false;
		taxRate = (editedDepot?.taxRateBasisPoints ?? DEFAULT_TAX_RATE_BASIS_POINTS) / 100;
		taxOnFullValue = editedDepot?.taxOnFullValue ?? false;
		color = (editedWallet?.color || editedDepot?.color) ?? '';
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

	function endpoint(): string {
		const base = type === 'WALLET' ? '/api/wallets' : '/api/depots';
		if (isNew) return base;
		return `${base}/${account!.type === 'WALLET' ? account!.wallet.id : account!.depot.id}`;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';

		const trimmed = name.trim();
		if (!trimmed) {
			errorMessage = t().common.nameMissing;
			return;
		}
		if (type === 'DEPOT' && (!walletId || !budgetId)) {
			errorMessage = t().accounts.linkMissing;
			return;
		}

		// An emptied number input binds to null (or an empty string in some browsers).
		const contributionInCents = Math.round(Number(contribution || 0) * 100);
		const growthBasisPoints = Math.round(Number(growth || 0) * 100);
		if (type === 'DEPOT' && contributionInCents < 0) {
			errorMessage = t().pensions.contributionNegative;
			return;
		}
		if (type === 'DEPOT' && (growthBasisPoints < -5000 || growthBasisPoints > 5000)) {
			errorMessage = t().pensions.growthInvalid;
			return;
		}
		const taxRateBasisPoints = Math.round(Number(taxRate || 0) * 100);
		if (type === 'DEPOT' && (taxRateBasisPoints < 0 || taxRateBasisPoints > 10000)) {
			errorMessage = t().accounts.taxRateInvalid;
			return;
		}

		const payload =
			type === 'WALLET'
				? { name: trimmed, color }
				: {
						name: trimmed,
						color,
						walletId,
						budgetId,
						monthlyContributionInCents: contributionInCents,
						expectedGrowthBasisPoints: growthBasisPoints,
						countsTowardsRetirement,
						taxRateBasisPoints,
						taxOnFullValue
					};

		saving = true;
		try {
			const res = await fetch(endpoint(), {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().accounts.saveFailed(await res.text());
				return;
			}
			await onsaved(trimmed, isNew);
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!account) return;
		const current = account.type === 'WALLET' ? account.wallet.name : account.depot.name;
		if (!confirm(t().accounts.deleteConfirm(current))) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(endpoint(), { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().accounts.deleteFailed(await res.text());
				return;
			}
			await ondeleted(current);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="account-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="account-dialog-title">{isNew ? t().accounts.add : t().accounts.edit}</h3>
		</header>

		<form id="account-form" onsubmit={handleSubmit}>
			<fieldset>
				<legend>{t().accounts.type}</legend>
				<label>
					<input
						type="radio"
						name="account-type"
						value="WALLET"
						bind:group={type}
						disabled={!isNew}
					/>
					{t().accounts.wallet}
				</label>
				<label>
					<input
						type="radio"
						name="account-type"
						value="DEPOT"
						bind:group={type}
						disabled={!isNew}
					/>
					{t().accounts.depot}
				</label>
				{#if !isNew}
					<small>{t().accounts.typeFixed}</small>
				{/if}
			</fieldset>

			<label>
				{t().common.name}
				<input
					type="text"
					bind:value={name}
					placeholder={type === 'WALLET'
						? t().accounts.walletPlaceholder
						: t().accounts.depotPlaceholder}
					required
				/>
			</label>

			<fieldset>
				<legend>{t().tags.color}</legend>
				<ColorSwatches bind:value={color} allowNone />
				<small>{t().accounts.colorHint}</small>
			</fieldset>

			{#if type === 'DEPOT'}
				<div class="grid">
					<label>
						{t().accounts.linkedWallet}
						<select bind:value={walletId} required>
							<option value={0} disabled>{t().accounts.selectWallet}</option>
							{#each wallets as wallet (wallet.id)}
								<option value={wallet.id}>{wallet.name}</option>
							{/each}
						</select>
					</label>
					<label>
						{t().accounts.linkedBudget}
						<select bind:value={budgetId} required>
							<option value={0} disabled>{t().common.selectBudget}</option>
							{#each budgetOptions as budget (budget.id)}
								<option value={budget.id}>{budget.name}</option>
							{/each}
						</select>
					</label>
				</div>
				<div class="grid">
					<label>
						{t().pensions.contribution}
						<input
							type="number"
							bind:value={contribution}
							step="0.01"
							min="0"
							placeholder={t().pensions.optionalPlaceholder}
						/>
					</label>
					<label>
						{t().pensions.growth}
						<input
							type="number"
							bind:value={growth}
							step="0.01"
							min="-50"
							max="50"
							placeholder="0"
						/>
					</label>
				</div>
				<small class="hint">{t().accounts.estimateHint}</small>
				<label>
					<input type="checkbox" role="switch" bind:checked={countsTowardsRetirement} />
					{t().accounts.countsTowardsRetirement}
				</label>
				<small class="hint">
					{t().accounts.countsTowardsRetirementHint}
				</small>
				<div class="grid">
					<label>
						{t().accounts.taxRate}
						<input
							type="number"
							bind:value={taxRate}
							step="0.01"
							min="0"
							max="100"
							placeholder="0"
						/>
					</label>
					<label>
						{t().accounts.taxBase}
						<select bind:value={taxOnFullValue}>
							<option value={false}>{t().accounts.taxOnGain}</option>
							<option value={true}>{t().accounts.taxOnFullValue}</option>
						</select>
					</label>
				</div>
				<small class="hint">{t().accounts.taxHint}</small>
			{/if}

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			{#if !isNew}
				<button
					type="button"
					class="secondary outline delete"
					onclick={handleDelete}
					disabled={saving || !canDelete}
					title={canDelete ? t().accounts.deleteTitle : t().accounts.cannotDelete}
				>
					{t().common.delete}
				</button>
			{/if}
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="account-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.hint {
		display: block;
		margin-top: -0.5rem;
		margin-bottom: var(--pico-spacing);
		color: var(--pico-muted-color);
	}

	fieldset small {
		display: block;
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

	footer .delete {
		margin-right: auto;
	}

	.error-message {
		color: var(--pico-del-color);
		margin-bottom: 0;
	}
</style>
