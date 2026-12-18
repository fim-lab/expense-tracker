<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import ColorSwatches from '$lib/components/ColorSwatches.svelte';
	import TagChip from '$lib/components/TagChip.svelte';
	import { formatCurrency } from '$lib/utils';
	import { pickableBudgets } from '$lib/goals';
	import type { Budget, Goal, Tag } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The goal to edit, or null to add a new one. */
		goal: Goal | null;
		/** Offered as the source of a new goal's starting amount. */
		budgets: Budget[];
		tags?: Tag[];
		/**
		 * Called after a successful save, before the dialog closes. warning is
		 * set when the goal was saved but its starting amount was not moved.
		 */
		onsaved: (saved: Goal, isNew: boolean, warning?: string) => Promise<void> | void;
		/** Called after the goal was deleted, before the dialog closes. */
		ondeleted: (deleted: Goal) => Promise<void> | void;
	}

	let { open = $bindable(), goal, budgets, tags = [], onsaved, ondeleted }: Props = $props();

	const DEFAULT_COLOR = '#0ea5e9';

	let dialog: HTMLDialogElement | undefined = $state();

	let name = $state('');
	let target: number | null = $state(null);
	let targetDate = $state('');
	let color = $state(DEFAULT_COLOR);
	let tagIds: number[] = $state([]);
	let startAmount: number | null = $state(null);
	let startBudgetId = $state(0);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(goal === null);
	const budgetOptions = $derived(pickableBudgets(budgets));
	const startCents = $derived(Math.max(0, Math.round((Number(startAmount) || 0) * 100)));

	function reset() {
		name = goal?.name ?? '';
		target = goal ? goal.targetCents / 100 : null;
		targetDate = goal?.targetDate ? goal.targetDate.slice(0, 10) : '';
		color = goal?.color ?? DEFAULT_COLOR;
		tagIds = [...(goal?.tagIds ?? [])];
		startAmount = null;
		startBudgetId = 0;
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

	function toggleTag(id: number) {
		tagIds = tagIds.includes(id) ? tagIds.filter((other) => other !== id) : [...tagIds, id];
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';

		const targetCents = Math.round((Number(target) || 0) * 100);
		if (targetCents <= 0) {
			errorMessage = t().goals.targetPositive;
			return;
		}
		if (isNew && startCents > 0 && !startBudgetId) {
			errorMessage = t().goals.startBudgetMissing;
			return;
		}

		const payload = {
			name: name.trim(),
			targetCents,
			targetDate: targetDate ? `${targetDate}T12:00:00Z` : null,
			color,
			tagIds: tagIds.filter((id) => tags.some((tag) => tag.id === id))
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/goals' : `/api/goals/${goal!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().goals.saveFailed(await res.text());
				return;
			}
			let saved: Goal = await res.json();

			// The starting amount is a transfer out of a budget, so budgets and
			// accounts stay in step.
			if (isNew && startCents > 0) {
				const transfer = await fetch('/api/goals/transfer', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						from: { kind: 'BUDGET', id: startBudgetId },
						to: { kind: 'GOAL', id: saved.id },
						amount: startCents
					})
				});
				if (!transfer.ok) {
					// The goal exists now: staying open would let a second save
					// create it twice, so close and let the page say what failed.
					await onsaved(saved, true, t().goals.startFailed(await transfer.text()));
					close();
					return;
				}
				saved = { ...saved, balanceCents: startCents, canDelete: false };
			}

			await onsaved(saved, isNew);
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!goal) return;
		if (!confirm(t().goals.deleteConfirm(goal.name))) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/goals/${goal.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().goals.deleteFailed(await res.text());
				return;
			}
			await ondeleted(goal);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="goal-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="goal-dialog-title">{isNew ? t().goals.add : t().goals.edit}</h3>
		</header>

		<form id="goal-form" onsubmit={handleSubmit}>
			<label>
				{t().common.name}
				<input type="text" bind:value={name} placeholder={t().goals.namePlaceholder} required />
			</label>

			<div class="grid">
				<label>
					{t().goals.target}
					<input type="number" bind:value={target} step="0.01" min="0.01" required />
				</label>
				<label>
					{t().goals.targetDate}
					<input type="date" bind:value={targetDate} />
					<small>{t().goals.optional}</small>
				</label>
			</div>

			{#if isNew}
				<div class="grid">
					<label>
						{t().goals.startAmount}
						<input
							type="number"
							bind:value={startAmount}
							step="0.01"
							min="0"
							placeholder={t().goals.optional}
						/>
					</label>
					<label>
						{t().goals.startFrom}
						<select bind:value={startBudgetId} disabled={startCents === 0}>
							<option value={0} disabled>{t().common.selectBudget}</option>
							{#each budgetOptions as budget (budget.id)}
								<option value={budget.id}>
									{budget.name} ({formatCurrency(budget.balanceCents)})
								</option>
							{/each}
						</select>
					</label>
				</div>
				<small class="hint">{t().goals.startHint}</small>
			{:else if goal}
				<p class="saved">
					{t().goals.saved}: <strong>{formatCurrency(goal.balanceCents)}</strong>
					<br /><small>{t().goals.balanceHint}</small>
				</p>
			{/if}

			<fieldset>
				<legend>{t().goals.color}</legend>
				<ColorSwatches bind:value={color} />
			</fieldset>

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

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			{#if !isNew && goal}
				<button
					type="button"
					class="secondary outline delete-btn"
					onclick={handleDelete}
					disabled={saving || !goal.canDelete}
					title={goal.canDelete ? undefined : t().goals.cannotDelete}
				>
					{t().common.delete}
				</button>
			{/if}
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="goal-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	fieldset {
		margin: 0 0 var(--pico-spacing);
		padding: 0;
		border: none;
	}

	.hint {
		display: block;
		margin: -0.5rem 0 var(--pico-spacing);
		color: var(--pico-muted-color);
	}

	.saved {
		margin-bottom: var(--pico-spacing);
	}

	.saved small {
		color: var(--pico-muted-color);
	}

	.tag-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
	}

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

	.delete-btn {
		margin-right: auto;
		color: var(--pico-del-color);
		border-color: var(--pico-del-color);
	}

	.error-message {
		color: var(--pico-del-color);
		margin-bottom: 0;
	}
</style>
