<script lang="ts">
	import { t } from '$lib/i18n.svelte';
	import { page } from '$app/state';
	let { ...props } = $props();

	// The caller's page wins, since it may have clamped an out-of-range URL value.
	// No "page" param means the first page (Number(null) would be 0).
	const pageNr = $derived(props.page || Number(page.url.searchParams.get('page')) || 1);

	const delta = 1;

	const pageUrl = (p: number) => {
		const url = new URL(page.url);
		url.searchParams.set('page', p.toString());
		return url.toString();
	};

	function pages() {
		const range: (number | '…')[] = [];

		const start = Math.max(1, pageNr - delta);
		const end = Math.min(props.totalPages, pageNr + delta);

		if (start > 1) {
			range.push(1);
			if (start > 2) range.push('…');
		}

		for (let i = start; i <= end; i++) {
			range.push(i);
		}

		if (end < props.totalPages) {
			if (end < props.totalPages - 1) range.push('…');
			range.push(props.totalPages);
		}

		return range;
	}
</script>

<!-- Page links only change the query of the current URL; resolve() takes route paths. -->
<!-- eslint-disable svelte/no-navigation-without-resolve -->
<nav aria-label={t().pagination.label}>
	<ul>
		{#if pageNr > 1}
			<li>
				<a href={pageUrl(pageNr - 1)} class="secondary" data-sveltekit-noscroll>
					← {t().pagination.prev}
				</a>
			</li>
		{:else}
			<li>
				<span aria-disabled="true"> ← {t().pagination.prev} </span>
			</li>
		{/if}

		{#each pages() as p, i (`${i}:${p}`)}
			<li>
				{#if p === '…'}
					<span aria-hidden="true">…</span>
				{:else if p === pageNr}
					<a
						href={pageUrl(p)}
						aria-current="page"
						style="font-weight: 600;"
						data-sveltekit-noscroll
					>
						{p}
					</a>
				{:else}
					<a href={pageUrl(p)} data-sveltekit-noscroll>
						{p}
					</a>
				{/if}
			</li>
		{/each}

		{#if pageNr < props.totalPages}
			<li>
				<a href={pageUrl(pageNr + 1)} class="secondary" data-sveltekit-noscroll>
					{t().pagination.next} →
				</a>
			</li>
		{:else}
			<li>
				<span aria-disabled="true"> {t().pagination.next} → </span>
			</li>
		{/if}
	</ul>
</nav>

<!-- eslint-enable svelte/no-navigation-without-resolve -->

<style>
	nav ul {
		margin: 0 auto;
	}
</style>
