<script lang="ts">
	import { tick } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { slide } from 'svelte/transition';
	import { invalidateAll } from '$app/navigation';
	import SettingsIcon from '$lib/components/icons/SettingsIcon.svelte';
	import { t } from '$lib/i18n.svelte';
	import {
		INFLATION_BASIS_POINTS,
		RETIREMENT_GOALS,
		readRetirementGoals,
		saveRetirementGoals,
		todaysValueInCents,
		type RetirementGoal
	} from '$lib/retirement';
	import type { User } from '$lib/types';
	import { formatEuros, formatPercent } from '$lib/utils';

	const MIN_YEAR = 1950;
	const MAX_YEAR = 2150;

	const duration = $derived(prefersReducedMotion.current ? 0 : 150);

	let open = $state(false);
	let button: HTMLButtonElement | undefined = $state();
	let baristaInput: HTMLInputElement | undefined = $state();

	// What is typed (amounts in euros), and the user as last loaded or saved.
	let retirementYear: number | null = $state(null);
	let targetIncome: number | null = $state(null);
	let baristaIncome: number | null = $state(null);
	let saved: User | null = $state(null);
	let goals: RetirementGoal[] = $state([]);
	let errorMessage = $state('');

	/** What the typed target buys today; null while it or the year is missing. */
	const targetToday = $derived(
		Number(targetIncome) > 0 && Number(retirementYear) >= MIN_YEAR
			? todaysValueInCents(Number(targetIncome) * 100, Number(retirementYear))
			: null
	);

	const toEuros = (cents: number | null) => (cents === null ? null : cents / 100);

	// An emptied number input binds to null (or an empty string in some browsers).
	const isEmpty = (value: number | null) => value === null || String(value) === '';
	const toCents = (euros: number | null) =>
		isEmpty(euros) ? null : Math.round(Number(euros) * 100);

	function toggle() {
		open = !open;
		if (open) load();
	}

	async function load() {
		errorMessage = '';
		goals = readRetirementGoals();
		// A change may still be on its way when the panel is opened again.
		await pending;
		const res = await fetch('/api/users/me');
		if (!res.ok) {
			errorMessage = t().plan.loadFailed(await res.text());
			return;
		}
		const user: User = await res.json();
		saved = user;
		retirementYear = user.retirementYear;
		targetIncome = toEuros(user.targetMonthlyIncomeInCents);
		baristaIncome = toEuros(user.baristaMonthlyIncomeInCents);
	}

	// One after the other, so an older value never overwrites a newer one.
	let pending: Promise<void> = Promise.resolve();
	function save() {
		pending = pending.then(saveNow).catch((e) => fail(t().plan.saveFailed(String(e))));
	}

	/** The panel may be closed by the time a save fails. */
	function fail(message: string) {
		errorMessage = message;
		if (!open) alert(message);
	}

	async function saveNow() {
		if (!saved) return;
		errorMessage = '';
		const year = isEmpty(retirementYear) ? null : Number(retirementYear);
		if (year !== null && (!Number.isInteger(year) || year < MIN_YEAR || year > MAX_YEAR)) {
			return fail(t().plan.retirementYearInvalid(MIN_YEAR, MAX_YEAR));
		}
		const target = toCents(targetIncome);
		if (target !== null && target <= 0) {
			return fail(t().plan.targetIncomeInvalid);
		}
		const barista = toCents(baristaIncome);
		if (barista !== null && barista <= 0) {
			return fail(t().plan.baristaIncomeInvalid);
		}
		if (
			year === saved.retirementYear &&
			target === saved.targetMonthlyIncomeInCents &&
			barista === saved.baristaMonthlyIncomeInCents
		) {
			return;
		}

		const res = await fetch('/api/users/me', {
			method: 'PATCH',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				retirementYear: year,
				targetMonthlyIncomeInCents: target,
				baristaMonthlyIncomeInCents: barista
			})
		});
		if (!res.ok) {
			return fail(t().plan.saveFailed(await res.text()));
		}
		saved = await res.json();
		await invalidateAll();
	}

	async function toggleGoal(goal: RetirementGoal, shown: boolean) {
		goals = RETIREMENT_GOALS.filter((g) => (g === goal ? shown : goals.includes(g)));
		saveRetirementGoals(goals);
		if (goal === 'barista') {
			if (shown && isEmpty(baristaIncome)) {
				await tick();
				baristaInput?.focus();
			} else if (!shown && saved) {
				// An invalid amount must not block saving once its field is gone.
				baristaIncome = toEuros(saved.baristaMonthlyIncomeInCents);
			}
		}
		await invalidateAll();
	}

	function closeOnEscape(e: KeyboardEvent) {
		if (!open || e.key !== 'Escape') return;
		// Leaving the field first saves what was typed.
		button?.focus();
		open = false;
	}
