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
type Debt struct {
	ID            int           `json:"id"`
	UserID        int           `json:"userId"`
	Description   string        `json:"description"`
	WalletID      int           `json:"walletId"`
	AmountInCents int           `json:"amountInCents"`
	Direction     DebtDirection `json:"direction"`
	DueDate       *time.Time    `json:"dueDate"`
}

// WalletEffectInCents is what the debt adds to its wallet's balance: lending
// takes money out, borrowing puts it in.
func (d Debt) WalletEffectInCents() int {
	if d.Direction == DebtOwedToMe {
		return -d.AmountInCents
	}
	return d.AmountInCents
}

// NetInCents is what the debt adds to the user's wealth on top of the wallet
// balances: an open claim counts positive, an open liability negative.
func (d Debt) NetInCents() int {
	return -d.WalletEffectInCents()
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
}

func (d Debt) Validate() error {
	if d.Description == "" {
		return ErrMissingDescription
	}
	if d.AmountInCents <= 0 {
		return ErrInvalidAmount
	}
	if d.Direction != DebtOwedToMe && d.Direction != DebtOwedByMe {
		return ErrInvalidDebtDirection
	}
	return nil
}
