<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import MoreIcon from '$lib/components/icons/MoreIcon.svelte';
	import { formatCurrency } from '$lib/utils';
	import type { WealthPart } from '$lib/wealth';

	interface Props {
		parts: { part: WealthPart; label: string; amountInCents: number; counted: boolean }[];
		ontoggle: (part: WealthPart, counted: boolean) => void;
	}

	let { parts, ontoggle }: Props = $props();

	let open = $state(false);
	let details: HTMLDetailsElement | undefined = $state();

	function closeOutside(e: MouseEvent) {
		if (open && !details?.contains(e.target as Node)) open = false;
	}

	function closeOnEscape(e: KeyboardEvent) {
		if (!open || e.key !== 'Escape') return;
		open = false;
		details?.querySelector('summary')?.focus();
	}
</script>

<svelte:window onclick={closeOutside} onkeydown={closeOnEscape} />

<!-- The three dots in the corner of the wealth tile. The empty title keeps the
     tile's tooltip away from the menu. -->
<details bind:this={details} bind:open title="">
	<summary aria-label={t().dashboard.wealthParts} title={t().dashboard.wealthParts}>
		<MoreIcon />
	</summary>
	<fieldset>
		<legend>{t().dashboard.wealthParts}</legend>
		{#each parts as { part, label, amountInCents, counted } (part)}
			<label>
				<input
					type="checkbox"
					checked={counted}
					onchange={(e) => ontoggle(part, e.currentTarget.checked)}
				/>
				<span class="name">{label}</span>
				<span class="amount">{formatCurrency(amountInCents)}</span>
			</label>
		{/each}
	</fieldset>
</details>

<style>
	/* Not positioned itself: button and menu are placed against the tile. */
	details {
		margin: 0;
	}

	summary {
		position: absolute;
		top: 0.25rem;
		right: 0.25rem;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2rem;
		height: 2rem;
		border-radius: var(--pico-border-radius);
		color: var(--pico-muted-color);
		list-style: none;
	}

	summary:hover,
	summary:focus-visible,
	details[open] summary {
		color: var(--pico-primary);
	}

	/* Pico's chevron. */
	summary::after {
		display: none;
	}

	fieldset {
		position: absolute;
		z-index: 10;
		top: calc(100% + 0.25rem);
		left: 0;
		width: max-content;
		min-width: 100%;
		max-width: calc(100vw - 2rem);
		margin: 0;
		padding: 0.75rem 1rem;
		background: var(--pico-dropdown-background-color);
		border: 1px solid var(--pico-dropdown-border-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-dropdown-box-shadow);
		color: var(--pico-dropdown-color);
	}

	legend {
		float: left;
		width: 100%;
		margin-bottom: 0.25rem;
		font-size: 0.875rem;
		font-weight: 600;
	}

	label {
		clear: both;
		/* Pico fits labels with a checkbox to their content. */
		width: 100%;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0;
		padding: 0.25rem 0;
		font-size: 0.875rem;
	}

	input {
		flex-shrink: 0;
		margin: 0;
	}

	.amount {
		margin-left: auto;
		padding-left: 1rem;
		color: var(--pico-muted-color);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
</style>
