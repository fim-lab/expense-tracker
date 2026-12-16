import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Debt, Wallet } from '$lib/types';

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

	const [debts, wallets] = await Promise.all([
		authedApiFetch('/debts'),
		authedApiFetch('/wallets')
	]);

	return {
		debts: (debts ?? []) as Debt[],
		wallets: (wallets ?? []) as Wallet[]
	};
};
