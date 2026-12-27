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
	// DebtID links a shared expense to the user's shared debt. AmountInCents
	// is then only the user's own part, and DebtShareInCents what the expense
	// adds to the debt: positive, the other person's part, when the user paid
	// everything; -AmountInCents when the other person did. It is 0 exactly
	// when there is no DebtID.
	DebtID           *int `json:"debtId"`
	DebtShareInCents int  `json:"debtShareInCents"`
	// FullPriceInCents is what a shared expense cost both together, 0 when
	// not shared. When the other person paid, it cannot be derived from the
	// user's part: the halves of an odd amount differ by a cent.
	FullPriceInCents int `json:"fullPriceInCents"`
}

// WalletEffectInCents is what the transaction adds to its wallet's balance. A
// shared expense takes out what the user really paid: both parts, or nothing
// when the other person paid.
func (t Transaction) WalletEffectInCents() int {
	if t.Type == Expense {
		return -(t.AmountInCents + t.DebtShareInCents)
	}
	return t.AmountInCents
}

// ValidateDebtShare checks that the debt link and its share fit together.
func (t Transaction) ValidateDebtShare() error {
	if t.DebtID == nil {
		if t.DebtShareInCents != 0 || t.FullPriceInCents != 0 {
			return ErrInvalidDebtShare
		}
		return nil
	}
	if t.Type != Expense || t.DebtShareInCents == 0 {
		return ErrInvalidDebtShare
	}
	if t.DebtShareInCents > 0 && t.FullPriceInCents != t.AmountInCents+t.DebtShareInCents {
		return ErrInvalidDebtShare
	}
	if t.DebtShareInCents < 0 && (t.DebtShareInCents != -t.AmountInCents || t.FullPriceInCents <= t.AmountInCents) {
		return ErrInvalidDebtShare
	}
	return nil
}
