/** What can count towards the wealth shown on the dashboard, in menu order. */
export const WEALTH_PARTS = ['wallets', 'depots', 'debts', 'pensions', 'assets'] as const;

export type WealthPart = (typeof WEALTH_PARTS)[number];

/** Not counted until the user picks something else. */
const DEFAULT_EXCLUDED: WealthPart[] = ['pensions'];

/**
 * The cookie holding the parts left out, like "pensions.assets". A cookie
 * rather than localStorage, so the server already renders the right sum. It is
 * set in the browser only; the API never reads it.
 */
export const WEALTH_COOKIE = 'wealth_excluded';

/** Stands for "nothing left out", which differs from no cookie at all. */
const NOTHING = 'none';

/** The parts left out, or the default without a cookie. Unknown names are ignored. */
export function parseWealthExcluded(value: string | undefined): WealthPart[] {
	if (!value) return DEFAULT_EXCLUDED;
	const names = value.split('.');
	return WEALTH_PARTS.filter((part) => names.includes(part));
}

/** Remembers the parts left out in this browser for a year. */
export function saveWealthExcluded(excluded: WealthPart[]) {
	const value = excluded.join('.') || NOTHING;
	document.cookie = `${WEALTH_COOKIE}=${value}; path=/; max-age=31536000; SameSite=Lax`;
}
