<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import TagChip from '$lib/components/TagChip.svelte';
	import TagDialog from '$lib/components/TagDialog.svelte';
	import type { Tag, TagDTO } from '$lib/types';

	let { data } = $props();

	const tags: TagDTO[] = $derived(data.tags);

	let message = $state('');

	// One dialog for adding and editing: editedTag is null when adding.
	let dialogOpen = $state(false);
	let editedTag: TagDTO | null = $state(null);

	function openDialog(tag: TagDTO | null) {
		message = '';
		editedTag = tag;
		dialogOpen = true;
	}

	async function handleSaved(saved: Tag, isNew: boolean) {
		await invalidateAll();
		message = `${isNew ? 'Added' : 'Saved'} "${saved.name}".`;
	}

	async function handleDeleted(deleted: Tag) {
		await invalidateAll();
		message = `Deleted "${deleted.name}".`;
	}
</script>

<h2>Tags</h2>

<article>
	<header class="toolbar">
		<span class="summary">
			Tags label transactions across budgets and accounts. Click a tag to edit it.
		</span>
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>Add tag</button>
	</header>

	{#if tags.length > 0}
		<ul class="chips">
			{#each tags as tag (tag.id)}
				<li>
					<TagChip
						{tag}
						suffix={String(tag.transactionCount)}
						title={`${tag.transactionCount} ${tag.transactionCount === 1 ? 'transaction' : 'transactions'}`}
						onclick={() => openDialog(tag)}
					/>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="empty">No tags yet. Add one, then pick it when booking or editing a transaction.</p>
	{/if}

	{#if message}
		<footer>
			<p class="message" role="status">{message}</p>
		</footer>
	{/if}
</article>

<TagDialog bind:open={dialogOpen} tag={editedTag} onsaved={handleSaved} ondeleted={handleDeleted} />

<style>
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}

	.summary {
		color: var(--pico-muted-color);
	}

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
	}

	.chips li {
		list-style: none;
		margin: 0;
	}

	.empty {
		margin: 0;
		color: var(--pico-muted-color);
	}

	.message {
		margin: 0;
		color: var(--pico-muted-color);
	}
</style>
