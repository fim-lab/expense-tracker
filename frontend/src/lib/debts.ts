import type { Debt, Recurring } from '$lib/types';

/** The monthly payment of a loan, to be listed among the bills. */
export interface LoanBill extends Recurring {
	/** The id of the debt. */
	id: number;
	description: string;
	walletId: number;
	/** The budget of the interest. */
	budgetId: number | null;
	repaymentBudgetId: number | null;
	interestInCents: number;
	repaymentInCents: number;
}

export function loanBills(debts: Debt[]): LoanBill[] {
	return debts.flatMap((d) =>
		d.nextPayment
			? [
					{
						id: d.id,
						description: d.description,
						walletId: d.walletId,
						budgetId: d.budgetId,
						repaymentBudgetId: d.repaymentBudgetId,
						amountInCents: d.nextPayment.amountInCents,
						interestInCents: d.nextPayment.interestInCents,
						repaymentInCents: d.nextPayment.repaymentInCents,
						frequency: 'MONTHLY' as const,
						dueDay: d.paymentDay,
						dueMonth: 0,
						nextDueDate: d.nextPayment.date,
						lastDueDate: d.nextPayment.lastDate
					}
				]
			: []
	);
}

/** One month's interest, as the API computes it: a twelfth of the yearly rate. */
export function monthlyInterest(balanceInCents: number, rateBasisPoints: number): number {
	return Math.round((balanceInCents * rateBasisPoints) / 120000);
}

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
	// Not -amountInCents: an even debt would be -0, shown as "-0,00".
	return debt.direction === 'OWED_TO_ME' ? debt.amountInCents : 0 - debt.amountInCents;
}

/** How a shared expense is divided between the user and the other person. */
export type SplitChoice =
	/** The odd cent goes to whoever did not pay, or with flipCent to the one who did. */
	| { kind: 'HALF'; flipCent: boolean }
	/** Whoever did not pay owes everything. */
	| { kind: 'ALL' }
	/** The user's part as typed, null while the field is empty. */
	| { kind: 'CUSTOM'; ownPartInCents: number | null };

/** The user's own part of a shared expense, null while it is not entered. */
export function ownPart(
	fullPriceInCents: number,
	paidByMe: boolean,
	split: SplitChoice
): number | null {
	if (split.kind === 'CUSTOM') return split.ownPartInCents;
	if (split.kind === 'ALL') return paidByMe ? 0 : fullPriceInCents;
	const half = Math.floor(fullPriceInCents / 2);
	return paidByMe === split.flipCent ? fullPriceInCents - half : half;
}

/** The choice that gives the user this part, so a typed or saved half counts as one. */
export function splitChoice(
	ownPartInCents: number | null,
	fullPriceInCents: number,
	paidByMe: boolean
): SplitChoice {
	const choices: SplitChoice[] = [
		{ kind: 'HALF', flipCent: false },
		{ kind: 'HALF', flipCent: true },
		{ kind: 'ALL' }
	];
	return (
		choices.find((c) => ownPart(fullPriceInCents, paidByMe, c) === ownPartInCents) ?? {
			kind: 'CUSTOM',
			ownPartInCents
		}
	);
}
