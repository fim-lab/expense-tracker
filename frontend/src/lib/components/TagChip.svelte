<script lang="ts">
	import { tagTextColor } from '$lib/tags';

	interface Props {
		tag: { name: string; color: string };
		/** "sm" for table rows and cards. */
		size?: 'sm' | 'md';
		/** False shows the chip outlined, for a tag that is not picked. */
		selected?: boolean;
		/** Makes the chip a button. */
		onclick?: () => void;
		title?: string;
		/** Text after the name, e.g. a count. */
		suffix?: string;
	}

	let { tag, size = 'md', selected = true, onclick, title, suffix }: Props = $props();

	const background = $derived(selected ? tag.color : 'transparent');
	// Not --pico-color: Pico redefines it inside buttons as their (white) text.
	const color = $derived(selected ? tagTextColor(tag.color) : 'var(--pico-contrast)');
</script>

{#if onclick}
	<button
		type="button"
		class="chip {size}"
		class:unselected={!selected}
		style:--tag-color={tag.color}
		style:background
		style:color
		aria-pressed={selected}
		{title}
		{onclick}
	>
		{tag.name}{#if suffix}<span class="suffix">{suffix}</span>{/if}
	</button>
{:else}
	<span
		class="chip {size}"
		class:unselected={!selected}
		style:--tag-color={tag.color}
		style:background
		style:color
		{title}
	>
		{tag.name}{#if suffix}<span class="suffix">{suffix}</span>{/if}
	</span>
{/if}

<style>
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 0.35em;
		max-width: 100%;
		margin: 0;
		padding: 0.25rem 0.75rem;
		border: 1px solid var(--tag-color);
		border-radius: 999px;
		font-size: 0.875rem;
		font-weight: 500;
		line-height: 1.3;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		vertical-align: middle;
	}

	.chip.sm {
		padding: 0 0.45rem;
		font-size: 0.7rem;
	}

	.chip.unselected::before {
		content: '';
		flex: 0 0 auto;
		width: 0.6em;
		height: 0.6em;
		border-radius: 50%;
		background: var(--tag-color);
	}

	button.chip {
		width: auto;
		cursor: pointer;
		transition:
			filter 0.15s,
			transform 0.15s;
	}

	button.chip:hover {
		filter: brightness(1.08);
	}

	button.chip:focus-visible {
		outline: 2px solid var(--pico-primary-focus);
		outline-offset: 2px;
	}

	.suffix {
		opacity: 0.75;
		font-weight: 400;
	}
</style>
