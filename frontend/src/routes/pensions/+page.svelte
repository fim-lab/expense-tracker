<script lang="ts">
	import type { Component } from 'svelte';
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import CalendarIcon from '$lib/components/icons/CalendarIcon.svelte';
	import CoffeeBeanIcon from '$lib/components/icons/CoffeeBeanIcon.svelte';
	import FlameIcon from '$lib/components/icons/FlameIcon.svelte';
	import HourglassIcon from '$lib/components/icons/HourglassIcon.svelte';
	import LeafIcon from '$lib/components/icons/LeafIcon.svelte';
	import WavesIcon from '$lib/components/icons/WavesIcon.svelte';
	import { resolve } from '$app/paths';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import RetirementPlanPanel from '$lib/components/RetirementPlanPanel.svelte';
	import PensionDialog from '$lib/components/PensionDialog.svelte';
	import { formatCurrency, formatEuros, formatPercent as percent } from '$lib/utils';
	import type { RetirementGoal } from '$lib/retirement';
	import { formatDay } from '$lib/recurrence';
	import type {
		GoalEstimate,
		Pension,
		PensionDTO,
		PensionOverview,
		RetirementDepotDTO
	} from '$lib/types';

	let { data } = $props();

	const overview: PensionOverview = $derived(data.overview);
	const pensions: PensionDTO[] = $derived(overview.pensions);
	// Depots marked "Count towards retirement" on the Accounts page.
	const depots: RetirementDepotDTO[] = $derived(overview.depots ?? []);
	const hasEntries = $derived(pensions.length > 0 || depots.length > 0);
	const retirementYear = $derived(overview.retirementYear);

	const withdrawalRate = $derived(percent(overview.withdrawalRateBasisPoints));

	interface GoalTile {
		goal: GoalEstimate;
		label: string;
		Icon: Component;
		color: 'water' | 'leaf' | 'coffee' | 'fire';
		/** What the user would live on when stopping today. */
		amountInCents: number;
		/** When the amount starts, shown with it. */
		from: string;
		reachedNote: string;
		title: string;
	}

	// A click on any tile switches all of them between percentages and amounts.
	let showAmounts = $state(false);
	const toggleAmounts = () => (showAmounts = !showAmounts);

	const paragraphs = (...parts: string[]) => parts.join('\n\n');

	// The tiles of the goals picked in the plan panel that have an estimate, as
	// milestones on the way to retirement: each lets the user give up more.
	const goalTiles: GoalTile[] = $derived.by(() => {
		const { coast, barista, lean, fire } = overview;
		if (retirementYear === null || !coast || !lean || !fire) return [];
		const income = (goal: GoalEstimate) => formatEuros(goal.monthlyIncomeInCents);
		const job = overview.baristaMonthlyIncomeInCents ?? 0;
		const target = formatEuros(overview.targetMonthlyIncomeInCents ?? 0);
		const { notIncluded, fromToday } = t().milestones;
		const fromRetirement = t().milestones.fromYear(retirementYear);
		// Only a goal that is still ahead has a day of its own to tell about.
		const ahead = (goal: GoalEstimate) => (goal.percent < 100 ? goal.whenReached : null);
		const [leanAhead, fireAhead] = [ahead(lean), ahead(fire)];

		const tiles: Record<RetirementGoal, GoalTile | null> = {
			coast: {
				goal: coast,
				label: t().coast.title,
				Icon: WavesIcon,
				color: 'water',
				amountInCents: coast.monthlyIncomeInCents,
				from: fromRetirement,
				reachedNote: t().coast.reachedNote,
				title: paragraphs(
					t().coast.giveUp,
					t().coast.income(income(coast), retirementYear),
					t().coast.details(withdrawalRate) + ' ' + notIncluded
				)
			},
			barista: barista && {
				goal: barista,
				label: t().barista.title,
				Icon: CoffeeBeanIcon,
				color: 'coffee',
				amountInCents: barista.monthlyIncomeInCents + job,
				from: fromToday,
				reachedNote: t().barista.reachedNote,
				title: paragraphs(
					t().barista.giveUp,
					t().barista.income(
						income(barista),
						formatEuros(job),
						formatEuros(barista.monthlyIncomeInCents + job)
					),
					t().barista.details(withdrawalRate) + ' ' + notIncluded
				)
			},
			lean: {
				goal: lean,
				label: t().lean.title,
				Icon: LeafIcon,
				color: 'leaf',
				// Until retirement the depots pay, like with FIRE; the percentage is
				// about the income from then on.
				amountInCents: fire.monthlyIncomeInCents,
				from: fromToday,
				reachedNote: t().lean.reachedNote,
				title: paragraphs(
					t().lean.giveUp,
					leanAhead && lean.year !== null
						? t().lean.whenReached(
								lean.year,
								formatEuros(leanAhead.untilRetirementInCents),
								target,
								retirementYear
							) +
								' ' +
								t().lean.today(income(fire), income(lean), retirementYear)
						: t().lean.income(income(fire), income(lean), retirementYear),
					t().lean.details(withdrawalRate) + ' ' + notIncluded
				)
			},
			fire: {
				goal: fire,
				label: t().fire.title,
				Icon: FlameIcon,
				color: 'fire',
				amountInCents: fire.monthlyIncomeInCents,
				from: fromToday,
				reachedNote: t().fire.reachedNote,
				title: paragraphs(
					t().fire.giveUp,
					fireAhead && fire.year !== null
						? t().fire.whenReached(
								income(fire),
								fire.year,
								target,
								retirementYear,
								formatEuros(fireAhead.fromRetirementInCents)
							)
						: t().fire.income(income(fire), income(lean), retirementYear),
					t().fire.details(withdrawalRate) + ' ' + notIncluded
				)
			},
			// Not a goal: it has a tile of its own, at the end.
			retirement: null
		};
		return data.goals.map((goal) => tiles[goal]).filter((tile) => tile !== null);
	});

	let message = $state('');

	// One dialog for adding and editing: editedPension is null when adding.
	let dialogOpen = $state(false);
	let editedPension: Pension | null = $state(null);

	function openDialog(pension: Pension | null) {
		message = '';
		editedPension = pension;
		dialogOpen = true;
	}

	async function handleSaved(saved: Pension, isNew: boolean) {
		await invalidateAll();
		message = isNew ? t().messages.added(saved.name) : t().messages.saved(saved.name);
	}

	async function handleDeleted(deleted: Pension) {
		await invalidateAll();
		message = t().messages.deleted(deleted.name);
	}
