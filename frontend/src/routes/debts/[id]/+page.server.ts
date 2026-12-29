import { error, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Budget, Debt, LoanProjection, Wallet } from '$lib/types';

export const load: PageServerLoad = async ({ fetch, cookies, params }) => {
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

	// The next payment and the outcome are only part of the list.
	const [debts, projection, wallets, budgets] = await Promise.all([
		authedApiFetch('/debts') as Promise<Debt[] | null>,
		authedApiFetch(`/debts/${params.id}/projection`) as Promise<LoanProjection | null>,
		authedApiFetch('/wallets') as Promise<Wallet[] | null>,
		authedApiFetch('/budgets') as Promise<Budget[] | null>
	]);

	const debt = debts?.find((d) => String(d.id) === params.id);
	if (!debt) {
		throw error(404, 'Debt not found');
	}
	// A simple debt has nothing to show here, e.g. after its terms were removed.
	if (!debt.isLoan) {
		throw redirect(302, '/debts');
	}

	return { debt, projection, wallets: wallets ?? [], budgets: budgets ?? [] };
};
