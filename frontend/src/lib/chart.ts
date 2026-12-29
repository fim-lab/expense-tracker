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
