<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import BanknoteIcon from '$lib/components/icons/BanknoteIcon.svelte';
	import ListIcon from '$lib/components/icons/ListIcon.svelte';
	import PieChartIcon from '$lib/components/icons/PieChartIcon.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { onMount, tick } from 'svelte';
	import BudgetIcon from '$lib/components/BudgetIcon.svelte';
	import RefreshIcon from '$lib/components/icons/RefreshIcon.svelte';
	import BudgetDialog from '$lib/components/BudgetDialog.svelte';
	import BudgetDetails from '$lib/components/BudgetDetails.svelte';
	import { formatCurrency } from '$lib/utils';
	import { buildBudgetTree, flattenBudgetTree, siblingsOf, type BudgetNode } from '$lib/budgets';
	import type { Budget } from '$lib/types';

	let { data } = $props();

	// A dropped order shows at once; it is dropped again once the reload has it.
	let pendingOrder: Map<number, number> | null = $state(null);
	const budgets: Budget[] = $derived(
		pendingOrder === null
			? data.budgets
			: data.budgets.map((b) =>
					pendingOrder!.has(b.id) ? { ...b, sortOrder: pendingOrder!.get(b.id) } : b
				)
	);
	const tree = $derived(buildBudgetTree(budgets));

	// Parents whose children are hidden; everything starts expanded.
	const collapsed = new SvelteSet<number>();
	const rows = $derived(flattenBudgetTree(tree, collapsed));

	// Roots already include their subtrees, so summing them counts each budget once.
	const totalLimitCents = $derived(tree.reduce((sum, n) => sum + n.totalLimitCents, 0));
	const totalBalanceCents = $derived(tree.reduce((sum, n) => sum + n.totalBalanceCents, 0));

	// The budget shown in the details panel.
	let selectedId: number | null = $state(null);
	const selected = $derived(
		selectedId === null
			? undefined
			: flattenBudgetTree(tree).find((n) => n.budget.id === selectedId)
	);
	// Names of the selected budget's ancestors, top-level first.
	const selectedPath = $derived.by(() => {
		const byId = new Map(data.budgets.map((b) => [b.id, b]));
		const names: string[] = [];
		let parentId = selected?.budget.parentId;
		while (parentId != null && byId.has(parentId) && names.length < data.budgets.length) {
			const parent = byId.get(parentId)!;
			names.unshift(parent.name);
			parentId = parent.parentId;
		}
		return names;
	});
	let refreshKey = $state(0);
	let detailsEl: HTMLElement | undefined = $state();

	async function select(id: number) {
		selectedId = id;
		// When the panel sits below the table (narrow screens), bring it into view.
		await tick();
		if (detailsEl && detailsEl.getBoundingClientRect().top > window.innerHeight) {
			detailsEl.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}
	}

	const busy = new SvelteSet<number>();
	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedBudget is null when adding.
	let dialogOpen = $state(false);
	let editedBudget: Budget | null = $state(null);

	function openDialog(budget: Budget | null) {
		message = '';
		errorMessage = '';
		editedBudget = budget;
		dialogOpen = true;
	}

	async function handleSaved(name: string, isNew: boolean) {
		await invalidateAll();
		refreshKey++;
		message = isNew ? t().messages.added(name) : t().messages.saved(name);
	}

	function toggle(id: number) {
		if (collapsed.has(id)) collapsed.delete(id);
		else collapsed.add(id);
	}

	// Shown as the row's tooltip when the figure includes children.
	function breakdown(node: BudgetNode, own: number, total: number): string | undefined {
		if (node.children.length === 0) return undefined;
		return t().budgets.breakdown(formatCurrency(own), formatCurrency(total - own));
	}

	function deleteTitle(node: BudgetNode): string {
		if (node.budget.canDelete) return t().common.delete;
		if (node.children.length > 0) return t().budgets.childrenFirst;
		return t().budgets.cannotDelete;
	}

	// Hidden budgets stay here but are not offered when booking.
	async function toggleVisibility(budget: Budget) {
		busy.add(budget.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/budgets/${budget.id}/visibility`, {
				method: 'PATCH',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ visible: !budget.visible })
			});
			if (!res.ok) {
				errorMessage = t().budgets.changeFailed(budget.name, await res.text());
				return;
			}
			await invalidateAll();
			message = budget.visible ? t().budgets.hid(budget.name) : t().budgets.showed(budget.name);
		} finally {
			busy.delete(budget.id);
		}
	}

	let recalculating = $state(false);

	// Repair tool: rebuilds every budget balance from its transactions.
	async function recalculateBalances() {
		if (!confirm(t().budgets.recalcConfirm)) return;
		message = '';
		errorMessage = '';
		recalculating = true;
		try {
			const res = await fetch('/api/budgets/recalculate', { method: 'POST' });
			if (!res.ok) {
				errorMessage = t().accounts.recalcFailed(await res.text());
				return;
			}
			await invalidateAll();
			refreshKey++;
			message = t().budgets.recalculated;
		} finally {
			recalculating = false;
		}
	}

	// Drag and drop reorders budgets among their siblings. Only with a mouse:
	// touch screens get no handle, which keeps the list clean there.
	let canDrag = $state(false);
	onMount(() => {
		const query = window.matchMedia('(hover: hover) and (pointer: fine)');
		canDrag = query.matches;
		const update = () => (canDrag = query.matches);
		query.addEventListener('change', update);
		return () => query.removeEventListener('change', update);
	});

	let dragId: number | null = $state(null);
	let dropTarget: { id: number; after: boolean } | null = $state(null);

	function isSibling(a: number, b: number): boolean {
		return siblingsOf(tree, a)?.some((n) => n.budget.id === b) ?? false;
	}

	function handleDragStart(e: DragEvent, id: number) {
		dragId = id;
		if (e.dataTransfer) {
			e.dataTransfer.effectAllowed = 'move';
			e.dataTransfer.setData('text/plain', String(id));
		}
	}

	function handleDragOver(e: DragEvent, id: number) {
		if (dragId === null || dragId === id || !isSibling(dragId, id)) {
			if (dropTarget?.id === id) dropTarget = null;
			return;
		}
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
		const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
		dropTarget = { id, after: e.clientY > rect.top + rect.height / 2 };
	}

	function handleDragEnd() {
		dragId = null;
		dropTarget = null;
	}

	async function handleDrop(e: DragEvent) {
		e.preventDefault();
		const moved = dragId;
		const target = dropTarget;
		handleDragEnd();
		if (moved === null || target === null) return;

		const ids = (siblingsOf(tree, moved) ?? [])
			.map((n) => n.budget.id)
			.filter((id) => id !== moved);
		const index = ids.indexOf(target.id) + (target.after ? 1 : 0);
		ids.splice(index, 0, moved);

		message = '';
		errorMessage = '';
		pendingOrder = new Map(ids.map((id, i) => [id, i]));
		try {
			const res = await fetch('/api/budgets/order', {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ budgetIds: ids })
			});
			if (!res.ok) {
				errorMessage = t().budgets.orderFailed(await res.text());
				return;
			}
			await invalidateAll();
		} finally {
			pendingOrder = null;
		}
	}

	async function deleteBudget(budget: Budget) {
		if (!confirm(t().budgets.deleteConfirm(budget.name))) return;
		busy.add(budget.id);
		message = '';
		errorMessage = '';
		try {
			const res = await fetch(`/api/budgets/${budget.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().budgets.deleteFailed(budget.name, await res.text());
				return;
			}
			if (selectedId === budget.id) selectedId = null;
			await invalidateAll();
		} finally {
			busy.delete(budget.id);
		}
	}
