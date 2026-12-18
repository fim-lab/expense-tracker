import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Budget, Goal, Tag } from '$lib/types';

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

	const [goals, budgets, tags] = await Promise.all([
		authedApiFetch('/goals'),
		authedApiFetch('/budgets'),
		authedApiFetch('/tags')
	]);

	return {
		goals: (goals ?? []) as Goal[],
		budgets: (budgets ?? []) as Budget[],
		tags: (tags ?? []) as Tag[]
	};
};
