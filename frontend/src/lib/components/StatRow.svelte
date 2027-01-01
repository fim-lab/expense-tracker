<script lang="ts">
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<!-- The row of StatTiles at the top of a page. -->
<section class="stats">
	{@render children()}
</section>

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: 0.75rem;
		margin-bottom: var(--pico-block-spacing-vertical);
	}

	/* Six tiles make two full rows instead of five and a leftover. */
	@media (min-width: 769px) {
		.stats:has(> :global(:nth-child(6):last-child)) {
			grid-template-columns: repeat(3, 1fr);
		}
	}

	@media (max-width: 768px) {
		.stats {
			grid-template-columns: 1fr 1fr;
			gap: 0.5rem;
		}

		/* With an odd number of tiles the first takes a line of its own, so
		   the others pair up below it. */
		.stats > :global(:first-child:nth-last-child(odd)) {
			grid-column: 1 / -1;
		}
	}
</style>
