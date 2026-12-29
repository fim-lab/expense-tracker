/**
 * Yearly inflation, 200 = 2 %. It is only used to show what an amount at
 * retirement is worth today; no estimate is raised or lowered by it.
 */
export const INFLATION_BASIS_POINTS = 200;

/**
 * What an amount in the money of 1 January of the retirement year buys today.
 * Null when that day is not in the future.
 */
export function todaysValueInCents(
	amountInCents: number,
	retirementYear: number,
	today = new Date()
): number | null {
	const months = (retirementYear - today.getFullYear()) * 12 - today.getMonth();
	if (months <= 0) return null;
	return Math.round(amountInCents / (1 + INFLATION_BASIS_POINTS / 10000) ** (months / 12));
}
