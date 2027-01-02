export type TransactionType = 'INCOME' | 'EXPENSE';

export interface TransactionSearchCriteria {
	q?: string;
	from?: string;
	until?: string;
	budget_id?: number;
	wallet_id?: number;
	goal_id?: number;
	tag_id?: number;
	type?: TransactionType;
	page?: number;
	pageSize?: number;
}

export interface Transaction {
	id: number;
	userId: number;
	date: string;
	/** null when the transaction is booked on a savings goal (or on nothing). */
	budgetId: number | null;
	/** The savings goal it is booked on instead of a budget, or null. */
	goalId: number | null;
	walletId: number;
	description: string;
	amountInCents: number;
	type: TransactionType;
	isPending: boolean;
	/** Ids of the user's tags; left out of an update, the tags are kept. */
	tagIds: number[];
	/** The debt a shared expense or a part of a loan payment belongs to, else null. */
	debtId: number | null;
	/**
	 * What a shared expense adds to the debt; amountInCents is then only the
	 * user's own part. Positive: the other person's part, the user paid
	 * everything. -amountInCents: the other person paid. Else 0. A repayment of
	 * a loan has amountInCents here, the interest 0.
	 */
	debtShareInCents: number;
	/** What a shared expense cost both together; amountInCents for a loan payment; else 0. */
	fullPriceInCents: number;
}

export interface TransactionDTO {
	id: number;
	date: string;
	description: string;
	amountInCents: number;
	type: TransactionType;
	budgetName: string;
	/** Set instead of budgetName for a transaction on a savings goal. */
	goalName: string;
	walletName: string;
	isPending: boolean;
	tagIds: number[];
	/** See Transaction.debtShareInCents. */
	debtShareInCents: number;
	/** See Transaction.fullPriceInCents. */
	fullPriceInCents: number;
	/** Shared by the transactions a grouped search shows as one line, else null. */
	groupId: number | null;
}

/** A coloured label for transactions. */
export interface Tag {
	id: number;
	userId: number;
	name: string;
	/** "#rrggbb" */
	color: string;
}

/** GET /api/tags: each tag with the number of transactions carrying it. */
export interface TagDTO extends Tag {
	transactionCount: number;
}

/** GET /api/budgets/{id}/insights: the budget and all its sub-budgets. */
export interface BudgetInsights {
	budgetId: number;
	transactionCount: number;
	/** Sum of all expenses, positive. */
	totalSpentInCents: number;
	/** Average of `months`, leaving out those before `firstMonth`. */
	averagePerMonthInCents: number;
	/** "2026-03": month of the oldest transaction, null when there is none. */
	firstMonth: string | null;
	/** Monthly limit of the budget plus its sub-budgets. */
	limitCents: number;
	/** Oldest first, the current month last. */
	months: { month: string; spentInCents: number }[];
	recent: TransactionDTO[];
}

export interface PaginatedTransactions {
	transactions: TransactionDTO[];
	/** Number of transactions. */
	total: number;
	/** What the pages are made of: fewer than total when the search is grouped. */
	lines: number;
	sumInCents: number;
	page: number;
	pageSize: number;
}

export interface Wallet {
	id: number;
	userId: number;
	name: string;
	balanceCents: number;
	canDelete: boolean;
	/** "#rrggbb", or "" for none. */
	color?: string;
	/** Position among the user's wallets, lowest first; the API returns them in this order. */
	sortOrder?: number;
	isEditing?: boolean;
	newName?: string;
}

export interface User {
	id: number;
	username: string;
	/** Year the user plans to retire, null when not set. */
	retirementYear: number | null;
	/** All income together once retired, as an amount of that time; null when not set. */
	targetMonthlyIncomeInCents: number | null;
	/** What an easier job would pay per month until retirement; null when not set. */
	baristaMonthlyIncomeInCents: number | null;
}

