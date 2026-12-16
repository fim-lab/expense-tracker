/**
 * Icons a budget can show: SVG markup for a 24×24, stroke-based viewBox
 * (rendered by BudgetIcon.svelte). The key is what the backend stores, so
 * keys must stay stable; an unknown key falls back to DEFAULT_BUDGET_ICON.
 */
export const BUDGET_ICONS: Record<string, { label: string; svg: string }> = {
	tag: {
		label: 'Tag',
		svg: '<path d="M12.6 2.6A2 2 0 0 0 11.2 2H4a2 2 0 0 0-2 2v7.2a2 2 0 0 0 .6 1.4l8.7 8.7a2.4 2.4 0 0 0 3.4 0l6.6-6.6a2.4 2.4 0 0 0 0-3.4z"/><circle cx="7.5" cy="7.5" r="1" fill="currentColor"/>'
	},
	home: {
		label: 'Home',
		svg: '<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9v11a1 1 0 0 0 1 1h4v-6h4v6h4a1 1 0 0 0 1-1V9"/>'
	},
	car: {
		label: 'Car',
		svg: '<path d="M19 17h2v-4l-2.2-5.2A2 2 0 0 0 17 6.5H7a2 2 0 0 0-1.8 1.3L3 13v4h2"/><path d="M3 13h18"/><circle cx="7" cy="17" r="2"/><circle cx="17" cy="17" r="2"/><path d="M9 17h6"/>'
	},
	bus: {
		label: 'Public transport',
		svg: '<rect x="4" y="3" width="16" height="16" rx="2"/><path d="M4 11h16"/><path d="M8 15h.01"/><path d="M16 15h.01"/><path d="M6 19v2"/><path d="M18 19v2"/>'
	},
	plane: {
		label: 'Travel',
		svg: '<path d="M17.8 19.2 16 11l3.5-3.5C21 6 21.5 4 21 3c-1-.5-3 0-4.5 1.5L13 8 4.8 6.2c-.5-.1-.9.1-1.1.5l-.3.5c-.2.5-.1 1 .3 1.3L9 12l-2 3H4l-1 1 3 2 2 3 1-1v-3l3-2 3.5 5.3c.3.4.8.5 1.3.3l.5-.2c.4-.3.6-.7.5-1.2z"/>'
	},
	palm: {
		label: 'Holidays',
		svg: '<path d="M10 22c1.5-4 2-8 1.5-12"/><path d="M11.5 10C10 6.5 6.5 5.5 3 7"/><path d="M11.5 10c1.5-3.5 5-4.5 8.5-3"/><path d="M11.5 10c-3 0-5.5 1.5-6.5 4"/><path d="M11.5 10c3 0 5.5 1.5 6.5 4"/><path d="M4 22h14"/>'
	},
	bike: {
		label: 'Road bike',
		svg: '<circle cx="5.5" cy="16" r="4"/><circle cx="18.5" cy="16" r="4"/><path d="M5.5 16 9 8h7l2.5 8"/><path d="M5.5 16H11l5-8"/><path d="m9 8 2 8"/><path d="M9 8 8.5 6"/><path d="M7 6h3"/><path d="M16 8l-.5-2.5H18a1.5 1.5 0 0 1 0 3h-1"/>'
	},
	phone: {
		label: 'Phone',
		svg: '<rect x="6" y="2" width="12" height="20" rx="2"/><path d="M11 18h2"/>'
	},
	wifi: {
		label: 'Internet',
		svg: '<path d="M12 20h.01"/><path d="M2 8.8a15 15 0 0 1 20 0"/><path d="M5 12.9a10 10 0 0 1 14 0"/><path d="M8.5 16.4a5 5 0 0 1 7 0"/>'
	},
	tv: {
		label: 'TV',
		svg: '<rect x="2" y="7" width="20" height="14" rx="2"/><path d="m17 2-5 5-5-5"/>'
	},
	music: {
		label: 'Music',
		svg: '<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>'
	},
	film: {
		label: 'Movies',
		svg: '<rect x="2" y="3" width="20" height="18" rx="2"/><path d="M7 3v18"/><path d="M17 3v18"/><path d="M2 8h5"/><path d="M2 16h5"/><path d="M17 8h5"/><path d="M17 16h5"/>'
	},
	gamepad: {
		label: 'Leisure',
		svg: '<rect x="2" y="6" width="20" height="12" rx="2"/><path d="M6 12h4"/><path d="M8 10v4"/><path d="M15 13h.01"/><path d="M18 11h.01"/>'
	},
	zap: {
		label: 'Electricity',
		svg: '<path d="M13 2 3 14h9l-1 8 10-12h-9l1-8z"/>'
	},
	flame: {
		label: 'Gas / heating',
		svg: '<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.4-.5-2-1-3-1.1-2.1-.2-4 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.2.4-2.3 1-3a2.5 2.5 0 0 0 2.5 2.5z"/>'
	},
	utensils: {
		label: 'Food',
		svg: '<path d="M3 2v7c0 1.1.9 2 2 2h4a2 2 0 0 0 2-2V2"/><path d="M7 2v20"/><path d="M21 15V2a5 5 0 0 0-5 5v6c0 1.1.9 2 2 2h3zm0 0v7"/>'
	},
	coffee: {
		label: 'Coffee',
		svg: '<path d="M17 8h1a4 4 0 1 1 0 8h-1"/><path d="M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4Z"/><path d="M6 2v2"/><path d="M10 2v2"/><path d="M14 2v2"/>'
	},
	cart: {
		label: 'Shopping',
		svg: '<circle cx="8" cy="21" r="1"/><circle cx="19" cy="21" r="1"/><path d="M2 2h2l2.7 12.4a2 2 0 0 0 2 1.6h9.7a2 2 0 0 0 2-1.6L22 7H5.1"/>'
	},
	shirt: {
		label: 'Clothing',
		svg: '<path d="M20.4 3.5 16 2a4 4 0 0 1-8 0L3.6 3.5a2 2 0 0 0-1.3 2.2l.6 3.5a1 1 0 0 0 1 .8H6v10c0 1.1.9 2 2 2h8a2 2 0 0 0 2-2V10h2.2a1 1 0 0 0 1-.8l.6-3.5a2 2 0 0 0-1.4-2.2z"/>'
	},
	gift: {
		label: 'Gifts',
		svg: '<rect x="3" y="8" width="18" height="4" rx="1"/><path d="M12 8v13"/><path d="M19 12v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7"/><path d="M7.5 8a2.5 2.5 0 0 1 0-5C10 3 12 8 12 8s2-5 4.5-5a2.5 2.5 0 0 1 0 5"/>'
	},
	heart: {
		label: 'Health',
		svg: '<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3 .5-4.5 2-1.5-1.5-2.7-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7Z"/>'
	},
	pill: {
		label: 'Medicine',
		svg: '<path d="m10.5 20.5 10-10a5 5 0 1 0-7-7l-10 10a5 5 0 1 0 7 7Z"/><path d="m8.5 8.5 7 7"/>'
	},
	dumbbell: {
		label: 'Sport',
		svg: '<path d="M6 7v10"/><path d="M18 7v10"/><path d="M3 10v4"/><path d="M21 10v4"/><path d="M6 12h12"/>'
	},
	umbrella: {
		label: 'Insurance',
		svg: '<path d="M22 12a10 10 0 0 0-20 0Z"/><path d="M12 12v8a2 2 0 0 0 4 0"/><path d="M12 2v1"/>'
	},
	graduation: {
		label: 'Education',
		svg: '<path d="M22 10 12 5 2 10l10 5 10-5z"/><path d="M6 12v5c3 3 9 3 12 0v-5"/>'
	},
	book: {
		label: 'Books',
		svg: '<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>'
	},
	users: {
		label: 'Family',
		svg: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.9"/><path d="M16 3.1a4 4 0 0 1 0 7.8"/>'
	},
	piggy: {
		label: 'Savings',
		svg: '<path d="M19 5c-1.5 0-2.8 1.4-3 2-3.5-1.5-11-.3-11 5 0 1.8 0 3 2 4.5V20h4v-2h3v2h4v-4c1-.5 1.7-1 2-2h2v-4h-2c0-1-.5-1.5-1-2V5z"/><path d="M2 9v1c0 1.1.9 2 2 2h1"/><path d="M16 11h.01"/>'
	},
	card: {
		label: 'Card',
		svg: '<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M2 10h20"/>'
	},
	briefcase: {
		label: 'Work',
		svg: '<rect x="2" y="7" width="20" height="14" rx="2"/><path d="M16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2"/><path d="M2 13h20"/>'
	},
	wrench: {
		label: 'Repairs',
		svg: '<path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.8-3.8a6 6 0 0 1-7.9 7.9l-6.9 6.9a2.1 2.1 0 0 1-3-3l6.9-6.9a6 6 0 0 1 7.9-7.9l-3.8 3.8z"/>'
	}
};

export const DEFAULT_BUDGET_ICON = 'tag';
export const DEFAULT_BUDGET_COLOR = '#64748b';

/** Preset swatches in the budget dialog; any other color via the color input. */
export const BUDGET_COLORS = [
	'#ef4444',
	'#f97316',
	'#eab308',
	'#22c55e',
	'#14b8a6',
	'#0ea5e9',
	'#3b82f6',
	'#6366f1',
	'#a855f7',
	'#ec4899',
	'#b45309',
	'#64748b'
];

export function budgetIconSvg(icon: string | undefined): string {
	return (BUDGET_ICONS[icon ?? ''] ?? BUDGET_ICONS[DEFAULT_BUDGET_ICON]).svg;
}
