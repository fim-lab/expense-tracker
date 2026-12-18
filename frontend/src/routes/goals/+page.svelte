<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import StatRow from '$lib/components/StatRow.svelte';
	import StatTile from '$lib/components/StatTile.svelte';
	import TagChip from '$lib/components/TagChip.svelte';
	import GoalDialog from '$lib/components/GoalDialog.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import TargetIcon from '$lib/components/icons/TargetIcon.svelte';
	import BanknoteIcon from '$lib/components/icons/BanknoteIcon.svelte';
	import HourglassIcon from '$lib/components/icons/HourglassIcon.svelte';
	import { formatCurrency } from '$lib/utils';
	import { formatDay, localToday } from '$lib/recurrence';
	import { goalMissingCents, goalPercent, monthlyNeededCents } from '$lib/goals';
	import type { Goal } from '$lib/types';

	let { data } = $props();

	const goals: Goal[] = $derived(data.goals);
	const tagsById = $derived(new Map(data.tags.map((tag) => [tag.id, tag])));
	const totalSaved = $derived(goals.reduce((sum, g) => sum + g.balanceCents, 0));
	const totalTarget = $derived(goals.reduce((sum, g) => sum + g.targetCents, 0));
	const totalMissing = $derived(goals.reduce((sum, g) => sum + goalMissingCents(g), 0));
	const today = localToday();

	let message = $state('');
	let errorMessage = $state('');

	// One dialog for adding and editing: editedGoal is null when adding.
	let dialogOpen = $state(false);
	let editedGoal: Goal | null = $state(null);

	function openDialog(goal: Goal | null) {
		message = '';
		errorMessage = '';
		editedGoal = goal;
		dialogOpen = true;
	}

	async function handleSaved(saved: Goal, isNew: boolean, warning?: string) {
		await invalidateAll();
		message = isNew ? t().messages.added(saved.name) : t().messages.saved(saved.name);
		errorMessage = warning ?? '';
	}

	async function handleDeleted(deleted: Goal) {
		await invalidateAll();
		message = t().messages.deleted(deleted.name);
	}

	function day(goal: Goal): string {
		return goal.targetDate ? goal.targetDate.slice(0, 10) : '';
	}
</script>

<h2>{t().nav.goals}</h2>

{#snippet savedIcon()}<BanknoteIcon />{/snippet}
{#snippet targetIcon()}<TargetIcon />{/snippet}
{#snippet missingIcon()}<HourglassIcon />{/snippet}

<StatRow>
	<StatTile label={t().goals.totalSaved} amountInCents={totalSaved} icon={savedIcon} tone="green" />
	<StatTile label={t().goals.totalTarget} amountInCents={totalTarget} icon={targetIcon} />
	<StatTile label={t().goals.stillMissing} amountInCents={totalMissing} icon={missingIcon} />
</StatRow>

<article>
	<header class="toolbar">
		<p class="intro">{t().goals.intro}</p>
		<button type="button" class="add-btn" onclick={() => openDialog(null)}>{t().goals.add}</button>
	</header>

	{#if message}
		<p class="message" role="status">{message}</p>
	{/if}
	{#if errorMessage}
		<p class="error-message" role="alert">{errorMessage}</p>
	{/if}

	{#if goals.length > 0}
		<ul class="tiles">
			{#each goals as goal (goal.id)}
				{@const percent = goalPercent(goal)}
				{@const missing = goalMissingCents(goal)}
				{@const monthly = monthlyNeededCents(goal)}
				<li class="tile" class:reached={missing === 0} style:--tone={goal.color}>
					<div class="tile-main">
						<div class="tile-head">
							<span class="tile-name" title={goal.name}>{goal.name}</span>
							<button
								type="button"
								class="icon-btn"
								title={t().common.edit}
								aria-label={t().common.editItem(goal.name)}
								onclick={() => openDialog(goal)}
							>
								<EditIcon />
							</button>
						</div>

						<span class="tile-balance">
							{formatCurrency(goal.balanceCents)}
							<span class="of">{t().goals.of(formatCurrency(goal.targetCents))}</span>
						</span>

						<div
							class="progress"
							role="progressbar"
							aria-valuemin={0}
							aria-valuemax={100}
							aria-valuenow={percent}
							aria-label={t().goals.progress(goal.name, percent)}
						>
							<div class="bar" style:width={`${percent}%`}></div>
						</div>

						<span class="tile-sub status">
							<span>{percent} %</span>
							<span>
								{missing === 0 ? t().goals.reached : t().goals.missing(formatCurrency(missing))}
							</span>
						</span>

						{#if goal.targetDate}
							<span class="tile-sub" class:overdue={missing > 0 && day(goal) < today}>
								{day(goal) < today && missing > 0
									? t().goals.overdue(formatDay(day(goal), 'numeric'))
									: t().goals.until(formatDay(day(goal), 'numeric'))}
								{#if monthly && missing > 0}
									· {t().goals.perMonthNeeded(formatCurrency(monthly))}
								{/if}
							</span>
						{/if}

						{#if goal.tagIds.length > 0}
							<div class="tile-tags">
								{#each goal.tagIds as tagId (tagId)}
									{@const tag = tagsById.get(tagId)}
									{#if tag}
										<TagChip {tag} size="sm" />
									{/if}
								{/each}
							</div>
						{/if}
					</div>
					<div class="tile-links">
						<a href={resolve('/wallets/transfer')}>{t().goals.fill}</a>
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
						<a href={`${resolve('/transactions')}?goal_id=${String(goal.id)}`}
							>{t().goals.transactions}</a
						>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<p>{t().goals.none}</p>
	{/if}
</article>

<GoalDialog
	bind:open={dialogOpen}
	goal={editedGoal}
	budgets={data.budgets}
	tags={data.tags}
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

	.intro {
		flex: 1 1 20rem;
		margin: 0;
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.message {
		color: var(--pico-ins-color);
	}

	.error-message {
		color: var(--pico-del-color);
	}

	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: 1rem;
		margin: 0;
		padding: 0;
	}

	.tile {
		--tone: var(--pico-primary);
		list-style: none;
		display: flex;
		flex-direction: column;
		margin: 0;
		background: var(--pico-card-sectioning-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-left: 4px solid var(--tone);
		border-radius: var(--pico-border-radius);
	}

	.tile-main {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		flex: 1;
		padding: 0.75rem 0.5rem 0.5rem 1rem;
	}

	.tile-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.25rem;
	}

	.tile-name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: bold;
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

	.tile-balance {
		font-size: 1.25rem;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.of {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
		font-family: var(--pico-font-family);
	}

	.progress {
		height: 0.5rem;
		margin: 0.25rem 0.5rem 0.125rem 0;
		overflow: hidden;
		border-radius: 999px;
		background: color-mix(in srgb, var(--tone) 15%, transparent);
	}

	.bar {
		height: 100%;
		border-radius: inherit;
		background: var(--tone);
		transition: width 0.3s ease;
	}

	.tile-sub {
		color: var(--pico-muted-color);
		font-size: 0.8125rem;
	}

	.status {
		display: flex;
		justify-content: space-between;
		padding-right: 0.5rem;
		font-variant-numeric: tabular-nums;
	}

	.reached .status {
		color: var(--pico-ins-color);
		font-weight: 600;
	}

	.overdue {
		color: var(--pico-del-color);
	}

	.tile-tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
		margin-top: 0.25rem;
	}

	.tile-links {
		display: flex;
		gap: 1rem;
		padding: 0.5rem 1rem 0.75rem;
		border-top: 1px solid var(--pico-muted-border-color);
		font-size: 0.875rem;
	}
</style>
