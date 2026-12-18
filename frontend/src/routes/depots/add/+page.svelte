<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';

	let { data } = $props();

	let name = $state('');
	let walletId = $state<number>(data.wallets?.[0]?.id || 0);
	let budgetId = $state<number>(data.budgets?.[0]?.id || 0);
	let isSubmitting = $state(false);

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (walletId === 0 || budgetId === 0) {
			alert(t().common.selectBudgetAndAccount);
			return;
		}
		isSubmitting = true;

		const payload = {
			id: 0,
			userId: 0,
			name: name,
			walletId: walletId,
			budgetId: budgetId
		};

		const res = await fetch('/api/depots', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(payload)
		});

		if (res.ok) {
			goto(resolve('/accounts'));
		} else {
			alert(t().depots.saveFailed);
			isSubmitting = false;
		}
	}
</script>

<article>
	<header><strong>{t().depots.addTitle}</strong></header>
	<form onsubmit={handleSubmit}>
		<label>
			{t().depots.name}
			<input type="text" bind:value={name} placeholder={t().depots.namePlaceholder} required />
		</label>

		<label>
			{t().accounts.linkedWallet}
			<select bind:value={walletId} required>
				<option value={0} disabled>{t().common.selectAccount}</option>
				{#each data.wallets || [] as wallet (wallet.id)}
					<option value={wallet.id}>{wallet.name}</option>
				{/each}
			</select>
		</label>

		<label>
			{t().accounts.linkedBudget}
			<select bind:value={budgetId} required>
				<option value={0} disabled>{t().common.selectBudget}</option>
				{#each data.budgets || [] as budget (budget.id)}
					<option value={budget.id}>{budget.name}</option>
				{/each}
			</select>
		</label>

		<button type="submit" aria-busy={isSubmitting}>{t().depots.create}</button>
	</form>
</article>
