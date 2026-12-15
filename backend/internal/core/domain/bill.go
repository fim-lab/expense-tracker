package domain

import "time"

// A Bill is a recurring expense. NextDueDate is the date the next payment is
// expected; paying or skipping the bill moves it one period ahead. Frequency,
// DueDay and DueMonth form its Schedule (see schedule.go).
type Bill struct {
	ID            int       `json:"id"`
	UserID        int       `json:"userId"`
	Description   string    `json:"description"`
	AmountInCents int       `json:"amountInCents"`
	Frequency     Frequency `json:"frequency"`
	DueDay        int       `json:"dueDay"`
	DueMonth      int       `json:"dueMonth"`
	NextDueDate   time.Time `json:"nextDueDate"`
	BudgetID      int       `json:"budgetId"`
	WalletID      int       `json:"walletId"`
}

func (b Bill) Schedule() Schedule {
	return Schedule{Frequency: b.Frequency, DueDay: b.DueDay, DueMonth: b.DueMonth}
}

// Normalize puts DueMonth into its canonical form for the frequency. Call it
// before Validate.
func (b *Bill) Normalize() {
	b.DueMonth = b.Schedule().Normalized().DueMonth
}

func (b Bill) Validate() error {
	if b.Description == "" {
		return ErrMissingDescription
	}
	if b.AmountInCents <= 0 {
		return ErrInvalidAmount
	}
	return b.Schedule().Validate()
}
