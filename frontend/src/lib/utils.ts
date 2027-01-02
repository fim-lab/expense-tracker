import type { PaginatedTransactions, TransactionSearchCriteria } from './types';

import { goto } from '$app/navigation';
import { page } from '$app/state';

export function updateParams(updates: Partial<TransactionSearchCriteria>, resetPage = true) {
	const params = new URLSearchParams(page.url.searchParams);

	for (const [key, value] of Object.entries(updates)) {
		if (value === undefined || value === null || value === '') {
			params.delete(key);
		} else {
			params.set(key, String(value));
		}
	}

	if (resetPage) {
		params.set('page', '1');
	}

	// Only the query of the current page changes; resolve() takes route paths.
	// eslint-disable-next-line svelte/no-navigation-without-resolve
	goto(`?${params.toString()}`, { keepFocus: true, replaceState: true, noScroll: true });
}

/** Basis points as a German percentage: 550 → "5,5 %". */
export const formatPercent = (basisPoints: number) =>
	(basisPoints / 100).toLocaleString('de-DE', { maximumFractionDigits: 2 }) + ' %';

export const formatCurrency = (cents: number) => {
	return (cents / 100).toLocaleString('de-DE', {
		style: 'currency',
		currency: 'EUR'
	});
};

/** Full euros, for estimates where cents would only pretend precision. */
export const formatEuros = (cents: number) =>
	(cents / 100).toLocaleString('de-DE', {
		style: 'currency',
		currency: 'EUR',
		maximumFractionDigits: 0
	});

export async function searchTransactions(
	criteria: TransactionSearchCriteria
): Promise<PaginatedTransactions> {
	const params = new URLSearchParams();

	if (criteria.q) {
		params.append('q', criteria.q);
	}
	if (criteria.from) {
		params.append('from', criteria.from);
	}
	if (criteria.until) {
		params.append('until', criteria.until);
	}
	if (criteria.budget_id) {
		params.append('budget_id', String(criteria.budget_id));
	}
	if (criteria.wallet_id) {
		params.append('wallet_id', String(criteria.wallet_id));
	}
	if (criteria.type) {
		params.append('type', criteria.type);
	}
	if (criteria.page) {
		params.append('page', String(criteria.page));
	}
	if (criteria.pageSize) {
		params.append('pageSize', String(criteria.pageSize));
	}

	const response = await fetch(`/api/transactions/search?${params.toString()}`);
	if (!response.ok) {
		throw new Error(`HTTP error! status: ${response.status}`);
	}
	const result = await response.json();
	return result.data || [];
}

/** A number of shares, without the noise of adding up or splitting fractions. */
export function formatShares(shares: number): string {
	return `${Number(shares.toFixed(6))}`;
}
