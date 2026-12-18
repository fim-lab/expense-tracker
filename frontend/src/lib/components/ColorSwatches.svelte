<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { BUDGET_COLORS } from '$lib/budgetIcons';

	interface Props {
		/** "#rrggbb", or "" for no color when allowNone is set. */
		value: string;
		/** Offers a "no color" swatch that sets value to "". */
		allowNone?: boolean;
	}

	let { value = $bindable(), allowNone = false }: Props = $props();

	const isPreset = $derived(value === '' || BUDGET_COLORS.includes(value.toLowerCase()));
</script>

<div class="swatches">
	{#if allowNone}
		<button
			type="button"
			class="swatch none"
			class:selected={value === ''}
			aria-label={t().colors.none}
			title={t().colors.none}
			aria-pressed={value === ''}
			onclick={() => (value = '')}
		></button>
	{/if}
	{#each BUDGET_COLORS as swatch (swatch)}
		<button
			type="button"
			class="swatch"
			class:selected={value.toLowerCase() === swatch}
			style:background={swatch}
			aria-label={t().colors.swatch(swatch)}
			aria-pressed={value.toLowerCase() === swatch}
			onclick={() => (value = swatch)}
		></button>
	{/each}
	<label
		class="swatch custom"
		class:selected={!isPreset}
		title={t().colors.custom}
		style:background={isPreset ? undefined : value}
	>
		<input
			type="color"
			value={value || '#64748b'}
			oninput={(e) => (value = e.currentTarget.value)}
			aria-label={t().colors.custom}
		/>
	</label>
</div>

<style>
	.swatches {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
	}

	.swatch {
		position: relative;
		width: 1.75rem;
		height: 1.75rem;
		margin: 0;
		padding: 0;
		border: 2px solid transparent;
		border-radius: 50%;
		outline-offset: 2px;
		cursor: pointer;
	}

	.swatch.selected {
		outline: 2px solid var(--pico-contrast);
	}

	/* A crossed-out circle for "no color". */
	.swatch.none {
		border-color: var(--pico-muted-color);
		background: linear-gradient(
			135deg,
			transparent 45%,
			var(--pico-del-color) 45%,
			var(--pico-del-color) 55%,
			transparent 55%
		);
	}

	.swatch.custom {
		overflow: hidden;
		background: conic-gradient(red, yellow, lime, aqua, blue, magenta, red);
	}

	/* The native color input stays clickable but invisible over the swatch. */
	.swatch.custom input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0;
		border: none;
		opacity: 0;
		cursor: pointer;
	}
</style>
