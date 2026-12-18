package domain

import "time"

type TransactionType string

const (
	Income  TransactionType = "INCOME"
	Expense TransactionType = "EXPENSE"
)

type Transaction struct {
	ID       int       `json:"id"`
	UserID   int       `json:"userId"`
	Date     time.Time `json:"date"`
	BudgetID *int      `json:"budgetId"`
	// GoalID books the transaction on a savings goal instead of a budget; at
	// most one of BudgetID and GoalID is set.
	GoalID        *int            `json:"goalId"`
	WalletID      int             `json:"walletId"`
	Description   string          `json:"description"`
	AmountInCents int             `json:"amountInCents"`
	Type          TransactionType `json:"type"`
	IsPending     *bool           `json:"isPending,omitempty"`
	// TagIDs are the ids of the user's tags on this transaction. Left out
	// (nil) in an update, the transaction keeps its tags.
	TagIDs []int `json:"tagIds"`
}