export interface Budget {
	id: number;
	userId: number;
	name: string;
	limitCents: number;
	balanceCents: number;
	canDelete: boolean;
	groupId?: number | null;
	/** Budgets form a tree; null for a top-level budget. */
	parentId?: number | null;
	/** "#rrggbb" */
	color: string;
	/** Key into BUDGET_ICONS (lib/budgetIcons.ts). */
	icon: string;
	visible: boolean;
	/** Position among the budgets with the same parent; ties sort by name. */
	sortOrder?: number;
	isEditing?: boolean;
	newName?: string;
	newLimitEuros?: number;
	newGroupId?: number;
}

export interface BudgetGroup {
	id: number;
	userId: number;
	name: string;
	isEditing?: boolean;
	newName?: string;
}

export interface Depot {
	id: number;
	userId?: number;
	walletId: number;
	budgetId: number;
	name: string;
	investedInCents?: number;
	currentValueInCents?: number;
	/** Planned monthly savings rate, 0 for none; only feeds the retirement estimate. */
	monthlyContributionInCents?: number;
	/** Expected annual growth, 500 = 5 %. */
	expectedGrowthBasisPoints?: number;
	/** Shown on the pensions page and counted in its totals. */
	countsTowardsRetirement?: boolean;
	/** Expected tax on selling, 1850 = 18.5 %; only feeds the tax estimate. */
	taxRateBasisPoints?: number;
	/** The rate applies to the whole value instead of the gain (Altersvorsorgedepot). */
	taxOnFullValue?: boolean;
	/** "#rrggbb", or "" for none. */
	color?: string;
	/** Position among the user's depots, lowest first; the API returns them in this order. */
	sortOrder?: number;
	isEditing?: boolean;
	newName?: string;
	newWalletId?: number;
	newBudgetId?: number;
}

/** Frontend-only: an account is either a wallet or a depot. */
export type AccountType = 'WALLET' | 'DEPOT';

export type Account = { type: 'WALLET'; wallet: Wallet } | { type: 'DEPOT'; depot: Depot };

export type Frequency = 'MONTHLY' | 'QUARTERLY' | 'YEARLY';

/** What bills and incomes have in common: an amount due on a schedule. */
export interface Recurring {
	amountInCents: number;
	frequency: Frequency;
	dueDay: number;
	/** 0 for monthly items; the month for yearly ones; the cycle start (1-3) for quarterly ones. */
	dueMonth: number;
	nextDueDate: string;
	/** The last time it is due, for a loan that ends; otherwise left out. */
	lastDueDate?: string | null;
}

export interface Bill extends Recurring {
	id: number;
	userId: number;
	description: string;
	budgetId: number;
	walletId: number;
}

/** Goes to one budget or one savings goal: exactly one of the ids is set, the other is 0. */
export interface IncomeShare {
	budgetId: number;
	goalId: number;
	amountInCents: number;
}

/** A savings goal: an envelope like a budget that money is saved up in. */
export interface Goal {
	id: number;
	userId: number;
	name: string;
	targetCents: number;
	/** Moved only by transfers and by transactions booked on the goal. */
	balanceCents: number;
	/** "2027-06-01T12:00:00Z", or null for no target date. */
	targetDate: string | null;
	/** "#rrggbb" */
	color: string;
	tagIds: number[];
	/** False while the goal holds money or an income pays into it. */
	canDelete: boolean;
}

/** One side of a transfer between budgets and savings goals. */
export interface Envelope {
	kind: 'BUDGET' | 'GOAL';
	id: number;
}

/** A recurring income, split across budgets and goals; the shares add up to amountInCents. */
export interface Income extends Recurring {
	id: number;
	userId: number;
	description: string;
	walletId: number;
	shares: IncomeShare[];
}

/** OWED_TO_ME: money lent, it left the wallet. OWED_BY_ME: money borrowed, it came in. */
export type DebtDirection = 'OWED_TO_ME' | 'OWED_BY_ME';

