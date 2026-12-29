package domain

import "time"

type TransactionDTO struct {
	ID            int             `json:"id"`
	Date          time.Time       `json:"date"`
	Description   string          `json:"description"`
	AmountInCents int             `json:"amountInCents"`
	Type          TransactionType `json:"type"`
	BudgetName    string          `json:"budgetName"`
	GoalName      string          `json:"goalName"`
	WalletName    string          `json:"walletName"`
	IsPending     bool            `json:"isPending"`
	TagIDs        []int           `json:"tagIds"`
	// DebtShareInCents, FullPriceInCents and DebtName are set for a shared expense, see
	// Transaction.DebtID.
	DebtShareInCents int    `json:"debtShareInCents"`
	FullPriceInCents int    `json:"fullPriceInCents"`
	DebtName         string `json:"debtName"`
	// IsLoanPayment tells a payment on a loan from a shared expense.
	IsLoanPayment bool `json:"isLoanPayment"`
	// GroupID is shared by the transactions a grouped search shows as one line
	// (see TransactionSearchCriteria.Grouped); nil for a line of its own. It is
	// derived on read and only identifies the group within one result.
	GroupID *int `json:"groupId"`
}

type TransactionSearchCriteria struct {
	SearchTerm *string
	FromDate   *time.Time
	UntilDate  *time.Time
	BudgetID   *int
	// BudgetIDs, when set, replaces BudgetID: the service fills it with the
	// budget and all its sub-budgets.
	BudgetIDs []int
	// WalletID asks for what moved on the wallet: shared expenses the other
	// person paid are left out, and the sum adds up what the transactions did
	// to the wallet (WalletEffectInCents) instead of the user's own parts.
	WalletID *int
	GoalID   *int
	TagID    *int
	Type     *TransactionType
	Page     int
	PageSize int
	// Grouped pages by line instead of by transaction: incomes with the same
	// date, description and wallet, such as the shares of a salary, form one
	// line and are never split across pages. A page then holds PageSize lines,
	// which can be more transactions.
	Grouped bool
}

// BudgetFilter is the set of budget ids a transaction must be booked on, or
// nil for no budget filter.
func (c TransactionSearchCriteria) BudgetFilter() []int {
	if len(c.BudgetIDs) > 0 {
		return c.BudgetIDs
	}
	if c.BudgetID != nil {
		return []int{*c.BudgetID}
	}
	return nil
}

type PaginatedTransactions struct {
	Transactions []TransactionDTO `json:"transactions"`
	// Total counts transactions, Lines what the pages are made of: the same,
	// unless the search is grouped.
	Total      int `json:"total"`
	Lines      int `json:"lines"`
	SumInCents int `json:"sumInCents"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
}

type ImportTransaction struct {
	ID            string    `json:"id"`
	Date          time.Time `json:"date"`
	Budget        string    `json:"budget"`
	Wallet        string    `json:"wallet"`
	Description   string    `json:"description"`
	AmountInCents int       `json:"amountInCents"`
	Type          string    `json:"type"`
	IsPending     bool      `json:"isPending"`
	// IsDebt imports the transaction as a Debt instead.
	IsDebt bool `json:"isDebt"`
}

type ImportBudget struct {
	Name         string `json:"name"`
	ValueInCents int    `json:"valueInCents"`
	Account      string `json:"account"`
}

type ImportWallet struct {
	Name    string `json:"name"`
	IsDepot bool   `json:"isDepot"`
}

type ImportSettings struct {
	Gehalt  int            `json:"gehalt"`
	Budgets []ImportBudget `json:"budgets"`
	Wallets []ImportWallet `json:"wallets"`
}

type FullImportData struct {
	Settings     ImportSettings      `json:"settings"`
	Transactions []ImportTransaction `json:"transactions"`
}