</script>

<svelte:window onkeydown={closeOnEscape} />

<!-- Everything the tiles of the pensions page depend on. It opens above them
     instead of covering them, and changes apply at once, so their effect shows
     right below. Both parts are placed by the page's header. -->
<button
	type="button"
	class="toggle"
	bind:this={button}
	aria-expanded={open}
	aria-controls="retirement-plan"
	onclick={toggle}
>
	<SettingsIcon />
	{t().plan.title}
</button>
{#if open}
	<section
		id="retirement-plan"
		class="panel"
		aria-label={t().plan.title}
		transition:slide={{ duration }}
	>
		<div>
			<div class="numbers">
				<label>
					{t().plan.retirementYear}
					<input
						type="number"
						bind:value={retirementYear}
						onchange={save}
						min={MIN_YEAR}
						max={MAX_YEAR}
						step="1"
						placeholder={t().plan.retirementYearPlaceholder}
						disabled={!saved}
					/>
				</label>
				<label>
					{t().plan.targetIncome}
					<input
						type="number"
						bind:value={targetIncome}
						onchange={save}
						min="0.01"
						step="0.01"
						placeholder={t().pensions.optionalPlaceholder}
						disabled={!saved}
						aria-describedby="target-income-hint"
					/>
				</label>
			</div>
			<small id="target-income-hint">
				{t().plan.targetIncomeHint}
				{#if targetToday !== null}
					{t().plan.targetIncomeToday(
						formatPercent(INFLATION_BASIS_POINTS),
						formatEuros(targetToday)
					)}
				{/if}
			</small>
		</div>

		<fieldset>
			<legend>{t().plan.goals}</legend>
			{#each RETIREMENT_GOALS as goal (goal)}
				<label class="goal">
					<input
						type="checkbox"
						value={goal}
						checked={goals.includes(goal)}
						onchange={(e) => toggleGoal(goal, e.currentTarget.checked)}
					/>
					<span>{t()[goal].title}</span>
					<small>{t().plan.goalHints[goal]}</small>
				</label>
				{#if goal === 'barista' && goals.includes('barista')}
					<label class="goal-detail" transition:slide={{ duration }}>
						{t().plan.baristaIncome}
						<input
							type="number"
							bind:this={baristaInput}
							bind:value={baristaIncome}
							onchange={save}
							min="0.01"
							step="0.01"
							disabled={!saved}
						/>
						{#if isEmpty(baristaIncome)}<small>{t().plan.baristaIncomeMissing}</small>{/if}
					</label>
				{/if}
			{/each}
		</fieldset>

		{#if errorMessage}
			<p class="error-message wide" role="alert">{errorMessage}</p>
		{/if}
		<small class="wide">{t().plan.savedHint}</small>
	</section>
{/if}

<style>
	.toggle {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
		border: 1px solid var(--pico-muted-border-color);
		background: var(--pico-card-background-color);
		/* Not --pico-color: inside a button that is the color on a filled one. */
		color: inherit;
		white-space: nowrap;
	}

	.toggle:hover,
	.toggle:focus-visible,
	.toggle[aria-expanded='true'] {
		border-color: var(--pico-primary);
		color: var(--pico-primary);
	}

	/* Numbers beside the goals where there is room. */
	.panel {
		flex: 1 0 100%;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(20rem, 100%), 1fr));
		gap: 0.75rem 2rem;
		margin: 0;
		padding: 1rem;
		background: var(--pico-card-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		font-size: 0.875rem;
	}

	.wide {
		grid-column: 1 / -1;
		margin: 0;
	}

	/* The fields line up even when one label takes two lines. */
	.numbers {
		display: grid;
		grid-template-columns: 1fr 1fr;
		align-items: end;
		gap: 0.75rem;
	}

	.numbers label,
	.numbers input {
		margin-bottom: 0;
	}

	small {
		display: block;
		margin: 0.25rem 0 0;
		color: var(--pico-muted-color);
	}

	fieldset {
		margin: 0;
	}

	/* Names and hints line up in two columns; on a phone the hint goes below. */
	.goal {
		display: grid;
		grid-template-columns: auto 6rem 1fr;
		align-items: center;
		width: 100%;
		margin-bottom: 0.375rem;
	}

	.goal small {
		margin: 0;
	}

	/* The income belongs to the goal above it: it starts under its name. */
	.goal-detail {
		margin: 0 0 0.75rem 1.9rem;
		padding-left: 0.75rem;
		border-left: 2px solid var(--pico-primary);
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

	.error-message {
		color: var(--pico-del-color);
	}
</style>
