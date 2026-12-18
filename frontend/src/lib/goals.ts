import type { Budget, Goal } from './types';

/**
 * Budgets and savings goals share one <select> in several forms; their ids
 * come from different tables, so an option's value is "b:<id>" or "g:<id>".
 */
export type TargetKey = `b:${number}` | `g:${number}` | '';

export const budgetKey = (id: number): TargetKey => `b:${id}`;
export const goalKey = (id: number): TargetKey => `g:${id}`;

/** The key of a budget id or goal id, "" when neither is set. */
export function targetKey(
	budgetId: number | null | undefined,
	goalId: number | null | undefined
): TargetKey {
	if (goalId) return goalKey(goalId);
	if (budgetId) return budgetKey(budgetId);
	return '';
}

/** Splits a key back into the two ids; the one not chosen is null. */
export function parseTargetKey(key: string): { budgetId: number | null; goalId: number | null } {
	const id = Number(key.slice(2));
	if (key.startsWith('g:') && id > 0) return { budgetId: null, goalId: id };
	if (key.startsWith('b:') && id > 0) return { budgetId: id, goalId: null };
	return { budgetId: null, goalId: null };
}

/** Saved share of the target, 0-100, rounded down so 100 means reached. */
export function goalPercent(goal: Goal): number {
	if (goal.targetCents <= 0) return 0;
	return Math.max(0, Math.min(100, Math.floor((goal.balanceCents / goal.targetCents) * 100)));
}

export function goalMissingCents(goal: Goal): number {
	return Math.max(0, goal.targetCents - goal.balanceCents);
}

/**
 * Whole months from today until the target date, counting the month the
 * target is in: saving in December for a goal on 15 January is 2 months
 * (December and January). 0 once the date is past.
 */
export function monthsUntil(targetDate: string, today = new Date()): number {
	const [y, m, d] = targetDate.slice(0, 10).split('-').map(Number);
	const target = new Date(y, m - 1, d);
	const start = new Date(today.getFullYear(), today.getMonth(), today.getDate());
	if (target < start) return 0;
	return (
		(target.getFullYear() - start.getFullYear()) * 12 + (target.getMonth() - start.getMonth()) + 1
	);
}

/** What to put aside per month to reach the goal on its date, or null without one. */
export function monthlyNeededCents(goal: Goal, today = new Date()): number | null {
	if (!goal.targetDate) return null;
	const missing = goalMissingCents(goal);
	if (missing === 0) return 0;
	const months = monthsUntil(goal.targetDate, today);
	return months > 0 ? Math.ceil(missing / months) : null;
}

/** Budgets that can be picked in a form: visible ones, plus the given ids. */
export function pickableBudgets(budgets: Budget[], keep: Iterable<number> = []): Budget[] {
	const kept = new Set(keep);
	return budgets.filter((b) => b.visible || kept.has(b.id));
}
