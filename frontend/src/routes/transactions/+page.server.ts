import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { TagDTO } from '$lib/types';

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

	const [wallets, budgets, tags, result] = await Promise.all([
		authedApiFetch('/wallets'),
		authedApiFetch('/budgets'),
		authedApiFetch('/tags'),
		authedApiFetch(`/transactions/search?${params}`)
	]);

	return {
		wallets: wallets ?? [],
		budgets: budgets ?? [],
		tags: (tags ?? []) as TagDTO[],
		transactions: result?.transactions ?? [],
		total: result?.total ?? 0,
		sumInCents: result?.sumInCents ?? 0,
		page: result?.page ?? 1,
		pageSize,
		pageSizes: PAGE_SIZES
	};
};
