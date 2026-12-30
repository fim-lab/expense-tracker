<script lang="ts">
	import AlertIcon from '$lib/components/icons/AlertIcon.svelte';
	import InfoIcon from '$lib/components/icons/InfoIcon.svelte';
	import { FORECAST_DAYS, type Shortfall } from '$lib/forecast';
	import { t } from '$lib/i18n.svelte';
	import { formatDay } from '$lib/recurrence';
	import { formatCurrency } from '$lib/utils';

	let {
		kind,
		shortfalls
	}: {
		/** warning: expected to happen; info: only if no income arrives. */
		kind: 'warning' | 'info';
		/** Nothing is shown when empty. */
		shortfalls: Shortfall[];
	} = $props();
</script>

{#if shortfalls.length > 0}
	<div class="banner {kind}" role={kind === 'warning' ? 'alert' : 'status'}>
		<span class="icon" aria-hidden="true">
			{#if kind === 'warning'}<AlertIcon />{:else}<InfoIcon />{/if}
		</span>
		<div>
			<strong
				>{kind === 'warning'
					? t().dashboard.shortfall(FORECAST_DAYS)
					: t().dashboard.shortfallWithoutIncome(FORECAST_DAYS)}</strong
			>
			<ul>
				{#each shortfalls as s (s.walletId)}
					<li>
						{t().dashboard.shortfallLine(
							s.name,
							formatDay(s.day, 'numeric'),
							formatCurrency(s.lowestInCents)
						)}
					</li>
				{/each}
			</ul>
		</div>
	</div>
{/if}

<style>
	.banner {
		--tone: var(--pico-primary);
		display: flex;
		gap: 0.75rem;
		margin-bottom: 1rem;
		padding: 0.75rem 1rem;
		background: color-mix(in srgb, var(--tone) 12%, transparent);
		border: 1px solid color-mix(in srgb, var(--tone) 50%, transparent);
		border-radius: var(--pico-border-radius);
		font-size: 0.875rem;
	}

	.warning {
		--tone: var(--pico-del-color);
	}

	.icon {
		flex-shrink: 0;
		color: var(--tone);
	}

	strong {
		color: var(--tone);
	}

	ul {
		margin: 0;
		padding: 0;
	}

	li {
		margin: 0;
		list-style: none;
		overflow-wrap: anywhere;
	}
</style>
