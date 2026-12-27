import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Debt, Goal, TagDTO } from '$lib/types';

const PAGE_SIZES = [25, 50, 100] as const;
const DEFAULT_PAGE_SIZE = 25;

export const load: PageServerLoad = async ({ fetch, url, cookies }) => {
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

	// Only the sizes offered in the UI; anything else falls back to the default.
	const requested = Number(url.searchParams.get('pageSize'));
	const pageSize = (PAGE_SIZES as readonly number[]).includes(requested)
		? requested
		: DEFAULT_PAGE_SIZE;

	const params = new URLSearchParams(url.searchParams);
	params.set('pageSize', String(pageSize));
	// A salary split across budgets takes one line of the page.
	params.set('grouped', 'true');

	const [wallets, budgets, goals, tags, debts, result] = await Promise.all([
		authedApiFetch('/wallets'),
		authedApiFetch('/budgets'),
		authedApiFetch('/goals'),
		authedApiFetch('/tags'),
		authedApiFetch('/debts'),
		authedApiFetch(`/transactions/search?${params}`)
	]);

	return {
		wallets: wallets ?? [],
		budgets: budgets ?? [],
		goals: (goals ?? []) as Goal[],
		tags: (tags ?? []) as TagDTO[],
		debts: (debts ?? []) as Debt[],
		transactions: result?.transactions ?? [],
		total: result?.total ?? 0,
		lines: result?.lines ?? 0,
		sumInCents: result?.sumInCents ?? 0,
		page: result?.page ?? 1,
		pageSize,
		pageSizes: PAGE_SIZES
	};
};
