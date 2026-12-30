<script lang="ts">
	import { untrack } from 'svelte';
	import { t } from '$lib/i18n.svelte';
	import { monthlyInterest } from '$lib/debts';
	import { localToday } from '$lib/recurrence';
	import { CHANGE_TYPES, hasEnd, isAvailable } from '$lib/scenarios';
	import type { ScenarioItem, ScenarioTargets } from '$lib/scenarios';
	import type { ScenarioChange, ScenarioChangeType } from '$lib/types';
	import { formatCurrency } from '$lib/utils';

	interface Props {
		/** Whether the dialog is shown; set back to false when it closes. */
		open: boolean;
		/** The change to edit, null to add one. */
		item: ScenarioItem | null;
		targets: ScenarioTargets;
		onsave: (name: string, change: ScenarioChange) => void;
	}

	let { open = $bindable(), item, targets, onsave }: Props = $props();

	let dialog: HTMLDialogElement | undefined = $state();

	let type = $state<ScenarioChangeType>('MONTHLY');
	let name = $state('');
	/** The sign of the amount: money in (or invested), or out. */
	let positive = $state(true);
	let amount: number | null = $state(null);
	let rate: number | null = $state(null);
	let installment: number | null = $state(null);
	let keepsValue = $state(false);
	/** "d:1" for a depot, "p:1" for a pension, "l:1" for a loan, "" for all. */
	let target = $state('');
	let date = $state('');
	let until = $state('');
	let errorMessage = $state('');

	const types = $derived(CHANGE_TYPES.filter((c) => isAvailable(c, targets)));
	const isSigned = $derived(type === 'MONTHLY' || type === 'ONE_OFF' || type === 'TRANSFER');
	const isLoan = $derived(type === 'LOAN_EXTRA' || type === 'LOAN_MONTHLY');
	const isSavings = $derived(type === 'SAVINGS_RATE' || type === 'TRANSFER' || type === 'GROWTH');
	const hasAmount = $derived(type !== 'GROWTH' && type !== 'CRASH');
	const hasRate = $derived(type === 'GROWTH' || type === 'CRASH' || type === 'NEW_LOAN');
	const amountLabel = $derived(
		type === 'SAVINGS_RATE'
			? t().scenarios.newRate
			: type === 'LOAN_MONTHLY'
				? t().scenarios.extraPerMonth
				: type === 'NEW_LOAN'
					? t().scenarios.borrowed
					: t().common.amountEur
	);
	const rateLabel = $derived(
		type === 'GROWTH'
			? t().scenarios.newGrowth
			: type === 'CRASH'
				? t().scenarios.loss
				: t().scenarios.interestRate
	);

	const cents = (euros: number | null) => Math.round((euros ?? 0) * 100);

	/** The first thing a type can be about, or all of them. */
	function defaultTarget(of: ScenarioChangeType): string {
		if (of === 'GROWTH' || of === 'CRASH') return '';
		if (of === 'LOAN_EXTRA' || of === 'LOAN_MONTHLY') return `l:${targets.loans[0]?.id}`;
		if (targets.depots.length > 0) return `d:${targets.depots[0].id}`;
		return `p:${targets.pensions[0]?.id}`;
	}

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			untrack(() => {
				const c = item?.change;
				type = c?.type ?? 'MONTHLY';
				name = item?.name ?? '';
				positive = (c?.amountInCents ?? 1) > 0;
				amount = c && hasAmount ? Math.abs(c.amountInCents) / 100 : null;
				rate = c && hasRate ? c.rateBasisPoints / 100 : null;
				installment = c?.installmentInCents ? c.installmentInCents / 100 : null;
				keepsValue = c?.keepsValue ?? false;
				target =
					c?.depotId != null
						? `d:${c.depotId}`
						: c?.pensionId != null
							? `p:${c.pensionId}`
							: c?.debtId != null
								? `l:${c.debtId}`
								: defaultTarget(type);
				date = c?.date.slice(0, 10) ?? localToday();
				until = c?.until?.slice(0, 10) ?? '';
				errorMessage = '';
			});
			dialog.showModal();
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	function close() {
		open = false;
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMessage = '';
		const amountInCents = hasAmount ? cents(amount) : 0;
		const rateBasisPoints = hasRate ? cents(rate) : 0;
		const installmentInCents = type === 'NEW_LOAN' ? cents(installment) : 0;
		// A savings rate of 0 means pausing it.
		if (hasAmount && amountInCents <= 0 && type !== 'SAVINGS_RATE') {
			errorMessage = t().common.amountPositive;
			return;
		}
		if (type === 'NEW_LOAN') {
			const interest = monthlyInterest(amountInCents, rateBasisPoints);
			if (installmentInCents <= interest) {
				errorMessage = t().scenarios.installmentTooLow(formatCurrency(interest));
				return;
			}
		}
		const end = hasEnd(type) ? until : '';
		if (end && end < date) {
			errorMessage = t().scenarios.untilBeforeStart;
			return;
		}

		const [kind, id] = isLoan || isSavings || type === 'CRASH' ? target.split(':') : [''];
		onsave(name.trim(), {
			type,
			date: `${date}T12:00:00Z`,
			until: end ? `${end}T12:00:00Z` : null,
			amountInCents: isSigned && !positive ? -amountInCents : amountInCents,
			rateBasisPoints,
			installmentInCents,
			keepsValue: type === 'ONE_OFF' && !positive && keepsValue,
			depotId: kind === 'd' ? Number(id) : null,
			pensionId: kind === 'p' ? Number(id) : null,
			debtId: kind === 'l' ? Number(id) : null
		});
		close();
	}
