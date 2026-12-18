<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import BanknoteIcon from '$lib/components/icons/BanknoteIcon.svelte';
	import BarChartIcon from '$lib/components/icons/BarChartIcon.svelte';
	import LandmarkIcon from '$lib/components/icons/LandmarkIcon.svelte';
	import { resolve } from '$app/paths';
	import AccountDialog from '$lib/components/AccountDialog.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import RefreshIcon from '$lib/components/icons/RefreshIcon.svelte';
	import { formatCurrency } from '$lib/utils';
	import type { Account, Depot } from '$lib/types';

	let { data } = $props();

	const accounts: Account[] = $derived([
		...data.wallets.map((wallet) => ({ type: 'WALLET' as const, wallet })),
		...data.depots.map((depot) => ({ type: 'DEPOT' as const, depot }))
	]);

	function depotBalance(depot: Depot): number {
		return depot.currentValueInCents ?? depot.investedInCents ?? 0;
	}

	/** Unrealized gain: current value minus the cost of the shares still held. */
	function depotGain(depot: Depot): number | null {
		if (depot.currentValueInCents === undefined || depot.investedInCents === undefined) return null;
		if (depot.currentValueInCents === 0 && depot.investedInCents === 0) return null;
		return depot.currentValueInCents - depot.investedInCents;
	}

	const walletTotal = $derived(data.wallets.reduce((sum, w) => sum + w.balanceCents, 0));
	const depotTotal = $derived(data.depots.reduce((sum, d) => sum + depotBalance(d), 0));

	let message = $state('');

	// One dialog for adding and editing: editedAccount is null when adding.
	let dialogOpen = $state(false);
	let editedAccount: Account | null = $state(null);

	function openDialog(account: Account | null) {
		message = '';
		editedAccount = account;
		dialogOpen = true;
	}

	async function handleSaved(name: string, isNew: boolean) {
		await invalidateAll();
		message = isNew ? t().messages.added(name) : t().messages.saved(name);
	}

	let recalculating = $state(false);
	let errorMessage = $state('');

	// Repair tool: rebuilds every wallet balance from its transactions and debts.
	async function recalculateBalances() {
		if (!confirm(t().accounts.recalcConfirm)) return;
		message = '';
		errorMessage = '';
		recalculating = true;
		try {
			const res = await fetch('/api/wallets/recalculate', { method: 'POST' });
			if (!res.ok) {
				errorMessage = t().accounts.recalcFailed(await res.text());
				return;
			}
			await invalidateAll();
			message = t().accounts.recalculated;
		} finally {
			recalculating = false;
		}
	}

	async function handleDeleted(name: string) {
		await invalidateAll();
		message = t().messages.deleted(name);
	}
</script>

<h2>{t().nav.accounts}</h2>

