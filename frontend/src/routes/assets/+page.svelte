<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import { onMount } from 'svelte';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import LandmarkIcon from '$lib/components/icons/LandmarkIcon.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import AssetDialog from '$lib/components/AssetDialog.svelte';
	import AssetTypeIcon from '$lib/components/AssetTypeIcon.svelte';
	import { assetTotalInCents } from '$lib/assets';
	import { formatCurrency } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import type { Asset } from '$lib/types';

	let { data } = $props();

	// A dropped order shows at once; it is dropped again once the reload has it.
	let pendingOrder: number[] | null = $state(null);

	// The API returns the assets in the user's order.
	const assets: Asset[] = $derived.by(() => {
		if (pendingOrder === null) return data.assets;
		const rank = new Map(pendingOrder.map((id, i) => [id, i]));
		return [...data.assets].sort((a, b) => (rank.get(a.id) ?? 0) - (rank.get(b.id) ?? 0));
	});
	const totalInCents = $derived(assetTotalInCents(data.assets));

	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedAsset is null when adding.
	let dialogOpen = $state(false);
	let editedAsset: Asset | null = $state(null);

	function openDialog(asset: Asset | null) {
		message = '';
		errorMessage = '';
		editedAsset = asset;
		dialogOpen = true;
	}

	async function handleSaved(saved: Asset, isNew: boolean) {
		await invalidateAll();
		message = isNew ? t().messages.added(saved.description) : t().messages.saved(saved.description);
	}

	async function handleDeleted(deleted: Asset) {
		await invalidateAll();
		message = t().messages.deleted(deleted.description);
	}

	// Drag and drop changes the order. Only with a mouse, like on Accounts:
	// touch screens get no handle.
	let canDrag = $state(false);
	onMount(() => {
		const query = window.matchMedia('(hover: hover) and (pointer: fine)');
		canDrag = query.matches;
		const update = () => (canDrag = query.matches);
		query.addEventListener('change', update);
		return () => query.removeEventListener('change', update);
	});

	let draggedId: number | null = $state(null);
	let dropTarget: { id: number; after: boolean } | null = $state(null);

	function handleDragStart(e: DragEvent, asset: Asset) {
		draggedId = asset.id;
		if (e.dataTransfer) {
			e.dataTransfer.effectAllowed = 'move';
			e.dataTransfer.setData('text/plain', String(asset.id));
		}
	}

	function handleDragOver(e: DragEvent, asset: Asset) {
		if (draggedId === null || draggedId === asset.id) {
			if (dropTarget?.id === asset.id) dropTarget = null;
			return;
		}
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
		// The tiles flow in rows, so the drop side is left or right of the tile.
		const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
		dropTarget = { id: asset.id, after: e.clientX > rect.left + rect.width / 2 };
	}

	function handleDragEnd() {
		draggedId = null;
		dropTarget = null;
	}

	async function handleDrop(e: DragEvent) {
		e.preventDefault();
		const moved = draggedId;
		const target = dropTarget;
		handleDragEnd();
		if (moved === null || target === null) return;

		const ids = assets.map((a) => a.id).filter((id) => id !== moved);
		ids.splice(ids.indexOf(target.id) + (target.after ? 1 : 0), 0, moved);

		message = '';
		errorMessage = '';
		pendingOrder = ids;
		try {
			const res = await fetch('/api/assets/order', {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ assetIds: ids })
			});
			if (!res.ok) {
				errorMessage = t().assets.orderFailed(await res.text());
				return;
			}
			await invalidateAll();
		} finally {
			pendingOrder = null;
		}
	}
</script>

<h2>{t().nav.assets}</h2>

{#snippet totalIcon()}<LandmarkIcon />{/snippet}

<StatRow>
	<StatTile
		label={t().assets.total}
		amountInCents={totalInCents}
		icon={totalIcon}
		title={t().assets.totalTitle}
	/>
</StatRow>

<article>
	<header class="toolbar">
		{#if canDrag && assets.length > 1}
			<small class="drag-hint">{t().assets.dragHint}</small>
		{/if}
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>{t().assets.add}</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if assets.length > 0}
		<ul class="tiles">
			{#each assets as asset (asset.id)}
				<li
					class="tile"
					class:draggable={canDrag}
					class:dragging={draggedId === asset.id}
					class:drop-before={dropTarget?.id === asset.id && !dropTarget.after}
					class:drop-after={dropTarget?.id === asset.id && dropTarget.after}
					draggable={canDrag}
					ondragstart={(e) => handleDragStart(e, asset)}
					ondragover={(e) => handleDragOver(e, asset)}
					ondragleave={() => {
						if (dropTarget?.id === asset.id) dropTarget = null;
					}}
					ondrop={handleDrop}
					ondragend={handleDragEnd}
				>
					<div class="tile-head">
						{#if canDrag}
							<span class="drag-handle" title={t().assets.dragToReorder} aria-hidden="true">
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
						<span class="type-icon" title={t().assets.types[asset.type]}>
							<AssetTypeIcon type={asset.type} />
						</span>
						<span class="tile-name" title={asset.description}>{asset.description}</span>
						<button
							type="button"
							class="icon-btn"
							title={t().common.edit}
							aria-label={t().common.editItem(asset.description)}
							onclick={() => openDialog(asset)}
						>
							<EditIcon />
						</button>
					</div>
					<span class="tile-sub">
						{t().assets.types[asset.type]} · {t().stocks.asOf(
							formatDay(asset.valuationDate.slice(0, 10), 'numeric')
						)}
					</span>
					<span class="tile-balance">{formatCurrency(asset.valueInCents)}</span>
				</li>
			{/each}
		</ul>
	{:else}
		<p>{t().assets.none}</p>
	{/if}
</article>

<AssetDialog
	bind:open={dialogOpen}
	asset={editedAsset}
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

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.drag-hint {
		margin-right: auto;
		color: var(--pico-muted-color);
	}

	.message {
		color: var(--pico-ins-color);
	}

	.error-message {
		color: var(--pico-del-color);
	}

	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: 1rem;
		margin: 0;
		padding: 0;
	}

	.tile {
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		margin: 0;
		padding: 0.75rem 0.5rem 0.75rem 1rem;
		background: var(--pico-card-sectioning-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-left: 4px solid var(--pico-primary);
		border-radius: var(--pico-border-radius);
	}

	.tile-head {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.type-icon {
		display: inline-flex;
		flex-shrink: 0;
		color: var(--pico-muted-color);
	}

	.tile-name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: bold;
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

	.tile-sub {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.tile-balance {
		margin-top: 0.5rem;
		font-size: 1.25rem;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.drag-handle {
		display: inline-flex;
		flex-shrink: 0;
		margin-left: -0.5rem;
		margin-right: -0.25rem;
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
</style>
