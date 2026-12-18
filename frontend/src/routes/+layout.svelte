<script lang="ts">
	import '@picocss/pico/css/pico.min.css';
	import '@picocss/pico/css/pico.colors.min.css';
	import '../app.css';
	import { page } from '$app/state';
	import { browser } from '$app/environment';
	import { resolve } from '$app/paths';
	import SunIcon from '$lib/components/icons/SunIcon.svelte';
	import MoonIcon from '$lib/components/icons/MoonIcon.svelte';
	import LogoutIcon from '$lib/components/icons/LogoutIcon.svelte';
	import MenuIcon from '$lib/components/icons/MenuIcon.svelte';
	import CloseIcon from '$lib/components/icons/CloseIcon.svelte';
	import SettingsIcon from '$lib/components/icons/SettingsIcon.svelte';
	import SettingsDialog from '$lib/components/SettingsDialog.svelte';
	import { onMount } from 'svelte';
	import { enableDateWheel } from '$lib/dateWheel';
	import { initLanguage, t } from '$lib/i18n.svelte';

	// label: the key in t().nav.
	const links = [
		{ href: '/', label: 'dashboard', exact: true },
		{ href: '/transactions', label: 'transactions', exact: true },
		// Depots are opened from their tile on Accounts.
		{ href: '/accounts', label: 'accounts', exact: false, also: ['/depots'] },
		{ href: '/budgets', label: 'budgets', exact: false },
		{ href: '/goals', label: 'goals', exact: false },
		{ href: '/income', label: 'income', exact: false },
		{ href: '/bills', label: 'bills', exact: false },
		{ href: '/wallets/transfer', label: 'transfer', exact: true },
		{ href: '/debts', label: 'debts', exact: false },
		{ href: '/pensions', label: 'pensions', exact: false },
		{ href: '/assets', label: 'assets', exact: false },
		{ href: '/tags', label: 'tags', exact: false }
	] as const;

	function matches(path: string, href: string, exact: boolean): boolean {
		return exact ? path === href : path === href || path.startsWith(href + '/');
	}

	function isActive(link: (typeof links)[number]): boolean {
		const path = page.url.pathname;
		const also: readonly string[] = 'also' in link ? link.also : [];
		return [link.href, ...also].some((href) => matches(path, href, link.exact));
	}

	async function handleLogout() {
		const res = await fetch('/auth/logout', { method: 'POST' });

		if (res.ok && browser) {
			window.location.href = '/login';
		}
	}

	let isDarkMode = $state(false);

	if (browser) {
		const storedTheme = document.documentElement.getAttribute('data-theme');
		isDarkMode =
			storedTheme === 'dark' ||
			(!storedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches);
	}

	/** Gives the system bars (theme-color) Pico's page background; same values as in app.html. */
	function syncThemeColor() {
		document
			.querySelector('meta[name="theme-color"]')
			?.setAttribute('content', isDarkMode ? '#13171f' : '#ffffff');
	}

	// Without a stored choice the theme follows the system, so the bars must too.
	onMount(() => {
		const query = window.matchMedia('(prefers-color-scheme: dark)');
		const onChange = () => {
			if (document.documentElement.hasAttribute('data-theme')) return;
			isDarkMode = query.matches;
			syncThemeColor();
		};
		query.addEventListener('change', onChange);
		return () => query.removeEventListener('change', onChange);
	});

	function toggleTheme() {
		isDarkMode = !isDarkMode;
		const theme = isDarkMode ? 'dark' : 'light';
		document.documentElement.setAttribute('data-theme', theme);
		localStorage.setItem('theme', theme);
		syncThemeColor();
	}

	// Mobile only: on desktop the sidebar is always visible and this flag is ignored by the CSS.
	let menuOpen = $state(false);

	// Close the drawer after every navigation.
	$effect(() => {
		void page.url.pathname;
		menuOpen = false;
	});

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') menuOpen = false;
	}

	// Mouse wheel over a focused date field steps its day (see dateWheel.ts).
	onMount(enableDateWheel);

	onMount(initLanguage);

	let settingsOpen = $state(false);

	let { data, children } = $props();
</script>

<svelte:window onkeydown={handleKeydown} />

