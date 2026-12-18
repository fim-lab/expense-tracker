<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { Budget, Wallet } from '$lib/types.js';

	let { data } = $props();
	const wallets: Wallet[] = data.wallets || [];
	const budgets: Budget[] = data.budgets || [];

	let fromWalletId = $state(0);
	let toWalletId = $state(0);
	let amount = $state(0);
	let errorMessage = $state('');

	let fromBudgetId = $state(0);
	let toBudgetId = $state(0);
	let budgetAmount = $state(0);
	let budgetErrorMessage = $state('');

	const availableToWallets = $derived(() => {
		if (fromWalletId === 0) {
			return [];
		}
		return wallets.filter((wallet) => wallet.id !== fromWalletId);
	});

	const availableToBudgets = $derived(() => {
		if (fromBudgetId === 0) {
			return [];
		}
		return budgets.filter((budget) => budget.id !== fromBudgetId);
	});

	function handleFocus(event: FocusEvent) {
		const input = event.target as HTMLInputElement;
		if (input.value === '0') {
			input.value = '';
		}
	}

	function handleBlur(event: FocusEvent) {
		const input = event.target as HTMLInputElement;
		if (input.value === '') {
			input.value = '0';
		}
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		errorMessage = '';

		if (fromWalletId === 0 || toWalletId === 0) {
			errorMessage = t().transfer.walletsMissing;
			return;
		}

		if (amount <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}

		const payload = {
			fromWalletId: Number(fromWalletId),
			toWalletId: Number(toWalletId),
			amount: Math.round(amount * 100)
		};

		const res = await fetch('/api/transactions/transfer', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(payload)
		});

		if (res.ok) {
			goto(resolve('/'));
		} else {
			const errorText = await res.text();
			console.error('Backend Error:', errorText);
			errorMessage = t().transfer.failed(errorText);
		}
	}

	async function handleBudgetSubmit(e: Event) {
		e.preventDefault();
		budgetErrorMessage = '';

		if (fromBudgetId === 0 || toBudgetId === 0) {
			budgetErrorMessage = t().transfer.budgetsMissing;
			return;
		}

		if (budgetAmount <= 0) {
			budgetErrorMessage = t().common.amountPositive;
			return;
		}

		const payload = {
			fromBudgetId: Number(fromBudgetId),
			toBudgetId: Number(toBudgetId),
			amount: Math.round(budgetAmount * 100)
		};

		const res = await fetch('/api/budgets/transfer', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(payload)
		});

		if (res.ok) {
			goto(resolve('/'));
		} else {
			const errorText = await res.text();
			console.error('Backend Error:', errorText);
			budgetErrorMessage = t().transfer.failed(errorText);
		}
	}
</script>

<article>
	<h3>{t().transfer.walletsTitle}</h3>
	{#if !wallets || wallets.length < 2}
		<p>{t().transfer.twoWallets}</p>
	{:else}
		<form onsubmit={handleSubmit}>
			<div class="grid">
				<label>
					{t().transfer.fromWallet}
					<select bind:value={fromWalletId} required>
						<option value={0} disabled>{t().common.selectAccount}</option>
						{#each wallets as wallet (wallet.id)}
							<option value={wallet.id}>{wallet.name} ({wallet.balanceCents / 100}€)</option>
						{/each}
					</select>
				</label>
				<label>
					{t().transfer.toWallet}
					<select bind:value={toWalletId} required>
						<option value={0} disabled>{t().common.selectAccount}</option>
						{#each availableToWallets() as wallet (wallet.id)}
							<option value={wallet.id}>{wallet.name} ({wallet.balanceCents / 100}€)</option>
						{/each}
					</select>
				</label>
			</div>

			<label>
				{t().common.amountEur}
				<input
					type="number"
					onfocus={handleFocus}
					onblur={handleBlur}
					step="0.01"
					bind:value={amount}
					required
				/>
			</label>

			{#if errorMessage}
				<p class="error-message">{errorMessage}</p>
			{/if}

			<button type="submit">{t().transfer.submit}</button>
		</form>
	{/if}
</article>

<article>
	<h3>{t().transfer.budgetsTitle}</h3>
	{#if !budgets || budgets.length < 2}
		<p>{t().transfer.twoBudgets}</p>
	{:else}
		<form onsubmit={handleBudgetSubmit}>
			<div class="grid">
				<label>
					{t().transfer.fromBudget}
					<select bind:value={fromBudgetId} required>
						<option value={0} disabled>{t().common.selectBudget}</option>
						{#each budgets as budget (budget.id)}
							<option value={budget.id}>{budget.name} ({budget.balanceCents / 100}€)</option>
						{/each}
					</select>
				</label>
				<label>
					{t().transfer.toBudget}
					<select bind:value={toBudgetId} required>
						<option value={0} disabled>{t().common.selectBudget}</option>
						{#each availableToBudgets() as budget (budget.id)}
							<option value={budget.id}>{budget.name} ({budget.balanceCents / 100}€)</option>
						{/each}
					</select>
				</label>
			</div>

			<label>
				{t().common.amountEur}
				<input
					type="number"
					onfocus={handleFocus}
					onblur={handleBlur}
					step="0.01"
					bind:value={budgetAmount}
					required
				/>
			</label>

			{#if budgetErrorMessage}
				<p class="error-message">{budgetErrorMessage}</p>
			{/if}

			<button type="submit">{t().transfer.submit}</button>
		</form>
	{/if}
</article>

<style>
	.error-message {
		color: var(--pico-del-color);
		margin-top: 1rem;
		margin-bottom: 0;
	}
</style>
