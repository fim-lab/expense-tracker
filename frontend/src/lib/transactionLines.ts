import type { TransactionDTO } from '$lib/types';

/** One line of a transaction list: a single transaction, or a group of them. */
export interface TransactionLine {
	key: string;
	/** null for a single transaction. */
	groupId: number | null;
	transactions: TransactionDTO[];
}

/**
 * Collects the transactions of a grouped search into lines. Which ones belong
 * together is the backend's decision: it marks them with the same groupId and
 * lists them next to each other.
 */
export function toLines(transactions: readonly TransactionDTO[]): TransactionLine[] {
	const lines: TransactionLine[] = [];
	for (const tx of transactions) {
		const last = lines.at(-1);
		if (tx.groupId !== null && last?.groupId === tx.groupId) {
			last.transactions.push(tx);
		} else if (tx.groupId !== null) {
			lines.push({ key: `g${tx.groupId}`, groupId: tx.groupId, transactions: [tx] });
		} else {
			lines.push({ key: `t${tx.id}`, groupId: null, transactions: [tx] });
		}
	}
	return lines;
}

/** A group is all incomes or all expenses, so its amounts simply add up. */
export const lineAmount = (transactions: readonly TransactionDTO[]) =>
	transactions.reduce((sum, tx) => sum + tx.amountInCents, 0);

/** The budgets and goals of a group: "Rent, Car". */
export const lineTargets = (transactions: readonly TransactionDTO[]) =>
	transactions
		.map((tx) => tx.budgetName || tx.goalName)
		.filter(Boolean)
		.join(', ');

/** The ids of all tags in a group, each once. */
export const lineTagIds = (transactions: readonly TransactionDTO[]) => [
	...new Set(transactions.flatMap((tx) => tx.tagIds ?? []))
];
