<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { localToday } from '$lib/recurrence';
	import AssetTypeIcon from '$lib/components/AssetTypeIcon.svelte';
	import { ASSET_TYPES } from '$lib/assets';
	import type { Asset, AssetType } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The asset to edit, or null to add a new one. */
		asset: Asset | null;
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Asset, isNew: boolean) => Promise<void> | void;
		/** Called after the asset was deleted, before the dialog closes. */
		ondeleted: (deleted: Asset) => Promise<void> | void;
	}

	let { open = $bindable(), asset, onsaved, ondeleted }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let description = $state('');
	let type: AssetType = $state('REAL_ESTATE');
	let value: number | null = $state(null);
	let valuationDate = $state('');
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(asset === null);

	function reset() {
		description = asset?.description ?? '';
		type = asset?.type ?? 'REAL_ESTATE';
		value = asset ? asset.valueInCents / 100 : null;
		valuationDate = asset ? asset.valuationDate.slice(0, 10) : localToday();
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

		// An emptied number input binds to null (or an empty string in some browsers).
		const valueNumber = value === null || String(value) === '' ? null : Number(value);
		if (valueNumber === null || valueNumber < 0) {
			errorMessage = t().assets.valueNegative;
			return;
		}
		if (!valuationDate) {
			errorMessage = t().assets.valuationDateMissing;
			return;
		}

		const payload = {
			description: description.trim(),
			type,
			valueInCents: Math.round(valueNumber * 100),
			valuationDate: `${valuationDate}T12:00:00Z`
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/assets' : `/api/assets/${asset!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().assets.saveFailed(await res.text());
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!asset) return;
		if (!confirm(t().assets.deleteConfirm(asset.description))) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/assets/${asset.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().assets.deleteFailed(await res.text());
				return;
			}
			await ondeleted(asset);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="asset-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="asset-dialog-title">{isNew ? t().assets.add : t().assets.edit}</h3>
		</header>

		<form id="asset-form" onsubmit={handleSubmit}>
			<fieldset>
				<legend>{t().assets.type}</legend>
				<div class="type-options">
					{#each ASSET_TYPES as option (option)}
						<label class="type-option" class:selected={type === option}>
							<input type="radio" name="asset-type" value={option} bind:group={type} />
							<AssetTypeIcon type={option} />
							{t().assets.types[option]}
						</label>
					{/each}
				</div>
			</fieldset>

			<label>
				{t().common.description}
				<input
					type="text"
					bind:value={description}
					placeholder={t().assets.descriptionPlaceholder}
					required
				/>
			</label>

			<div class="grid">
				<label>
					{t().assets.value}
					<input type="number" bind:value step="0.01" min="0" required />
					<small>{t().assets.valueHint}</small>
				</label>
				<label>
					{t().assets.valuationDate}
					<input type="date" bind:value={valuationDate} required />
				</label>
			</div>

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
					{t().common.delete}
				</button>
			{/if}
			<button type="button" class="secondary" onclick={close} disabled={saving}
				>{t().common.cancel}</button
			>
			<button type="submit" form="asset-form" disabled={saving} aria-busy={saving}
				>{t().common.save}</button
			>
		</footer>
	</article>
</dialog>

<style>
	.type-options {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	/* The radios become pills with the type's icon. */
	.type-option {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		margin: 0;
		padding: 0.35rem 0.75rem;
		border: 1px solid var(--pico-muted-border-color);
		border-radius: 2rem;
		color: var(--pico-muted-color);
		cursor: pointer;
	}

	.type-option input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}

	.type-option.selected {
		border-color: var(--pico-primary);
		color: var(--pico-primary);
	}

	.type-option:has(input:focus-visible) {
		outline: 2px solid var(--pico-primary-focus);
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
