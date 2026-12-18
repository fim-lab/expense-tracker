<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import { onMount, type Snippet } from 'svelte';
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

	type AccountType = Account['type'];

	let { data } = $props();

	// A dropped order shows at once; it is dropped again once the reload has it.
	let pendingOrder: { type: AccountType; ids: number[] } | null = $state(null);

	function inPendingOrder<T extends { id: number }>(type: AccountType, items: T[]): T[] {
		if (pendingOrder?.type !== type) return items;
		const rank = new Map(pendingOrder.ids.map((id, i) => [id, i]));
		return [...items].sort((a, b) => (rank.get(a.id) ?? 0) - (rank.get(b.id) ?? 0));
	}

	// The API returns both lists in the user's order.
	const walletAccounts: Account[] = $derived(
		inPendingOrder('WALLET', data.wallets).map((wallet) => ({ type: 'WALLET' as const, wallet }))
	);
	const depotAccounts: Account[] = $derived(
		inPendingOrder('DEPOT', data.depots).map((depot) => ({ type: 'DEPOT' as const, depot }))
	);

	function accountId(account: Account): number {
		return account.type === 'WALLET' ? account.wallet.id : account.depot.id;
	}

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

	// Drag and drop reorders wallets among wallets and depots among depots. Only
	// with a mouse: touch screens get no handle, which keeps the tiles clean there.
	let canDrag = $state(false);
	onMount(() => {
		const query = window.matchMedia('(hover: hover) and (pointer: fine)');
		canDrag = query.matches;
		const update = () => (canDrag = query.matches);
		query.addEventListener('change', update);
		return () => query.removeEventListener('change', update);
	});

	let dragged: { type: AccountType; id: number } | null = $state(null);
	let dropTarget: { type: AccountType; id: number; after: boolean } | null = $state(null);

	function isDropTarget(account: Account, after: boolean): boolean {
		return (
			dropTarget?.type === account.type &&
			dropTarget.id === accountId(account) &&
			dropTarget.after === after
		);
	}

	function handleDragStart(e: DragEvent, account: Account) {
		dragged = { type: account.type, id: accountId(account) };
		if (e.dataTransfer) {
			e.dataTransfer.effectAllowed = 'move';
			e.dataTransfer.setData('text/plain', String(dragged.id));
		}
	}

	function handleDragOver(e: DragEvent, account: Account) {
		const id = accountId(account);
		if (dragged === null || dragged.type !== account.type || dragged.id === id) {
			if (dropTarget?.type === account.type && dropTarget.id === id) dropTarget = null;
			return;
		}
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
		// The tiles flow in rows, so the drop side is left or right of the tile.
		const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
		dropTarget = { type: account.type, id, after: e.clientX > rect.left + rect.width / 2 };
	}

	function handleDragEnd() {
		dragged = null;
		dropTarget = null;
	}

	async function handleDrop(e: DragEvent) {
		e.preventDefault();
		const moved = dragged;
		const target = dropTarget;
		handleDragEnd();
		if (moved === null || target === null || moved.type !== target.type) return;

		const list = moved.type === 'WALLET' ? walletAccounts : depotAccounts;
		const ids = list.map(accountId).filter((id) => id !== moved.id);
		const index = ids.indexOf(target.id) + (target.after ? 1 : 0);
		ids.splice(index, 0, moved.id);

		message = '';
		errorMessage = '';
		pendingOrder = { type: moved.type, ids };
		const [path, key] =
			moved.type === 'WALLET'
				? ['/api/wallets/order', 'walletIds']
				: ['/api/depots/order', 'depotIds'];
		try {
			const res = await fetch(path, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ [key]: ids })
			});
			if (!res.ok) {
				errorMessage = t().accounts.orderFailed(await res.text());
				return;
			}
			await invalidateAll();
		} finally {
			pendingOrder = null;
		}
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