export interface Debt {
	id: number;
	userId: number;
	description: string;
	walletId: number;
	amountInCents: number;
	direction: DebtDirection;
	/** Optional; a calendar date pinned to 12:00 UTC. */
	dueDate: string | null;
	/** The running balance shared expenses are booked on; at most one per user. */
	isShared: boolean;
	/** The part of the balance that comes from linked shared expenses, signed. */
	linkedInCents: number;
	/** Number of linked shared expenses; the debt cannot be deleted while > 0. */
	linkedCount: number;
	/** Yearly interest of a loan, 350 = 3.5 %. */
	interestRateBasisPoints: number;
	/** Fixed monthly payment of a loan, interest included; 0 for none. */
	installmentInCents: number;
	/** Day of the month it is due (1-31), 0 without monthly payments. */
	paymentDay: number;
	nextPaymentDate: string | null;
	/** The budget the interest is booked on. */
	budgetId: number | null;
	/** The budget the rest of the payment, the repayment, is booked on. */
	repaymentBudgetId: number | null;
	/** The borrowed money never came into the account. */
	outsideWallet: boolean;
	/** Has interest, monthly payments or outsideWallet. Only in the list, like nextPayment. */
	isLoan: boolean;
	/** Null when nothing is paid monthly (any more). */
	nextPayment: LoanPayment | null;
	/** How a loan is expected to end; null for a simple debt. Only in the list. */
	outcome: LoanOutcome | null;
}

export interface LoanPayment {
	date: string;
	/** Interest plus repayment; less than the installment for the last one. */
	amountInCents: number;
	interestInCents: number;
	repaymentInCents: number;
	/** Date of the last expected payment, null without an end in sight. */
	lastDate: string | null;
}

/** How a loan is expected to end: paid off, or at its due date. */
export interface LoanOutcome {
	/** Null when there is no end in sight. */
	endDate: string | null;
	/** Null when it is not paid off by the due date. */
	payoffDate: string | null;
	/** What is left at the end. */
	remainingInCents: number;
	/** All interest until the end. */
	interestInCents: number;
}

/** GET /api/debts/{id}/projection: how a loan is expected to continue. */
export interface LoanProjection extends LoanOutcome {
	/** Starts with the balance today; no other point when there is no end in sight. */
	points: { date: string; balanceInCents: number }[];
}

export type TradeType = 'BUY' | 'SELL';

export interface Trade {
	id: number;
	depotId: number;
	walletTransactionId: number | null;
	stockId?: number;
	wkn: string;
	type: TradeType;
	quantity: number;
	totalInCents: number;
	feesInCents: number;
	taxesInCents: number;
	timestamp: string;
}

export interface TradeDTO extends Trade {
	costBasisInCents: number;
	proceedsInCents: number;
	realizedGainInCents: number;
	canDelete: boolean;
}

export interface Lot {
	tradeId: number;
	depotId: number;
	stockId: number;
	dateOfPurchase: string;
	quantity: number;
	remaining: number;
	totalInCents: number;
	remainingCostInCents: number;
}

export interface Position {
	depotId: number;
	stockId: number;
	wkn: string;
	ticker?: string;
	quantity: number;
	investedInCents: number;
	avgPriceInCents: number;
	currentPriceInCents?: number;
	currentValueInCents?: number;
	unrealizedGainInCents?: number;
	/** Prepaid tax (Vorabpauschale) still credited to the shares held; sells use up their share. */
	paidTaxInCents: number;
	/** Tax that selling the position today would still cost at the depot's rate, after the paid tax. */
	estimatedTaxInCents: number;
	/** Every prepaid tax payment on this stock in the depot, newest first. */
	prepaidTaxes: PrepaidTax[];
	/** Every split of this stock in the depot, newest first. */
	splits: StockSplit[];
	lots: Lot[];
}

/** Tax paid on a position before any gain is realized (Vorabpauschale). */
export interface PrepaidTax {
	id: number;
	depotId: number;
	stockId: number;
	walletTransactionId?: number | null;
	amountInCents: number;
	date: string;
}