{#snippet walletsIcon()}<BanknoteIcon />{/snippet}
{#snippet depotsIcon()}<BarChartIcon />{/snippet}
{#snippet totalIcon()}<LandmarkIcon />{/snippet}

<StatRow>
	<StatTile label={t().common.total} amountInCents={walletTotal + depotTotal} icon={totalIcon} />
	<StatTile
		label={t().accounts.wallets}
		amountInCents={walletTotal}
		icon={walletsIcon}
		tone="secondary"
	/>
	<StatTile
		label={t().accounts.depots}
		amountInCents={depotTotal}
		icon={depotsIcon}
		tone="secondary"
	/>
</StatRow>

<article>
	<header class="toolbar">
		<div class="toolbar-actions">
			<button
				type="button"
				class="recalc-btn"
				disabled={recalculating}
				aria-busy={recalculating}
				title={t().accounts.recalcTitle}
				aria-label={t().accounts.recalcLabel}
				onclick={recalculateBalances}
			>
				<RefreshIcon />
			</button>
			<button type="button" class="add-btn" onclick={() => openDialog(null)}
				>{t().accounts.add}</button
			>
		</div>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if accounts.length > 0}
		<ul class="tiles">
			{#each accounts as account (`${account.type}-${account.type === 'WALLET' ? account.wallet.id : account.depot.id}`)}
				{@const name = account.type === 'WALLET' ? account.wallet.name : account.depot.name}
				{@const balance =
					account.type === 'WALLET' ? account.wallet.balanceCents : depotBalance(account.depot)}
				{@const color = account.type === 'WALLET' ? account.wallet.color : account.depot.color}
				<li
					class="tile"
					class:depot={account.type === 'DEPOT'}
					style:--account-color={color || undefined}
				>
					<div class="tile-main">
						<div class="tile-head">
							<span class="tile-name" title={name}>{name}</span>
							<button
								type="button"
								class="icon-btn"
								title={t().common.edit}
								aria-label={t().common.editItem(name)}
								onclick={() => openDialog(account)}
							>
								<EditIcon />
							</button>
						</div>
						<span class="tile-type"
							>{account.type === 'WALLET' ? t().accounts.wallet : t().accounts.depot}</span
						>
						<span class="tile-balance" class:negative={balance < 0}>
							{formatCurrency(balance)}
							{#if account.type === 'DEPOT'}
								{@const gain = depotGain(account.depot)}
								{#if gain !== null}
									<small
										class="tile-gain"
										class:gain={gain > 0}
										class:loss={gain < 0}
										title={t().accounts.gainTitle}
									>
										({gain > 0 ? '+' : ''}{formatCurrency(gain)})
									</small>
								{/if}
							{/if}
						</span>
					</div>
					{#if account.type === 'WALLET'}
						<!-- The path goes through resolve(); the rule rejects an appended query string. -->
						{@const href = `${resolve('/transactions')}?wallet_id=${account.wallet.id}`}
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
						<a class="tile-link" {href}>{t().accounts.showTransactions}</a>
					{:else}
						<a class="tile-link" href={resolve('/depots/[id]', { id: String(account.depot.id) })}>
							{t().accounts.openDepot}
						</a>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p>{t().accounts.none}</p>
	{/if}
</article>

<AccountDialog
	bind:open={dialogOpen}
	account={editedAccount}
	wallets={data.wallets}
	budgets={data.budgets}
	onsaved={handleSaved}
	ondeleted={handleDeleted}
/>

<style>
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: 0.5rem 1rem;
	}

	.toolbar-actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.recalc-btn {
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

	.recalc-btn:hover:not(:disabled) {
		color: var(--pico-primary);
	}

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.message {
		color: var(--pico-ins-color);
	}

	.error-message {
		color: var(--pico-del-color);
	}

	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
		gap: 1rem;
		margin: 0;
		padding: 0;
	}

	.tile {
		list-style: none;
		display: flex;
		flex-direction: column;
		margin: 0;
		background: var(--pico-card-sectioning-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-left: 4px solid var(--account-color, var(--pico-primary));
		border-radius: var(--pico-border-radius);
		overflow: hidden;
	}

	/* The account's own color, if it has one, as a faint wash. */
	.tile[style*='--account-color'] {
		background: color-mix(
			in srgb,
			var(--account-color) 7%,
			var(--pico-card-sectioning-background-color)
		);
	}

	.tile.depot {
		border-left-color: var(--account-color, var(--pico-secondary));
	}

	.tile-main {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		flex: 1;
		padding: 0.75rem 0.5rem 0.5rem 1rem;
	}

	.tile-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.25rem;
	}

	.icon-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
		width: 2rem;
		height: 2rem;
		margin: 0;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--pico-muted-color);
	}

	.icon-btn:hover,
	.icon-btn:focus-visible {
		color: var(--pico-primary);
	}

	.tile-name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: bold;
	}

	.tile-type {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.tile-balance {
		margin-top: 0.5rem;
		font-size: 1.25rem;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.tile-balance.negative {
		color: var(--pico-del-color);
	}

	.tile-gain {
		font-size: 0.5em;
		font-weight: 600;
		color: var(--pico-muted-color);
		white-space: nowrap;
	}

	.tile-gain.gain {
		color: var(--pico-ins-color);
	}

	.tile-gain.loss {
		color: var(--pico-del-color);
	}

	.tile-link {
		padding: 0.5rem 1rem 0.75rem;
		font-size: 0.875rem;
	}
</style>
