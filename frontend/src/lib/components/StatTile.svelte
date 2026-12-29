<script lang="ts">
	import type { Snippet } from 'svelte';
	import { formatCurrency } from '$lib/utils';

	let {
		label,
		amountInCents = 0,
		value = '',
		icon,
		tone = 'primary',
		note = '',
		href = '',
		title = '',
		menu
	}: {
		label: string;
		amountInCents?: number;
		/** Shown instead of the amount, e.g. a count. */
		value?: string;
		icon: Snippet;
		/** Colors the icon badge; green and red also color the amount. */
		tone?: 'primary' | 'secondary' | 'green' | 'red';
		/** A small line under the amount. */
		note?: string;
		/** Resolved by the caller. */
		href?: string;
		title?: string;
		/** Placed in the tile's corner; only for tiles without href. */
		menu?: Snippet;
	} = $props();

	const shown = $derived(value || formatCurrency(amountInCents));
</script>

{#snippet content()}
	<span class="badge" aria-hidden="true">{@render icon()}</span>
	<span class="text">
		<span class="label">{label}</span>
		<span class="amount">{shown}</span>
		{#if note}<span class="note">{note}</span>{/if}
	</span>
{/snippet}

{#if href}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
	<a {href} {title} aria-label={`${label} ${shown}`} class="tile {tone}">{@render content()}</a>
{:else}
	<div {title} class="tile {tone}">
		{@render content()}
		{@render menu?.()}
	</div>
{/if}

<style>
	.tile {
		--tone: var(--pico-primary);
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
		padding: 0.75rem 1rem;
		background: var(--pico-card-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-card-box-shadow);
		color: inherit;
		text-decoration: none;
	}

	a.tile:hover {
		border-color: color-mix(in srgb, var(--tone) 50%, transparent);
	}

	.secondary {
		--tone: var(--pico-secondary);
	}

	.green {
		--tone: var(--pico-color-green-500);
	}

	.red {
		--tone: var(--pico-del-color);
	}

	.badge {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
		width: 2.5rem;
		height: 2.5rem;
		border-radius: var(--pico-border-radius);
		background: color-mix(in srgb, var(--tone) 14%, transparent);
		color: var(--tone);
	}

	.text {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.label {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	/* Proportional digits (tabular, so they line up): monospace ones would
	   not fit five tiles in a row. */
	.amount {
		font-size: 1.125rem;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}

	.green .amount,
	.red .amount {
		color: var(--tone);
	}

	.note {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	@media (max-width: 768px) {
		.tile {
			gap: 0.5rem;
			padding: 0.5rem 0.75rem;
		}

		.badge {
			width: 2rem;
			height: 2rem;
		}

		.amount {
			font-size: 1rem;
		}
	}
</style>
