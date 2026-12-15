/**
 * Schedules of recurring items (bills, incomes): frequencies, due months and
 * the date maths the pages need. The API owns the authoritative version in
 * backend/internal/core/domain/schedule.go.
 */
import type { Frequency, Recurring } from './types';

export const FREQUENCIES: { value: Frequency; label: string; months: number }[] = [
	{ value: 'MONTHLY', label: 'Monthly', months: 1 },
	{ value: 'QUARTERLY', label: 'Quarterly', months: 3 },
	{ value: 'YEARLY', label: 'Yearly', months: 12 }
];

export function frequencyMonths(frequency: Frequency): number {
	return FREQUENCIES.find((f) => f.value === frequency)?.months ?? 1;
}

export function frequencyLabel(frequency: Frequency): string {
	return FREQUENCIES.find((f) => f.value === frequency)?.label ?? frequency;
}

const monthName = (month: number, style: 'long' | 'short') =>
	new Date(2000, month - 1, 1).toLocaleDateString('en-GB', { month: style });

/** Options for a yearly item: every month. */
export const YEARLY_MONTHS = Array.from({ length: 12 }, (_, i) => ({
	value: i + 1,
	label: monthName(i + 1, 'long')
}));

/** Options for a quarterly item: the three cycles, stored as their first month (1-3). */
export const QUARTERLY_CYCLES = [1, 2, 3].map((start) => ({
	value: start,
	label: [0, 3, 6, 9].map((offset) => monthName(start + offset, 'short')).join(', ')
}));

/** The canonical due month for a frequency, as the API stores it. */
export function normalizeDueMonth(frequency: Frequency, month: number): number {
	if (frequency === 'MONTHLY' || month < 1 || month > 12) return 0;
	return frequency === 'QUARTERLY' ? ((month - 1) % 3) + 1 : month;
}

/** Calendar days as 'YYYY-MM-DD', which compare correctly as strings. */
export type IsoDay = string;

const pad = (n: number) => String(n).padStart(2, '0');

/** The day in the month `months` after year/month, clamped to its last day. */
function dayInMonth(year: number, month: number, months: number, day: number): IsoDay {
	const first = new Date(year, month - 1 + months, 1);
	const lastDay = new Date(first.getFullYear(), first.getMonth() + 1, 0).getDate();
	return `${first.getFullYear()}-${pad(first.getMonth() + 1)}-${pad(Math.min(day, lastDay))}`;
}

export function addMonths(isoDay: IsoDay, months: number, day?: number): IsoDay {
	const [y, m, d] = isoDay.split('-').map(Number);
	return dayInMonth(y, m, months, day ?? d);
}

/**
 * The money due before `until` (exclusive): every occurrence from each item's
 * next due date on, so overdue items count, and an overdue monthly item can
 * count twice.
 */
export function dueBeforeInCents(items: Recurring[], until: IsoDay): number {
	let sum = 0;
	for (const item of items) {
		const period = frequencyMonths(item.frequency);
		let due = dueDayOf(item);
		for (let i = 1; due < until && i <= 24; i++) {
			sum += item.amountInCents;
			due = addMonths(dueDayOf(item), i * period, item.dueDay);
		}
	}
	return sum;
}

/** Monthly items in full, quarterly ones divided by 3, yearly ones by 12. */
export function averagePerMonthInCents(items: Recurring[]): number {
	return Math.round(
		items.reduce((sum, i) => sum + i.amountInCents / frequencyMonths(i.frequency), 0)
	);
}

/**
 * Due dates are calendar dates (pinned to 12:00 UTC by the API): compare the
 * date part only, against the local calendar day.
 */
export function dueDayOf(item: Recurring): IsoDay {
	return item.nextDueDate.slice(0, 10);
}

export function localToday(): IsoDay {
	const now = new Date();
	return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function formatDay(isoDay: IsoDay, year: 'numeric' | '2-digit'): string {
	const [y, m, d] = isoDay.split('-').map(Number);
	return new Date(y, m - 1, d).toLocaleDateString('de-DE', {
		day: '2-digit',
		month: '2-digit',
		year
	});
}

/** Sorted by due date, then id: the order the API returns them in. */
export function byDueDate<T extends Recurring & { id: number }>(items: T[]): T[] {
	return [...items].sort((a, b) => a.nextDueDate.localeCompare(b.nextDueDate) || a.id - b.id);
}
