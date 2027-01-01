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
		onclick,
		title = '',
		menu,
		fill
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
		/** Makes the whole tile a button; not together with href or menu. */
		onclick?: () => void;
		title?: string;
		/** Placed in the tile's corner; only for tiles without href. */
		menu?: Snippet;
		/** Fills the icon badge from the bottom, up to this percentage. */
		fill?: { percent: number; color: 'water' | 'leaf' | 'coffee' | 'fire' };
	} = $props();

	const shown = $derived(value || formatCurrency(amountInCents));
	const level = $derived(Math.max(0, Math.min(100, fill?.percent ?? 0)));
</script>

{#snippet content()}
	<span class="badge" class:filling={fill} aria-hidden="true">
		{#if fill}<span class="fill {fill.color}" style:height={`${level}%`}></span>{/if}
		{@render icon()}
	</span>
	<span class="text">
		<span class="label">{label}</span>
		<span class="amount">{shown}</span>
		{#if note}<span class="note">{note}</span>{/if}
	</span>
{/snippet}

{#if href}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
	<a {href} {title} aria-label={`${label} ${shown}`} class="tile {tone}">{@render content()}</a>
{:else if onclick}
	<button type="button" {title} {onclick} class="tile {tone}">{@render content()}</button>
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

	/* Undoes Pico's button. */
	button.tile {
		width: 100%;
		margin: 0;
		font-weight: inherit;
		line-height: inherit;
		text-align: left;
	}

	button.tile:focus-visible {
		border-color: var(--tone);
		box-shadow: 0 0 0 var(--pico-outline-width) var(--pico-primary-focus);
	}

	button.tile:hover,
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

	/* The icon stays on top of the fill, in the text color: the tone would
	   get lost on it. */
	.filling {
		position: relative;
		overflow: hidden;
		/* Not --pico-color: Pico changes that inside buttons, also on hover. */
		color: inherit;
	}

	.filling > :global(svg) {
		position: relative;
	}

	.fill {
		position: absolute;
		inset: auto 0 0;
		transition: height 0.4s ease-out;
	}

	.water {
		background: linear-gradient(to top, rgb(2 132 199 / 75%), rgb(56 189 248 / 65%));
	}

	.leaf {
		background: linear-gradient(to top, rgb(21 128 61 / 75%), rgb(132 204 22 / 65%));
	}

	.coffee {
		background: linear-gradient(to top, rgb(120 66 32 / 80%), rgb(200 150 100 / 70%));
	}

	.fire {
		background: linear-gradient(to top, rgb(220 38 38 / 75%), rgb(251 146 60 / 70%));
	}

	@media (prefers-reduced-motion: reduce) {
		.fill {
			transition: none;
		}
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

	/* Room for five tiles in a row on a small window. */
	@media (max-width: 1200px) {
		.tile {
			gap: 0.5rem;
			padding: 0.75rem;
		}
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
