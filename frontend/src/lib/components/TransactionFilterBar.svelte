<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import type { Budget, Tag, TransactionType, Wallet } from '$lib/types';
	import { updateParams } from '$lib/utils';
	import { quickRanges } from '$lib/dateRanges';

	let {
		budgets = [],
		wallets = [],
		tags = []
	}: { budgets: Budget[]; wallets: Wallet[]; tags?: Tag[] } = $props();

	const params = $derived(page.url.searchParams);
	const visibleBudgets = $derived(budgets.filter((b) => b.visible));

	const searchTerm = $derived(params.get('q') ?? '');
	const from = $derived(params.get('from') ?? '');
	const until = $derived(params.get('until') ?? '');
	const budgetId = $derived(params.get('budget_id') ?? '');
	const walletId = $derived(params.get('wallet_id') ?? '');
	const type = $derived(params.get('type') ?? '');
	const tagId = $derived(params.get('tag_id') ?? '');

	const FILTER_KEYS = ['q', 'from', 'until', 'budget_id', 'wallet_id', 'tag_id', 'type'];
	const activeCount = $derived(FILTER_KEYS.filter((k) => params.get(k)).length);

	const ranges = $derived(quickRanges());
	let rangeMenuOpen = $state(false);

	// The search waits until typing pauses: SEARCH_DELAY after the last change,
	// and never while a key is held down. Holding Backspace deletes one
	// character, pauses for the OS key-repeat delay (often ~500 ms) and then
	// repeats, so a plain debounce on input would fire in that pause.
	const SEARCH_DELAY = 400;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	let keyHeld = false;

	// What the user typed. It follows the URL (Clear filters, Back) only while
	// nothing typed is waiting to be searched, so a search that lands while
	// the user keeps typing does not overwrite the newer text.
	let query = $state(page.url.searchParams.get('q') ?? '');
	let unsent = false;

	$effect(() => {
		const term = searchTerm;
		untrack(() => {
			if (!unsent) query = term;
		});
	});

	function cancelSearch() {
		clearTimeout(searchTimer);
		searchTimer = undefined;
	}

	function search() {
		cancelSearch();
		unsent = false;
		if (query !== searchTerm) updateParams({ q: query });
	}

	function scheduleSearch() {
		cancelSearch();
		searchTimer = setTimeout(search, SEARCH_DELAY);
	}

	function handleSearchInput(e: Event & { currentTarget: HTMLInputElement }) {
		query = e.currentTarget.value;
		unsent = true;
		// While a key is down, its keyup schedules the search. Input without a
		// held key (paste, the clear button, autocomplete) schedules it here.
		if (!keyHeld) scheduleSearch();
	}

	function handleSearchKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			search();
			return;
		}
		keyHeld = true;
		cancelSearch();
	}

	function handleSearchKeyup() {
		keyHeld = false;
		if (unsent) scheduleSearch();
	}

	// A key released outside the field sends no keyup here.
	function handleSearchBlur() {
		keyHeld = false;
		if (unsent) scheduleSearch();
	}

	function applyRange(fromDate: string) {
		rangeMenuOpen = false;
		updateParams({ from: fromDate, until: undefined });
	}

	// Drops every filter; updateParams keeps the page size.
	function clearFilters() {
		updateParams({
			q: undefined,
			from: undefined,
			until: undefined,
			budget_id: undefined,
			wallet_id: undefined,
			tag_id: undefined,
			type: undefined
		});
	}

	let mobileOpen = $state(false);
</script>

<button
	type="button"
	class="mobile-toggle"
	aria-expanded={mobileOpen}
	aria-controls="transaction-filters"
	onclick={() => (mobileOpen = !mobileOpen)}
