<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { SvelteSet } from 'svelte/reactivity';
	import TransactionFilterBar from '$lib/components/TransactionFilterBar.svelte';
	import Pagination from '$lib/components/Pagination.svelte';
	import TransactionDialog from '$lib/components/TransactionDialog.svelte';
	import TagChip from '$lib/components/TagChip.svelte';
	import EditIcon from '$lib/components/icons/EditIcon.svelte';
	import DeleteIcon from '$lib/components/icons/DeleteIcon.svelte';
	import { formatCurrency, updateParams } from '$lib/utils';
	import { tagsFor } from '$lib/tags';
	import { fullPriceInCents } from '$lib/debts';
	import { lineAmount, lineTagIds, lineTargets, toLines } from '$lib/transactionLines';
	import type { Tag, TransactionDTO, Wallet } from '$lib/types';
	import { t } from '$lib/i18n.svelte';

	let { data } = $props();

	const transactions: TransactionDTO[] = $derived(data.transactions);
	const lines = $derived(toLines(transactions));
	const tags: Tag[] = $derived(data.tags);
	// Rows carry only the wallet's name, which is unique per user.
	const walletColors = $derived(
		new Map((data.wallets as Wallet[]).map((w) => [w.name, w.color ?? '']))
	);
	const totalPages = $derived(Math.ceil(data.lines / data.pageSize));

	// The ids of the groups shown with their transactions.
	const expanded = new SvelteSet<number>();

	// Rows selected for bulk tagging.
	const selected = new SvelteSet<number>();
	const allSelected = $derived(
		transactions.length > 0 && transactions.every((tx) => selected.has(tx.id))
	);
	const someSelected = $derived(!allSelected && transactions.some((tx) => selected.has(tx.id)));

	// A new page or filter shows other rows: drop what is no longer listed.
	// Rows that stay (after tagging, for one) stay selected.
	$effect(() => {
		const listed = new Set(transactions.map((tx) => tx.id));
		for (const id of [...selected]) {
			if (!listed.has(id)) selected.delete(id);
		}
	});

	const selectedRows = $derived(transactions.filter((tx) => selected.has(tx.id)));

	/** Whether every selected row already carries the tag. */
	function allSelectedHave(tagId: number): boolean {
		return selectedRows.length > 0 && selectedRows.every((tx) => tx.tagIds?.includes(tagId));
	}

	let tagging = $state(false);

	// Adds the tag to all selected rows, or removes it from all of them when
	// they all carry it already.
	async function toggleTagOnSelection(tag: Tag) {
		const assign = !allSelectedHave(tag.id);
		tagging = true;
		try {
			const res = await fetch('/api/transactions/tag', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ tagId: tag.id, transactionIds: [...selected], assign })
			});
			if (!res.ok) {
				alert(t().transactions.tagFailed(await res.text()));
				return;
			}
			await invalidateAll();
		} finally {
			tagging = false;
		}
	}

	/** Selects all of the rows, or none when they all are already. */
	function toggleRows(rows: TransactionDTO[]) {
		const all = rows.every((tx) => selected.has(tx.id));
		for (const tx of rows) {
			if (all) selected.delete(tx.id);
			else selected.add(tx.id);
		}
	}

	function toggle(id: number) {
		if (selected.has(id)) selected.delete(id);
		else selected.add(id);
	}

	function formatDate(date: string, year: 'numeric' | '2-digit') {
		return new Date(date).toLocaleDateString('de-DE', {
			day: '2-digit',
			month: '2-digit',
			year
		});
	}

	// One dialog for adding and editing: editedId is null when adding.
	let dialogOpen = $state(false);
	let editedId: number | null = $state(null);

	function openDialog(id: number | null) {
		editedId = id;
		dialogOpen = true;
	}

	async function deleteTransaction(id: number) {
		if (!confirm(t().transactions.deleteConfirm)) return;

		const res = await fetch(`/api/transactions/${id}`, { method: 'DELETE' });
		if (res.ok) {
			await invalidateAll();
		} else {
			alert(t().transactions.deleteFailed);
		}
	}
</script>

