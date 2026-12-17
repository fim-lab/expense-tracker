import type { Tag } from '$lib/types';

export const DEFAULT_TAG_COLOR = '#64748b';

/** Black or white, whichever reads better on the given "#rrggbb" background. */
export function tagTextColor(background: string): string {
	const hex = /^#([0-9a-f]{6})$/i.exec(background)?.[1];
	if (!hex) return '#fff';
	const [r, g, b] = [0, 2, 4].map((i) => {
		const c = parseInt(hex.slice(i, i + 2), 16) / 255;
		return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
	});
	const luminance = 0.2126 * r + 0.7152 * g + 0.0722 * b;
	return luminance > 0.4 ? '#1f2937' : '#fff';
}

/** The tags with the given ids, in the order of ids; unknown ids are skipped. */
export function tagsFor<T extends Tag>(
	ids: readonly number[] | undefined,
	tags: readonly T[]
): T[] {
	if (!ids?.length) return [];
	const byId = new Map(tags.map((t) => [t.id, t]));
	return ids.map((id) => byId.get(id)).filter((t): t is T => t !== undefined);
}