</script>

<h2>{t().nav.budgets}</h2>

{#snippet countIcon()}<ListIcon />{/snippet}
{#snippet limitIcon()}<PieChartIcon />{/snippet}
{#snippet balanceIcon()}<BanknoteIcon />{/snippet}

<StatRow>
	<StatTile
		label={t().nav.budgets}
		value={String(data.budgets.length)}
		icon={countIcon}
		tone="secondary"
	/>
	<StatTile
		label={t().common.budget}
		amountInCents={totalLimitCents}
		icon={limitIcon}
		title={t().budgets.limitsTitle}
	/>
	<StatTile
		label={t().budgets.balance}
		amountInCents={totalBalanceCents}
		icon={balanceIcon}
		tone={totalBalanceCents < 0 ? 'red' : 'green'}
	/>
</StatRow>

<div class="layout" class:with-details={selected !== undefined}>
	<article class="list">
		<header class="toolbar">
			{#if canDrag && rows.length > 1}
				<small class="drag-hint">{t().budgets.dragHint}</small>
			{/if}
			<div class="toolbar-actions">
				<button
					type="button"
					class="recalc-btn"
					disabled={recalculating}
					aria-busy={recalculating}
					title={t().budgets.recalcTitle}
					aria-label={t().budgets.recalcLabel}
					onclick={recalculateBalances}
				>
					<RefreshIcon />
				</button>
				<button type="button" class="add-btn" onclick={() => openDialog(null)}
					>{t().budgets.add}</button
				>
			</div>
		</header>

		{#if message}
			<p class="message" role="status">{message}</p>
		{/if}
		{#if errorMessage}
			<p class="error-message" role="alert">{errorMessage}</p>
		{/if}

		{#if rows.length > 0}
			<div class="table-wrap">
				<table class="striped">
					<thead>
						<tr>
							{#if canDrag}
								<th class="col-drag"><span class="visually-hidden">{t().budgets.move}</span></th>
							{/if}
							<th class="col-name">{t().common.name}</th>
							<th class="col-amount">{t().common.budget}</th>
							<th class="col-amount">{t().budgets.balance}</th>
						</tr>
					</thead>
					<tbody>
						{#each rows as node (node.budget.id)}
							{@const budget = node.budget}
							{@const hasChildren = node.children.length > 0}
							<!-- The name is a button for keyboard users; the row is a larger mouse target. -->
							<tr
								class:hidden-budget={!budget.visible}
								class:selected={budget.id === selectedId}
								class:dragging={budget.id === dragId}
								class:drop-before={dropTarget?.id === budget.id && !dropTarget.after}
								class:drop-after={dropTarget?.id === budget.id && dropTarget.after}
								draggable={canDrag}
								ondragstart={(e) => handleDragStart(e, budget.id)}
								ondragover={(e) => handleDragOver(e, budget.id)}
								ondragleave={() => {
									if (dropTarget?.id === budget.id) dropTarget = null;
								}}
								ondrop={handleDrop}
								ondragend={handleDragEnd}
								onclick={() => select(budget.id)}
							>
								{#if canDrag}
									<td class="col-drag" title={t().budgets.dragToReorder} aria-hidden="true">
										<svg viewBox="0 0 24 24" width="16" height="16">
											<circle cx="9" cy="6" r="1.6" fill="currentColor" />
											<circle cx="15" cy="6" r="1.6" fill="currentColor" />
											<circle cx="9" cy="12" r="1.6" fill="currentColor" />
											<circle cx="15" cy="12" r="1.6" fill="currentColor" />
											<circle cx="9" cy="18" r="1.6" fill="currentColor" />
											<circle cx="15" cy="18" r="1.6" fill="currentColor" />
										</svg>
									</td>
								{/if}
								<td class="col-name">
									<div class="name-cell" style:--depth={node.depth}>
										{#if hasChildren}
											<button
												type="button"
												class="toggle"
												class:collapsed={collapsed.has(budget.id)}
												aria-expanded={!collapsed.has(budget.id)}
												aria-label={collapsed.has(budget.id)
													? t().budgets.expand(budget.name)
													: t().budgets.collapse(budget.name)}
												onclick={(e) => {
													e.stopPropagation();
													toggle(budget.id);
												}}
											>
												<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
													<path d="M7 10l5 5 5-5z" fill="currentColor" />
												</svg>
											</button>
										{:else}
											<span class="toggle-spacer"></span>
										{/if}
										<BudgetIcon icon={budget.icon} color={budget.color} />
										<button
											type="button"
											class="name"
											class:parent={hasChildren}
											title={budget.name}
											aria-pressed={budget.id === selectedId}
											onclick={(e) => {
												e.stopPropagation();
												select(budget.id);
											}}
										>
											{budget.name}
										</button>
										{#if !budget.visible}
											<small class="hidden-label">{t().budgets.hidden}</small>
										{/if}
									</div>
								</td>
								<td
									class="col-amount"
									title={breakdown(node, budget.limitCents, node.totalLimitCents)}
								>
									{formatCurrency(node.totalLimitCents)}
								</td>
								<td
									class="col-amount"
									class:negative={node.totalBalanceCents < 0}
									title={breakdown(node, budget.balanceCents, node.totalBalanceCents)}
								>
									{formatCurrency(node.totalBalanceCents)}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{:else}
			<p>{t().budgets.none}</p>
		{/if}
	</article>

	{#if selected}
		<div class="details-wrap" bind:this={detailsEl}>
			<BudgetDetails
				node={selected}
				path={selectedPath}
				{refreshKey}
				busy={busy.has(selected.budget.id)}
				deleteTitle={deleteTitle(selected)}
				onedit={() => openDialog(selected.budget)}
				ondelete={() => deleteBudget(selected.budget)}
				ontogglevisibility={() => toggleVisibility(selected.budget)}
				onclose={() => (selectedId = null)}
			/>
		</div>
	{/if}
</div>

<BudgetDialog
	bind:open={dialogOpen}
	budget={editedBudget}
	budgets={data.budgets}
	onsaved={handleSaved}
/>

<style>
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--pico-block-spacing-vertical) 1.5rem;
		align-items: start;
	}

	.layout > :global(article) {
		margin: 0;
	}

	/* Side by side once there is room for both: the sidebar takes 13rem. */
	@media (min-width: 1280px) {
		.layout.with-details {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}

		.details-wrap {
			position: sticky;
			top: 1rem;
		}
	}

	.drag-hint {
		margin-right: auto;
		color: var(--pico-muted-color);
	}

	.col-drag {
		width: 1.75rem;
		padding-left: 0.25rem;
		padding-right: 0;
		color: var(--pico-muted-color);
		cursor: grab;
	}

	tr:hover .col-drag {
		color: var(--pico-contrast);
	}

	tbody tr.dragging {
		opacity: 0.4;
	}

	/* The drop position: a line above or below the row. */
	tbody tr.drop-before td {
		box-shadow: inset 0 2px 0 var(--pico-primary);
	}

	tbody tr.drop-after td {
		box-shadow: inset 0 -2px 0 var(--pico-primary);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

	tbody tr {
		cursor: pointer;
	}

	/* Pico stripes rows with a background on the cells. */
	tbody tr.selected td {
		background: var(--pico-primary-focus);
	}

	.name {
		min-width: 0;
		margin: 0;
		padding: 0;
		border: none;
		background: transparent;
		color: inherit;
		font: inherit;
		text-align: left;
	}

	.name:focus-visible {
		outline: 2px solid var(--pico-primary);
		outline-offset: 2px;
	}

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

	.table-wrap {
		overflow-x: auto;
	}

	table {
		margin-bottom: 0;
		table-layout: fixed;
	}

	th,
	td {
		white-space: nowrap;
		vertical-align: middle;
		padding-left: 0.5rem;
		padding-right: 0.5rem;
	}

	.col-name {
		overflow: hidden;
	}

	.name-cell {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-width: 0;
		padding-left: calc(var(--depth) * 1.75rem);
	}

	.name {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.name.parent {
		font-weight: 600;
	}

	.toggle,
	.toggle-spacer {
		flex-shrink: 0;
		width: 1.5rem;
		height: 1.5rem;
	}

	.toggle {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		margin: 0;
		padding: 0;
		border: none;
		border-radius: var(--pico-border-radius);
		background: transparent;
		color: var(--pico-muted-color);
	}

	.toggle:hover {
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
	}

	.toggle svg {
		transition: transform 0.15s ease;
	}

	.toggle.collapsed svg {
		transform: rotate(-90deg);
	}

	.hidden-budget .name,
	.hidden-budget .col-amount {
		color: var(--pico-muted-color);
	}

	.hidden-label {
		color: var(--pico-muted-color);
		font-size: 0.75em;
	}

	.col-amount {
		width: 7.5rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	td.col-amount.negative {
		color: var(--pico-del-color);
	}

	@media (max-width: 768px) {
		.table-wrap {
			margin-left: calc(var(--pico-block-spacing-horizontal) * -1);
			margin-right: calc(var(--pico-block-spacing-horizontal) * -1);
		}

		table {
			font-size: 0.8125rem;
		}

		th,
		td {
			padding-left: 0.375rem;
			padding-right: 0.375rem;
		}

		.name-cell {
			gap: 0.375rem;
			padding-left: calc(var(--depth) * 1rem);
		}

		.col-amount {
			width: 6rem;
		}
	}
</style>
