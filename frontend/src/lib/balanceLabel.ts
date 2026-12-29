import { t } from '$lib/i18n.svelte';
import { formatCurrency } from '$lib/utils';

/** Spells out a debt's signed balance: who owes whom how much. */
export function balanceLabel(netInCents: number): string {
	if (netInCents === 0) return t().transactions.even;
	const text = formatCurrency(Math.abs(netInCents));
	return netInCents > 0 ? t().transactions.owedToYou(text) : t().transactions.youOwe(text);
}
