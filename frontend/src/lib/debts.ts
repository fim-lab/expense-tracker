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
