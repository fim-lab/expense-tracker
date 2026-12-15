package domain

import "time"

// Frequency is how often a recurring item (a bill, an income) is due.
type Frequency string

const (
	FrequencyMonthly   Frequency = "MONTHLY"
	FrequencyQuarterly Frequency = "QUARTERLY"
	FrequencyYearly    Frequency = "YEARLY"
)

// Months is the number of months between two due dates, 0 for an unknown
// frequency.
func (f Frequency) Months() int {
	switch f {
	case FrequencyMonthly:
		return 1
	case FrequencyQuarterly:
		return 3
	case FrequencyYearly:
		return 12
	}
	return 0
}

// A Schedule says when a recurring item is due. DueDay is kept separately from
// the next due date so an item due on the 31st returns to the 31st after a
// shorter month.
//
// DueMonth (1-12) says in which months a quarterly or yearly item is due: a
// yearly item in that month, a quarterly one in that month and every third
// month from it. For quarterly items it is stored as the first month of the
// cycle (1-3), so January, April, July and October are all 1. Monthly items
// have no due month (0).
type Schedule struct {
	Frequency Frequency
	DueDay    int
	DueMonth  int
}

// Scheduled is anything that is due on a Schedule.
type Scheduled interface {
	Schedule() Schedule
}

// Schedule makes a Schedule usable wherever a Scheduled is expected.
func (s Schedule) Schedule() Schedule {
	return s
}

// Normalized returns the schedule with DueMonth in its canonical form for the
// frequency.
func (s Schedule) Normalized() Schedule {
	switch s.Frequency {
	case FrequencyMonthly:
		s.DueMonth = 0
	case FrequencyQuarterly:
		if s.DueMonth >= 1 && s.DueMonth <= 12 {
			s.DueMonth = (s.DueMonth-1)%3 + 1
		}
	}
	return s
}

func (s Schedule) Validate() error {
	if s.Frequency.Months() == 0 {
		return ErrInvalidFrequency
	}
	if s.DueDay < 1 || s.DueDay > 31 {
		return ErrInvalidDueDay
	}
	if s.Frequency != FrequencyMonthly && (s.DueMonth < 1 || s.DueMonth > 12) {
		return ErrInvalidDueMonth
	}
	return nil
}

// isDueIn reports whether the schedule is due in the given month.
func (s Schedule) isDueIn(month time.Month) bool {
	switch s.Frequency {
	case FrequencyQuarterly:
		return (int(month)-s.DueMonth)%3 == 0
	case FrequencyYearly:
		return int(month) == s.DueMonth
	}
	return true
}

// CalendarDate pins a date to 12:00 UTC, because due dates and transaction
// dates are DATE columns and a time near midnight could otherwise shift to a
// neighbouring day.
func CalendarDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
}

// dueDateInMonth returns the due date in the given month, clamping dueDay to
// the month's last day (an item due on the 31st is due on 28/29 Feb). month
// may be out of range; it is normalised like time.Date does.
func dueDateInMonth(year int, month time.Month, dueDay int) time.Time {
	first := time.Date(year, month, 1, 12, 0, 0, 0, time.UTC)
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 12, 0, 0, 0, time.UTC).Day()
	return CalendarDate(first.Year(), first.Month(), min(dueDay, lastDay))
}

// AlignDueDate returns the due date in the first month, starting with the
// month of from, in which the item is due. The result can lie before from
// within that month.
func AlignDueDate(from time.Time, item Scheduled) time.Time {
	s := item.Schedule()
	for i := 0; i < 12; i++ {
		month := time.Date(from.Year(), from.Month()+time.Month(i), 1, 12, 0, 0, 0, time.UTC)
		if s.isDueIn(month.Month()) {
			return dueDateInMonth(month.Year(), month.Month(), s.DueDay)
		}
	}
	return dueDateInMonth(from.Year(), from.Month(), s.DueDay)
}

// FirstDueDate is the item's first due date on or after today.
func FirstDueDate(today time.Time, item Scheduled) time.Time {
	today = CalendarDate(today.Year(), today.Month(), today.Day())
	candidate := AlignDueDate(today, item)
	if candidate.Before(today) {
		return AdvanceDueDate(candidate, item)
	}
	return candidate
}

// AdvanceDueDate moves a due date one period ahead, back to the due day.
func AdvanceDueDate(current time.Time, item Scheduled) time.Time {
	s := item.Schedule()
	return dueDateInMonth(current.Year(), current.Month()+time.Month(s.Frequency.Months()), s.DueDay)
}