{#if page.url.pathname !== '/login'}
	<div class="app-shell">
		<header class="mobile-bar">
			<button
				class="icon-btn"
				onclick={() => (menuOpen = !menuOpen)}
				aria-label={menuOpen ? t().nav.closeMenu : t().nav.openMenu}
				aria-expanded={menuOpen}
				aria-controls="sidebar"
			>
				{#if menuOpen}
					<CloseIcon />
				{:else}
					<MenuIcon />
				{/if}
			</button>
		</header>

		{#if menuOpen}
			<button
				class="backdrop"
				aria-label={t().nav.closeMenu}
				tabindex="-1"
				onclick={() => (menuOpen = false)}
			></button>
		{/if}

		<aside id="sidebar" class="sidebar" class:open={menuOpen}>
			<nav>
				<ul class="nav-links">
					{#each links as link (link.href)}
						<li>
							<a href={resolve(link.href)} aria-current={isActive(link) ? 'page' : undefined}>
								{t().nav[link.label]}
							</a>
						</li>
					{/each}
				</ul>
				<ul class="nav-actions">
					<li>
						<button
							class="icon-btn"
							onclick={() => (settingsOpen = true)}
							aria-label={t().nav.settings}
							title={t().nav.settings}
						>
							<SettingsIcon />
						</button>
					</li>
					<li>
						<button
							class="icon-btn"
							onclick={toggleTheme}
							aria-label={isDarkMode ? t().nav.lightMode : t().nav.darkMode}
							title={isDarkMode ? t().nav.lightMode : t().nav.darkMode}
						>
							{#if isDarkMode}
								<SunIcon />
							{:else}
								<MoonIcon />
							{/if}
						</button>
					</li>
					<li>
						<button
							class="icon-btn"
							onclick={handleLogout}
							aria-label={t().nav.logout}
							title={t().nav.logout}
						>
							<LogoutIcon />
						</button>
					</li>
				</ul>
			</nav>
		</aside>

		<main class="container content">{@render children()}</main>
	</div>

	<SettingsDialog bind:open={settingsOpen} showImport={data.showImport} />
{:else}
	<main class="container login">{@render children()}</main>
{/if}

<style>
	.app-shell {
		--sidebar-width: 13rem;
		--bar-height: 3.25rem;
		min-height: 100vh;
	}

	.sidebar {
		position: fixed;
		top: 0;
		bottom: 0;
		left: 0;
		z-index: 20;
		width: var(--sidebar-width);
		padding: calc(1.5rem + var(--safe-top)) 1rem calc(1.5rem + var(--safe-bottom));
		overflow-y: auto;
		background: var(--pico-background-color);
		border-right: 1px solid var(--pico-muted-border-color);
	}

	.sidebar nav {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		align-items: stretch;
		height: 100%;
	}

	.sidebar ul {
		display: flex;
		margin: 0;
		padding: 0;
	}

	.sidebar li {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	.nav-links {
		flex-direction: column;
		align-items: stretch;
		gap: 0.25rem;
	}

	.nav-links a {
		display: block;
		margin: 0;
		padding: 0.5rem 0.75rem;
		border-radius: var(--pico-border-radius);
		color: var(--pico-color);
		text-decoration: none;
	}

	.nav-links a:hover {
		background: var(--pico-secondary-background);
		color: var(--pico-secondary-inverse);
	}

	.nav-links a[aria-current='page'] {
		background: var(--pico-primary-background);
		color: var(--pico-primary-inverse);
	}

	.nav-actions {
		flex-direction: row;
		align-items: center;
		gap: 0.5rem;
		padding-top: 1rem;
		border-top: 1px solid var(--pico-muted-border-color);
	}

	.content {
		margin-left: var(--sidebar-width);
		padding-top: calc(2rem + var(--safe-top));
		max-width: calc(100% - var(--sidebar-width));
	}

	.login {
		margin-top: var(--safe-top);
	}

	.mobile-bar,
	.backdrop {
		display: none;
	}

	.icon-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 2.25rem;
		height: 2.25rem;
		margin: 0;
		padding: 0;
		border: none;
		border-radius: 50%;
		background: transparent;
		color: var(--pico-contrast);
	}

	/* Burger below 1024px: Pico's own grids only collapse at 768px, so a sidebar
	   in between would leave the page content too narrow. */
	@media (max-width: 1024px) {
		.mobile-bar {
			position: sticky;
			top: 0;
			z-index: 30;
			display: flex;
			align-items: center;
			/* Reaches under the status bar of the installed iOS app, so the bar
			   colours it in the page background. */
			height: calc(var(--bar-height) + var(--safe-top));
			padding: var(--safe-top) 1rem 0;
			background: var(--pico-background-color);
			border-bottom: 1px solid var(--pico-muted-border-color);
		}

		.sidebar {
			top: calc(var(--bar-height) + var(--safe-top));
			padding-top: 1.5rem;
			transform: translateX(-100%);
			transition: transform 0.2s ease;
			box-shadow: none;
		}

		.sidebar.open {
			transform: translateX(0);
			box-shadow: 0 0 2rem rgba(0, 0, 0, 0.3);
		}

		.backdrop {
			display: block;
			position: fixed;
			inset: 0;
			z-index: 15;
			width: 100%;
			height: 100%;
			margin: 0;
			padding: 0;
			border: none;
			border-radius: 0;
			background: rgba(0, 0, 0, 0.4);
		}

		.content {
			margin-left: auto;
			max-width: none;
			padding-top: 1rem;
		}
	}
</style>
