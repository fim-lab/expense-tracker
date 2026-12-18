<script lang="ts" module>
	export interface TransferItem {
		/** Unique among the items; budgets and goals use "b:1" / "g:1". */
		id: number | string;
		name: string;
		balanceCents: number;
		/** "#rrggbb", or "" for none. */
		color?: string;
		/** Nesting level, indents the option (budgets form a tree). */
		depth?: number;
		/** Puts the option into an <optgroup> of this label. */
		group?: string;
	}
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import ArrowLeftRightIcon from '$lib/components/icons/ArrowLeftRightIcon.svelte';
	import { formatCurrency } from '$lib/utils';
	import { t } from '$lib/i18n.svelte';

	interface Props {
		/** Unique per page, prefixes the element ids. */
		id: string;
		title: string;
		description: string;
		/** What is moved between: picks the wording of the labels. */
		kind: 'account' | 'budget';
		items: TransferItem[];
		endpoint: string;
		/** Request body keys for the two ids, e.g. fromWalletId / toWalletId. */
		fromKey?: string;
		toKey?: string;
		/** Builds the request body instead of fromKey / toKey. */
		body?: (from: TransferItem, to: TransferItem, amountCents: number) => object;
		/** The small badge in front of a chosen item. */
		badge: Snippet<[TransferItem]>;
		/** Called after a successful transfer, e.g. to reload the balances. */
		ondone: () => Promise<void> | void;
	}

	let {
		id,
		title,
		description,
		kind,
		items,
		endpoint,
		fromKey = 'fromId',
		toKey = 'toId',
		body,
		badge,
		ondone
	}: Props = $props();

	// With exactly two items there is nothing to choose but the direction.
	// The <select> values are strings; 0 / '' stands for nothing chosen.
	let fromId: number | string = $state(0);
	let toId: number | string = $state(0);
	$effect.pre(() => {
		if (items.length === 2 && !fromId && !toId) {
			fromId = items[0].id;
			toId = items[1].id;
		}
	});

	const labels = $derived(t().transfer[kind]);

	let amount: number | null = $state(null);
	let message = $state('');
	let errorMessage = $state('');
	let saving = $state(false);

	const byId = $derived(new Map(items.map((item) => [String(item.id), item])));
	const from = $derived(byId.get(String(fromId)));
	const to = $derived(byId.get(String(toId)));

	/** The items in order, split into runs of the same group for <optgroup>s. */
	const groups = $derived(
		items.reduce<{ label?: string; items: TransferItem[] }[]>((runs, item) => {
			const last = runs.at(-1);
			if (last && last.label === item.group) last.items.push(item);
			else runs.push({ label: item.group, items: [item] });
			return runs;
		}, [])
	);
	const amountCents = $derived(Math.max(0, Math.round((amount ?? 0) * 100)));

	// Picking the item already on the other side swaps the two, so both stay valid.
	function pickFrom(id: number | string) {
		if (String(id) === String(toId)) toId = fromId;
		fromId = id;
	}

	function pickTo(id: number | string) {
		if (String(id) === String(fromId)) fromId = toId;
		toId = id;
	}

	function swap() {
		[fromId, toId] = [toId, fromId];
	}

	function optionLabel(item: TransferItem): string {
		return '\u2003'.repeat(item.depth ?? 0) + item.name;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		message = '';
		errorMessage = '';

		if (!from || !to) {
			errorMessage = labels.chooseBoth;
			return;
		}
		if (amountCents <= 0) {
			errorMessage = t().common.amountPositive;
			return;
		}

		saving = true;
		try {
			const res = await fetch(endpoint, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(
					body
						? body(from, to, amountCents)
						: { [fromKey]: from.id, [toKey]: to.id, amount: amountCents }
				)
			});
			if (!res.ok) {
				errorMessage = t().transfer.failed(await res.text());
				return;
			}
			const moved = t().transfer.moved(formatCurrency(amountCents), from.name, to.name);
			amount = null;
			await ondone();
			message = moved;
		} finally {
			saving = false;
		}
	}
</script>

