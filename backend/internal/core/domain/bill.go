package domain

import "time"

type BillFrequency string

// Only monthly bills exist for now; the type leaves room for other cadences.
const BillMonthly BillFrequency = "MONTHLY"

// A Bill is a recurring expense. NextDueDate is the date the next payment is
// expected; paying or skipping the bill moves it one period ahead. DueDay is
// kept separately so a bill due on the 31st returns to the 31st after a
// shorter month.
type Bill struct {
	ID            int           `json:"id"`
	UserID        int           `json:"userId"`
	Description   string        `json:"description"`
	AmountInCents int           `json:"amountInCents"`
	Frequency     BillFrequency `json:"frequency"`
	DueDay        int           `json:"dueDay"`
	NextDueDate   time.Time     `json:"nextDueDate"`
	BudgetID      int           `json:"budgetId"`
	WalletID      int           `json:"walletId"`
}

func (b Bill) Validate() error {
	if b.Description == "" {
		return ErrMissingDescription
	}
	if b.AmountInCents <= 0 {
		return ErrInvalidAmount
	}
	if b.Frequency != BillMonthly {
		return ErrInvalidBillFrequency
	}
	if b.DueDay < 1 || b.DueDay > 31 {
		return ErrInvalidDueDay
	}
	return nil
}

// BillDate pins a date to 12:00 UTC, because next_due_date is a DATE column
// and a time near midnight could otherwise shift to a neighbouring day.
func BillDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
}

// dueDateInMonth returns the due date in the given month, clamping dueDay to
// the month's last day (a bill due on the 31st is due on 28/29 Feb).
func dueDateInMonth(year int, month time.Month, dueDay int) time.Time {
	lastDay := time.Date(year, month+1, 0, 12, 0, 0, 0, time.UTC).Day()
	return BillDate(year, month, min(dueDay, lastDay))
}

// FirstDueDate is the first due date on or after today.
func FirstDueDate(today time.Time, dueDay int) time.Time {
	today = BillDate(today.Year(), today.Month(), today.Day())
	candidate := dueDateInMonth(today.Year(), today.Month(), dueDay)
	if candidate.Before(today) {
		return AdvanceDueDate(candidate, dueDay)
	}
	return candidate
}

// AdvanceDueDate moves a due date to the same due day of the following month.
func AdvanceDueDate(current time.Time, dueDay int) time.Time {
	firstOfNext := time.Date(current.Year(), current.Month()+1, 1, 12, 0, 0, 0, time.UTC)
	return dueDateInMonth(firstOfNext.Year(), firstOfNext.Month(), dueDay)
}

// AlignDueDate moves a due date to dueDay within its own month.
func AlignDueDate(current time.Time, dueDay int) time.Time {
	return dueDateInMonth(current.Year(), current.Month(), dueDay)
}
