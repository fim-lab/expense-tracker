import type { Bill, BillFrequency } from './types';

export const FREQUENCIES: { value: BillFrequency; label: string; months: number }[] = [
	{ value: 'MONTHLY', label: 'Monthly', months: 1 },
	{ value: 'QUARTERLY', label: 'Quarterly', months: 3 },
	{ value: 'YEARLY', label: 'Yearly', months: 12 }
];

export function frequencyMonths(frequency: BillFrequency): number {
	return FREQUENCIES.find((f) => f.value === frequency)?.months ?? 1;
}

export function frequencyLabel(frequency: BillFrequency): string {
	return FREQUENCIES.find((f) => f.value === frequency)?.label ?? frequency;
}

const monthName = (month: number, style: 'long' | 'short') =>
	new Date(2000, month - 1, 1).toLocaleDateString('en-GB', { month: style });

/** Options for a yearly bill: every month. */
export const YEARLY_MONTHS = Array.from({ length: 12 }, (_, i) => ({
	value: i + 1,
	label: monthName(i + 1, 'long')
}));

/** Options for a quarterly bill: the three cycles, stored as their first month (1-3). */
export const QUARTERLY_CYCLES = [1, 2, 3].map((start) => ({
	value: start,
	label: [0, 3, 6, 9].map((offset) => monthName(start + offset, 'short')).join(', ')
}));

/** The canonical due month for a frequency, as the API stores it. */
export function normalizeDueMonth(frequency: BillFrequency, month: number): number {
	if (frequency === 'MONTHLY' || month < 1 || month > 12) return 0;
	return frequency === 'QUARTERLY' ? ((month - 1) % 3) + 1 : month;
}

/** Calendar days as 'YYYY-MM-DD', which compare correctly as strings. */
type IsoDay = string;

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
 * The cash that bills need before `until` (exclusive): every payment from each
 * bill's next due date on, so overdue bills count, and an overdue monthly bill
 * can count twice.
 */
export function dueBeforeInCents(bills: Bill[], until: IsoDay): number {
	let sum = 0;
	for (const bill of bills) {
		const period = frequencyMonths(bill.frequency);
		let due = bill.nextDueDate.slice(0, 10);
		for (let i = 1; due < until && i <= 24; i++) {
			sum += bill.amountInCents;
			due = addMonths(bill.nextDueDate.slice(0, 10), i * period, bill.dueDay);
		}
	}
	return sum;
}

/** Monthly bills in full, quarterly ones divided by 3, yearly ones by 12. */
export function averagePerMonthInCents(bills: Bill[]): number {
	return Math.round(
		bills.reduce((sum, b) => sum + b.amountInCents / frequencyMonths(b.frequency), 0)
	);
}