{#snippet end(
	role: 'from' | 'to',
	label: string,
	item: TransferItem | undefined,
	pick: (id: number | string) => void
)}
	{@const after = item ? item.balanceCents + (role === 'from' ? -amountCents : amountCents) : 0}
	<div class="end" class:chosen={!!item} style:--tone={item?.color || undefined}>
		<label for={`${id}-${role}`}>{label}</label>
		<select
			id={`${id}-${role}`}
			value={String((role === 'from' ? fromId : toId) || '')}
			onchange={(e) => pick(byId.get(e.currentTarget.value)?.id ?? 0)}
		>
			<option value="" disabled>{labels.choose}</option>
			{#each groups as run, index (index)}
				{#if run.label}
					<optgroup label={run.label}>
						{#each run.items as option (option.id)}
							<option value={String(option.id)}>{optionLabel(option)}</option>
						{/each}
					</optgroup>
				{:else}
					{#each run.items as option (option.id)}
						<option value={String(option.id)}>{optionLabel(option)}</option>
					{/each}
				{/if}
			{/each}
		</select>
		<div class="balance" aria-live="polite">
			{#if item}
				{@render badge(item)}
				<span class="figures">
					<span class:negative={item.balanceCents < 0}>{formatCurrency(item.balanceCents)}</span>
					{#if amountCents > 0}
						<span class="after" class:negative={after < 0}>
							<span class="visually-hidden">, {t().transfer.after}</span>
							<span aria-hidden="true">→</span>
							{formatCurrency(after)}
						</span>
					{/if}
				</span>
			{:else}
				<span class="muted">{labels.noneChosen}</span>
			{/if}
		</div>
	</div>
{/snippet}

<article>
	<header>
		<h3 id={`${id}-title`}>{title}</h3>
		<p class="description">{description}</p>
	</header>

	{#if items.length < 2}
		<p>{labels.needTwo}</p>
	{:else}
		<form onsubmit={handleSubmit} aria-labelledby={`${id}-title`}>
			<div class="route">
				{@render end('from', t().transfer.from, from, pickFrom)}
				<button
					type="button"
					class="swap-btn"
					title={t().transfer.swap}
					aria-label={t().transfer.swap}
					disabled={!from && !to}
					onclick={swap}
				>
					<ArrowLeftRightIcon />
				</button>
				{@render end('to', t().transfer.to, to, pickTo)}
			</div>

			<div class="submit-row">
				<label class="amount">
					{t().common.amountEur}
					<input
						type="number"
						inputmode="decimal"
						step="0.01"
						min="0.01"
						placeholder="0,00"
						bind:value={amount}
						required
					/>
				</label>
				<button type="submit" disabled={saving} aria-busy={saving}>{t().transfer.submit}</button>
			</div>

			{#if message}
				<p class="message" role="status">{message}</p>
			{/if}
			{#if errorMessage}
				<p class="error-message" role="alert">{errorMessage}</p>
			{/if}
		</form>
	{/if}
</article>

<style>
	h3 {
		margin-bottom: 0.25rem;
	}

	.description {
		margin: 0;
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.route {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 0.75rem;
		margin-bottom: var(--pico-spacing);
	}

	/* One side of the transfer, washed in the chosen item's own color. */
	.end {
		--tone: var(--pico-primary);
		padding: 0.75rem;
		border-radius: var(--pico-border-radius);
		background: color-mix(in srgb, var(--pico-muted-border-color) 45%, transparent);
	}

	.end.chosen {
		background: color-mix(in srgb, var(--tone) 8%, transparent);
	}

	.end label {
		margin-bottom: 0.25rem;
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.end select {
		margin-bottom: 0.625rem;
	}

	.balance {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		min-height: 1.875rem;
	}

	.figures {
		display: flex;
		flex-wrap: wrap;
		gap: 0 0.5rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.after {
		color: var(--tone);
	}

	.negative,
	.after.negative {
		color: var(--pico-del-color);
	}

	.muted {
		color: var(--pico-muted-color);
		font-size: 0.875rem;
	}

	.swap-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2.25rem;
		height: 2.25rem;
		margin: 0;
		padding: 0;
		border: 1px solid var(--pico-muted-border-color);
		border-radius: 50%;
		background: var(--pico-card-background-color);
		color: var(--pico-muted-color);
	}

	.swap-btn:hover:not(:disabled) {
		border-color: var(--pico-primary);
		color: var(--pico-primary);
	}

	.submit-row {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.75rem;
	}

	.amount {
		flex: 1 1 12rem;
		margin-bottom: 0;
	}

	.amount input {
		margin-bottom: 0;
		font-variant-numeric: tabular-nums;
	}

	.submit-row button {
		width: auto;
		margin: 0;
	}

	.message {
		margin: var(--pico-spacing) 0 0;
		color: var(--pico-ins-color);
	}

	.error-message {
		margin: var(--pico-spacing) 0 0;
		color: var(--pico-del-color);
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
		.route {
			grid-template-columns: 1fr;
			gap: 0.5rem;
		}

		.swap-btn {
			justify-self: center;
			transform: rotate(90deg);
		}

		.submit-row button {
			flex: 1 1 100%;
		}
	}
</style>
