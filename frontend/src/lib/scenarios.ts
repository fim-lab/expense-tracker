/** What the scenarios page needs to list and describe its changes. */
import { t } from './i18n.svelte';
import { formatDay } from './recurrence';
import { formatCurrency, formatPercent } from './utils';
import type { ScenarioChange, ScenarioChangeType } from './types';

/** Something a change can be about. */
export interface ScenarioTarget {
	id: number;
	name: string;
}

/** The user's real depots, pensions with a balance, and loans being paid off. */
export interface ScenarioTargets {
	depots: ScenarioTarget[];
	pensions: ScenarioTarget[];
	loans: ScenarioTarget[];
}

/** A change in the list, which can be switched off without losing it. */
export interface ScenarioItem {
	id: number;
	name: string;
	enabled: boolean;
	change: ScenarioChange;
}

/** In the order they are offered. */
export const CHANGE_TYPES: ScenarioChangeType[] = [
	'MONTHLY',
	'ONE_OFF',
	'SAVINGS_RATE',
	'TRANSFER',
	'GROWTH',
	'CRASH',
	'LOAN_EXTRA',
	'LOAN_MONTHLY',
	'NEW_LOAN'
];

/** Whether there is anything the change could be about. */
export function isAvailable(type: ScenarioChangeType, targets: ScenarioTargets): boolean {
	switch (type) {
		case 'SAVINGS_RATE':
		case 'TRANSFER':
		case 'GROWTH':
			return targets.depots.length + targets.pensions.length > 0;
		case 'CRASH':
			return targets.depots.length > 0;
		case 'LOAN_EXTRA':
		case 'LOAN_MONTHLY':
			return targets.loans.length > 0;
	}
	return true;
}

/** Types that go on month after month and can end. */
export const hasEnd = (type: ScenarioChangeType) =>
	type === 'MONTHLY' || type === 'SAVINGS_RATE' || type === 'LOAN_MONTHLY';

const signed = (cents: number) => (cents > 0 ? '+' : '') + formatCurrency(cents);

function targetName(change: ScenarioChange, targets: ScenarioTargets): string {
	const find = (list: ScenarioTarget[], id: number) => list.find((x) => x.id === id)?.name ?? '';
	if (change.depotId !== null) return find(targets.depots, change.depotId);
	if (change.pensionId !== null) return find(targets.pensions, change.pensionId);
	if (change.debtId !== null) return find(targets.loans, change.debtId);
	if (change.type === 'GROWTH') return t().scenarios.allSavings;
	if (change.type === 'CRASH') return t().scenarios.allDepots;
	return '';
}

/** The name given to the change, or its type and what it is about. */
export function changeTitle(item: ScenarioItem, targets: ScenarioTargets): string {
	if (item.name) return item.name;
	const target = targetName(item.change, targets);
	return t().scenarios.types[item.change.type] + (target ? ` · ${target}` : '');
}

/** What it does and when: "+300,00 € per month · from 01.01.2028". */
export function changeDetails(change: ScenarioChange): string {
	const s = t().scenarios;
	const amount = () => {
		switch (change.type) {
			case 'MONTHLY':
				return s.perMonth(signed(change.amountInCents));
			case 'SAVINGS_RATE':
				return s.perMonth(formatCurrency(change.amountInCents));
			case 'LOAN_MONTHLY':
				return s.perMonth(signed(change.amountInCents));
			case 'GROWTH':
				return s.perYear(formatPercent(change.rateBasisPoints));
			case 'CRASH':
				return `-${formatPercent(change.rateBasisPoints)}`;
			case 'LOAN_EXTRA':
				return formatCurrency(change.amountInCents);
			case 'NEW_LOAN':
				return s.newLoanTerms(
					formatCurrency(change.amountInCents),
					formatPercent(change.rateBasisPoints),
					formatCurrency(change.installmentInCents)
				);
			default:
				return signed(change.amountInCents);
		}
	};
	const from = formatDay(change.date.slice(0, 10), 'numeric');
	const goesOn = hasEnd(change.type) || change.type === 'GROWTH';
	const when = change.until
		? s.fromUntil(from, formatDay(change.until.slice(0, 10), 'numeric'))
		: goesOn
			? s.fromDay(from)
			: from;
	return `${amount()} · ${when}`;
}
