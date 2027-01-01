import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { PensionOverview } from '$lib/types';
import { RETIREMENT_GOALS_COOKIE, parseRetirementGoals } from '$lib/retirement';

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

	const overview: PensionOverview | null = await authedApiFetch('/pensions');

	return {
		goals: parseRetirementGoals(cookies.get(RETIREMENT_GOALS_COOKIE)),
		overview: overview ?? {
			pensions: [],
			depots: [],
			retirementYear: null,
			targetMonthlyIncomeInCents: null,
			coast: null,
			fire: null,
			lean: null,
			barista: null,
			baristaMonthlyIncomeInCents: null,
			withdrawalRateBasisPoints: 400,
			totalBalanceInCents: 0,
			totalDepotValueInCents: 0,
			currentMonthlyIncomeInCents: 0,
			totalProjectedValueInCents: null,
			totalMonthlyIncomeInCents: null
		}
	};
};