{#snippet row(tx: TransactionDTO, member: boolean)}
	{@const txTags = tagsFor(tx.tagIds, tags)}
	<tr class:selected={selected.has(tx.id)} class:member>
		<td class="col-select">
			<input
				type="checkbox"
				aria-label={t().transactions.select(tx.description)}
				checked={selected.has(tx.id)}
				onchange={() => toggle(tx.id)}
			/>
		</td>
		<td class="col-date">
			<span class="date-long">{formatDate(tx.date, 'numeric')}</span>
			<span class="date-short">{formatDate(tx.date, '2-digit')}</span>
		</td>
		<td class="col-description" title={tx.description}>
			{#each txTags as tag (tag.id)}<span
					class="tag-dot"
					style:background={tag.color}
					title={tag.name}
				></span>{/each}
			{tx.description}
			{#if tx.isPending}<small class="badge">{t().transactions.pending}</small>{/if}
		</td>
		<td class="col-tags" title={txTags.map((tag) => tag.name).join(', ')}>
			<span class="tag-list">
				{#each txTags as tag (tag.id)}
					<TagChip {tag} size="sm" />
				{/each}
			</span>
		</td>
		<td class="col-budget" title={tx.budgetName || tx.goalName}>
			{tx.budgetName || tx.goalName}
		</td>
		{#if tx.debtShareInCents < 0}
			<!-- The other person paid: nothing left an account. -->
			<td class="col-account">–</td>
		{:else}
			<td class="col-account" title={tx.walletName}>
				{#if walletColors.get(tx.walletName)}<span
						class="account-dot"
						style:--tone={walletColors.get(tx.walletName)}
					></span>{/if}{tx.walletName}
			</td>
		{/if}
		<td class="col-amount" class:expense={tx.type === 'EXPENSE'}>
			{tx.type === 'EXPENSE' ? '−' : '+'}{formatCurrency(tx.amountInCents)}
			{#if tx.debtName}
				<small class="shared" title={tx.debtName}
					>{tx.debtShareInCents < 0
						? t().transactions.partnerPaid
						: t().transactions.ofTotal(formatCurrency(fullPriceInCents(tx)))}</small
				>
			{/if}
		</td>
		<td class="col-action">
			<button
				type="button"
				class="icon-btn"
				aria-label={t().common.editItem(tx.description)}
				title={t().common.edit}
				onclick={() => openDialog(tx.id)}
			>
				<EditIcon />
			</button>
		</td>
		<td class="col-action">
			<button
				type="button"
				class="icon-btn delete"
				aria-label={t().common.deleteItem(tx.description)}
				title={t().common.delete}
				onclick={() => deleteTransaction(tx.id)}
			>
				<DeleteIcon />
			</button>
		</td>
	</tr>
{/snippet}

{#snippet groupRow(id: number, txs: TransactionDTO[])}
	{@const first = txs[0]}
	{@const txTags = tagsFor(lineTagIds(txs), tags)}
	{@const count = txs.filter((tx) => selected.has(tx.id)).length}
	{@const open = expanded.has(id)}
	<tr class:selected={count === txs.length}>
		<td class="col-select">
			<input
				type="checkbox"
				aria-label={t().transactions.select(first.description)}
				checked={count === txs.length}
				indeterminate={count > 0 && count < txs.length}
				onchange={() => toggleRows(txs)}
			/>
		</td>
		<td class="col-date">
			<span class="date-long">{formatDate(first.date, 'numeric')}</span>
			<span class="date-short">{formatDate(first.date, '2-digit')}</span>
		</td>
		<td class="col-description" title={first.description}>
			{#each txTags as tag (tag.id)}<span
					class="tag-dot"
					style:background={tag.color}
					title={tag.name}
				></span>{/each}
			{first.description}
			{#if txs.some((tx) => tx.isPending)}<small class="badge">{t().transactions.pending}</small
				>{/if}
		</td>
		<td class="col-tags" title={txTags.map((tag) => tag.name).join(', ')}>
			<span class="tag-list">
				{#each txTags as tag (tag.id)}
					<TagChip {tag} size="sm" />
				{/each}
			</span>
		</td>
		<td class="col-budget" title={lineTargets(txs)}>{t().transactions.count(txs.length)}</td>
		<td class="col-account" title={first.walletName}>
			{#if walletColors.get(first.walletName)}<span
					class="account-dot"
					style:--tone={walletColors.get(first.walletName)}
				></span>{/if}{first.walletName}
		</td>
		<td class="col-amount">+{formatCurrency(lineAmount(txs))}</td>
		<td class="col-action"></td>
		<td class="col-action">
			<button
				type="button"
				class="icon-btn toggle"
				class:expanded={open}
				aria-expanded={open}
				aria-label={open
					? t().transactions.collapse(first.description)
					: t().transactions.expand(first.description)}
				onclick={() => (open ? expanded.delete(id) : expanded.add(id))}
			>
				<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
					<path d="M7 10l5 5 5-5z" fill="currentColor" />
				</svg>
			</button>
		</td>
	</tr>
{/snippet}

<h2>{t().nav.transactions}</h2>

<TransactionFilterBar budgets={data.budgets} wallets={data.wallets} {tags} />

<article>
	<header class="toolbar">
		<span class="summary">
			{t().transactions.count(data.total)} · {t().transactions.sum}
			<strong>{formatCurrency(data.sumInCents)}</strong>
		</span>
		<div class="toolbar-actions">
			<label class="page-size">
				{t().transactions.perPage}
				<select
					value={data.pageSize}
					onchange={(e) => updateParams({ pageSize: Number(e.currentTarget.value) })}
				>
					{#each data.pageSizes as size (size)}
						<option value={size}>{size}</option>
					{/each}
				</select>
			</label>
			<button type="button" class="add-btn" onclick={() => openDialog(null)}
				>{t().transactions.addShort}</button
			>
		</div>
	</header>

	{#if selected.size > 0}
		<div class="bulk-bar" aria-busy={tagging}>
			<span class="bulk-count">{t().transactions.selected(selected.size)}</span>
			{#if tags.length > 0}<span class="bulk-hint">{t().transactions.bulkHint}</span>{/if}
			{#if tags.length > 0}
				<!-- No role="group": Pico styles that as a joined button group. -->
				<div class="bulk-tags">
					{#each tags as tag (tag.id)}
						{@const all = allSelectedHave(tag.id)}
						<TagChip
							{tag}
							size="sm"
							selected={all}
							title={all
								? t().transactions.bulkRemove(tag.name)
								: t().transactions.bulkAdd(tag.name)}
							onclick={() => !tagging && toggleTagOnSelection(tag)}
						/>
					{/each}
				</div>
			{:else}
				<small
					><a href={resolve('/tags')}>{t().transactions.createTags}</a>
					{t().transactions.createTagsAfter}</small
				>
			{/if}
			<button type="button" class="link-btn" onclick={() => selected.clear()}
				>{t().filters.clear}</button
			>
		</div>
	{/if}

	{#if transactions.length > 0}
		<div class="table-wrap">
			<table class="striped">
				<thead>
					<tr>
						<th class="col-select">
							<input
								type="checkbox"
								aria-label={t().transactions.selectAll}
								checked={allSelected}
								indeterminate={someSelected}
								onchange={() => toggleRows(transactions)}
							/>
						</th>
						<th class="col-date">{t().common.date}</th>
						<th class="col-description">{t().common.description}</th>
						<th class="col-tags">{t().common.tags}</th>
						<th class="col-budget">{t().common.budget}</th>
						<th class="col-account">{t().common.account}</th>
						<th class="col-amount">{t().common.amount}</th>
						<th class="col-action"><span class="visually-hidden">{t().common.edit}</span></th>
						<th class="col-action"><span class="visually-hidden">{t().common.delete}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each lines as line (line.key)}
						{#if line.groupId !== null}
							{@render groupRow(line.groupId, line.transactions)}
							{#if expanded.has(line.groupId)}
								{#each line.transactions as tx (tx.id)}
									{@render row(tx, true)}
								{/each}
							{/if}
						{:else}
							{@render row(line.transactions[0], false)}
						{/if}
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<p>{t().transactions.none}</p>
	{/if}

	{#if totalPages > 1}
		<footer>
			<Pagination page={data.page} {totalPages} />
		</footer>
	{/if}
</article>

<TransactionDialog
	bind:open={dialogOpen}
	transactionId={editedId}
	budgets={data.budgets}
	goals={data.goals}
	wallets={data.wallets}
	{tags}
	debts={data.debts}
	onsaved={invalidateAll}
/>

<style>
	/* The selected rows and the bar above them: a shade darker than Pico's
	   stripes, which are the same grey at 0.0375. */
	article {
		--selected-background: rgba(111, 120, 135, 0.16);
	}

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

	.toolbar-actions {
		display: flex;
		align-items: center;
		gap: 1rem;
	}

	.add-btn {
		width: auto;
		margin: 0;
		padding: 0.25rem 0.75rem;
	}

	.page-size {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0;
		white-space: nowrap;
	}

	.page-size select {
		width: auto;
		margin: 0;
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		margin-bottom: 0;
	}

	th,
	td {
		white-space: nowrap;
		vertical-align: middle;
	}

	/* Fixed layout: the narrow columns get set widths and the description takes
	   the rest. Overlong text in any column is cut off with an ellipsis. */
	table {
		table-layout: fixed;
	}

	/* Widths include the padding (Pico uses border-box). */
	th,
	td {
		padding-left: 0.5rem;
		padding-right: 0.5rem;
	}

	.col-description,
	.col-budget,
	.col-account {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.col-select {
		width: 2.5rem;
	}

	.col-date {
		width: 7rem;
	}

	.col-budget,
	.col-account {
		width: 15%;
	}

	.col-tags {
		width: 13%;
	}

	.tag-list {
		display: flex;
		gap: 0.25rem;
		overflow: hidden;
	}

	.tag-list :global(.chip) {
		flex: 0 1 auto;
		min-width: 2rem;
	}

	.account-dot {
		display: inline-block;
		width: 0.5rem;
		height: 0.5rem;
		margin-right: 0.4rem;
		border-radius: 50%;
		/* Dark colors are mirrored in dark mode, as in AccountRow. */
		background: light-dark(var(--tone), oklch(from var(--tone) max(l, 1 - l) c h));
		vertical-align: middle;
		opacity: 0.8;
	}

	/* Mobile has no tags column: coloured dots before the description stand in. */
	.tag-dot {
		display: none;
		width: 0.5rem;
		height: 0.5rem;
		margin-right: 0.2rem;
		border-radius: 50%;
		vertical-align: middle;
	}

	.bulk-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
		margin-bottom: var(--pico-spacing);
		padding: 0.5rem 0.75rem;
		border-radius: var(--pico-border-radius);
		background: var(--selected-background);
		font-size: 0.875rem;
	}

	.bulk-count {
		font-weight: 600;
	}

	.bulk-hint {
		color: var(--pico-muted-color);
	}

	.bulk-tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
		flex: 1 1 auto;
	}

	.bulk-tags :global(.chip.sm) {
		padding: 0.1rem 0.55rem;
		font-size: 0.8rem;
	}

	.link-btn {
		width: auto;
		margin: 0 0 0 auto;
		padding: 0;
		border: none;
		background: none;
		color: var(--pico-primary);
		font-size: inherit;
		text-decoration: underline;
	}

	.col-amount {
		width: 7.5rem;
	}

	.col-action {
		width: 2.5rem;
	}

	.col-select input {
		margin: 0;
	}

	.col-amount {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	td.col-amount {
		color: var(--pico-ins-color);
	}

	td.col-amount.expense {
		color: var(--pico-del-color);
	}

	th.col-action,
	td.col-action {
		padding-left: 0.25rem;
		padding-right: 0.25rem;
	}

	/* Specific enough to replace Pico's stripes, so every selected row looks the
	   same. */
	table.striped tbody tr.selected td {
		background-color: var(--selected-background);
	}

	/* The transactions of an expanded group, under its row. */
	tr.member .col-description {
		padding-left: 1.5rem;
	}

	.toggle svg {
		transform: rotate(-90deg);
		transition: transform 0.15s ease;
	}

	.toggle.expanded svg {
		transform: none;
	}

	.shared {
		display: block;
		font-size: 0.75rem;
		line-height: 1.2;
		color: var(--pico-muted-color);
	}

	.badge {
		margin-left: 0.5rem;
		padding: 0 0.4rem;
		border-radius: var(--pico-border-radius);
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
		font-size: 0.7rem;
	}

	.icon-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2rem;
		height: 2rem;
		margin: 0;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--pico-muted-color);
	}

	.icon-btn:hover {
		color: var(--pico-primary);
	}

	.icon-btn.delete:hover {
		color: var(--pico-del-color);
	}

	.date-short {
		display: none;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

	@media (max-width: 768px) {
		.col-budget,
		.col-account,
		.col-tags {
			display: none;
		}

		.tag-dot {
			display: inline-block;
		}

		/* Use the card's full width and tighten everything so the description
		   keeps some room next to the fixed columns. */
		.table-wrap {
			margin-left: calc(var(--pico-block-spacing-horizontal) * -1);
			margin-right: calc(var(--pico-block-spacing-horizontal) * -1);
		}

		table {
			font-size: 0.8125rem;
		}

		th,
		td {
			padding-left: 0.375rem;
			padding-right: 0.375rem;
		}

		.col-select {
			width: 2rem;
		}

		.col-date {
			width: 4.5rem;
		}

		.col-amount {
			width: 5.25rem;
		}

		.col-action {
			width: 2rem;
		}

		th.col-action,
		td.col-action {
			padding-left: 0;
			padding-right: 0;
		}

		.date-long {
			display: none;
		}

		.date-short {
			display: inline;
		}
	}
</style>
