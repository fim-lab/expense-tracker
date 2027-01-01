<script lang="ts">
	import { untrack } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { slide } from 'svelte/transition';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { User } from '$lib/types';
	import { LANGUAGES, type LanguageCode } from '$lib/language';
	import {
		INFLATION_BASIS_POINTS,
		RETIREMENT_GOALS,
		readRetirementGoals,
		saveRetirementGoals,
		todaysValueInCents,
		type RetirementGoal
	} from '$lib/retirement';
	import { formatEuros, formatPercent } from '$lib/utils';
	import { language as currentLanguage, setLanguage, t } from '$lib/i18n.svelte';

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
			importError = t().settings.importChooseFile;
			return;
		}

		const formData = new FormData();
		formData.append('file', file);
		importing = true;
		try {
			const res = await fetch('/api/transactions/import', { method: 'POST', body: formData });
			if (!res.ok) {
				importError = t().settings.importFailed(file.name, await res.text());
				return;
			}
			const { count } = await res.json();
			importMessage = t().settings.imported(count);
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
	/** In euros. */
	let targetIncome: number | null = $state(null);
	let savedTargetInCents: number | null = $state(null);
	/** What the typed target buys today; null while it or the year is missing. */
	const targetToday = $derived(
		Number(targetIncome) > 0 && Number(retirementYear) >= MIN_YEAR
			? todaysValueInCents(Number(targetIncome) * 100, Number(retirementYear))
			: null
	);
	let goals: RetirementGoal[] = $state([]);
	/** In euros; only asked for, and only saved, while barista FIRE is picked. */
	let baristaIncome: number | null = $state(null);
	let savedBaristaInCents: number | null = $state(null);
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
		targetIncome = null;
		savedTargetInCents = null;
		goals = readRetirementGoals();
		baristaIncome = null;
		savedBaristaInCents = null;
		language = currentLanguage();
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
				errorMessage = t().settings.loadFailed(await res.text());
				return;
			}
			const user: User = await res.json();
			retirementYear = savedRetirementYear = user.retirementYear ?? null;
			savedTargetInCents = user.targetMonthlyIncomeInCents ?? null;
			targetIncome = savedTargetInCents === null ? null : savedTargetInCents / 100;
			savedBaristaInCents = user.baristaMonthlyIncomeInCents ?? null;
			baristaIncome = savedBaristaInCents === null ? null : savedBaristaInCents / 100;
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
			errorMessage = t().settings.retirementYearInvalid(MIN_YEAR, MAX_YEAR);
			return;
		}
		const targetInCents =
			targetIncome === null || String(targetIncome) === ''
				? null
				: Math.round(Number(targetIncome) * 100);
		if (targetInCents !== null && targetInCents <= 0) {
			errorMessage = t().settings.targetIncomeInvalid;
			return;
		}
		const baristaInCents = goals.includes('barista')
			? Math.round(Number(baristaIncome) * 100)
			: savedBaristaInCents;
		if (baristaInCents !== null && !(baristaInCents > 0)) {
			errorMessage = t().settings.baristaIncomeInvalid;
			return;
		}

		saving = true;
		try {
			if (
				year !== savedRetirementYear ||
				targetInCents !== savedTargetInCents ||
				baristaInCents !== savedBaristaInCents
			) {
				const res = await fetch('/api/users/me', {
					method: 'PATCH',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						retirementYear: year,
						targetMonthlyIncomeInCents: targetInCents,
						baristaMonthlyIncomeInCents: baristaInCents
					})
				});
				if (!res.ok) {
					errorMessage = t().settings.saveFailed(await res.text());
					return;
				}
			}
			saveRetirementGoals(RETIREMENT_GOALS.filter((goal) => goals.includes(goal)));
			setLanguage(language);
			await invalidateAll();
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete(e: SubmitEvent) {
		e.preventDefault();
		if (deleteConfirm !== t().settings.deleteWord) return;

		if (!confirm(t().settings.deleteConfirm)) {
			return;
		}

		deleting = true;
		deleteError = '';
		try {
			const res = await fetch('/api/users/me/data', { method: 'DELETE' });
			if (!res.ok) {
				deleteError = t().settings.deleteFailed;
				return;
			}
			alert(t().settings.deleted);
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
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="settings-dialog-title">{t().settings.title}</h3>
		</header>

		<form id="settings-form" onsubmit={handleSubmit} aria-busy={loading}>
			<div class="grid">
				<label>
					{t().settings.retirementYear}
					<input
						type="number"
						bind:value={retirementYear}
						min={MIN_YEAR}
						max={MAX_YEAR}
						step="1"
						placeholder={t().settings.retirementYearPlaceholder}
						disabled={loading}
					/>
					<small>{t().settings.retirementYearHint}</small>
				</label>
				<label>
					{t().settings.targetIncome}
					<input
						type="number"
						bind:value={targetIncome}
						min="0.01"
						step="0.01"
						placeholder={t().pensions.optionalPlaceholder}
						disabled={loading}
					/>
					<small
						>{t().settings.targetIncomeHint}
						{#if targetToday !== null}
							{t().settings.targetIncomeToday(
								formatPercent(INFLATION_BASIS_POINTS),
								formatEuros(targetToday)
							)}
						{/if}</small
					>
				</label>
			</div>
			<fieldset class="goals">
				<legend>{t().settings.goals}</legend>
				{#each RETIREMENT_GOALS as goal (goal)}
					<label class="goal">
						<input type="checkbox" value={goal} bind:group={goals} />
						<span>{t()[goal].title}</span>
						<small>{t().settings.goalHints[goal]}</small>
					</label>
					{#if goal === 'barista' && goals.includes('barista')}
						<label
							class="goal-detail"
							transition:slide={{ duration: prefersReducedMotion.current ? 0 : 150 }}
						>
							{t().settings.baristaIncome}
							<input
								type="number"
								bind:value={baristaIncome}
								min="0.01"
								step="0.01"
								required
								disabled={loading}
							/>
						</label>
					{/if}
				{/each}
				<small>{t().settings.goalsHint}</small>
			</fieldset>
			<div class="grid">
				<label>
					{t().settings.language}
					<select bind:value={language}>
						{#each LANGUAGES as option (option.code)}
							<option value={option.code}>{option.label}</option>
						{/each}
					</select>
					<small>{t().settings.languageHint}</small>
				</label>
			</div>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}

			<div class="form-actions">
				<button type="button" class="secondary" onclick={close} disabled={saving}
					>{t().common.cancel}</button
				>
				<button type="submit" disabled={saving || loading} aria-busy={saving}
					>{t().common.save}</button
				>
			</div>
		</form>

		{#if showImport}
			<section class="import" aria-labelledby="import-title">
				<h4 id="import-title">{t().settings.importTitle}</h4>
				<form class="import-form" onsubmit={handleImport}>
					<label>
						{t().settings.importFile}
						<input type="file" accept=".json,application/json" bind:files={importFiles} />
					</label>
					<button type="submit" class="secondary" disabled={importing} aria-busy={importing}>
						{t().settings.importSubmit}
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
			<h4 id="delete-data-title">{t().settings.deleteTitle}</h4>
			<p>
				<strong>{t().settings.deleteWarningLabel}</strong>
				{t().settings.deleteWarning}
			</p>
			<form class="delete-form" onsubmit={handleDelete}>
				<label>
					{t().settings.deleteTypeBefore} <strong>{t().settings.deleteWord}</strong>
					{t().settings.deleteTypeAfter}
					<input
						type="text"
						bind:value={deleteConfirm}
						placeholder={t().settings.deleteWord}
						required
						autocomplete="off"
					/>
				</label>
				<button
					type="submit"
					class="danger"
					disabled={deleteConfirm !== t().settings.deleteWord || deleting}
					aria-busy={deleting}
				>
					{t().settings.deleteSubmit}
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

	/* Pico pulls a small after a checkbox up, as if it were under a field. */
	.goals small {
		display: inline;
		margin: 0;
	}

	/* Names and hints line up in two columns; on a phone the hint goes below. */
	.goal {
		display: grid;
		grid-template-columns: auto 7rem 1fr;
		align-items: center;
		margin-bottom: 0.375rem;
	}

	/* The income belongs to the goal above it: it starts under its name. */
	.goal-detail {
		margin: 0 0 0.75rem 1.9rem;
		padding-left: 0.75rem;
		border-left: 2px solid var(--pico-primary);
		font-size: 0.875rem;
	}

	.goal-detail input {
		display: block;
		max-width: 12rem;
		margin-bottom: 0;
	}

	@media (max-width: 576px) {
		.goal {
			grid-template-columns: auto 1fr;
		}

		.goal small {
			grid-column: 2;
		}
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
