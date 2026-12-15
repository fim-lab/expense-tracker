import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Budget, Income, Wallet } from '$lib/types';

export const load: PageServerLoad = async ({ fetch, cookies }) => {
	const cookieHeader = cookies
		.getAll()
		.map((c) => `${c.name}=${c.value}`)
		.join('; ');

	const authedApiFetch = async (path: string) => {
		const res = await fetch(`/api${path}`, { headers: { Cookie: cookieHeader } });
		if (res.status === 401) {
			throw redirect(302, '/login');
		}
		if (!res.ok) return null;
		return res.json();
	};

	const [incomes, budgets, wallets] = await Promise.all([
		authedApiFetch('/incomes'),
		authedApiFetch('/budgets'),
		authedApiFetch('/wallets')
	]);

	return {
		incomes: (incomes ?? []) as Income[],
		budgets: (budgets ?? []) as Budget[],
		wallets: (wallets ?? []) as Wallet[]
	};
};
