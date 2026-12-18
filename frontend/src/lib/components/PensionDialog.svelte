<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { localToday } from '$lib/recurrence';
	import type { Pension } from '$lib/types';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The pension to edit, or null to add a new one. */
		pension: Pension | null;
		/** Called after a successful save, before the dialog closes. */
		onsaved: (saved: Pension, isNew: boolean) => Promise<void> | void;
		/** Called after the pension was deleted, before the dialog closes. */
		ondeleted: (deleted: Pension) => Promise<void> | void;
	}

	let { open = $bindable(), pension, onsaved, ondeleted }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let name = $state('');
	let balance: number | null = $state(null);
	let balanceDate = $state('');
	let contribution: number | null = $state(null);
	let growth: number | null = $state(null);
	let errorMessage = $state('');
	let saving = $state(false);

	const isNew = $derived(pension === null);

	function reset() {
		name = pension?.name ?? '';
		balance = pension ? pension.balanceInCents / 100 : null;
		balanceDate = pension ? pension.balanceDate.slice(0, 10) : localToday();
		contribution =
			pension && pension.monthlyContributionInCents > 0
				? pension.monthlyContributionInCents / 100
				: null;
		growth = pension ? pension.expectedGrowthBasisPoints / 100 : null;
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

	// An emptied number input binds to null (or an empty string in some browsers).
	function numberOrNull(value: number | null): number | null {
		return value === null || String(value) === '' ? null : Number(value);
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';

		const balanceValue = numberOrNull(balance);
		if (balanceValue === null || balanceValue < 0) {
			errorMessage = t().pensions.balanceNegative;
			return;
		}
		if (!balanceDate) {
			errorMessage = t().pensions.balanceDateMissing;
			return;
		}
		const contributionInCents = Math.round((numberOrNull(contribution) ?? 0) * 100);
		if (contributionInCents < 0) {
			errorMessage = t().pensions.contributionNegative;
			return;
		}
		const growthBasisPoints = Math.round((numberOrNull(growth) ?? 0) * 100);
		if (growthBasisPoints < -5000 || growthBasisPoints > 5000) {
			errorMessage = t().pensions.growthInvalid;
			return;
		}

		const payload = {
			name: name.trim(),
			balanceInCents: Math.round(balanceValue * 100),
			balanceDate: `${balanceDate}T12:00:00Z`,
			monthlyContributionInCents: contributionInCents,
			expectedGrowthBasisPoints: growthBasisPoints
		};

		saving = true;
		try {
			const res = await fetch(isNew ? '/api/pensions' : `/api/pensions/${pension!.id}`, {
				method: isNew ? 'POST' : 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) {
				errorMessage = t().pensions.saveFailed(await res.text());
				return;
			}
			await onsaved(await res.json(), isNew);
			close();
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!pension) return;
		if (!confirm(t().pensions.deleteConfirm(pension.name))) return;
		errorMessage = '';
		saving = true;
		try {
			const res = await fetch(`/api/pensions/${pension.id}`, { method: 'DELETE' });
			if (!res.ok) {
				errorMessage = t().pensions.deleteFailed(await res.text());
				return;
			}
			await ondeleted(pension);
			close();
		} finally {
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="pension-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="pension-dialog-title">{isNew ? t().pensions.add : t().pensions.edit}</h3>
		</header>

		<form id="pension-form" onsubmit={handleSubmit}>
			<label>
				{t().common.name}
				<input type="text" bind:value={name} placeholder={t().pensions.namePlaceholder} required />
			</label>

			<div class="grid">
				<label>
					{t().pensions.balance}
					<input type="number" bind:value={balance} step="0.01" min="0" required />
					<small>{t().pensions.balanceHint}</small>
				</label>
				<label>
					{t().pensions.balanceDate}
					<input type="date" bind:value={balanceDate} required />
				</label>
			</div>

			<div class="grid">
				<label>
					{t().pensions.contribution}
					<input
						type="number"
						bind:value={contribution}
						step="0.01"
						min="0"
						placeholder={t().pensions.optionalPlaceholder}
					/>
				</label>
				<label>
					{t().pensions.growth}
					<input type="number" bind:value={growth} step="0.01" min="-50" max="50" placeholder="0" />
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
			<button type="submit" form="pension-form" disabled={saving} aria-busy={saving}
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