/** Every sharesBefore shares held before the day became sharesAfter shares. */
export interface StockSplit {
	id: number;
	depotId: number;
	stockId: number;
	sharesBefore: number;
	sharesAfter: number;
	date: string;
	/** False when shares created by the split were sold. */
	canDelete: boolean;
}

export interface Portfolio {
	depotId: number;
	positions: Position[];
	investedInCents: number;
	realizedGainInCents: number;
	currentValueInCents?: number;
	unrealizedGainInCents?: number;
	paidTaxInCents: number;
	estimatedTaxInCents: number;
	/** Null while the user has no retirement year. */
	retirement?: RetirementEstimate | null;
}

/** What savings are expected to be worth at retirement, and what that pays monthly. */
export interface RetirementEstimate {
	retirementYear: number;
	projectedValueInCents: number;
	monthlyIncomeInCents: number;
	/** 400 = 4 % per year. */
	withdrawalRateBasisPoints: number;
}

export interface Stock {
	id: number;
	wkn: string;
	ticker: string;
	priceInCents: number;
	lastFetched: string | null;
	isEditing?: boolean;
	newWkn?: string;
	newTicker?: string;
	newPriceEuros?: number;
}

export type AssetType = 'REAL_ESTATE' | 'VEHICLE' | 'OTHER';

/** Something the user owns, valued by hand; it only counts towards total wealth. */
export interface Asset {
	id: number;
	userId: number;
	description: string;
	type: AssetType;
	/** The value as of valuationDate. */
	valueInCents: number;
	/** ISO timestamp pinned to 12:00 UTC. */
	valuationDate: string;
	/** Position among the user's assets, lowest first. */
	sortOrder: number;
}

/** A retirement account known only by its last reported balance. */
/** A STATE pension has no balance, only the two monthly amounts of its statement. */
export type PensionType = 'SAVINGS' | 'STATE';

export interface Pension {
	id: number;
	userId: number;
	name: string;
	type: PensionType;
	/** State pension: what is earned so far, per month. 0 for savings. */
	guaranteedMonthlyInCents: number;
	/** State pension: what is expected with contributions until retirement. */
	projectedMonthlyInCents: number;
	/** Last known balance, as of balanceDate. */
	balanceInCents: number;
	/** ISO timestamp pinned to 12:00 UTC. */
	balanceDate: string;
	/** 0 when nothing is paid in. */
	monthlyContributionInCents: number;
	/** Expected annual growth, 500 = 5 %. */
	expectedGrowthBasisPoints: number;
}

/**
 * A pension with its estimate at retirement; null without a retirement year. A
 * state pension only has the income.
 */
export interface PensionDTO extends Pension {
	projectedValueInCents: number | null;
	monthlyIncomeInCents: number | null;
}

/** A depot that counts towards retirement, as the pensions page shows it. */
export interface RetirementDepotDTO {
	id: number;
	name: string;
	currentValueInCents: number;
	monthlyContributionInCents: number;
	expectedGrowthBasisPoints: number;
	projectedValueInCents: number | null;
	monthlyIncomeInCents: number | null;
}

/** How close the user is to the target income, and when it is reached. */
export interface GoalEstimate {
	/** Share of the target reached today. */
	percent: number;
	/** The same at retirement, when paying in until then. */
	planPercent: number;
	/** The income behind percent: at retirement (coast, lean) or right away (barista, FIRE). */
	monthlyIncomeInCents: number;
	/** Null when the goal is not reached until retirement. */
	year: number | null;
	/**
	 * The income when stopping work on the day the goal is reached; only set for
	 * lean and fire, and null when it is not reached.
	 */
	whenReached: { untilRetirementInCents: number; fromRetirementInCents: number } | null;
}