>
	<span class="caret">{mobileOpen ? '▾' : '▸'}</span>
	{t().filters.toggle}{#if activeCount > 0}&nbsp;<span class="count">{activeCount}</span>{/if}
</button>

<form
	id="transaction-filters"
	class="filter-bar"
	class:collapsed={!mobileOpen}
	aria-label={t().filters.label}
	onsubmit={(e) => e.preventDefault()}
>
	<div class="row">
		<input
			class="search"
			type="search"
			value={query}
			placeholder={t().filters.searchPlaceholder}
			aria-label={t().filters.search}
			title={t().filters.searchHint}
			oninput={handleSearchInput}
			onkeydown={handleSearchKeydown}
			onkeyup={handleSearchKeyup}
			onblur={handleSearchBlur}
		/>

		<div class="dates">
			<input
				type="date"
				value={from}
				aria-label={t().filters.fromDate}
				title={t().filters.from}
				oninput={(e) => updateParams({ from: e.currentTarget.value })}
			/>
			<span class="sep" aria-hidden="true">–</span>
			<input
				type="date"
				value={until}
				aria-label={t().filters.untilDate}
				title={t().filters.until}
				oninput={(e) => updateParams({ until: e.currentTarget.value })}
			/>
		</div>
		<details class="dropdown range-menu" bind:open={rangeMenuOpen}>
			<summary aria-label={t().filters.quickRange} title={t().filters.quickRange}
				>{t().filters.range}</summary
			>
			<ul dir="rtl">
				{#each ranges as range (range.label)}
					<li dir="ltr">
						<button
							type="button"
							title={range.description}
							onclick={() => applyRange(range.from())}
						>
							{range.label}
						</button>
					</li>
				{/each}
			</ul>
		</details>
	</div>

	<div class="row">
		<select
			aria-label={t().common.budget}
			value={budgetId}
			onchange={(e) =>
				updateParams({
					budget_id: e.currentTarget.value ? Number(e.currentTarget.value) : undefined
				})}
		>
			<option value="">{t().filters.allBudgets}</option>
			{#each visibleBudgets as budget (budget.id)}
				<option value={String(budget.id)}>{budget.name}</option>
			{/each}
		</select>

		<select
			aria-label={t().common.account}
			value={walletId}
			onchange={(e) =>
				updateParams({
					wallet_id: e.currentTarget.value ? Number(e.currentTarget.value) : undefined
				})}
		>
			<option value="">{t().filters.allAccounts}</option>
			{#each wallets as wallet (wallet.id)}
				<option value={String(wallet.id)}>{wallet.name}</option>
			{/each}
		</select>

		{#if tags.length > 0 || tagId}
			<select
				aria-label={t().filters.tag}
				value={tagId}
				onchange={(e) =>
					updateParams({
						tag_id: e.currentTarget.value ? Number(e.currentTarget.value) : undefined
					})}
			>
				<option value="">{t().filters.allTags}</option>
				{#each tags as tag (tag.id)}
					<option value={String(tag.id)}>{tag.name}</option>
				{/each}
			</select>
		{/if}

		<select
			aria-label={t().transactions.type}
			value={type}
			onchange={(e) =>
				updateParams({ type: (e.currentTarget.value || undefined) as TransactionType | undefined })}
		>
			<option value="">{t().filters.allTypes}</option>
			<option value="INCOME">{t().transactions.income}</option>
			<option value="EXPENSE">{t().transactions.expense}</option>
		</select>

		{#if activeCount > 0}
			<button type="button" class="clear secondary outline" onclick={clearFilters}
				>{t().filters.clear}</button
			>
		{/if}
	</div>
</form>

<style>
	.filter-bar {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin-bottom: 1rem;
		font-size: 0.875rem;
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}

	/* Pico gives form controls a bottom margin and full width; the bar sizes
	   them itself. */
	.filter-bar :global(input:not([type='checkbox'])),
	.filter-bar :global(select),
	.filter-bar :global(button),
	.filter-bar :global(summary) {
		margin: 0;
		font-size: inherit;
	}

	.search {
		flex: 1 1 14rem;
	}

	.dates {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		flex: 1 1 24rem;
		min-width: 0;
	}

	.dates input {
		flex: 1 1 0;
		min-width: 0;
	}

	.sep {
		color: var(--pico-muted-color);
	}

	select {
		flex: 1 1 9rem;
		width: auto;
	}

	.range-menu {
		flex: 0 0 auto;
		margin: 0;
	}

	.range-menu summary {
		white-space: nowrap;
	}

	.range-menu ul button {
		width: 100%;
		margin: 0;
		padding: 0.25rem 0.75rem;
		border: none;
		background: transparent;
		/* Pico sets --pico-color on every button to its (white) button text
		   color, so the dropdown's own text color is used instead. */
		color: var(--pico-dropdown-color);
		font-size: 0.875rem;
		text-align: left;
	}

	.range-menu ul button:hover {
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
	}

	.clear {
		flex: 0 0 auto;
		width: auto;
		padding: 0.2rem 0.75rem;
	}

	.mobile-toggle {
		display: none;
	}

	@media (max-width: 768px) {
		.mobile-toggle {
			display: flex;
			align-items: center;
			gap: 0.25rem;
			width: auto;
			margin: 0 0 0.5rem;
			padding: 0;
			background: none;
			border: none;
			color: inherit;
			font-weight: 600;
		}

		.caret {
			color: var(--pico-muted-color);
		}

		.count {
			padding: 0 0.4rem;
			border-radius: 1rem;
			background: var(--pico-primary-background);
			color: var(--pico-primary-inverse);
			font-size: 0.75rem;
		}

		.filter-bar.collapsed {
			display: none;
		}

		/* Search and the range menu share the first line; the dates get the
		   whole second line so a full date fits. */
		.search {
			flex: 1 1 0;
		}

		.dates {
			order: 1;
			flex-basis: 100%;
		}
	}
</style>
