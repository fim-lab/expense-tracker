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
 * Splits a shared expense in half. The odd cent goes to whoever did not pay,
 * or with flipCent to the one who did.
 */
export function splitShared(
	fullPriceInCents: number,
	paidByMe: boolean,
	flipCent: boolean
): { amountInCents: number; debtShareInCents: number } {
	const half = Math.floor(fullPriceInCents / 2);
	const centIsMine = paidByMe === flipCent;
	const mine = centIsMine ? fullPriceInCents - half : half;
	return { amountInCents: mine, debtShareInCents: paidByMe ? fullPriceInCents - mine : -mine };
}

/** Whether a saved shared expense was split with flipCent. */
export function isCentFlipped(tx: {
	amountInCents: number;
	debtShareInCents: number;
	fullPriceInCents: number;
}): boolean {
	const other = tx.fullPriceInCents - tx.amountInCents;
	return tx.debtShareInCents < 0 ? tx.amountInCents < other : tx.amountInCents > other;
}
