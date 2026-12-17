<script lang="ts">
	import { formatCurrency } from '$lib/utils';

	let { depot, href = '', subtitle = '' } = $props();
</script>

{#snippet content()}
	<div class="card-info">
		<p class="card-title">
			{depot.name}
			<span class="card-amount"
				>{formatCurrency(depot.currentValueInCents ?? depot.investedInCents ?? 0)}</span
			>
		</p>
		{#if subtitle}
			<small class="card-subtitle">{subtitle}</small>
		{/if}
	</div>
{/snippet}

{#if href}
	<!-- href is resolved by the caller. -->
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
	<a {href} class="card" style:--account-color={depot.color || undefined}>
		{@render content()}
	</a>
{:else}
	<div class="card" style:--account-color={depot.color || undefined}>
		{@render content()}
	</div>
{/if}

<style>
	.card {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 1rem;
		margin-bottom: 0.75rem;
		background: var(--pico-card-background-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-card-box-shadow);
		border-left: 4px solid var(--account-color, var(--pico-primary-inverse));
		color: inherit;
		text-decoration: none;

		p {
			color: inherit;
		}
	}

	/* The account's own color, if it has one, as a faint wash. */
	.card[style*='--account-color'] {
		background: color-mix(in srgb, var(--account-color) 6%, var(--pico-card-background-color));
	}

	.card:hover,
	.card:focus,
	.card:active {
		color: inherit;
		text-decoration: none;
	}

	.card-info {
		width: 100%;
	}

	.card-title {
		font-weight: bold;
		margin-bottom: 0;
		display: flex;
		justify-content: space-between;
	}

	.card-amount {
		font-weight: normal;
		font-size: 1em;
		font-family: ui-monospace, SFMono-Regular, monospace;
	}

	.card-subtitle {
		color: var(--pico-muted-color);
	}
</style>
