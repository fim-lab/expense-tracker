import { t } from '$lib/i18n.svelte';
import { formatCurrency } from '$lib/utils';
import type { TransactionDTO } from '$lib/types';

/** Tells next to the user's own part of a shared expense who paid, or how much. */
export function sharedNote(tx: TransactionDTO): string {
	if (tx.debtShareInCents < 0) return t().transactions.partnerPaid;
	const full = formatCurrency(tx.fullPriceInCents);
	return tx.amountInCents === 0
		? t().transactions.forPartner(full)
		: t().transactions.ofTotal(full);
}
