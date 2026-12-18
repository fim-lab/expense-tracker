<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import type { Snippet } from 'svelte';

	let {
		title,
		links = [],
		children
	}: {
		title: string;
		/** Shown on the right of the title; hrefs are resolved by the caller. */
		links?: { href: string; label: string }[];
		children: Snippet;
	} = $props();

	const id = $derived(`panel-${title.toLowerCase().replace(/\W+/g, '-')}`);
</script>

<!-- One source of information on the dashboard: a titled, bordered section. -->
<section class="panel" aria-labelledby={id}>
	<header>
		<h2 {id}>{title}</h2>
		{#if links.length > 0}
			<nav aria-label={t().common.panelLinks(title)}>
				{#each links as link (link.href)}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={link.href}>{link.label}</a>
				{/each}
			</nav>
		{/if}
	</header>
	{@render children()}
</section>

<style>
	.panel {
		min-width: 0;
		margin: 0;
		padding: 1rem 1.25rem 1.125rem;
		background: var(--pico-card-background-color);
		border: 1px solid var(--pico-muted-border-color);
		border-radius: var(--pico-border-radius);
	}

	header {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 1rem;
		margin-bottom: 0.75rem;
	}

	h2 {
		margin: 0;
		font-size: 1rem;
		font-weight: 600;
		--pico-color: var(--pico-h3-color);
	}

	nav {
		display: flex;
		gap: 0.875rem;
	}

	nav a {
		font-size: 0.8125rem;
		text-decoration: none;
	}

	nav a:hover {
		text-decoration: underline;
	}

	@media (max-width: 768px) {
		.panel {
			padding: 0.875rem 1rem 1rem;
		}
	}
</style>
