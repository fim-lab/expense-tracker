<script lang="ts">
	import { untrack } from 'svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { User } from '$lib/types';
	import { LANGUAGES, storeLanguage, storedLanguage, type LanguageCode } from '$lib/language';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** Offers the JSON import (switched on by SHOW_IMPORT_SETTING). */
		showImport?: boolean;
	}

	let { open = $bindable(), showImport = false }: Props = $props();

	let importFiles: FileList | undefined = $state();
	let importing = $state(false);
	let importMessage = $state('');
	let importError = $state('');

	async function handleImport(e: SubmitEvent) {
		e.preventDefault();
		importMessage = '';
		importError = '';
		const file = importFiles?.[0];
		if (!file) {
			importError = 'Choose a JSON file to import.';
			return;
		}

		const formData = new FormData();
		formData.append('file', file);
		importing = true;
		try {
			const res = await fetch('/api/transactions/import', { method: 'POST', body: formData });
			if (!res.ok) {
				importError = `Could not import ${file.name}: ${await res.text()}`;
				return;
			}
			const { count } = await res.json();
			importMessage = `Imported ${count} ${count === 1 ? 'transaction' : 'transactions'}.`;
			await invalidateAll();
		} finally {
			importing = false;
		}
	}

	const MIN_YEAR = 1950;
	const MAX_YEAR = 2150;

	let dialog: HTMLDialogElement | undefined = $state();

	let retirementYear: number | null = $state(null);
	let savedRetirementYear: number | null = $state(null);
	let language = $state<LanguageCode>('en');
	let loading = $state(false);
	let saving = $state(false);
	let errorMessage = $state('');

	let deleteConfirm = $state('');
	let deleting = $state(false);
	let deleteError = $state('');

	async function reset() {
		retirementYear = null;
		savedRetirementYear = null;
		language = storedLanguage();
		errorMessage = '';
		saving = false;
		deleteConfirm = '';
		deleting = false;
		deleteError = '';
		importFiles = undefined;
		importMessage = '';
		importError = '';

		loading = true;
		try {
			const res = await fetch('/api/users/me');
			if (!res.ok) {
				errorMessage = `Could not load your settings: ${await res.text()}`;
				return;
			}
			const user: User = await res.json();
			retirementYear = savedRetirementYear = user.retirementYear ?? null;
		} finally {
			loading = false;
		}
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
		const year =
			retirementYear === null || String(retirementYear) === '' ? null : Number(retirementYear);
		if (year !== null && (!Number.isInteger(year) || year < MIN_YEAR || year > MAX_YEAR)) {
			errorMessage = `The retirement year must be a whole number between ${MIN_YEAR} and ${MAX_YEAR}.`;
			return;
		}

		saving = true;
		try {
			if (year !== savedRetirementYear) {
				const res = await fetch('/api/users/me', {
					method: 'PATCH',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ retirementYear: year })
				});
				if (!res.ok) {
					errorMessage = `Could not save your settings: ${await res.text()}`;
					return;
				}
			}
			storeLanguage(language);
			await invalidateAll();
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete(e: SubmitEvent) {
		e.preventDefault();
		if (deleteConfirm !== 'delete') return;

		if (
			!confirm(
				'Are you ABSOLUTELY sure? This will delete all your transactions, budgets, wallets and depots. This action cannot be undone.'
			)
		) {
			return;
		}

		deleting = true;
		deleteError = '';
		try {
			const res = await fetch('/api/users/me/data', { method: 'DELETE' });
			if (!res.ok) {
				deleteError = 'Failed to delete data. Please try again.';
				return;
			}
			alert('All data has been deleted.');
			close();
			await goto(resolve('/'), { invalidateAll: true });
		} finally {
			deleting = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="settings-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label="Close" onclick={close}></button>
			<h3 id="settings-dialog-title">Settings</h3>
		</header>

		<form id="settings-form" onsubmit={handleSubmit} aria-busy={loading}>
			<div class="grid">
				<label>
					Year of retirement
					<input
						type="number"
						bind:value={retirementYear}
						min={MIN_YEAR}
						max={MAX_YEAR}
						step="1"
						placeholder="e.g. 2055"
						disabled={loading}
					/>
					<small>Leave empty if you have not planned it yet.</small>
				</label>
				<label>
					Language
					<select bind:value={language}>
						{#each LANGUAGES as option (option.code)}
							<option value={option.code}>{option.label}</option>
						{/each}
					</select>
					<small>Saved in this browser only.</small>
				</label>
			</div>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}

			<div class="form-actions">
				<button type="button" class="secondary" onclick={close} disabled={saving}>Cancel</button>
				<button type="submit" disabled={saving || loading} aria-busy={saving}>Save</button>
			</div>
		</form>

		{#if showImport}
			<section class="import" aria-labelledby="import-title">
				<h4 id="import-title">Import transactions</h4>
				<form class="import-form" onsubmit={handleImport}>
					<label>
						JSON export
						<input type="file" accept=".json,application/json" bind:files={importFiles} />
					</label>
					<button type="submit" class="secondary" disabled={importing} aria-busy={importing}>
						Import
					</button>
				</form>
				{#if importMessage}
					<p class="import-message" role="status">{importMessage}</p>
				{/if}
				{#if importError}
					<p class="error-message" role="alert">{importError}</p>
				{/if}
			</section>
		{/if}

		<section class="danger-zone" aria-labelledby="delete-data-title">
			<h4 id="delete-data-title">Delete all data</h4>
			<p>
				<strong>Warning:</strong> This action is permanent and cannot be undone. All your transactions,
				budgets, wallets, depots, stocks and bills will be deleted.
			</p>
			<form class="delete-form" onsubmit={handleDelete}>
				<label>
					Type <strong>delete</strong> to confirm:
					<input
						type="text"
						bind:value={deleteConfirm}
						placeholder="delete"
						required
						autocomplete="off"
					/>
				</label>
				<button
					type="submit"
					class="danger"
					disabled={deleteConfirm !== 'delete' || deleting}
					aria-busy={deleting}
				>
					Delete everything
				</button>
			</form>
			{#if deleteError}
				<p class="error-message" role="alert">{deleteError}</p>
			{/if}
		</section>
	</article>
</dialog>

<style>
	.form-actions {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
	}

	/* Pico stretches submit buttons to full width. */
	.form-actions button,
	.delete-form button {
		width: auto;
		margin: 0;
	}

	small {
		color: var(--pico-muted-color);
	}

	.import {
		margin: 1.5rem 0 0;
		padding-top: 1rem;
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.import h4 {
		margin-bottom: 0.5rem;
	}

	.import-form {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.5rem 1rem;
		margin: 0;
	}

	.import-form label {
		flex: 1 1 14rem;
		margin: 0;
	}

	.import-form input,
	.import-form button {
		width: auto;
		margin: 0;
	}

	.import-message {
		margin: 0.5rem 0 0;
		color: var(--pico-ins-color);
		font-size: 0.875rem;
	}

	.danger-zone {
		margin: 1.5rem 0 0;
		padding: 1rem;
		border: 1px solid var(--pico-del-color);
		border-radius: var(--pico-border-radius);
	}

	.danger-zone h4 {
		margin-bottom: 0.5rem;
		color: var(--pico-del-color);
	}

	.danger-zone p {
		font-size: 0.875rem;
	}

	.delete-form {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.5rem 1rem;
		margin: 0;
	}

	.delete-form label {
		flex: 1;
		min-width: 12rem;
		margin: 0;
	}

	.delete-form input {
		margin-bottom: 0;
	}

	.danger {
		background-color: rgb(187, 20, 20);
		border-color: red;
		color: #fff;
	}

	.error-message {
		color: var(--pico-del-color);
	}
</style>
