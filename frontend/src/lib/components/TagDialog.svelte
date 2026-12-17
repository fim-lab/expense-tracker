<script lang="ts">
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import TagChip from '$lib/components/TagChip.svelte';
	import { BUDGET_COLORS } from '$lib/budgetIcons';
	import { DEFAULT_TAG_COLOR } from '$lib/tags';
	import type { Tag, TagDTO } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The tag to edit, or null to add a new one. */
		tag: TagDTO | null;
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Tag, isNew: boolean) => Promise<void> | void;
		/** Called after the tag was deleted, before the dialog closes. */
		ondeleted: (deleted: Tag) => Promise<void> | void;
	}

	let { open = $bindable(), tag, onsaved, ondeleted }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let name = $state('');
	let color = $state(DEFAULT_TAG_COLOR);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(tag === null);
	const isPresetColor = $derived(BUDGET_COLORS.includes(color.toLowerCase()));

	function reset() {
		name = tag?.name ?? '';
		color = tag?.color || DEFAULT_TAG_COLOR;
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

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/tags' : `/api/tags/${tag!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ name: name.trim(), color })
			});
			if (!res.ok) {
				errorMessage = `Could not save the tag: ${await res.text()}`;
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!tag) return;
		const usage =
			tag.transactionCount > 0
				? ` It is removed from ${tag.transactionCount} ${tag.transactionCount === 1 ? 'transaction' : 'transactions'}.`
				: '';
		if (!confirm(`Delete the tag "${tag.name}"?${usage}`)) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/tags/${tag.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = `Could not delete the tag: ${await res.text()}`;
				return;
			}
			await ondeleted(tag);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="tag-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="tag-dialog-title">{isNew ? 'Add tag' : 'Edit tag'}</h3>
		</header>

		<form id="tag-form" onsubmit={handleSubmit}>
			<div class="preview">
				<TagChip tag={{ name: name.trim() || 'Tag', color }} />
			</div>

			<label>
				Name
				<input type="text" bind:value={name} placeholder="Holiday, Car, Gifts, ..." required />
			</label>

			<fieldset>
				<legend>Color</legend>
				<div class="swatches">
					{#each BUDGET_COLORS as swatch (swatch)}
						<button
							type="button"
							class="swatch"
							class:selected={color.toLowerCase() === swatch}
							style:background={swatch}
							aria-label={`Color ${swatch}`}
							aria-pressed={color.toLowerCase() === swatch}
							onclick={() => (color = swatch)}
						></button>
					{/each}
					<label
						class="swatch custom"
						class:selected={!isPresetColor}
						title="Custom color"
						style:background={isPresetColor ? undefined : color}
					>
						<input type="color" bind:value={color} aria-label="Custom color" />
					</label>
				</div>
			</fieldset>

			{#if tag}
				<p class="usage">
					{#if tag.transactionCount > 0}
						Used by {tag.transactionCount}
						{tag.transactionCount === 1 ? 'transaction' : 'transactions'}.
						<!-- The path goes through resolve(); the rule rejects an appended query string. -->
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
						<a href={`${resolve('/transactions')}?tag_id=${String(tag.id)}`}>Show them →</a>
					{:else}
						Not used by any transaction yet.
					{/if}
				</p>
			{/if}

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			{#if !isNew}
				<button
					type="button"
					class="secondary outline delete-btn"
					onclick={handleDelete}
					disabled={saving}
				>
					Delete
				</button>
			{/if}
			<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
			<button type="submit" form="tag-form" disabled={saving} aria-busy={saving}>Save</button>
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

	.delete-btn {
		margin-right: auto;
		color: var(--pico-del-color);
		border-color: var(--pico-del-color);
	}

	.preview {
		display: flex;
		justify-content: center;
		margin-bottom: 1rem;
	}

	.swatches {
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

	.usage {
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.error-message {
		color: var(--pico-del-color);
		margin-bottom: 0;
	}
</style>
