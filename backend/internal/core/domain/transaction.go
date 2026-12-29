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
	// everything; -AmountInCents when the other person did. It is 0
	// without a DebtID. Any split is possible: AmountInCents is 0 when
	// the user paid something that is entirely the other person's.
	//
	// The two parts of a payment on a loan are linked too, see IsLoanPart.
	DebtID           *int `json:"debtId"`
	DebtShareInCents int  `json:"debtShareInCents"`
	// FullPriceInCents is what a shared expense cost both together, 0 when
	// not shared. When the other person paid, it cannot be derived from the
	// user's part.
	FullPriceInCents int `json:"fullPriceInCents"`
}

// WalletEffectInCents is what the transaction adds to its wallet's balance. A
// shared expense takes out what the user really paid: the full price, or
// nothing when the other person paid. The adapters repeat this in SQL.
func (t Transaction) WalletEffectInCents() int {
	switch {
	case t.Type != Expense:
		return t.AmountInCents
	case t.DebtShareInCents < 0:
		return 0
	case t.DebtShareInCents > 0:
		return -t.FullPriceInCents
	}
	return -t.AmountInCents
}

// IsLoanPart reports whether the transaction is the interest or the repayment
// of a payment on a loan. Both are linked to the loan and paid by the user
// alone, so FullPriceInCents is AmountInCents; the repayment also lowers the
// debt by it (DebtShareInCents), the interest by nothing. A grouped search
// shows both parts as one line.
func (t Transaction) IsLoanPart() bool {
	return t.DebtID != nil && t.FullPriceInCents == t.AmountInCents &&
		(t.DebtShareInCents == 0 || t.DebtShareInCents == t.AmountInCents)
}

// ValidateDebtShare checks that the debt link and its share fit together.
func (t Transaction) ValidateDebtShare() error {
	if t.DebtID == nil {
		if t.DebtShareInCents != 0 || t.FullPriceInCents != 0 {
			return ErrInvalidDebtShare
		}
		return nil
	}
	if t.Type != Expense || t.AmountInCents < 0 {
		return ErrInvalidDebtShare
	}
	if t.IsLoanPart() {
		return nil
	}
	if t.DebtShareInCents == 0 {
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
