import type { Debt } from '$lib/types';

export interface DebtTotals {
	/** What others still owe the user. */
	owedToMeInCents: number;
	/** What the user still owes others. */
	owedByMeInCents: number;
	/** owedToMe - owedByMe: what the debts add to the user's wealth. */
	netInCents: number;
}

export function debtTotals(debts: Debt[]): DebtTotals {
	let owedToMeInCents = 0;
	let owedByMeInCents = 0;
	for (const d of debts) {
		if (d.direction === 'OWED_TO_ME') owedToMeInCents += d.amountInCents;
		else owedByMeInCents += d.amountInCents;
	}
	return { owedToMeInCents, owedByMeInCents, netInCents: owedToMeInCents - owedByMeInCents };
}

/** Signed balance: positive when owed to the user. */
export function debtNet(debt: Debt): number {
	return debt.direction === 'OWED_TO_ME' ? debt.amountInCents : -debt.amountInCents;
}

/**
 * Splits a shared expense in half. Whoever paid bears the odd cent, so the
 * debt never grows by more than the other half.
 */
export function splitShared(
	totalInCents: number,
	paidByMe: boolean
): { amountInCents: number; debtShareInCents: number } {
	const half = Math.floor(totalInCents / 2);
	return paidByMe
		? { amountInCents: totalInCents - half, debtShareInCents: half }
		: { amountInCents: half, debtShareInCents: -half };
}

/** The full price of an expense, of which amountInCents is the user's part. */
export function fullPriceInCents(tx: { amountInCents: number; debtShareInCents: number }): number {
	return tx.amountInCents + Math.abs(tx.debtShareInCents);
}
