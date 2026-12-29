import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Asset, Bill, Goal, Income, Pension, Tag } from '$lib/types';
import { assetTotalInCents } from '$lib/assets';
import { WEALTH_COOKIE, parseWealthExcluded } from '$lib/wealth';

// How many lines of the newest transactions the dashboard shows (a salary split
// across budgets is one line); the full list,
// with search, sums and paging, is the Transactions page.
const RECENT_TRANSACTIONS = 5;

export const load: PageServerLoad = async ({ fetch, cookies }) => {
	const cookieHeader = cookies
		.getAll()
		.map((c) => `${c.name}=${c.value}`)
		.join('; ');

	const apiFetch = async (path: string) => {
		const res = await fetch(`/api${path}`, {
			headers: { Cookie: cookieHeader }
		});

		if (!res.ok) return null;
		return res.json();
	};

	// All at once: the requests do not depend on each other.
	const [
		walletsRes,
		depots,
		budgets,
		goals,
		recent,
		debts,
		pensions,
		assets,
		incomes,
		bills,
		tags
	] = await Promise.all([
		fetch('/api/wallets', { headers: { Cookie: cookieHeader } }),
		apiFetch('/depots'),
		apiFetch('/budgets'),
		apiFetch('/goals'),
		apiFetch(`/transactions/search?grouped=true&pageSize=${RECENT_TRANSACTIONS}`),
		apiFetch('/debts'),
		apiFetch('/pensions'),
		apiFetch('/assets'),
		apiFetch('/incomes'),
		apiFetch('/bills'),
		apiFetch('/tags')
	]);
	if (walletsRes.status === 401) {
		throw redirect(302, '/login');
	}
	const wallets = (walletsRes.ok ? await walletsRes.json() : null) ?? [];

	return {
		wealthExcluded: parseWealthExcluded(cookies.get(WEALTH_COOKIE)),
		transactions: recent?.transactions ?? [],
		total: recent?.total ?? 0,
		wallets,
		depots: depots ?? [],
		budgets: budgets ?? [],
		goals: (goals ?? []) as Goal[],
		debts: debts ?? [],
		incomes: (incomes ?? []) as Income[],
		bills: (bills ?? []) as Bill[],
		tags: (tags ?? []) as Tag[],
		pensionTotalInCents: (pensions?.totalBalanceInCents ?? 0) as number,
		// A state pension has no balance, so it is no part of the wealth shown.
		hasPensions: (pensions?.pensions ?? []).some((p: Pension) => p.type !== 'STATE'),
		// Assets only count towards total wealth; they get no row of their own.
		assetTotalInCents: assetTotalInCents((assets ?? []) as Asset[])
	};
};
