<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Budget } from '$lib/types';
	let { data } = $props();

	const visibleBudgets = $derived((data.budgets || []).filter((b: Budget) => b.visible));

	const urlParams = page.url.searchParams;

	let description = $state(urlParams.get('description') || '');
	let amount = $state(Number(urlParams.get('amount')) || 0);
	let date = $state(new Date().toISOString().split('T')[0]);
	let walletId = $state(Number(urlParams.get('walletId')) || 0);
	let budgetId = $state(Number(urlParams.get('budgetId')) || 0);
	let type = $state(urlParams.get('type') || 'EXPENSE');
	let isDebt = $state(false);
	let isShared = $state(false);
	let shareAmount = $state(0);
	let errorMessage = $state('');

	$effect(() => {
		if (isDebt) budgetId = 0;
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

		const rfc3339Date = new Date(date).toISOString();

		const payload = {
			date: rfc3339Date,
			description: description,
			amountInCents: Math.round(amount * 100),
			walletId: Number(walletId),
			budgetId: isDebt ? null : Number(budgetId),
			type: type,
			isPending: false,
			isDebt: isDebt,
			tags: [],
			shareInCents: isShared ? Math.round(shareAmount * 100) : null
		};

		if (payload.amountInCents <= 0) {
			errorMessage = 'Amount must be greater than zero.';
			return;
		}
		if (payload.walletId === 0) {
			errorMessage = 'Please select a wallet.';
			return;
		}
		if (!isDebt && payload.budgetId === 0) {
			errorMessage = 'Please select a budget.';
			return;
		}
		if (isShared && (payload.shareInCents ?? 0) === 0) {
			errorMessage = 'Share cannot be zero.';
			return;
		}

		const res = await fetch('/api/transactions', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(payload)
		});

		if (res.ok) {
			goto(resolve('/'));
		} else {
			const errorText = await res.text();
			console.error('Backend Error:', errorText);
			errorMessage = `Failed to save transaction: ${errorText}`;
		}
	}
</script>

<article>
	<h3>Add New Transaction</h3>
	<form onsubmit={handleSubmit}>
		<div class="grid">
			<label>
				Date
				<input type="date" bind:value={date} required />
			</label>
			<label>
				Type
				<select bind:value={type}>
					<option value="EXPENSE">Expense</option>
					<option value="INCOME">Income</option>
				</select>
			</label>
		</div>

		<label>
			Description
			<input type="text" bind:value={description} placeholder="Grocery shopping..." required />
		</label>
		<div class="grid">
			<label>
				Amount (EUR)
				<input
					type="number"
					onfocus={handleFocus}
					onblur={handleBlur}
					step="0.01"
					bind:value={amount}
					required
				/>
			</label>
			<label>
				Budget
				<select bind:value={budgetId} disabled={isDebt} required={!isDebt}>
					<option value={0} disabled>Select Budget Category</option>
					{#each visibleBudgets as budget (budget.id)}
						<option value={budget.id}>{budget.name}</option>
					{/each}
				</select>
			</label>
			<label>
				Wallet
				<select bind:value={walletId} required>
					<option value={0} disabled>Select Wallet</option>
					{#each data.wallets || [] as wallet (wallet.id)}
						<option value={wallet.id}>{wallet.name}</option>
					{/each}
				</select>
			</label>
		</div>

		<div class="toggle-row">
			<label class="checkbox-label">
				<input type="checkbox" bind:checked={isDebt} />
				Debt
			</label>

			<label class="checkbox-label">
				<input
					type="checkbox"
					bind:checked={isShared}
					onchange={() => {
						if (isShared) shareAmount = -amount;
					}}
				/>
				Shared
			</label>

			{#if isShared}
				<div class="signed-amount-input inline-share">
					<input
						type="number"
						step="0.01"
						bind:value={shareAmount}
						aria-label="Share (EUR)"
						placeholder="Share (EUR)"
					/>
					<button
						type="button"
						class="sign-toggle"
						title="Switch sign"
						onclick={() => (shareAmount = -shareAmount)}
					>
						±
					</button>
				</div>
			{/if}
		</div>

		{#if errorMessage}
			<p class="error-message">{errorMessage}</p>
		{/if}

		<button type="submit">Save Transaction</button>
	</form>
</article>

<style>
	.error-message {
		color: var(--pico-del-color);
		margin-top: 1rem;
		margin-bottom: 0;
	}

	.toggle-row {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 1.5rem;
		margin-bottom: var(--pico-spacing);
	}

	.checkbox-label {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		width: auto;
		margin-bottom: 0;
		white-space: nowrap;
	}

	.signed-amount-input {
		display: flex;
		gap: 0.5rem;
		align-items: center;
	}

	.signed-amount-input input {
		margin: 0;
	}

	.signed-amount-input.inline-share {
		flex: 1 1 200px;
		max-width: 260px;
	}

	.sign-toggle {
		flex-shrink: 0;
		width: 2.5rem;
		padding: 0;
		margin: 0;
	}
</style>
