<script lang="ts">
	import { onDestroy } from 'svelte';
	import { t, locale } from '$lib/i18n.svelte';
	import DashboardPanel from '$lib/components/DashboardPanel.svelte';
	import ScenarioChangeDialog from '$lib/components/ScenarioChangeDialog.svelte';
	import ScenarioChart from '$lib/components/ScenarioChart.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import { formatDay } from '$lib/recurrence';
	import { changeDetails, changeTitle, type ScenarioItem } from '$lib/scenarios';
	import { formatCurrency, formatEuros } from '$lib/utils';
	import { WEALTH_PARTS, type WealthPart } from '$lib/wealth';
	import type {
		GoalEstimate,
		ScenarioChange,
		ScenarioComparison,
		ScenarioLoan,
		ScenarioOutcome,
		ScenarioPoint,
		ScenarioRequest
	} from '$lib/types';

	let { data } = $props();

	// Everything the user plays with lives in this page only.
	let items: ScenarioItem[] = $state([]);
	let everyday: number | null = $state(null);
	let retirementYear: number | null = $state(null);
	let targetIncome: number | null = $state(null);
	let baristaIncome: number | null = $state(null);

	let comparison: ScenarioComparison | null = $derived(data.comparison);
	let errorMessage = $state('');
	let calculating = $state(false);

	const thisYear = new Date().getFullYear();
	const activeChanges = $derived(items.filter((i) => i.enabled).map((i) => i.change));
	const isChanged = $derived(
		activeChanges.length > 0 ||
			retirementYear !== null ||
			targetIncome !== null ||
			baristaIncome !== null
	);
	const canReset = $derived(items.length > 0 || isChanged || everyday !== null);

	// --- Calculating ---

	let timer: ReturnType<typeof setTimeout> | undefined;
	let running: AbortController | undefined;

	/** Waits for a pause in typing, then asks the API; only the last answer counts. */
	function recalculate() {
		clearTimeout(timer);
		timer = setTimeout(calculate, 250);
	}

	async function calculate() {
		running?.abort();
		const controller = new AbortController();
		running = controller;
		const inCents = (euros: number | null) => (euros === null ? null : Math.round(euros * 100));
		const request: ScenarioRequest = {
			changes: activeChanges,
			everydaySpendingInCents: inCents(everyday),
			retirementYear,
			targetMonthlyIncomeInCents: inCents(targetIncome),
			baristaMonthlyIncomeInCents: inCents(baristaIncome)
		};
		calculating = true;
		try {
			const res = await fetch('/api/scenarios/compare', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(request),
				signal: controller.signal
			});
			if (res.status === 401) {
				window.location.href = '/login';
				return;
			}
			if (!res.ok) {
				errorMessage = t().scenarios.failed((await res.text()).trim());
				return;
			}
			comparison = await res.json();
			errorMessage = '';
		} catch (e) {
			if (!controller.signal.aborted) errorMessage = t().scenarios.failed(String(e));
		} finally {
			if (running === controller) calculating = false;
		}
	}

	onDestroy(() => {
		clearTimeout(timer);
		running?.abort();
	});

	// --- Changes ---

	let dialogOpen = $state(false);
	let editedItem: ScenarioItem | null = $state(null);
	let nextId = 1;

	function openDialog(item: ScenarioItem | null) {
		editedItem = item;
		dialogOpen = true;
	}

	function saveChange(name: string, change: ScenarioChange) {
		if (editedItem) {
			const id = editedItem.id;
			items = items.map((i) => (i.id === id ? { ...i, name, change } : i));
		} else {
			items = [...items, { id: nextId++, name, enabled: true, change }];
		}
		recalculate();
	}

	function removeChange(id: number) {
		items = items.filter((i) => i.id !== id);
		recalculate();
	}

	function reset() {
		items = [];
		everyday = retirementYear = targetIncome = baristaIncome = null;
		recalculate();
	}

	// --- Results ---

	// Starts with what the dashboard counts; changing it here does not affect it.
	let excluded: WealthPart[] = $derived(data.wealthExcluded);
	const partLabels = $derived<Record<WealthPart, string>>({
		wallets: t().nav.accounts,
		depots: t().accounts.depots,
		debts: t().nav.debts,
		pensions: t().nav.pensions,
		assets: t().nav.assets
	});

	const wealthOf = (p: ScenarioPoint) =>
		WEALTH_PARTS.reduce(
			(sum, part) => (excluded.includes(part) ? sum : sum + p[`${part}InCents`]),
			0
		);
	const series = (o: ScenarioOutcome) =>
		o.points.map((p) => ({ day: p.date.slice(0, 10), cents: wealthOf(p) }));
	const wealthOn = (o: ScenarioOutcome, date: string) => {
		const point = o.points.find((p) => p.date === date);
		return point ? wealthOf(point) : 0;
	};
	const dayLabel = (iso: string) => formatDay(iso.slice(0, 10), 'numeric');

	interface Row {
		label: string;
		title?: string;
		current: string;
		currentNote?: string;
		changed: string;
		changedNote?: string;
		/** In cents; left out where a difference says nothing. */
		difference?: number;
		/** Less is better, as for interest. */
		inverted?: boolean;
	}

	const goalLabel = (goal: GoalEstimate | null) =>
		goal === null
			? '–'
			: goal.percent >= 100
				? t().scenarios.reached
				: goal.year === null
					? t().scenarios.notReached
					: String(goal.year);
	const payoffLabel = (loan: ScenarioLoan | undefined) =>
		loan === undefined
			? '–'
			: loan.payoffDate === null
				? t().scenarios.never
				: new Date(loan.payoffDate).toLocaleDateString(locale(), {
						month: 'short',
						year: 'numeric',
						timeZone: 'UTC'
					});

	function loanRows(current: ScenarioOutcome, changed: ScenarioOutcome): Row[] {
		// The loans of the scenario alone have no id and come last.
		return changed.loans.flatMap((loan) => {
			const before =
				loan.debtId === null ? undefined : current.loans.find((l) => l.debtId === loan.debtId);
			const name = loan.debtId === null ? t().scenarios.types.NEW_LOAN : loan.description;
			const rows: Row[] = [
				{
					label: t().scenarios.payoff(name),
					current: payoffLabel(before),
					changed: payoffLabel(loan)
				}
			];
			if (loan.payoffDate && (!before || before.payoffDate)) {
				const interest = before?.interestInCents ?? 0;
				rows.push({
					label: t().scenarios.interest(name),
					current: before ? formatEuros(interest) : '–',
					changed: formatEuros(loan.interestInCents),
					difference: loan.interestInCents - interest,
					inverted: true
				});
			}
			return rows;
		});
	}

	const rows: Row[] = $derived.by(() => {
		if (!comparison) return [];
		const { current, changed, compareDate, leftOverFrom } = comparison;
		const wealth = [wealthOn(current, compareDate), wealthOn(changed, compareDate)];
		const list: Row[] = [
			{
				label: t().scenarios.wealthOn(dayLabel(compareDate)),
				current: formatEuros(wealth[0]),
				changed: formatEuros(wealth[1]),
				difference: wealth[1] - wealth[0]
			},
			{
				label: t().scenarios.leftOver,
				title: t().scenarios.leftOverNote(dayLabel(leftOverFrom)),
				current: formatEuros(current.leftOverInCents),
				changed: formatEuros(changed.leftOverInCents),
				difference: changed.leftOverInCents - current.leftOverInCents
			},
			{
				label: t().scenarios.lowest,
				title: t().scenarios.lowestNote,
				current: formatEuros(current.lowestInCents),
				currentNote: t().scenarios.on(dayLabel(current.lowestDate)),
				changed: formatEuros(changed.lowestInCents),
				changedNote: t().scenarios.on(dayLabel(changed.lowestDate)),
				difference: changed.lowestInCents - current.lowestInCents
			}
		];
		if (current.monthlyIncomeInCents !== null || changed.monthlyIncomeInCents !== null) {
			const [a, b] = [current.monthlyIncomeInCents, changed.monthlyIncomeInCents];
			const from = (year: number | null) => (year === null ? '' : t().scenarios.from(year));
			list.push({
				label: t().scenarios.retirementIncome,
				current: a === null ? '–' : formatEuros(a),
				currentNote: from(current.retirementYear),
				changed: b === null ? '–' : formatEuros(b),
				changedNote: from(changed.retirementYear),
				difference: a === null || b === null ? undefined : b - a
			});
		}
		for (const goal of ['coast', 'barista', 'lean', 'fire'] as const) {
			if (!current[goal] && !changed[goal]) continue;
			list.push({
				label: t()[goal].title,
				current: goalLabel(current[goal]),
				changed: goalLabel(changed[goal])
			});
		}
		return [...list, ...loanRows(current, changed)];
	});

	const signedEuros = (cents: number) =>
		(Math.round(cents / 100) > 0 ? '+' : '') + formatEuros(Math.round(cents / 100) * 100 || 0);

	const spending = $derived(comparison?.everydaySpending);
