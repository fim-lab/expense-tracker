<script lang="ts">
	import { tick } from 'svelte';
	import { t } from '$lib/i18n.svelte';

	interface Option {
		value: string;
		/** A second name of the option: shown next to it and searched as well. */
		detail?: string;
		/** Shown at the end of the line. */
		hint?: string;
	}

	interface Props {
		/** Of the input, for the label outside. */
		id: string;
		value: string;
		options: Option[];
		/** The line offering what was typed when it is none of the options; without it, typed values find no match. */
		newLabel?: (typed: string) => string;
		required?: boolean;
	}

	let { id, value = $bindable(), options, newLabel, required = false }: Props = $props();

	let root: HTMLDivElement | undefined = $state();
	let input: HTMLInputElement | undefined = $state();
	let popup: HTMLDivElement | undefined = $state();
	let open = $state(false);
	// Only what was typed since the list opened narrows it down, so opening it
	// on a picked value still shows the alternatives.
	let typed = $state(false);
	let activeIndex = $state(-1);

	const query = $derived(value.trim().toUpperCase());
	const matches = $derived(
		typed && query
			? options.filter((o) => `${o.value} ${o.detail ?? ''}`.toUpperCase().includes(query))
			: options
	);
	const isNew = $derived(
		query !== '' && !options.some((option) => option.value.toUpperCase() === query)
	);
	const offersNew = $derived(isNew && newLabel !== undefined);
	const lineCount = $derived(matches.length + (offersNew ? 1 : 0));
	// Without options there is nothing to choose from: a plain input.
	const expanded = $derived(open && options.length > 0);

	const optionId = (index: number) => `${id}-option-${index}`;

	// The on-screen keyboard opens after the list and may cover it.
	$effect(() => {
		const viewport = window.visualViewport;
		if (!expanded || !viewport) return;
		const reveal = () => popup?.scrollIntoView({ block: 'nearest' });
		viewport.addEventListener('resize', reveal, { once: true });
		return () => viewport.removeEventListener('resize', reveal);
	});

	function show() {
		if (open) return;
		typed = false;
		activeIndex = -1;
		open = true;
	}

	function close() {
		open = false;
		activeIndex = -1;
	}

	function pick(index: number) {
		value = index < matches.length ? matches[index].value : query;
		close();
	}

	function handleInput() {
		open = true;
		typed = true;
		activeIndex = -1;
	}

	async function moveTo(index: number) {
		show();
		activeIndex = lineCount > 0 ? (index + lineCount) % lineCount : -1;
		await tick();
		document.getElementById(optionId(activeIndex))?.scrollIntoView({ block: 'nearest' });
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.isComposing) return;
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			moveTo(expanded ? activeIndex + 1 : 0);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			moveTo(expanded && activeIndex > 0 ? activeIndex - 1 : -1);
		} else if (e.key === 'Enter' && expanded && activeIndex >= 0) {
			// Takes the line; the next Enter submits the form.
			e.preventDefault();
			pick(activeIndex);
		} else if (e.key === 'Enter') {
			close();
		} else if (e.key === 'Escape' && expanded) {
			e.preventDefault();
			e.stopPropagation();
			close();
		}
	}

	function toggle(e: MouseEvent) {
		if (expanded) {
			close();
			return;
		}
		show();
		// On touch screens the arrow only opens the list, without the keyboard.
		if ((e as PointerEvent).pointerType !== 'touch') input?.focus();
	}

	function closeOutside(e: PointerEvent) {
		if (open && !root?.contains(e.target as Node)) close();
	}

	function closeOnLeave(e: FocusEvent) {
		if (!root?.contains(e.relatedTarget as Node | null)) close();
	}
</script>

<svelte:window onpointerdown={closeOutside} />

