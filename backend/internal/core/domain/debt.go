package domain

import (
	"strings"
	"time"
)

// DebtDirection says who owes whom.
type DebtDirection string

const (
	// DebtOwedToMe: the user lent money, it left the wallet and is still to
	// come back.
	DebtOwedToMe DebtDirection = "OWED_TO_ME"
	// DebtOwedByMe: the user borrowed money, it came into the wallet and is
	// still to be paid back.
	DebtOwedByMe DebtDirection = "OWED_BY_ME"
)

// A Debt is money lent or borrowed through a wallet. It is not a transaction
// and has no budget, but it moves the wallet's balance like one would: the
// repository adjusts the balance by WalletEffectInCents on every write, so a
// debt that is settled (deleted) gives the amount back to, or takes it from,
// the wallet again. DueDate is optional and, like other dates, pinned to
// 12:00 UTC.
//
// The shared debt (IsShared, at most one per user) is a running balance with
// someone the user splits expenses with. Shared expenses refer to it through
// Transaction.DebtID and move it by their DebtShareInCents. AmountInCents and
// Direction are always the whole balance, including those shares; it can be 0
// and change direction. LinkedInCents is the part that comes from the shares:
// their transactions already moved the money, so only the rest, the debt's own
// part, has an effect on the debt's wallet and is what the repository stores.
type Debt struct {
	ID            int           `json:"id"`
	UserID        int           `json:"userId"`
	Description   string        `json:"description"`
	WalletID      int           `json:"walletId"`
	AmountInCents int           `json:"amountInCents"`
	Direction     DebtDirection `json:"direction"`
	DueDate       *time.Time    `json:"dueDate"`
	IsShared      bool          `json:"isShared"`
	// LinkedInCents is the sum of the shares of the transactions linked to
	// the debt, positive when owed to the user, and LinkedCount their number.
	// Both are derived on read.
	LinkedInCents int `json:"linkedInCents"`
	LinkedCount   int `json:"linkedCount"`

	// The terms of a loan, see loan.go. All are empty for a simple debt.
	//
	// InterestRateBasisPoints is the yearly rate, 350 = 3.5 %.
	InterestRateBasisPoints int `json:"interestRateBasisPoints"`
	// InstallmentInCents is the fixed monthly payment, interest included; 0
	// when nothing is paid monthly. It is due on PaymentDay (1-31), next on
	// NextPaymentDate (12:00 UTC). Its interest is booked on BudgetID, the rest
	// on RepaymentBudgetID.
	InstallmentInCents int        `json:"installmentInCents"`
	PaymentDay         int        `json:"paymentDay"`
	NextPaymentDate    *time.Time `json:"nextPaymentDate"`
	BudgetID           *int       `json:"budgetId"`
	RepaymentBudgetID  *int       `json:"repaymentBudgetId"`
	// OutsideWallet says the borrowed money never came into the wallet, e.g.
	// because the bank paid the seller of a house. The debt itself then does
	// not touch the wallet; its payments still do.
	OutsideWallet bool `json:"outsideWallet"`
}

// WalletEffectInCents is what the debt adds to its wallet's balance: lending
// takes money out, borrowing puts it in. The linked shares are left out, their
// transactions moved that money. So is all of a loan paid out elsewhere.
func (d Debt) WalletEffectInCents() int {
	if d.OutsideWallet {
		return 0
	}
	return d.LinkedInCents - d.NetInCents()
}

// NetInCents is what the debt adds to the user's wealth on top of the wallet
// balances: an open claim counts positive, an open liability negative.
func (d Debt) NetInCents() int {
	if d.Direction == DebtOwedByMe {
		return -d.AmountInCents
	}
	return d.AmountInCents
}

// withNet returns the debt with the given signed balance. At 0 it keeps its
// direction.
func (d Debt) withNet(net int) Debt {
	switch {
	case net > 0:
		d.AmountInCents, d.Direction = net, DebtOwedToMe
	case net < 0:
		d.AmountInCents, d.Direction = -net, DebtOwedByMe
	default:
		d.AmountInCents = 0
	}
	return d
}

// WithPayment returns the debt after money changed hands between the user and
// the other person: what the user paid counts in the user's favor, what the
// user received against it. This settles the balance, or raises it when paid in
// the other direction; paying more than the balance leaves the difference owed
// the other way. The due date was for the old balance and goes once nothing of
// it is left.
func (d Debt) WithPayment(amountInCents int, paidByMe bool) Debt {
	if !paidByMe {
		amountInCents = -amountInCents
	}
	before := d.NetInCents()
	after := before + amountInCents
	if after == 0 || (before > 0) != (after > 0) {
		d.DueDate = nil
	}
	return d.withNet(after)
}

// OwnPart is what a repository stores: the debt without its linked shares.
func (d Debt) OwnPart() Debt {
	own := d.withNet(d.NetInCents() - d.LinkedInCents)
	own.LinkedInCents, own.LinkedCount = 0, 0
	return own
}

// WithLinked is the inverse of OwnPart: it adds the shares of the linked
// transactions to a stored debt.
func (d Debt) WithLinked(sumInCents, count int) Debt {
	d = d.withNet(d.NetInCents() + sumInCents)
	d.LinkedInCents, d.LinkedCount = sumInCents, count
	return d
}

// Normalize trims the description and pins the due date to 12:00 UTC. Call it
// before Validate.
func (d *Debt) Normalize() {
	d.Description = strings.TrimSpace(d.Description)
	if d.DueDate != nil {
		if d.DueDate.IsZero() {
			d.DueDate = nil
		} else {
			due := d.DueDate.UTC()
			pinned := CalendarDate(due.Year(), due.Month(), due.Day())
			d.DueDate = &pinned
		}
	}
	d.normalizeLoan()
}

func (d Debt) Validate() error {
	if d.Description == "" {
		return ErrMissingDescription
	}
	// Only a running balance can be even.
	if d.AmountInCents < 0 || (d.AmountInCents == 0 && !d.IsShared && d.LinkedCount == 0) {
		return ErrInvalidAmount
	}
	if d.Direction != DebtOwedToMe && d.Direction != DebtOwedByMe {
		return ErrInvalidDebtDirection
	}
	return d.validateLoan()
}