</script>

<dialog bind:this={dialog} onclose={close} aria-labelledby="scenario-dialog-title">
	<article>
		<header>
			<button type="button" class="close" aria-label={t().common.close} onclick={close}></button>
			<h3 id="scenario-dialog-title">
				{item ? t().scenarios.editChange : t().scenarios.addChange}
			</h3>
		</header>

		<form id="scenario-form" onsubmit={handleSubmit}>
			<label>
				{t().scenarios.kind}
				<select bind:value={type} onchange={() => (target = defaultTarget(type))}>
					{#each types as option (option)}
						<option value={option}>{t().scenarios.types[option]}</option>
					{/each}
				</select>
			</label>

			{#if isLoan}
				<label>
					{t().scenarios.loan}
					<select bind:value={target}>
						{#each targets.loans as loan (loan.id)}
							<option value={`l:${loan.id}`}>{loan.name}</option>
						{/each}
					</select>
				</label>
			{:else if isSavings || type === 'CRASH'}
				<label>
					{type === 'CRASH' ? t().scenarios.depot : t().scenarios.target}
					<select bind:value={target}>
						{#if type === 'GROWTH'}
							<option value="">{t().scenarios.allSavings}</option>
						{:else if type === 'CRASH'}
							<option value="">{t().scenarios.allDepots}</option>
						{/if}
						{#each targets.depots as depot (depot.id)}
							<option value={`d:${depot.id}`}>{depot.name}</option>
						{/each}
						{#if type !== 'CRASH'}
							{#each targets.pensions as pension (pension.id)}
								<option value={`p:${pension.id}`}>{pension.name}</option>
							{/each}
						{/if}
					</select>
				</label>
			{/if}

			{#if isSigned}
				<fieldset>
					<legend>{t().scenarios.direction}</legend>
					<label>
						<input type="radio" bind:group={positive} value={true} />
						{type === 'TRANSFER' ? t().scenarios.invest : t().scenarios.moreMoney}
					</label>
					<label>
						<input type="radio" bind:group={positive} value={false} />
						{type === 'TRANSFER' ? t().scenarios.withdraw : t().scenarios.lessMoney}
					</label>
				</fieldset>
			{/if}

			{#if hasAmount}
				<label>
					{amountLabel}
					<input
						type="number"
						bind:value={amount}
						step="0.01"
						min={type === 'SAVINGS_RATE' ? 0 : 0.01}
						max="1000000000"
						required
					/>
				</label>
			{/if}
			{#if hasRate}
				<label>
					{rateLabel}
					<input
						type="number"
						bind:value={rate}
						step="0.01"
						min={type === 'GROWTH' ? -50 : type === 'CRASH' ? 0.01 : 0}
						max={type === 'GROWTH' ? 50 : 100}
						required
					/>
				</label>
			{/if}
			{#if type === 'NEW_LOAN'}
				<label>
					{t().scenarios.installment}
					<input
						type="number"
						bind:value={installment}
						step="0.01"
						min="0.01"
						max="1000000000"
						required
					/>
				</label>
			{/if}
			{#if type === 'ONE_OFF' && !positive}
				<label>
					<input type="checkbox" bind:checked={keepsValue} />
					{t().scenarios.keepsValue}
				</label>
			{/if}

			<div class="grid">
				<label>
					{hasEnd(type) || type === 'GROWTH' ? t().scenarios.start : t().common.date}
					<input type="date" bind:value={date} required />
				</label>
				{#if hasEnd(type)}
					<label>
						{t().scenarios.until}
						{t().common.optional}
						<input type="date" bind:value={until} />
					</label>
				{/if}
			</div>

			<label>
				{t().scenarios.label}
				{t().common.optional}
				<input
					type="text"
					bind:value={name}
					maxlength="100"
					placeholder={t().scenarios.labelHint}
				/>
			</label>

			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>

		<footer>
			<button type="button" class="secondary" onclick={close}>{t().common.cancel}</button>
			<button type="submit" form="scenario-form">
				{item ? t().common.save : t().common.add}
			</button>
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

	.error-message {
		margin: 0.5rem 0 0;
		color: var(--pico-del-color);
	}
</style>