<div class="combobox" bind:this={root}>
	<input
		bind:this={input}
		{id}
		type="text"
		role="combobox"
		aria-autocomplete="list"
		aria-expanded={expanded}
		aria-controls="{id}-list"
		aria-activedescendant={expanded && activeIndex >= 0 ? optionId(activeIndex) : undefined}
		autocomplete="off"
		autocapitalize="characters"
		autocorrect="off"
		spellcheck="false"
		class:with-arrow={options.length > 0}
		{required}
		bind:value
		onclick={show}
		oninput={handleInput}
		onkeydown={handleKeydown}
		onblur={closeOnLeave}
	/>
	{#if options.length > 0}
		<!-- The keyboard opens the list with the arrow keys instead. Keeping the
		     mouse down from taking the focus keeps the list open. -->
		<button
			type="button"
			class="arrow"
			tabindex="-1"
			aria-label={t().common.showOptions}
			aria-expanded={expanded}
			aria-controls="{id}-list"
			onmousedown={(e) => e.preventDefault()}
			onclick={toggle}
		></button>
	{/if}

	<div class="popup" bind:this={popup} hidden={!expanded}>
		<div role="listbox" id="{id}-list" aria-label={t().common.options}>
			{#each matches as option, index (option.value)}
				<!-- The keys are handled on the input, which keeps the focus. -->
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<div
					class="option"
					class:active={index === activeIndex}
					role="option"
					id={optionId(index)}
					tabindex="-1"
					aria-selected={option.value.toUpperCase() === query}
					onmousedown={(e) => e.preventDefault()}
					onclick={() => pick(index)}
				>
					<span class="value">{option.value}</span>
					{#if option.detail}<span class="detail">{option.detail}</span>{/if}
					{#if option.hint}<span class="hint">{option.hint}</span>{/if}
				</div>
			{/each}
			{#if offersNew && newLabel}
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<div
					class="option new"
					class:active={activeIndex === matches.length}
					class:separated={matches.length > 0}
					role="option"
					id={optionId(matches.length)}
					tabindex="-1"
					aria-selected="false"
					onmousedown={(e) => e.preventDefault()}
					onclick={() => pick(matches.length)}
				>
					{newLabel(query)}
				</div>
			{/if}
		</div>
		{#if lineCount === 0}
			<p role="status">{t().common.noMatches}</p>
		{/if}
	</div>
</div>

<style>
	.combobox {
		position: relative;
	}

	/* Values are saved in capitals. */
	input {
		width: 100%;
		text-transform: uppercase;
	}

	input.with-arrow {
		padding-right: 2.25rem;
	}

	/* The same arrow as on Pico's selects. */
	.arrow {
		position: absolute;
		top: 0;
		right: 0;
		width: 2.25rem;
		height: 100%;
		margin: 0;
		padding: 0;
		border: none;
		background: var(--pico-icon-chevron) center / 1rem auto no-repeat;
		box-shadow: none;
	}

	.popup {
		position: absolute;
		z-index: 10;
		top: calc(100% + 0.25rem);
		left: 0;
		width: max-content;
		min-width: 100%;
		max-width: min(20rem, calc(100vw - 3rem));
		max-height: 14rem;
		overflow-y: auto;
		overscroll-behavior: contain;
		background: var(--pico-dropdown-background-color);
		border: 1px solid var(--pico-dropdown-border-color);
		border-radius: var(--pico-border-radius);
		box-shadow: var(--pico-dropdown-box-shadow);
		color: var(--pico-dropdown-color);
	}

	.popup[hidden] {
		display: none;
	}

	.option {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 2.25rem;
		padding: 0.25rem 0.75rem;
		cursor: pointer;
	}

	.option:hover,
	.option.active {
		background: var(--pico-dropdown-hover-background-color);
	}

	.option.active {
		box-shadow: inset 2px 0 var(--pico-primary);
	}

	.option[aria-selected='true'] .value {
		color: var(--pico-primary);
		font-weight: 600;
	}

	.detail,
	.hint {
		color: var(--pico-muted-color);
		font-size: 0.75rem;
	}

	.hint {
		margin-left: auto;
		padding-left: 0.5rem;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}

	.new {
		color: var(--pico-primary);
		overflow-wrap: anywhere;
	}

	.separated {
		border-top: 1px solid var(--pico-dropdown-border-color);
	}

	p {
		margin: 0;
		padding: 0.5rem 0.75rem;
		color: var(--pico-muted-color);
		font-size: inherit;
	}

	/* Lines big enough for a finger. */
	@media (pointer: coarse) {
		.option {
			min-height: 2.75rem;
		}
	}
</style>
