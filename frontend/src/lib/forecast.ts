/**
 * Looks a few days ahead at the wallets: could the bills that are due overdraw
 * one, with or without the incomes that are expected?
 */
import { addDays, dueDaysBefore, type IsoDay } from './recurrence';
import type { Recurring, Wallet } from './types';

/** How many days after today the forecast covers. */
export const FORECAST_DAYS = 5;

type WalletItem = Recurring & { walletId: number };

export interface Shortfall {
	walletId: number;
	name: string;
	/** The first day the balance is below zero. */
	day: IsoDay;
	/** The lowest balance in the days covered. */
	lowestInCents: number;
}

export interface BalanceForecast {
	/** Wallets that go below zero although every income arrives. */
	expected: Shortfall[];
	/** The other wallets that would go below zero if no income arrived. */
	worstCase: Shortfall[];
}

/**
 * Follows each wallet's balance from today on. What is overdue is taken as due
 * today, and what is due on the same day is netted.
 */
export function forecastBalances(
	wallets: Wallet[],
	outgoing: WalletItem[],
	incoming: WalletItem[],
	today: IsoDay
): BalanceForecast {
	const until = addDays(today, FORECAST_DAYS + 1);

	function shortfall(wallet: Wallet, withIncome: boolean): Shortfall | null {
		const changes = new Map<IsoDay, number>([[today, 0]]);
		const collect = (items: WalletItem[], sign: 1 | -1) => {
			for (const item of items) {
				if (item.walletId !== wallet.id) continue;
				for (const due of dueDaysBefore(item, until)) {
					const day = due < today ? today : due;
					changes.set(day, (changes.get(day) ?? 0) + sign * item.amountInCents);
				}
			}
		};
		collect(outgoing, -1);
		if (withIncome) collect(incoming, 1);

		let balance = wallet.balanceCents;
		let lowestInCents = 0;
		let firstDay: IsoDay | null = null;
		for (const day of [...changes.keys()].sort()) {
			balance += changes.get(day) ?? 0;
			if (balance < 0) firstDay ??= day;
			lowestInCents = Math.min(lowestInCents, balance);
		}
		if (firstDay === null) return null;
		return { walletId: wallet.id, name: wallet.name, day: firstDay, lowestInCents };
	}

	const forecast: BalanceForecast = { expected: [], worstCase: [] };
	for (const wallet of wallets) {
		const expected = shortfall(wallet, true);
		const worstCase = expected ? null : shortfall(wallet, false);
		if (expected) forecast.expected.push(expected);
		if (worstCase) forecast.worstCase.push(worstCase);
	}
	return forecast;
}