export interface PensionOverview {
	targetMonthlyIncomeInCents: number | null;
	/** Null without a target income, a future retirement year or any entry. */
	coast: GoalEstimate | null;
	/** The depots alone, without waiting for retirement; null like coast. */
	fire: GoalEstimate | null;
	/**
	 * Living off the depots from today, with the target reached at retirement
	 * only; null like coast. Its income is the one from retirement on.
	 */
	lean: GoalEstimate | null;
	/** Like fire, with the target reduced by the barista income; null without one. */
	barista: GoalEstimate | null;
	baristaMonthlyIncomeInCents: number | null;
	pensions: PensionDTO[];
	depots: RetirementDepotDTO[];
	retirementYear: number | null;
	/** Share of the value withdrawn per year, 400 = 4 %. */
	withdrawalRateBasisPoints: number;
	/** The pensions alone; total wealth already counts the depots. */
	totalBalanceInCents: number;
	totalDepotValueInCents: number;
	/** What everything would pay per month as it stands today. */
	currentMonthlyIncomeInCents: number;
	totalProjectedValueInCents: number | null;
	totalMonthlyIncomeInCents: number | null;
}

export type ScenarioChangeType =
	| 'MONTHLY'
	| 'ONE_OFF'
	| 'SAVINGS_RATE'
	| 'TRANSFER'
	| 'GROWTH'
	| 'CRASH'
	| 'LOAN_EXTRA'
	| 'LOAN_MONTHLY'
	| 'NEW_LOAN';

/** One "what if"; which fields count depends on the type (domain/scenario.go). */
export interface ScenarioChange {
	type: ScenarioChangeType;
	date: string;
	/** The last day of a monthly change, null for no end. */
	until: string | null;
	/** Signed for MONTHLY, ONE_OFF and TRANSFER (positive: into the depot). */
	amountInCents: number;
	/** Growth, loss of a crash, or interest. */
	rateBasisPoints: number;
	installmentInCents: number;
	/** Money spent once that turns into an asset of that value. */
	keepsValue: boolean;
	depotId: number | null;
	pensionId: number | null;
	debtId: number | null;
}

/** POST /api/scenarios/compare; null keeps the real value. */
export interface ScenarioRequest {
	changes: ScenarioChange[];
	/** Applies with and without the changes. */
	everydaySpendingInCents: number | null;
	retirementYear: number | null;
	targetMonthlyIncomeInCents: number | null;
	baristaMonthlyIncomeInCents: number | null;
}

export interface ScenarioPoint {
	date: string;
	walletsInCents: number;
	depotsInCents: number;
	pensionsInCents: number;
	debtsInCents: number;
	assetsInCents: number;
}

export interface ScenarioLoan {
	/** Null for a loan that only exists in the scenario. */
	debtId: number | null;
	description: string;
	/** Null when there is no end in sight. */
	payoffDate: string | null;
	interestInCents: number;
}

export interface ScenarioOutcome {
	points: ScenarioPoint[];
	leftOverInCents: number;
	lowestInCents: number;
	lowestDate: string;
	/** This and the following are null without a retirement ahead. */
	retirementYear: number | null;
	monthlyIncomeInCents: number | null;
	coast: GoalEstimate | null;
	/** Also null without an income from the easier job. */
	barista: GoalEstimate | null;
	lean: GoalEstimate | null;
	fire: GoalEstimate | null;
	loans: ScenarioLoan[];
}

/** The real course beside the one with the changes. Nothing of it is stored. */
export interface ScenarioComparison {
	/** How the everyday spending was estimated, all per month. */
	everydaySpending: {
		/** Past months covered, 0 without any. */
		months: number;
		expensesInCents: number;
		billsInCents: number;
		loansInCents: number;
		estimateInCents: number;
	};
	/** The last day both versions cover. */
	compareDate: string;
	/** leftOverInCents is the average of the year from this day on. */
	leftOverFrom: string;
	current: ScenarioOutcome;
	changed: ScenarioOutcome;
}
