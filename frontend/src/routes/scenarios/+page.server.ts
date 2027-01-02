import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Debt, Depot, PensionOverview, ScenarioComparison } from '$lib/types';
import type { ScenarioTargets } from '$lib/scenarios';
import { WEALTH_COOKIE, parseWealthExcluded } from '$lib/wealth';

export const load: PageServerLoad = async ({ fetch, cookies }) => {
	const cookieHeader = cookies
		.getAll()
		.map((c) => `${c.name}=${c.value}`)
		.join('; ');

	const authedApiFetch = async (path: string, init: RequestInit = {}) => {
		const res = await fetch(`/api${path}`, {
			...init,
			headers: { ...init.headers, Cookie: cookieHeader }
		});
		if (res.status === 401) {
			throw redirect(302, '/login');
		}
		if (!res.ok) return null;
		return res.json();
	};

	const [depots, overview, debts, comparison] = await Promise.all([
		authedApiFetch('/depots') as Promise<Depot[] | null>,
		authedApiFetch('/pensions') as Promise<PensionOverview | null>,
		authedApiFetch('/debts') as Promise<Debt[] | null>,
		// Without changes: where things lead as they are.
		authedApiFetch('/scenarios/compare', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ changes: [] })
		}) as Promise<ScenarioComparison | null>
	]);

	const targets: ScenarioTargets = {
		depots: (depots ?? []).map(({ id, name }) => ({ id, name })),
		pensions: (overview?.pensions ?? [])
			.filter((p) => p.type !== 'STATE')
			.map(({ id, name }) => ({ id, name })),
		loans: (debts ?? [])
			.filter((d) => d.nextPayment)
			.map(({ id, description }) => ({ id, name: description }))
	};

	return {
		targets,
		comparison,
		retirementYear: overview?.retirementYear ?? null,
		targetMonthlyIncomeInCents: overview?.targetMonthlyIncomeInCents ?? null,
		baristaMonthlyIncomeInCents: overview?.baristaMonthlyIncomeInCents ?? null,
		wealthExcluded: parseWealthExcluded(cookies.get(WEALTH_COOKIE))
	};
};
