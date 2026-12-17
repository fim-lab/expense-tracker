<script lang="ts">
	import { formatCurrency } from '$lib/utils';
	import { resolve } from '$app/paths';

	let { wallet } = $props();

	// Opens the Transactions page filtered to this wallet.
	const href = $derived(`${resolve('/transactions')}?wallet_id=${String(wallet.id)}`);
</script>

<!-- The path goes through resolve(); the rule rejects an appended query string. -->
<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
<a {href} class="card" style:--account-color={wallet.color || undefined}>
	<div class="card-info">
		<p class="card-title">
			{wallet.name}
			<span class="card-amount">{formatCurrency(wallet.balanceCents)}</span>
		</p>
	</div>
</a>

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
</style>
