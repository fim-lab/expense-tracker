<script lang="ts">
	import HomeIcon from '$lib/components/icons/HomeIcon.svelte';
	import CarIcon from '$lib/components/icons/CarIcon.svelte';
	import PackageIcon from '$lib/components/icons/PackageIcon.svelte';
	import type { AssetType } from '$lib/types';

	let { type }: { type: AssetType } = $props();
</script>

{#if type === 'REAL_ESTATE'}
	<HomeIcon />
{:else if type === 'VEHICLE'}
	<CarIcon />
{:else}
	<PackageIcon />
{/if}
