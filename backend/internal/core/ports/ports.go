package ports

import (
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

// --- Driving Ports ---
type TransactionService interface {
	CreateTransaction(userID int, t domain.Transaction) (int, error)
	// CreateTransactions saves all transactions or none of them.
	CreateTransactions(userID int, ts []domain.Transaction) ([]int, error)
	CreateTransfer(userID, fromWalletID, toWalletID, amount int) error
	GetTransactions(userID int, limit int, offset int) ([]domain.TransactionDTO, error)
	Search(userID int, criteria domain.TransactionSearchCriteria) (*domain.PaginatedTransactions, error)
	GetTransactionCount(userID int) (int, error)
	UpdateTransaction(userID int, t domain.Transaction) error
	DeleteTransaction(userID int, id int) error
	GetTransactionByID(userID int, id int) (domain.Transaction, error)
	// BulkUpdateTransactions makes the same change to all given transactions.
	// Nothing is changed unless they, and everything they are moved to, are
	// the user's.
	BulkUpdateTransactions(userID int, change domain.TransactionBulkChange) error
}

type TagService interface {
	CreateTag(userID int, t domain.Tag) (domain.Tag, error)
	// GetTags returns the user's tags ordered by name, each with the number
	// of transactions carrying it.
	GetTags(userID int) ([]domain.TagDTO, error)
	UpdateTag(userID int, t domain.Tag) (domain.Tag, error)
	// DeleteTag deletes the tag and removes it from all transactions.
	DeleteTag(userID int, id int) error
}

type BudgetService interface {
	CreateBudget(userID int, b domain.Budget) error
	GetBudget(userID int, id int) (domain.Budget, error)
	UpdateBudget(userID int, budget domain.Budget) error
	GetBudgets(userID int) ([]domain.Budget, error)
	GetTotalOfBudgets(userID int) (int, error)
	DeleteBudget(userID int, id int) error
	CreateBudgetTransfer(userID, fromBudgetID, toBudgetID, amount int) error
	SetBudgetVisibility(userID, id int, visible bool) error
	// ReorderBudgets gives the budgets, which must be the user's and share a
	// parent, the order of the list.
	ReorderBudgets(userID int, budgetIDs []int) error
	RecalculateBudgetBalances(userID int) ([]domain.Budget, error)
	// GetBudgetInsights covers the budget and all its sub-budgets; months is
	// how many months, the current one included, the monthly breakdown has
	// and the average looks back at most.
	GetBudgetInsights(userID, id int, now time.Time, months int) (domain.BudgetInsights, error)
}

type BudgetGroupService interface {
	CreateBudgetGroup(userID int, g domain.BudgetGroup) error
	GetBudgetGroups(userID int) ([]domain.BudgetGroup, error)
	UpdateBudgetGroup(userID int, g domain.BudgetGroup) error
	DeleteBudgetGroup(userID int, id int) error
}

type WalletService interface {
	CreateWallet(userID int, w domain.Wallet) error
	GetWallet(userID int, id int) (domain.Wallet, error)
	UpdateWallet(userID int, wallet domain.Wallet) error
	GetWallets(userID int) ([]domain.Wallet, error)
	GetTotalOfWallets(userID int) (int, error)
	DeleteWallet(userID int, id int) error
	RecalculateWalletBalances(userID int) ([]domain.Wallet, error)
	// ReorderWallets gives the wallets, which must be the user's, the order
	// of the list.
	ReorderWallets(userID int, walletIDs []int) error
}

type UserService interface {
	Authenticate(username, password string) (domain.User, error)
	GetUserByID(userID int) (domain.User, error)
	// SetRetirementPlan stores the user's planned retirement year, target
	// monthly income and barista monthly income; nil clears each.
	SetRetirementPlan(userID int, year, targetMonthlyIncomeInCents, baristaMonthlyIncomeInCents *int) error
}

type SessionService interface {
	CreateSession(session domain.Session) error
	ValidateSession(token string) (bool, int)
	DeleteSession(sessionID string) error
}

type DepotService interface {
	CreateDepot(userID int, d domain.Depot) error
	GetDepots(userID int) ([]domain.DepotDTO, error)
	GetDepotByID(userID int, id int) (domain.Depot, error)
	UpdateDepot(userID int, d domain.Depot) error
	DeleteDepot(userID int, id int) error
	// ReorderDepots gives the depots, which must be the user's, the order of
	// the list.
	ReorderDepots(userID int, depotIDs []int) error
}

type TradeService interface {
	CreateTrade(userID int, t domain.Trade) (domain.Trade, error)
	UpdateTrade(userID int, t domain.Trade) error
	DeleteTrade(userID int, id int) error
	// CreatePrepaidTax records tax paid ahead on a position (Vorabpauschale)
	// and books it as an expense on the depot's wallet and budget.
	CreatePrepaidTax(userID int, p domain.PrepaidTax) (domain.PrepaidTax, error)
	// DeletePrepaidTax removes the payment and its expense.
	DeletePrepaidTax(userID int, id int) error
	// CreateStockSplit converts the shares the depot held before the day of
	// the split. It moves no money.
	CreateStockSplit(userID int, split domain.StockSplit) (domain.StockSplit, error)
	// DeleteStockSplit is refused when sells need the shares it created.
	DeleteStockSplit(userID int, id int) error
}

type PortfolioService interface {
	GetPortfolio(userID int, depotID int) (domain.Portfolio, error)
	GetTrades(userID int, depotID int) ([]domain.TradeDTO, error)
	GetOwnedStocks(userID int) ([]domain.Stock, error)
	RefreshStaleStockPrices(userID int) error
}

type BillService interface {
	CreateBill(userID int, b domain.Bill) (domain.Bill, error)
	GetBill(userID int, id int) (domain.Bill, error)
	// GetBills returns the user's bills ordered by next due date.
	GetBills(userID int) ([]domain.Bill, error)
	UpdateBill(userID int, b domain.Bill) (domain.Bill, error)
	DeleteBill(userID int, id int) error
	// PayBill books the bill as an expense transaction and moves it to its next due date.
	PayBill(userID int, id int) (domain.Bill, error)
	// SkipBill moves the bill to its next due date without booking a transaction.
	SkipBill(userID int, id int) (domain.Bill, error)
}

type IncomeService interface {
	CreateIncome(userID int, i domain.RecurringIncome) (domain.RecurringIncome, error)
	GetIncome(userID int, id int) (domain.RecurringIncome, error)
	// GetIncomes returns the user's incomes ordered by next due date.
	GetIncomes(userID int) ([]domain.RecurringIncome, error)
	UpdateIncome(userID int, i domain.RecurringIncome) (domain.RecurringIncome, error)
	DeleteIncome(userID int, id int) error
	// EarnIncome books one income transaction per share, on its budget or
	// goal, and moves the income to its next due date.
	EarnIncome(userID int, id int) (domain.RecurringIncome, error)
	// SkipIncome moves the income to its next due date without booking anything.
	SkipIncome(userID int, id int) (domain.RecurringIncome, error)
}

type DebtService interface {
	CreateDebt(userID int, d domain.Debt) (domain.Debt, error)
	GetDebt(userID int, id int) (domain.Debt, error)
	// GetDebts returns the user's debts, those with a due date first, soonest
	// first, and loans that are paid off last.
	GetDebts(userID int) ([]domain.DebtDTO, error)
	// GetProjection returns how a loan is expected to continue from today on.
	GetProjection(userID int, id int) (domain.LoanProjection, error)
	UpdateDebt(userID int, d domain.Debt) (domain.Debt, error)
	// DeleteDebt settles the debt: its amount goes back to, or out of, its
	// wallet. A debt with linked shared expenses cannot be deleted.
	DeleteDebt(userID int, id int) error
	// SettleDebt books money that changed hands on the shared debt: out of its
	// wallet when the user paid it, into it when the user received it. The
	// debt stays, with its new balance.
	SettleDebt(userID int, id int, amountInCents int, paidByMe bool) (domain.Debt, error)
	// PayInstallment books the monthly payment of a loan that is due next: one
	// expense dated today for its interest and one for the repayment, which
	// lowers the debt. Both get the description, or the loan's if it is empty.
	PayInstallment(userID int, id int, description string) (domain.Debt, error)
	// RepayLoan books an extra repayment on a loan, at most what is still owed.
	RepayLoan(userID int, id int, amountInCents int, budgetID *int, description string) (domain.Debt, error)
}

type PensionService interface {
	CreatePension(userID int, p domain.Pension) (domain.Pension, error)
	GetPension(userID int, id int) (domain.Pension, error)
	// GetPensionOverview returns the user's pensions, ordered by name, with
	// their estimates at the user's retirement year and the totals.
	GetPensionOverview(userID int) (domain.PensionOverview, error)
	UpdatePension(userID int, p domain.Pension) (domain.Pension, error)
	DeletePension(userID int, id int) error
}

// ScenarioService answers what-if questions on top of the user's real data. It
// only reads: nothing is stored or changed.
type ScenarioService interface {
	// Compare follows the user's finances until retirement, as they are and
	// with the changes of the request.
	Compare(userID int, request domain.ScenarioRequest) (domain.ScenarioComparison, error)
}

// AssetService manages assets: things the user owns, valued by hand, that
// only count towards total wealth.
type AssetService interface {
	CreateAsset(userID int, a domain.Asset) (domain.Asset, error)
	GetAsset(userID int, id int) (domain.Asset, error)
	// GetAssets returns the user's assets in their order.
	GetAssets(userID int) ([]domain.Asset, error)
	UpdateAsset(userID int, a domain.Asset) (domain.Asset, error)
	DeleteAsset(userID int, id int) error
	// ReorderAssets gives the assets, which must be the user's, the order of
	// the list.
	ReorderAssets(userID int, assetIDs []int) error
}

// GoalService manages savings goals. Their balances only move through
// transactions booked on them and through Transfer.
type GoalService interface {
	CreateGoal(userID int, g domain.Goal) (domain.Goal, error)
	GetGoal(userID int, id int) (domain.Goal, error)
	// GetGoals returns the user's goals, those with a target date first,
	// soonest first, then by name.
	GetGoals(userID int) ([]domain.Goal, error)
	// UpdateGoal changes everything but the balance.
	UpdateGoal(userID int, g domain.Goal) (domain.Goal, error)
	// DeleteGoal refuses a goal that still holds money or that an income pays
	// into; transactions booked on it keep their wallet and lose the goal.
	DeleteGoal(userID int, id int) error
	// Transfer moves assigned money between two of the user's budgets and
	// goals, in any combination.
	Transfer(userID int, from, to domain.Envelope, amount int) error
}

type ImportService interface {
	ImportData(userID int, data domain.FullImportData) error
	ImportTestData(userID int) error
	DeleteAllUserData(userID int) error
}

type StockService interface {
	GetStocks() ([]domain.Stock, error)
	GetOrCreateByWKN(wkn string, fallbackPriceInCents int) (domain.Stock, error)
	CreateStock(s domain.Stock) (domain.Stock, error)
	UpdateStock(s domain.Stock) (domain.Stock, error)
	DeleteStock(id int) error
	RefreshStockPrice(id int, confirmedPriceInCents *int) (domain.StockPriceRefresh, error)
}

// --- Driven Ports  ---

type UserRepository interface {
	GetUserByUsername(username string) (domain.User, error)
	GetUserByID(userID int) (domain.User, error)
	SaveUser(u domain.User) error
	UpdateRetirementPlan(userID int, year, targetMonthlyIncomeInCents, baristaMonthlyIncomeInCents *int) error
}

type SessionRepository interface {
	SaveSession(s domain.Session) error
	GetSessionByToken(token string) (domain.Session, error)
	DeleteSession(sessionId string) error
}

type BudgetRepository interface {
	SaveBudget(b domain.Budget) error
	GetBudgetByID(id int) (domain.Budget, error)
	UpdateBudget(budget domain.Budget) error
	FindBudgetsByUser(userID int) ([]domain.Budget, error)
	DeleteBudget(id int) error
	DeleteAllByUser(userID int) error
	CreateBudgetTransfer(fromBudgetID, toBudgetID, amount int) error
	SetBudgetVisibility(id int, visible bool) error
	// SetBudgetOrder sets each budget's SortOrder to its index in ids.
	SetBudgetOrder(ids []int) error
	RecalculateBudgetBalances(userID int) ([]domain.Budget, error)
}

type BudgetGroupRepository interface {
	SaveBudgetGroup(g domain.BudgetGroup) error
	FindBudgetGroupsByUser(userID int) ([]domain.BudgetGroup, error)
	UpdateBudgetGroup(g domain.BudgetGroup) error
	DeleteBudgetGroup(id int) error
	DeleteAllByUser(userID int) error
}

type WalletRepository interface {
	SaveWallet(w domain.Wallet) error
	GetWalletByID(id int) (domain.Wallet, error)
	UpdateWallet(wallet domain.Wallet) error
	FindWalletsByUser(userID int) ([]domain.Wallet, error)
	DeleteWallet(id int) error
	// SetWalletOrder sets each wallet's SortOrder to its index in ids.
	SetWalletOrder(ids []int) error
	DeleteAllByUser(userID int) error
	RecalculateWalletBalances(userID int) ([]domain.Wallet, error)
}

type DepotRepository interface {
	SaveDepot(d domain.Depot) error
	GetDepotByID(id int) (domain.Depot, error)
	UpdateDepot(d domain.Depot) error
	FindDepotsByUser(userID int) ([]domain.Depot, error)
	DeleteDepot(id int) error
	// SetDepotOrder sets each depot's SortOrder to its index in ids.
	SetDepotOrder(ids []int) error
	DeleteAllByUser(userID int) error
}

// TransactionRepository stores transactions and keeps the balances of their
// wallet and of their budget or savings goal in step on every write.
type TransactionRepository interface {
	SaveTransaction(t domain.Transaction) (int, error)
	// SaveTransactions saves all transactions, with their balance changes, or
	// none of them.
	SaveTransactions(ts []domain.Transaction) ([]int, error)
	GetTransactionByID(id int) (domain.Transaction, error)
	GetTransactionCount(userId int) (int, error)
	FindTransactionsByUser(userID int, limit int, offset int) ([]domain.TransactionDTO, error)
	SearchTransactions(userID int, criteria domain.TransactionSearchCriteria) ([]domain.TransactionDTO, error)
	CountSearchedTransactions(userID int, criteria domain.TransactionSearchCriteria) (int, error)
	// CountSearchedLines counts the lines of a grouped search.
	CountSearchedLines(userID int, criteria domain.TransactionSearchCriteria) (int, error)
	SumSearchedTransactionAmounts(userID int, criteria domain.TransactionSearchCriteria) (int, error)
	UpdateTransaction(t domain.Transaction) error
	// UpdateTransactions updates all transactions, with their balance changes,
	// or none of them. Unlike UpdateTransaction, it shows a hidden budget again
	// only when a transaction is newly booked on it.
	UpdateTransactions(ts []domain.Transaction) error
	DeleteTransaction(id int) error
	DeleteAllByUser(userID int) error
	CreateTransfer(from, to domain.Transaction) error
	CountTransactionsByBudgetID(budgetID int) (int, error)
	CountTransactionsByWalletID(walletID int) (int, error)
	// CountTransactionsPerTag maps each tag id to the number of the user's
	// transactions carrying it.
	CountTransactionsPerTag(userID int) (map[int]int, error)
}

// TagRepository stores tags. DeleteTag also removes the tag from every
// transaction in the same write.
type TagRepository interface {
	SaveTag(t domain.Tag) (int, error)
	GetTagByID(id int) (domain.Tag, error)
	FindTagsByUser(userID int) ([]domain.Tag, error)
	UpdateTag(t domain.Tag) error
	DeleteTag(id int) error
	DeleteAllByUser(userID int) error
}

type TradeRepository interface {
	SaveTrade(t domain.Trade) (int, error)
	GetTradeByID(id int) (domain.Trade, error)
	FindTradesByDepot(depotID int) ([]domain.Trade, error)
	CountTradesByDepot(depotID int) (int, error)
	CountTradesByStock(stockID int) (int, error)
	UpdateTrade(t domain.Trade) error
	DeleteTrade(id int) error
	DeleteAllTradesOfDepot(depotID int) error
	// Prepaid taxes and stock splits belong to a depot like its trades;
	// DeleteAllByUser and CountTradesByStock include them.
	SavePrepaidTax(p domain.PrepaidTax) (int, error)
	GetPrepaidTaxByID(id int) (domain.PrepaidTax, error)
	FindPrepaidTaxesByDepot(depotID int) ([]domain.PrepaidTax, error)
	UpdatePrepaidTax(p domain.PrepaidTax) error
	DeletePrepaidTax(id int) error
	SaveStockSplit(split domain.StockSplit) (int, error)
	GetStockSplitByID(id int) (domain.StockSplit, error)
	FindStockSplitsByDepot(depotID int) ([]domain.StockSplit, error)
	DeleteStockSplit(id int) error
	DeleteAllByUser(userID int) error
}

type StockRepository interface {
	FindAllStocks() ([]domain.Stock, error)
	GetStockByID(id int) (domain.Stock, error)
	FindStockByWKN(wkn string) (domain.Stock, error)
	SaveStock(s domain.Stock) (int, error)
	UpdateStock(s domain.Stock) error
	DeleteStock(id int) error
}

// StockPriceFetcher fetches the current market price of a stock, in cents,
// from whatever external source is configured. Ticker is the stock's own
// Ticker field.
type StockPriceFetcher interface {
	FetchPrice(ticker string) (priceInCents int, err error)
}

type BillRepository interface {
	SaveBill(b domain.Bill) (int, error)
	GetBillByID(id int) (domain.Bill, error)
	FindBillsByUser(userID int) ([]domain.Bill, error)
	UpdateBill(b domain.Bill) error
	DeleteBill(id int) error
	DeleteAllByUser(userID int) error
}

// IncomeRepository stores incomes together with their shares: a saved or
// updated income always has exactly the shares it was given, in that order.
type IncomeRepository interface {
	SaveIncome(i domain.RecurringIncome) (int, error)
	GetIncomeByID(id int) (domain.RecurringIncome, error)
	FindIncomesByUser(userID int) ([]domain.RecurringIncome, error)
	UpdateIncome(i domain.RecurringIncome) error
	DeleteIncome(id int) error
	DeleteAllByUser(userID int) error
	CountIncomesByBudgetID(budgetID int) (int, error)
	CountIncomesByWalletID(walletID int) (int, error)
	CountIncomesByGoalID(goalID int) (int, error)
}

// GoalRepository stores savings goals. The balance is never written by
// SaveGoal or UpdateGoal: transactions (see TransactionRepository) and
// Transfer move it. DeleteGoal also takes the goal off every transaction in
// the same write.
type GoalRepository interface {
	SaveGoal(g domain.Goal) (int, error)
	GetGoalByID(id int) (domain.Goal, error)
	FindGoalsByUser(userID int) ([]domain.Goal, error)
	UpdateGoal(g domain.Goal) error
	DeleteGoal(id int) error
	DeleteAllByUser(userID int) error
	// Transfer takes amount from one budget or goal and adds it to another,
	// in one write.
	Transfer(from, to domain.Envelope, amount int) error
}

// DebtRepository stores debts and keeps wallet balances in step: saving,
// updating and deleting a debt apply, swap and undo its WalletEffectInCents on
// its wallet in the same write. They store Debt.OwnPart and return the debt
// with the shares of its linked transactions (Debt.WithLinked).
type DebtRepository interface {
	SaveDebt(d domain.Debt) (int, error)
	GetDebtByID(id int) (domain.Debt, error)
	FindDebtsByUser(userID int) ([]domain.Debt, error)
	UpdateDebt(d domain.Debt) error
	DeleteDebt(id int) error
	DeleteAllByUser(userID int) error
	CountDebtsByWalletID(walletID int) (int, error)
}

type PensionRepository interface {
	SavePension(p domain.Pension) (int, error)
	GetPensionByID(id int) (domain.Pension, error)
	FindPensionsByUser(userID int) ([]domain.Pension, error)
	UpdatePension(p domain.Pension) error
	DeletePension(id int) error
	DeleteAllByUser(userID int) error
}

type AssetRepository interface {
	SaveAsset(a domain.Asset) (int, error)
	GetAssetByID(id int) (domain.Asset, error)
	FindAssetsByUser(userID int) ([]domain.Asset, error)
	UpdateAsset(a domain.Asset) error
	DeleteAsset(id int) error
	// SetAssetOrder sets each asset's SortOrder to its index in ids.
	SetAssetOrder(ids []int) error
	DeleteAllByUser(userID int) error
}

type Repositories interface {
	UserRepository() UserRepository
	SessionRepository() SessionRepository
	BudgetRepository() BudgetRepository
	BudgetGroupRepository() BudgetGroupRepository
	WalletRepository() WalletRepository
	DepotRepository() DepotRepository
	TransactionRepository() TransactionRepository
	TradeRepository() TradeRepository
	BillRepository() BillRepository
	IncomeRepository() IncomeRepository
	DebtRepository() DebtRepository
	PensionRepository() PensionRepository
	AssetRepository() AssetRepository
	GoalRepository() GoalRepository
	TagRepository() TagRepository
	StockRepository() StockRepository
}
