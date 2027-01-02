/** Euro amounts on a chart's axis: "300.000 €". */
export const axisFormat = new Intl.NumberFormat('de-DE', {
	style: 'currency',
	currency: 'EUR',
	maximumFractionDigits: 0
});

/**
 * An axis from 0 up to at least the peak, with a 1-2-5 step that gives about
 * four gridlines.
 */
export function niceScale(peakInCents: number): { max: number; ticks: number[] } {
	const peak = Math.max(peakInCents, 100);
	const raw = peak / 4;
	const magnitude = 10 ** Math.floor(Math.log10(raw));
	const step = [1, 2, 5, 10].map((f) => f * magnitude).find((s) => s >= raw) ?? raw;
	const max = Math.ceil(peak / step) * step;
	return { max, ticks: Array.from({ length: Math.round(max / step) + 1 }, (_, i) => i * step) };
}

/** Like niceScale, for amounts that can be negative; the axis always has 0. */
export function signedScale(
	lowestInCents: number,
	peakInCents: number
): { min: number; max: number; ticks: number[] } {
	const low = Math.min(lowestInCents, 0);
	const high = Math.max(peakInCents, 0);
	// The step of the whole range, so both sides share their gridlines.
	const { ticks: range } = niceScale(high - low);
	const step = range[1];
	const from = Math.floor(low / step);
	const until = Math.max(Math.ceil(high / step), from + 1);
	return {
		min: from * step,
		max: until * step,
		ticks: Array.from({ length: until - from + 1 }, (_, i) => (from + i) * step)
	};
}
