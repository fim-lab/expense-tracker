<script lang="ts">
	import { resolve } from '$app/paths';
	import { SvelteMap } from 'svelte/reactivity';
	import TagChip from '$lib/components/TagChip.svelte';
	import { budgetKey, goalKey, parseTargetKey, pickableBudgets, type TargetKey } from '$lib/goals';
	import { t } from '$lib/i18n.svelte';
	import type { Budget, Goal, Tag, TransactionDTO, Wallet } from '$lib/types';

	interface Props {
		/** The selected transactions. */
		rows: TransactionDTO[];
		budgets: Budget[];
		goals: Goal[];
		wallets: Wallet[];
		tags: Tag[];
		/** Called after the changes were saved. */
		onsaved: () => Promise<void> | void;
		/** Drops the selection, and the bar with it. */
		onclear: () => void;
	}

	let { rows, budgets, goals, wallets, tags, onsaved, onclear }: Props = $props();

	// What is chosen here is only collected; it is sent once the user confirms.
	let target: TargetKey = $state('');
	/** 0 leaves the account as it is. */
	let walletId = $state(0);
	const tagChanges = new SvelteMap<number, 'add' | 'remove'>();

	let dialog: HTMLDialogElement | undefined = $state();
	let saving = $state(false);
	let errorMessage = $state('');

	const budgetOptions = $derived(pickableBudgets(budgets));
	// An expense the partner paid is on no account, so it cannot be moved.
	const movable = $derived(rows.filter((tx) => tx.debtShareInCents >= 0).length);

	function taggedCount(tagId: number): number {
		return rows.filter((tx) => tx.tagIds?.includes(tagId)).length;
	}

	/**
	 * What a click on the tag does next: add it to all rows, remove it from all
	 * of them, or go back to no change. Steps without an effect are left out.
	 */
	function nextTagChange(tagId: number): 'add' | 'remove' | null {
		const current = tagChanges.get(tagId);
		const count = taggedCount(tagId);
		if (!current && count < rows.length) return 'add';
		if (current !== 'remove' && count > 0) return 'remove';
		return null;
	}

	function toggleTag(tagId: number) {
		const next = nextTagChange(tagId);
		if (next) tagChanges.set(tagId, next);
		else tagChanges.delete(tagId);
	}

	/** One sentence per change, as shown before saving. */
	const changes = $derived.by(() => {
		const list: string[] = [];
		const { budgetId, goalId } = parseTargetKey(target);
		const budget = budgets.find((b) => b.id === budgetId);
		const goal = goals.find((g) => g.id === goalId);
		const wallet = wallets.find((w) => w.id === walletId);
		if (budget) list.push(t().bulkEdit.setBudget(budget.name, rows.length));
		if (goal) list.push(t().bulkEdit.setGoal(goal.name, rows.length));
		if (wallet && movable > 0) list.push(t().bulkEdit.setAccount(wallet.name, movable));
		for (const tag of tags) {
			const change = tagChanges.get(tag.id);
			if (change === 'add') list.push(t().bulkEdit.addTag(tag.name, rows.length));
			if (change === 'remove') list.push(t().bulkEdit.removeTag(tag.name, rows.length));
		}
		return list;
	});

	function askToSave() {
		errorMessage = '';
		dialog?.showModal();
	}

	async function save() {
		const tagIds = (kind: 'add' | 'remove') =>
			tags.filter((tag) => tagChanges.get(tag.id) === kind).map((tag) => tag.id);

		errorMessage = '';
		saving = true;
		try {
			const res = await fetch('/api/transactions/bulk', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					transactionIds: rows.map((tx) => tx.id),
					...parseTargetKey(target),
					walletId: walletId || null,
					addTagIds: tagIds('add'),
					removeTagIds: tagIds('remove')
				})
			});
			if (!res.ok) {
				errorMessage = t().bulkEdit.saveFailed(await res.text());
				return;
			}
			dialog?.close();
			await onsaved();
		} catch (error) {
			errorMessage = t().bulkEdit.saveFailed(String(error));
		} finally {
			saving = false;
		}
	}
</script>

