import { locale, t } from './i18n.svelte';

// Quick date-range presets for the transaction filters. Each sets only the
// start date ("from") and leaves the end open.

export function formatDateISO(date: Date): string {
	const year = date.getFullYear();
	const month = String(date.getMonth() + 1).padStart(2, '0');
	const day = String(date.getDate()).padStart(2, '0');
	return `${year}-${month}-${day}`;
}

export interface QuickRange {
	label: string;
	description: string;
	from: () => string;
}

export function quickRanges(now = new Date()): QuickRange[] {
	const tr = t().quickRanges;
	const y = now.getFullYear();
	const m = now.getMonth();
	const d = now.getDate();
	return [
		{
			label: now.toLocaleDateString(locale(), { month: 'long' }),
			description: tr.thisMonth,
			from: () => formatDateISO(new Date(y, m, 1))
		},
		{
			label: tr.mtd,
			description: tr.mtdDescription,
			from: () => formatDateISO(new Date(y, m - 1, d))
		},
		{
			label: String(y),
			description: tr.thisYear,
			from: () => formatDateISO(new Date(y, 0, 1))
		},
		{
			label: tr.ytd,
			description: tr.ytdDescription,
			from: () => formatDateISO(new Date(y - 1, m, d))
		}
	];
}
