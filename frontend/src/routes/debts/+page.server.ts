import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Budget, Debt, LoanProjection, Wallet } from '$lib/types';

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

	const [debtList, wallets, budgets] = await Promise.all([
		authedApiFetch('/debts'),
		authedApiFetch('/wallets'),
		authedApiFetch('/budgets')
	]);
	const debts = (debtList ?? []) as Debt[];

	// The course of every loan that is not paid off yet.
	const loans = await Promise.all(
		debts
			.filter((d) => d.isLoan && d.amountInCents > 0)
			.map(async (debt) => ({
				debt,
				projection: (await authedApiFetch(`/debts/${debt.id}/projection`)) as LoanProjection | null
			}))
	);

	return {
		debts,
		loans,
		budgets: (budgets ?? []) as Budget[],
		wallets: (wallets ?? []) as Wallet[]
	};
};
