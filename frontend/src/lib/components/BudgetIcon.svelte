<script lang="ts">
	import { DEFAULT_BUDGET_COLOR, budgetIconSvg } from '$lib/budgetIcons';

	interface Props {
		icon: string | undefined;
		color: string | undefined;
		/** Diameter of the colored circle in rem. */
		size?: number;
	}

	let { icon, color, size = 1.75 }: Props = $props();
</script>

<span
	class="badge"
	style:background={color || DEFAULT_BUDGET_COLOR}
	style:width={`${size}rem`}
	style:height={`${size}rem`}
	aria-hidden="true"
>
	<svg
		viewBox="0 0 24 24"
		fill="none"
		stroke="currentColor"
		stroke-width="2"
		stroke-linecap="round"
		stroke-linejoin="round"
	>
		<!-- Static markup from BUDGET_ICONS, never user input. -->
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		{@html budgetIconSvg(icon)}
	</svg>
</span>

<style>
	.badge {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		border-radius: 50%;
		color: #fff;
	}

	svg {
		width: 58%;
		height: 58%;
	}
</style>