</script>

<div class="page-head">
	<h2>{t().nav.pensions}</h2>
	<RetirementPlanPanel />
</div>

{#snippet currentIcon()}<CalendarIcon />{/snippet}
{#snippet incomeIcon()}<HourglassIcon />{/snippet}

{#snippet goalTile(
	{ goal, label, Icon, color, amountInCents, from, reachedNote, title }: GoalTile,
	byYear: number
)}
	{@const reached = goal.percent >= 100}
	<StatTile
		{label}
		value={showAmounts ? formatEuros(amountInCents) : `${goal.percent}\u00a0%`}
		onclick={toggleAmounts}
		tone={reached ? 'green' : 'secondary'}
		fill={{ percent: goal.percent, color }}
		note={showAmounts
			? from
			: reached
				? reachedNote
				: goal.year !== null
					? t().milestones.reachedIn(goal.year)
					: t().milestones.never(goal.planPercent, byYear)}
		{title}
	>
		{#snippet icon()}<Icon />{/snippet}
	</StatTile>
{/snippet}

<StatRow>
	<!-- Only a stand-in: it also counts pensions that do not pay out yet. -->
	{#if goalTiles.length === 0}
		<StatTile
			label={t().pensions.current}
			amountInCents={overview.currentMonthlyIncomeInCents}
			icon={currentIcon}
			note={t().pensions.currentNote}
			title={t().pensions.currentExplanation(withdrawalRate)}
		/>
	{/if}
	{#if retirementYear !== null}
		{#each goalTiles as tile (tile.label)}
			{@render goalTile(tile, retirementYear)}
		{/each}
		{#if data.goals.includes('retirement')}
			<StatTile
				label={t().retirement.title}
				value={overview.coast && !showAmounts
					? `${overview.coast.planPercent}\u00a0%`
					: formatEuros(overview.totalMonthlyIncomeInCents ?? 0)}
				onclick={overview.coast ? toggleAmounts : undefined}
				icon={incomeIcon}
				tone="green"
				note={t().retirement.asPlanned(retirementYear)}
				title={paragraphs(
					t().retirement.giveUp,
					t().retirement.income(
						formatEuros(overview.totalMonthlyIncomeInCents ?? 0),
						retirementYear
					),
					t().retirement.details(withdrawalRate) + ' ' + t().milestones.notIncluded
				)}
			/>
		{/if}
	{/if}
</StatRow>

{#if data.goals.some((goal) => goal !== 'retirement') && hasEntries && retirementYear !== null && overview.targetMonthlyIncomeInCents === null}
	<p class="hint">{t().milestones.setTarget}</p>
{/if}

<article>
	<header class="toolbar">
		<button type="button" class="add-btn" onclick={() => openDialog(null)}
			>{t().pensions.add}</button
		>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}

	{#if hasEntries}
		{#if retirementYear === null}
			<p class="hint">
				{t().pensions.setYearHint}
			</p>
		{/if}

		<ul class="tiles">
			{#each pensions as pension (pension.id)}
				<li class="tile" class:state={pension.type === 'STATE'}>
					<div class="tile-main">
						<div class="tile-head">
							<span class="tile-name" title={pension.name}>{pension.name}</span>
							<button
								type="button"
								class="icon-btn"
								title={t().common.edit}
								aria-label={t().common.editItem(pension.name)}
								onclick={() => openDialog(pension)}
							>
								<EditIcon />
							</button>
						</div>
						<span class="tile-sub">
							{t().stocks.asOf(formatDay(pension.balanceDate.slice(0, 10), 'numeric'))}
						</span>
						{#if pension.type === 'STATE'}
							<span class="tile-balance">{formatCurrency(pension.projectedMonthlyInCents)}</span>
							<span class="tile-sub">
								{t().pensions.projectedPerMonth} ·
								{t().pensions.earnedSoFar(formatCurrency(pension.guaranteedMonthlyInCents))}
							</span>
						{:else}
							<span class="tile-balance">{formatCurrency(pension.balanceInCents)}</span>
							<span class="tile-sub">
								{#if pension.monthlyContributionInCents > 0}
									+{formatCurrency(pension.monthlyContributionInCents)} / {t().pensions.month} ·
								{/if}
								{percent(pension.expectedGrowthBasisPoints)}
								{t().pensions.perYear}
							</span>
						{/if}
					</div>
					{#if pension.projectedValueInCents !== null}
						<dl class="tile-projection">
							<div>
								<dt>{t().pensions.atRetirement}</dt>
								<dd>{formatCurrency(pension.projectedValueInCents)}</dd>
							</div>
							<div>
								<dt>
									{t().pensions.monthlyIncome}
									<span class="info" data-tooltip={t().pensions.rateTooltip(withdrawalRate)}>ⓘ</span
									>
								</dt>
								<dd>{formatCurrency(pension.monthlyIncomeInCents ?? 0)}</dd>
							</div>
						</dl>
					{/if}
				</li>
			{/each}
			{#each depots as depot (`depot-${depot.id}`)}
				<li class="tile depot">
					<div class="tile-main">
						<div class="tile-head">
							<span class="tile-name" title={depot.name}>{depot.name}</span>
						</div>
						<span class="tile-sub">{t().pensions.depotValue}</span>
						<span class="tile-balance">{formatCurrency(depot.currentValueInCents)}</span>
						<span class="tile-sub">
							{#if depot.monthlyContributionInCents > 0}
								+{formatCurrency(depot.monthlyContributionInCents)} / {t().pensions.month} ·
							{/if}
							{percent(depot.expectedGrowthBasisPoints)}
							{t().pensions.perYear}
						</span>
					</div>
					{#if depot.projectedValueInCents !== null}
						<dl class="tile-projection">
							<div>
								<dt>{t().pensions.atRetirement}</dt>
								<dd>{formatCurrency(depot.projectedValueInCents)}</dd>
							</div>
							<div>
								<dt>
									{t().pensions.monthlyPayout}
									<span class="info" data-tooltip={t().pensions.rateTooltip(withdrawalRate)}>ⓘ</span
									>
								</dt>
								<dd>{formatCurrency(depot.monthlyIncomeInCents ?? 0)}</dd>
							</div>
						</dl>
					{/if}
					<a class="tile-link" href={resolve('/depots/[id]', { id: String(depot.id) })}>
						{t().accounts.openDepot}
					</a>
				</li>
			{/each}
		</ul>
		{#if depots.length > 0}
			<p class="hint footnote">
				{t().pensions.depotsFootnote}
			</p>
		{/if}
	{:else}
		<p>{t().pensions.none}</p>
		<p class="hint">
			{t().pensions.depotHint}
		</p>
	{/if}
</article>

<PensionDialog
	bind:open={dialogOpen}
	pension={editedPension}
	onsaved={handleSaved}
	ondeleted={handleDeleted}
/>

<style>
	.page-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 1rem;
		margin-bottom: var(--pico-typography-spacing-vertical);
	}

	.page-head h2 {
		margin: 0;
	}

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

	.message {
		color: var(--pico-ins-color);
	}

	.hint {
		color: var(--pico-muted-color);
	}

	.info {
		cursor: help;
		border-bottom: none;
		color: var(--pico-muted-color);
	}

	/* Pico's tooltips are one line; the explanations need several. */
	.info[data-tooltip]::before {
		width: max-content;
		max-width: min(18rem, 80vw);
		white-space: normal;
		text-align: left;
		line-height: 1.4;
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
		margin: 0;
		background: var(--pico-card-sectioning-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-left: 4px solid var(--pico-primary);
		border-radius: var(--pico-border-radius);
	}

	.tile.state {
		border-left-color: var(--pico-color-green-500);
	}

	.tile.depot {
		border-left-color: var(--pico-secondary);
	}

	.tile-link {
		padding: 0.5rem 1rem 0.75rem;
		font-size: 0.875rem;
	}

	.footnote {
		margin: 1rem 0 0;
		font-size: 0.8125rem;
	}

	.tile-main {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		flex: 1;
		padding: 0.75rem 0.5rem 0.5rem 1rem;
	}

	.tile-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.25rem;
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

	.tile-name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: bold;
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

	.tile-projection {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
		margin: 0;
		padding: 0.5rem 1rem 0.75rem;
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.tile-projection dt {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
		font-weight: normal;
	}

	.tile-projection dd {
		margin: 0;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}
</style>
