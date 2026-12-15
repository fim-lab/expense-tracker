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
	const y = now.getFullYear();
	const m = now.getMonth();
	const d = now.getDate();
	return [
		{
			label: now.toLocaleDateString('de-DE', { month: 'long' }),
			description: 'Since the 1st of this month',
			from: () => formatDateISO(new Date(y, m, 1))
		},
		{
			label: 'MTD',
			description: 'The last month up to today',
			from: () => formatDateISO(new Date(y, m - 1, d))
		},
		{
			label: String(y),
			description: 'Since 1 January',
			from: () => formatDateISO(new Date(y, 0, 1))
		},
		{
			label: 'YTD',
			description: 'The last year up to today',
			from: () => formatDateISO(new Date(y - 1, m, d))
		}
	];
}
