<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { t } from '$lib/i18n.svelte';

	let username = '';
	let password = '';
	let error = '';

	async function handleSubmit() {
		error = '';

		const payload = {
			username: username,
			password: password
		};

		try {
			const response = await fetch('/auth/login', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify(payload)
			});

			if (response.ok) {
				goto(resolve('/'));
			} else {
				error = t().login.invalidCredentials;
			}
		} catch {
			error = t().login.connectionFailed;
		}
	}
</script>

<div class="container">
	<article>
		<header><strong>{t().login.title}</strong></header>

		<form on:submit|preventDefault={handleSubmit}>
			<label>
				{t().login.username}
				<input type="text" name="username" placeholder="admin" bind:value={username} required />
			</label>

			<label>
				{t().login.password}
				<input
					type="password"
					name="password"
					placeholder={t().login.passwordPlaceholder}
					bind:value={password}
					required
				/>
			</label>

			{#if error}
				<p style="color: var(--pico-del-color);">{error}</p>
			{/if}

			<button type="submit" aria-busy={false}>{t().login.submit}</button>
		</form>
	</article>
</div>

<style>
	.container {
		display: grid;
		place-items: center;
		height: 100vh;
	}
	article {
		width: 100%;
		max-width: 400px;
	}
</style>
