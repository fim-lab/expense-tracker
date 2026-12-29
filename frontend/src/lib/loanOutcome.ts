import { locale, t } from '$lib/i18n.svelte';
import { formatDay } from '$lib/recurrence';
import { formatEuros } from '$lib/utils';
import type { Debt } from '$lib/types';

/** Says how a loan is expected to end; "" for a simple debt. */
export function outcomeLabel(debt: Debt): string {
	const outcome = debt.outcome;
	if (!outcome) return '';
	if (debt.amountInCents === 0) return t().loans.paidOff;
	if (!outcome.endDate) {
		return debt.installmentInCents > 0 && !debt.dueDate
			? t().loans.neverPaidOff
			: t().loans.noCourse;
	}
	if (outcome.payoffDate) {
		return t().loans.paidOffIn(
			new Date(outcome.payoffDate).toLocaleDateString(locale(), {
				month: 'long',
				year: 'numeric',
				timeZone: 'UTC'
			})
		);
	}
	return t().loans.leftOn(
		formatEuros(outcome.remainingInCents),
		formatDay(outcome.endDate.slice(0, 10), 'numeric')
	);
}