<div class="bulk-bar">
	<div class="line">
		<span class="count">{t().transactions.selected(rows.length)}</span>
		<label>
			{goals.length > 0 ? t().transactions.budgetOrGoal : t().common.budget}
			<select bind:value={target}>
				<option value="">{t().bulkEdit.unchanged}</option>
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
		<label>
			{t().common.account}
			<select
				bind:value={walletId}
				disabled={movable === 0}
				title={movable === 0 ? t().bulkEdit.withoutAccount(rows.length) : undefined}
			>
				<option value={0}>{t().bulkEdit.unchanged}</option>
				{#each wallets as wallet (wallet.id)}
					<option value={wallet.id}>{wallet.name}</option>
				{/each}
			</select>
		</label>
		<div class="actions">
			<button type="button" class="link-btn" onclick={onclear}>{t().filters.clear}</button>
			<button type="button" class="save-btn" disabled={changes.length === 0} onclick={askToSave}
				>{t().common.save}</button
			>
		</div>
	</div>

	<div class="line">
		{#if tags.length > 0}
			<span class="hint">{t().transactions.bulkHint}</span>
			<!-- No role="group": Pico styles that as a joined button group. -->
			<div class="tags">
				{#each tags as tag (tag.id)}
					{@const change = tagChanges.get(tag.id)}
					{@const next = nextTagChange(tag.id)}
					<TagChip
						{tag}
						size="sm"
						selected={change ? change === 'add' : taggedCount(tag.id) === rows.length}
						suffix={change === 'add' ? '+' : change === 'remove' ? '−' : undefined}
						title={next === 'add'
							? t().transactions.bulkAdd(tag.name)
							: next === 'remove'
								? t().transactions.bulkRemove(tag.name)
								: t().bulkEdit.keepTag(tag.name)}
						onclick={() => toggleTag(tag.id)}
					/>
				{/each}
			</div>
		{:else}
			<small
				><a href={resolve('/tags')}>{t().transactions.createTags}</a>
				{t().transactions.createTagsAfter}</small
			>
		{/if}
	</div>
</div>

<dialog
	bind:this={dialog}
	aria-labelledby="bulk-edit-title"
	oncancel={(e) => saving && e.preventDefault()}
>
	<article>
		<header>
			<h3 id="bulk-edit-title">{t().bulkEdit.confirmTitle}</h3>
		</header>

		{#if changes.length === 1}
			<p>{changes[0]}</p>
		{:else}
			<ul>
				{#each changes as change (change)}
					<li>{change}</li>
				{/each}
			</ul>
		{/if}
		{#if walletId && movable < rows.length}
			<p><small>{t().bulkEdit.withoutAccount(rows.length - movable)}</small></p>
		{/if}
		{#if errorMessage}
			<p class="error-message" role="alert">{errorMessage}</p>
		{/if}

		<footer>
			<button type="button" class="secondary" onclick={() => dialog?.close()} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="button" onclick={save} disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.bulk-bar {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin-bottom: var(--pico-spacing);
		padding: 0.5rem 0.75rem;
		border-radius: var(--pico-border-radius);
		background: var(--selected-background);
		font-size: 0.875rem;
	}

	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
	}

	.count {
		font-weight: 600;
	}

	.hint {
		color: var(--pico-muted-color);
	}

	label {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0;
		font-size: inherit;
		white-space: nowrap;
	}

	select {
		width: auto;
		max-width: 13rem;
		height: auto;
		margin: 0;
		padding-top: 0.25rem;
		padding-bottom: 0.25rem;
		font-size: inherit;
		text-overflow: ellipsis;
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
		flex: 1 1 auto;
	}

	.tags :global(.chip.sm) {
		padding: 0.1rem 0.55rem;
		font-size: 0.8rem;
	}

	.actions {
		display: flex;
		align-items: center;
		gap: 1rem;
		margin-left: auto;
	}

	.link-btn {
		width: auto;
		margin: 0;
		padding: 0;
		border: none;
		background: none;
		color: var(--pico-primary);
		font-size: inherit;
		text-decoration: underline;
	}

	.save-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
		font-size: inherit;
	}

	footer {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
	}

	footer button {
		width: auto;
		margin: 0;
	}

	.error-message {
		color: var(--pico-del-color);
	}

	@media (max-width: 768px) {
		label {
			flex: 1 1 100%;
			justify-content: space-between;
		}

		select {
			flex: 0 1 60%;
			max-width: 60%;
		}
	}
</style>