{#snippet tile(account: Account)}
	{@const name = account.type === 'WALLET' ? account.wallet.name : account.depot.name}
	{@const balance =
		account.type === 'WALLET' ? account.wallet.balanceCents : depotBalance(account.depot)}
	{@const color = account.type === 'WALLET' ? account.wallet.color : account.depot.color}
	{@const id = accountId(account)}
	<li
		class="tile"
		class:depot={account.type === 'DEPOT'}
		class:draggable={canDrag}
		class:dragging={dragged?.type === account.type && dragged.id === id}
		class:drop-before={isDropTarget(account, false)}
		class:drop-after={isDropTarget(account, true)}
		style:--account-color={color || undefined}
		draggable={canDrag}
		ondragstart={(e) => handleDragStart(e, account)}
		ondragover={(e) => handleDragOver(e, account)}
		ondragleave={() => {
			if (dropTarget?.type === account.type && dropTarget.id === id) dropTarget = null;
		}}
		ondrop={handleDrop}
		ondragend={handleDragEnd}
	>
		<div class="tile-main">
			<div class="tile-head">
				{#if canDrag}
					<span class="drag-handle" title={t().accounts.dragToReorder} aria-hidden="true">
						<svg viewBox="0 0 24 24" width="14" height="14">
							<circle cx="9" cy="6" r="1.6" fill="currentColor" />
							<circle cx="15" cy="6" r="1.6" fill="currentColor" />
							<circle cx="9" cy="12" r="1.6" fill="currentColor" />
							<circle cx="15" cy="12" r="1.6" fill="currentColor" />
							<circle cx="9" cy="18" r="1.6" fill="currentColor" />
							<circle cx="15" cy="18" r="1.6" fill="currentColor" />
						</svg>
					</span>
				{/if}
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
			<a class="tile-link" {href} draggable="false">{t().accounts.showTransactions}</a>
		{:else}
			<a
				class="tile-link"
				href={resolve('/depots/[id]', { id: String(account.depot.id) })}
				draggable="false"
			>
				{t().accounts.openDepot}
			</a>
		{/if}
	</li>
{/snippet}

{#snippet group(title: string, icon: Snippet, accounts: Account[])}
	{#if accounts.length > 0}
		<section class="group">
			<h3 class="group-title">
				<span class="group-icon">{@render icon()}</span>
				{title}
				<small class="group-count">{accounts.length}</small>
			</h3>
			<ul class="tiles">
				{#each accounts as account (`${account.type}-${accountId(account)}`)}
					{@render tile(account)}
				{/each}
			</ul>
		</section>
	{/if}
{/snippet}

<article>
	<header class="toolbar">
		{#if canDrag && (walletAccounts.length > 1 || depotAccounts.length > 1)}
			<small class="drag-hint">{t().accounts.dragHint}</small>
		{/if}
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

	{#if walletAccounts.length > 0 || depotAccounts.length > 0}
		{@render group(t().accounts.wallets, walletsIcon, walletAccounts)}
		{@render group(t().accounts.depots, depotsIcon, depotAccounts)}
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

	.drag-hint {
		margin-right: auto;
		color: var(--pico-muted-color);
	}

	/* Wallets and depots each get a titled group; a rule sets the second apart. */
	.group + .group {
		margin-top: 1.5rem;
		padding-top: 1.25rem;
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.group-title {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
		font-size: 1rem;
		color: var(--pico-muted-color);
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}

	.group-icon {
		display: inline-flex;
	}

	.group-count {
		padding: 0 0.45rem;
		border-radius: 1rem;
		background: var(--pico-muted-border-color);
		font-size: 0.75rem;
		font-weight: normal;
		letter-spacing: 0;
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

	.drag-handle {
		display: inline-flex;
		flex-shrink: 0;
		margin-left: -0.5rem;
		color: var(--pico-muted-color);
		cursor: grab;
	}

	.tile.draggable:hover .drag-handle {
		color: var(--pico-contrast);
	}

	.tile.dragging {
		opacity: 0.4;
	}

	/* The drop position: a line left or right of the tile. */
	.tile.drop-before {
		box-shadow: -0.5rem 0 0 -0.25rem var(--pico-primary);
	}

	.tile.drop-after {
		box-shadow: 0.5rem 0 0 -0.25rem var(--pico-primary);
	}

	.tile-name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: bold;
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
