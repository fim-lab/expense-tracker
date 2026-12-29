package domain

import (
	"slices"
	"time"
)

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
	// when there is no DebtID. Any split is possible: AmountInCents is 0 when
	// the user paid something that is entirely the other person's.
	//
	// A payment on a loan is linked the same way: AmountInCents is the
	// interest and DebtShareInCents, always positive, the repayment.
	DebtID           *int `json:"debtId"`
	DebtShareInCents int  `json:"debtShareInCents"`
	// FullPriceInCents is what a shared expense cost both together, 0 when
	// not shared. When the other person paid, it cannot be derived from the
	// user's part.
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
	if t.Type != Expense || t.DebtShareInCents == 0 || t.AmountInCents < 0 {
		return ErrInvalidDebtShare
	}
	if t.DebtShareInCents > 0 && t.FullPriceInCents != t.AmountInCents+t.DebtShareInCents {
		return ErrInvalidDebtShare
	}
	if t.DebtShareInCents < 0 && (t.DebtShareInCents != -t.AmountInCents || t.FullPriceInCents < t.AmountInCents) {
		return ErrInvalidDebtShare
	}
	return nil
}

// TransactionBulkChange is one change made to several transactions at once.
// What is left out (nil or empty) stays as it is on each of them.
type TransactionBulkChange struct {
	TransactionIDs []int `json:"transactionIds"`
	// BudgetID or GoalID, at most one, replaces the budget or goal.
	BudgetID *int `json:"budgetId"`
	GoalID   *int `json:"goalId"`
	// WalletID moves the transactions to another wallet, except the shared
	// expenses the other person paid: those are on no wallet of the user's.
	WalletID     *int  `json:"walletId"`
	AddTagIDs    []int `json:"addTagIds"`
	RemoveTagIDs []int `json:"removeTagIds"`
}

// ApplyTo returns the transaction with the change made to it.
func (c TransactionBulkChange) ApplyTo(t Transaction) Transaction {
	if c.BudgetID != nil || c.GoalID != nil {
		t.BudgetID, t.GoalID = c.BudgetID, c.GoalID
	}
	if c.WalletID != nil && t.DebtShareInCents >= 0 {
		t.WalletID = *c.WalletID
	}
	tagIDs := UniqueIDs(slices.Concat(t.TagIDs, c.AddTagIDs))
	t.TagIDs = slices.DeleteFunc(tagIDs, func(id int) bool { return slices.Contains(c.RemoveTagIDs, id) })
	return t
}
