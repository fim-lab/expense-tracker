import { t } from '$lib/i18n.svelte';
import { formatCurrency } from '$lib/utils';
import type { TransactionDTO } from '$lib/types';

/**
 * Tells next to the user's own part of a shared expense who paid, or how much,
 * and next to the interest of a loan payment how much was paid.
 */
export function sharedNote(tx: TransactionDTO): string {
	if (tx.debtShareInCents < 0) return t().transactions.partnerPaid;
	const full = formatCurrency(tx.fullPriceInCents);
	if (tx.isLoanPayment) {
		return tx.amountInCents === 0 ? t().loans.repaymentOf(full) : t().loans.interestOf(full);
	}
	return tx.amountInCents === 0
		? t().transactions.forPartner(full)
		: t().transactions.ofTotal(full);
}
