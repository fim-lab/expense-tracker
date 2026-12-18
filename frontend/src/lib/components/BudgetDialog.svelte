<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import type { Budget } from '$lib/types';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';
	import {
		BUDGET_COLORS,
		BUDGET_ICONS,
		DEFAULT_BUDGET_COLOR,
		DEFAULT_BUDGET_ICON
	} from '$lib/budgetIcons';
	import { buildBudgetTree, flattenBudgetTree, subtreeIds } from '$lib/budgets';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The budget to edit, or null to add a new one. */
		budget: Budget | null;
		/** All budgets of the user, to pick the parent from. */
		budgets: Budget[];
		/** Called after a successful save, before the dialog closes. */
		onsaved: (name: string, isNew: boolean) => Promise<void> | void;
	}

	let { open = $bindable(), budget, budgets, onsaved }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let name = $state('');
	let limit: number | null = $state(null);
	let parentId = $state(0);
	let color = $state(DEFAULT_BUDGET_COLOR);
	let icon = $state(DEFAULT_BUDGET_ICON);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(budget === null);
	const tree = $derived(buildBudgetTree(budgets));

	// A budget cannot move below itself or one of its own descendants.
	const parentOptions = $derived.by(() => {
		const excluded = budget ? subtreeIds(tree, budget.id) : new Set<number>();
		return flattenBudgetTree(tree).filter((n) => !excluded.has(n.budget.id));
	});

	const isPresetColor = $derived(BUDGET_COLORS.includes(color.toLowerCase()));

	function reset() {
		name = budget?.name ?? '';
		limit = budget ? budget.limitCents / 100 : null;
		parentId = budget?.parentId ?? 0;
		color = budget?.color || DEFAULT_BUDGET_COLOR;
		icon = budget?.icon && budget.icon in BUDGET_ICONS ? budget.icon : DEFAULT_BUDGET_ICON;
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

		const limitCents = Math.round((limit ?? 0) * 100);
		if (!name.trim()) {
			errorMessage = t().common.nameMissing;
			return;
		}
		if (limitCents <= 0) {
			errorMessage = t().budgets.limitPositive;
			return;
		}

		// Spread the existing budget so fields this dialog does not edit
		// (group, visibility) are sent back unchanged.
		const payload = {
			...(budget ?? {}),
			name: name.trim(),
			limitCents,
			parentId: parentId || null,
			color,
			icon
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/budgets' : `/api/budgets/${budget!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().budgets.saveFailed(await res.text());
				return;
			}
			await onsaved(payload.name, isNew);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="budget-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="budget-dialog-title">{isNew ? t().budgets.add : t().budgets.edit}</h3>
		</header>

		<form id="budget-form" onsubmit={handleSubmit}>
			<div class="name-row">
				<BudgetIcon {icon} {color} size={2.5} />
				<label>
					{t().common.name}
					<input type="text" bind:value={name} placeholder={t().budgets.namePlaceholder} required />
				</label>
			</div>

			<div class="grid">
				<label>
					{t().budgets.limit}
					<input type="number" bind:value={limit} step="0.01" min="0.01" required />
				</label>
				<label>
					{t().budgets.parent}
					<select bind:value={parentId}>
						<option value={0}>{t().budgets.noParent}</option>
						{#each parentOptions as node (node.budget.id)}
							<option value={node.budget.id}>
								{'   '.repeat(node.depth)}{node.budget.name}
							</option>
						{/each}
					</select>
				</label>
			</div>

			<fieldset>
				<legend>{t().tags.color}</legend>
				<div class="swatches">
					{#each BUDGET_COLORS as swatch (swatch)}
						<button
							type="button"
							class="swatch"
							class:selected={color.toLowerCase() === swatch}
							style:background={swatch}
							aria-label={t().colors.swatch(swatch)}
							aria-pressed={color.toLowerCase() === swatch}
							onclick={() => (color = swatch)}
						></button>
					{/each}
					<label
						class="swatch custom"
						class:selected={!isPresetColor}
						title={t().colors.custom}
						style:background={isPresetColor ? undefined : color}
					>
						<input type="color" bind:value={color} aria-label={t().colors.custom} />
					</label>
				</div>
			</fieldset>

			<fieldset>
				<legend>{t().budgets.icon}</legend>
				<div class="icons">
					{#each Object.keys(BUDGET_ICONS) as key (key)}
						<button
							type="button"
							class="icon-option"
							class:selected={icon === key}
							title={t().budgetIcons[key]}
							aria-label={t().budgetIcons[key]}
							aria-pressed={icon === key}
							onclick={() => (icon = key)}
						>
							<BudgetIcon icon={key} color={icon === key ? color : undefined} size={2} />
						</button>
					{/each}
				</div>
			</fieldset>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="budget-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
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

	.name-row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	.name-row label {
		flex: 1;
	}

	.swatches,
	.icons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
	}

	.swatch {
		position: relative;
		width: 1.75rem;
		height: 1.75rem;
		margin: 0;
		padding: 0;
		border: 2px solid transparent;
		border-radius: 50%;
		outline-offset: 2px;
		cursor: pointer;
	}

	.swatch.selected {
		outline: 2px solid var(--pico-contrast);
	}

	.swatch.custom {
		overflow: hidden;
		background: conic-gradient(red, yellow, lime, aqua, blue, magenta, red);
	}

	/* The native color input stays clickable but invisible over the swatch. */
	.swatch.custom input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0;
		border: none;
		opacity: 0;
		cursor: pointer;
	}

	.icon-option {
		display: inline-flex;
		width: auto;
		margin: 0;
		padding: 0.125rem;
		border: 2px solid transparent;
		border-radius: 50%;
		background: transparent;
	}

	.icon-option.selected {
		border-color: var(--pico-contrast);
	}

	/* Unselected icons in neutral grey so the chosen one stands out. */
	.icon-option:not(.selected) :global(.badge) {
		background: var(--pico-muted-color) !important;
		opacity: 0.6;
	}

	.icon-option:hover :global(.badge) {
		opacity: 1;
	}

	.error-message {
		color: var(--pico-del-color);
		margin-bottom: 0;
	}
</style>