</script>

<h2>{t().nav.scenarios}</h2>
<p class="hint">{t().scenarios.intro}</p>

{#if errorMessage}
	<p class="error-message top" role="alert">{errorMessage}</p>
{/if}

<div class="page">
	{#if comparison}
		<div class="wide">
			<DashboardPanel title={t().scenarios.wealth}>
				<div class:stale={calculating}>
					<ScenarioChart
						current={series(comparison.current)}
						changed={isChanged ? series(comparison.changed) : null}
					/>
				</div>
				<fieldset class="parts">
					<legend>{t().scenarios.counted}</legend>
					{#each WEALTH_PARTS as part (part)}
						<label>
							<input
								type="checkbox"
								checked={!excluded.includes(part)}
								onchange={(e) =>
									(excluded = e.currentTarget.checked
										? excluded.filter((p) => p !== part)
										: [...excluded, part])}
							/>
							{partLabels[part]}
						</label>
					{/each}
				</fieldset>
				{#if isChanged && comparison.changed.lowestInCents < 0}
					<p class="error-message" role="status">
						{t().scenarios.belowZero(
							dayLabel(comparison.changed.lowestDate),
							formatEuros(comparison.changed.lowestInCents)
						)}
					</p>
				{/if}
			</DashboardPanel>
		</div>
	{/if}

	<div class="inputs">
		<DashboardPanel title={t().scenarios.changes}>
			{#if items.length === 0}
				<p class="hint">{t().scenarios.noChanges}</p>
			{:else}
				<ul class="changes">
					{#each items as item (item.id)}
						{@const title = changeTitle(item, data.targets)}
						<li class:off={!item.enabled}>
							<input
								type="checkbox"
								role="switch"
								bind:checked={item.enabled}
								onchange={recalculate}
								aria-label={t().scenarios.include(title)}
							/>
							<span class="change">
								<span>{title}</span>
								<small>{changeDetails(item.change)}</small>
							</span>
							<button
								type="button"
								class="icon-btn"
								title={t().common.edit}
								aria-label={t().common.editItem(title)}
								onclick={() => openDialog(item)}
							>
								<EditIcon />
							</button>
							<button
								type="button"
								class="icon-btn"
								title={t().common.delete}
								aria-label={t().common.deleteItem(title)}
								onclick={() => removeChange(item.id)}
							>
								<DeleteIcon />
							</button>
						</li>
					{/each}
				</ul>
			{/if}
			<div class="actions">
				<button type="button" onclick={() => openDialog(null)}>{t().scenarios.addChange}</button>
				{#if canReset}
					<button type="button" class="secondary outline" onclick={reset}>
						{t().scenarios.reset}
					</button>
				{/if}
			</div>
		</DashboardPanel>

		<DashboardPanel title={t().scenarios.assumptions}>
			<label>
				{t().scenarios.everyday}
				<input
					type="number"
					min="0"
					max="1000000000"
					step="0.01"
					bind:value={everyday}
					oninput={recalculate}
					placeholder={spending ? (spending.estimateInCents / 100).toFixed(2) : ''}
					aria-describedby="everyday-hint"
				/>
			</label>
			{#if spending}
				<small id="everyday-hint" class="hint">
					{spending.months > 0
						? t().scenarios.everydayBreakdown(
								spending.months,
								formatCurrency(spending.expensesInCents),
								formatCurrency(spending.billsInCents),
								formatCurrency(spending.loansInCents)
							)
						: t().scenarios.everydayUnknown}
				</small>
			{/if}
			<label>
				{t().scenarios.retirementYear}
				<input
					type="number"
					min={thisYear + 1}
					max={thisYear + 80}
					step="1"
					bind:value={retirementYear}
					onchange={recalculate}
					placeholder={data.retirementYear === null ? '' : String(data.retirementYear)}
				/>
			</label>
			<label>
				{t().scenarios.targetIncome}
				<input
					type="number"
					min="0.01"
					max="1000000000"
					step="0.01"
					bind:value={targetIncome}
					onchange={recalculate}
					placeholder={data.targetMonthlyIncomeInCents === null
						? ''
						: (data.targetMonthlyIncomeInCents / 100).toFixed(2)}
				/>
			</label>
			<label>
				{t().scenarios.baristaIncome}
				<input
					type="number"
					min="0.01"
					max="1000000000"
					step="0.01"
					bind:value={baristaIncome}
					onchange={recalculate}
					placeholder={data.baristaMonthlyIncomeInCents === null
						? ''
						: (data.baristaMonthlyIncomeInCents / 100).toFixed(2)}
					aria-describedby="barista-hint"
				/>
			</label>
			<small id="barista-hint" class="hint">{t().scenarios.baristaHint}</small>
		</DashboardPanel>
	</div>

	{#if comparison}
		<div>
			<DashboardPanel title={t().scenarios.result}>
				<table class:stale={calculating}>
					<thead>
						<tr>
							<td></td>
							<th scope="col">{t().scenarios.current}</th>
							{#if isChanged}<th scope="col">{t().scenarios.changed}</th>{/if}
						</tr>
					</thead>
					<tbody>
						{#each rows as row, i (i)}
							<tr>
								<th scope="row">
									{row.label}
									{#if row.title}<small>{row.title}</small>{/if}
								</th>
								<td>
									{row.current}
									{#if row.currentNote}<small>{row.currentNote}</small>{/if}
								</td>
								{#if isChanged}
									<td>
										<strong>{row.changed}</strong>
										{#if row.difference !== undefined && Math.round(row.difference / 100) !== 0}
											<small
												class={row.difference > 0 !== !!row.inverted ? 'better' : 'worse'}
												title={t().scenarios.difference}>{signedEuros(row.difference)}</small
											>
										{/if}
										{#if row.changedNote}<small>{row.changedNote}</small>{/if}
									</td>
								{/if}
							</tr>
						{/each}
					</tbody>
				</table>
				<p class="hint notes">{t().scenarios.notes}</p>
			</DashboardPanel>
		</div>
	{/if}
</div>

<ScenarioChangeDialog
	bind:open={dialogOpen}
	item={editedItem}
	targets={data.targets}
	onsave={saveChange}
/>

<style>
	.page {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
		align-items: start;
		gap: 1rem;
	}

	.wide {
		grid-column: 1 / -1;
	}

	.inputs {
		display: grid;
		gap: 1rem;
	}

	.hint {
		color: var(--pico-muted-color);
	}

	small.hint {
		display: block;
		margin: calc(var(--pico-spacing) * -0.5) 0 var(--pico-spacing);
	}

	.notes {
		margin: 0.75rem 0 0;
		font-size: 0.8125rem;
	}

	.error-message {
		margin: 0.75rem 0 0;
		color: var(--pico-del-color);
	}

	.error-message.top {
		margin: 0 0 1rem;
	}

	/* The numbers of the last answer, while the next one is on its way. */
	.stale {
		opacity: 0.6;
		transition: opacity 0.2s 0.2s;
	}

	.parts {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.25rem 1rem;
		margin: 0.75rem 0 0;
		font-size: 0.8125rem;
	}

	/* Floated, a legend lines up with the rest of the row. */
	.parts legend {
		float: left;
		width: auto;
		margin: 0;
		color: var(--pico-muted-color);
	}

	.parts label {
		margin: 0;
	}

	.changes {
		margin: 0 0 1rem;
		padding: 0;
	}

	.changes li {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		margin: 0;
		padding: 0.5rem 0;
		border-bottom: 1px solid var(--pico-muted-border-color);
		list-style: none;
	}

	.changes input {
		flex-shrink: 0;
		margin: 0 0.5rem 0 0;
	}

	.change {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		overflow-wrap: anywhere;
		line-height: 1.35;
	}

	.change small {
		color: var(--pico-muted-color);
	}

	.off .change {
		opacity: 0.55;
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

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.actions button {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	table {
		margin: 0;
		font-size: 0.9375rem;
	}

	th,
	td {
		padding: 0.5rem;
		background: none;
		vertical-align: top;
	}

	tr > :first-child {
		padding-left: 0;
	}

	tr > :last-child {
		padding-right: 0;
	}

	tbody th {
		font-weight: normal;
	}

	thead th,
	tbody td {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	table small {
		display: block;
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	tbody td small {
		white-space: nowrap;
	}

	table small.better {
		color: var(--pico-ins-color);
	}

	table small.worse {
		color: var(--pico-del-color);
	}

	@media (max-width: 1024px) {
		.page {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
