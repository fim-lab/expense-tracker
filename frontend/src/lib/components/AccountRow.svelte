<script lang="ts">
	import type { Snippet } from 'svelte';
	import { formatCurrency } from '$lib/utils';

	let {
		name,
		amountInCents,
		icon,
		href,
		subtitle = '',
		tone = 'primary',
		color = ''
	}: {
		name: string;
		amountInCents: number;
		icon: Snippet;
		/** Resolved by the caller. */
		href: string;
		subtitle?: string;
		/** Colors the icon badge, as on the stat tiles. */
		tone?: 'primary' | 'secondary' | 'green' | 'red';
		/** The account's own "#rrggbb" color, if it has one; it replaces the tone. */
		color?: string;
	} = $props();
</script>

<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
<a {href} class="row {tone}" class:colored={!!color} style:--tone={color || undefined}>
	<span class="badge" aria-hidden="true">{@render icon()}</span>
	<span class="text">
		<span class="name">{name}</span>
		{#if subtitle}<span class="subtitle">{subtitle}</span>{/if}
	</span>
	<span class="amount" class:negative={amountInCents < 0}>{formatCurrency(amountInCents)}</span>
</a>

<style>
	.row {
		--tone: var(--pico-primary);
		/* In dark mode a dark color would vanish: mirror its lightness, so black
		   turns white. Colors of medium lightness and up stay as they are. */
		--shown: light-dark(var(--tone), oklch(from var(--tone) max(l, 1 - l) c h));
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 0.625rem;
		border-radius: var(--pico-border-radius);
		background: var(--pico-secondary-background);
		background: color-mix(in srgb, var(--pico-muted-border-color) 45%, transparent);
		color: inherit;
		text-decoration: none;
	}

	/* The account's own color as a faint wash, a little stronger on hover. */
	.row.colored {
		background: color-mix(in srgb, var(--shown) 8%, transparent);
	}

	.row:hover {
		background: color-mix(in srgb, var(--shown) 10%, transparent);
	}

	.row.colored:hover {
		background: color-mix(in srgb, var(--shown) 14%, transparent);
	}

	.row + :global(.row) {
		margin-top: 0.375rem;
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
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 1.875rem;
		height: 1.875rem;
		border-radius: var(--pico-border-radius);
		background: color-mix(in srgb, var(--shown) 14%, transparent);
		color: var(--shown);
	}

	.badge :global(svg) {
		width: 16px;
		height: 16px;
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		line-height: 1.25;
	}

	.name {
		overflow: hidden;
		font-size: 0.875rem;
		font-weight: 600;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.subtitle {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.amount {
		flex-shrink: 0;
		font-size: 0.875rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.amount.negative {
		color: var(--pico-del-color);
	}
</style>
