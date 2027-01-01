/**
 * Yearly inflation, 200 = 2 %. It is only used to show what an amount at
 * retirement is worth today; no estimate is raised or lowered by it.
 */
export const INFLATION_BASIS_POINTS = 200;

/**
 * What an amount in the money of 1 January of the retirement year buys today.
 * Null when that day is not in the future.
 */
export function todaysValueInCents(
	amountInCents: number,
	retirementYear: number,
	today = new Date()
): number | null {
	const months = (retirementYear - today.getFullYear()) * 12 - today.getMonth();
	if (months <= 0) return null;
	return Math.round(amountInCents / (1 + INFLATION_BASIS_POINTS / 10000) ** (months / 12));
}

/**
 * The goals the pensions page can show a tile for, in page order: from stopping
 * to pay in to living off the depots alone.
 */
export const RETIREMENT_GOALS = ['coast', 'lean', 'barista', 'fire'] as const;

export type RetirementGoal = (typeof RETIREMENT_GOALS)[number];

/**
 * The cookie holding the goals to show, like "coast.fire", or "none". It is
 * set in the browser only (plan panel on the pensions page); the API never reads it.
 */
export const RETIREMENT_GOALS_COOKIE = 'retirement_goals';

/** The goals to show; coast FIRE alone without a cookie. */
export function parseRetirementGoals(value: string | undefined): RetirementGoal[] {
	if (!value) return ['coast'];
	const names = value.split('.');
	return RETIREMENT_GOALS.filter((goal) => names.includes(goal));
}

/** The goals picked in this browser. */
export function readRetirementGoals(): RetirementGoal[] {
	const match = document.cookie.match(new RegExp(`(?:^|; )${RETIREMENT_GOALS_COOKIE}=([^;]*)`));
	return parseRetirementGoals(match?.[1]);
}

/** Remembers the goals to show in this browser for a year. */
export function saveRetirementGoals(goals: RetirementGoal[]) {
	const value = goals.join('.') || 'none';
	document.cookie = `${RETIREMENT_GOALS_COOKIE}=${value}; path=/; max-age=31536000; SameSite=Lax`;
}
