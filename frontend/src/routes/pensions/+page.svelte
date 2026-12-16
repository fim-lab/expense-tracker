<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import PensionDialog from '$lib/components/PensionDialog.svelte';
	import { formatCurrency, formatPercent as percent } from '$lib/utils';
	import { formatDay } from '$lib/recurrence';
	import type { Pension, PensionDTO, PensionOverview, RetirementDepotDTO } from '$lib/types';

	let { data } = $props();

	const overview: PensionOverview = $derived(data.overview);
	const pensions: PensionDTO[] = $derived(overview.pensions);
	// Depots marked "Count towards retirement" on the Accounts page.
	const depots: RetirementDepotDTO[] = $derived(overview.depots ?? []);
	const hasEntries = $derived(pensions.length > 0 || depots.length > 0);
	const currentInCents = $derived(
		overview.totalBalanceInCents + (overview.totalDepotValueInCents ?? 0)
	);
	const retirementYear = $derived(overview.retirementYear);

	const withdrawalRate = $derived(percent(overview.withdrawalRateBasisPoints));
	const incomeExplanation = $derived(
		`Rule of thumb: ${withdrawalRate} of the value at retirement can be withdrawn per year without ` +
			`running out of money for about 30 years. Shown here divided by 12 months.`
	);
	const projectionExplanation = $derived(
		`Estimated from each pension's last known balance and each depot's value today until ` +
			`1 January ${retirementYear ?? ''}: each year ` +
			`the monthly contributions are added and then the value grows once by the expected rate. ` +
			`The months of an incomplete last year only add their contributions.`
	);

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
		message = `${isNew ? 'Added' : 'Saved'} "${saved.name}".`;
	}

	async function handleDeleted(deleted: Pension) {
		await invalidateAll();
		message = `Deleted "${deleted.name}".`;
	}
</script>

<h2>Pensions</h2>

<article>
	<header class="toolbar">
		<span class="summary">
			{pensions.length}
			{pensions.length === 1 ? 'pension' : 'pensions'}
			{#if depots.length > 0}
				· {depots.length} {depots.length === 1 ? 'depot' : 'depots'}
			{/if}
			· Current
			<strong>{formatCurrency(currentInCents)}</strong>
		</span>
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>Add pension</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}

	{#if hasEntries}
		{#if retirementYear !== null && overview.totalProjectedValueInCents !== null}
			<div class="totals">
				<div class="total">
					<span class="total-label">
						Estimated at retirement ({retirementYear})
						<span class="info" data-tooltip={projectionExplanation} data-placement="bottom">ⓘ</span>
					</span>
					<span class="total-amount">{formatCurrency(overview.totalProjectedValueInCents)}</span>
				</div>
				<div class="total">
					<span class="total-label">
						Expected monthly income
						<span class="info" data-tooltip={incomeExplanation} data-placement="bottom">ⓘ</span>
					</span>
					<span class="total-amount">
						{formatCurrency(overview.totalMonthlyIncomeInCents ?? 0)}
					</span>
				</div>
			</div>
		{:else}
			<p class="hint">
				Set your retirement year in the settings (gear icon) to see what your savings are estimated
				to be worth at retirement and what monthly income they could pay.
			</p>
		{/if}

		<ul class="tiles">
			{#each pensions as pension (pension.id)}
				<li class="tile">
					<div class="tile-main">
						<div class="tile-head">
							<span class="tile-name" title={pension.name}>{pension.name}</span>
							<button
								type="button"
								class="icon-btn"
								title="Edit"
								aria-label={`Edit ${pension.name}`}
								onclick={() => openDialog(pension)}
							>
								<EditIcon />
							</button>
						</div>
						<span class="tile-sub">
							as of {formatDay(pension.balanceDate.slice(0, 10), 'numeric')}
						</span>
						<span class="tile-balance">{formatCurrency(pension.balanceInCents)}</span>
						<span class="tile-sub">
							{#if pension.monthlyContributionInCents > 0}
								+{formatCurrency(pension.monthlyContributionInCents)} / month ·
							{/if}
							{percent(pension.expectedGrowthBasisPoints)} p.a.
						</span>
					</div>
					{#if pension.projectedValueInCents !== null}
						<dl class="tile-projection">
							<div>
								<dt>At retirement</dt>
								<dd>{formatCurrency(pension.projectedValueInCents)}</dd>
							</div>
							<div>
								<dt>
									Monthly income
									<span class="info" data-tooltip={`${withdrawalRate} per year / 12`}>ⓘ</span>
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
						<span class="tile-sub">Depot · market value today</span>
						<span class="tile-balance">{formatCurrency(depot.currentValueInCents)}</span>
						<span class="tile-sub">
							{#if depot.monthlyContributionInCents > 0}
								+{formatCurrency(depot.monthlyContributionInCents)} / month ·
							{/if}
							{percent(depot.expectedGrowthBasisPoints)} p.a.
						</span>
					</div>
					{#if depot.projectedValueInCents !== null}
						<dl class="tile-projection">
							<div>
								<dt>At retirement</dt>
								<dd>{formatCurrency(depot.projectedValueInCents)}</dd>
							</div>
							<div>
								<dt>
									Monthly payout
									<span class="info" data-tooltip={`${withdrawalRate} per year / 12`}>ⓘ</span>
								</dt>
								<dd>{formatCurrency(depot.monthlyIncomeInCents ?? 0)}</dd>
							</div>
						</dl>
					{/if}
					<a class="tile-link" href={resolve('/depots/[id]', { id: String(depot.id) })}>
						Open depot
					</a>
				</li>
			{/each}
		</ul>
		{#if depots.length > 0}
			<p class="hint footnote">
				Depots are already part of total wealth on the dashboard; here they only add to the
				estimate. Their plan and the checkbox are edited on the Accounts page.
			</p>
		{/if}
	{:else}
		<p>No pensions yet.</p>
		<p class="hint">
			A depot meant for retirement can be added here too: tick "Count towards retirement" when
			editing it on the Accounts page.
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

	.message {
		color: var(--pico-ins-color);
	}

	.hint {
		color: var(--pico-muted-color);
	}

	.totals {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
		gap: 1rem;
		margin-bottom: 1.5rem;
	}

	.total {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		padding: 0.75rem 1rem;
		background: color-mix(in srgb, var(--pico-primary) 8%, var(--pico-card-background-color));
		border: 1px solid color-mix(in srgb, var(--pico-primary) 30%, transparent);
		border-radius: var(--pico-border-radius);
	}

	.total-label {
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.total-amount {
		font-size: 1.5rem;
		font-weight: 700;
		font-family: ui-monospace, SFMono-Regular, monospace;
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
