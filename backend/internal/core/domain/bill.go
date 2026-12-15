package domain

import "time"

type BillFrequency string

const (
	BillMonthly   BillFrequency = "MONTHLY"
	BillQuarterly BillFrequency = "QUARTERLY"
	BillYearly    BillFrequency = "YEARLY"
)

// Months is the number of months between two payments, 0 for an unknown
// frequency.
func (f BillFrequency) Months() int {
	switch f {
	case BillMonthly:
		return 1
	case BillQuarterly:
		return 3
	case BillYearly:
		return 12
	}
	return 0
}

// A Bill is a recurring expense. NextDueDate is the date the next payment is
// expected; paying or skipping the bill moves it one period ahead. DueDay is
// kept separately so a bill due on the 31st returns to the 31st after a
// shorter month.
//
// DueMonth (1-12) says in which months a quarterly or yearly bill is due: a
// yearly bill in that month, a quarterly one in that month and every third
// month from it. For quarterly bills it is stored as the first month of the
// cycle (1-3), so January, April, July and October are all 1. Monthly bills
// have no due month (0).
type Bill struct {
	ID            int           `json:"id"`
	UserID        int           `json:"userId"`
	Description   string        `json:"description"`
	AmountInCents int           `json:"amountInCents"`
	Frequency     BillFrequency `json:"frequency"`
	DueDay        int           `json:"dueDay"`
	DueMonth      int           `json:"dueMonth"`
	NextDueDate   time.Time     `json:"nextDueDate"`
	BudgetID      int           `json:"budgetId"`
	WalletID      int           `json:"walletId"`
}

// Normalize puts DueMonth into its canonical form for the frequency. Call it
// before Validate.
func (b *Bill) Normalize() {
	switch b.Frequency {
	case BillMonthly:
		b.DueMonth = 0
	case BillQuarterly:
		if b.DueMonth >= 1 && b.DueMonth <= 12 {
			b.DueMonth = (b.DueMonth-1)%3 + 1
		}
	}
}

func (b Bill) Validate() error {
	if b.Description == "" {
		return ErrMissingDescription
	}
	if b.AmountInCents <= 0 {
		return ErrInvalidAmount
	}
	if b.Frequency.Months() == 0 {
		return ErrInvalidBillFrequency
	}
	if b.DueDay < 1 || b.DueDay > 31 {
		return ErrInvalidDueDay
	}
	if b.Frequency != BillMonthly && (b.DueMonth < 1 || b.DueMonth > 12) {
		return ErrInvalidDueMonth
	}
	return nil
}

// isDueIn reports whether the bill is due in the given month.
func (b Bill) isDueIn(month time.Month) bool {
	switch b.Frequency {
	case BillQuarterly:
		return (int(month)-b.DueMonth)%3 == 0
	case BillYearly:
		return int(month) == b.DueMonth
	}
	return true
}

// BillDate pins a date to 12:00 UTC, because next_due_date is a DATE column
// and a time near midnight could otherwise shift to a neighbouring day.
func BillDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
}

// dueDateInMonth returns the due date in the given month, clamping dueDay to
// the month's last day (a bill due on the 31st is due on 28/29 Feb). month
// may be out of range; it is normalised like time.Date does.
func dueDateInMonth(year int, month time.Month, dueDay int) time.Time {
	first := time.Date(year, month, 1, 12, 0, 0, 0, time.UTC)
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 12, 0, 0, 0, time.UTC).Day()
	return BillDate(first.Year(), first.Month(), min(dueDay, lastDay))
}

// AlignDueDate returns the bill's due date in the first month, starting with
// the month of from, in which the bill is due. The result can lie before from
// within that month.
func AlignDueDate(from time.Time, b Bill) time.Time {
	for i := 0; i < 12; i++ {
		month := time.Date(from.Year(), from.Month()+time.Month(i), 1, 12, 0, 0, 0, time.UTC)
		if b.isDueIn(month.Month()) {
			return dueDateInMonth(month.Year(), month.Month(), b.DueDay)
		}
	}
	return dueDateInMonth(from.Year(), from.Month(), b.DueDay)
}

// FirstDueDate is the bill's first due date on or after today.
func FirstDueDate(today time.Time, b Bill) time.Time {
	today = BillDate(today.Year(), today.Month(), today.Day())
	candidate := AlignDueDate(today, b)
	if candidate.Before(today) {
		return AdvanceDueDate(candidate, b)
	}
	return candidate
}

// AdvanceDueDate moves a due date one period ahead, back to the bill's due day.
func AdvanceDueDate(current time.Time, b Bill) time.Time {
	return dueDateInMonth(current.Year(), current.Month()+time.Month(b.Frequency.Months()), b.DueDay)
}
