package domain

import "time"

// An IncomeShare is the part of a recurring income that goes to one budget or
// one savings goal: exactly one of BudgetID and GoalID is set, the other is 0.
type IncomeShare struct {
	BudgetID      int `json:"budgetId"`
	GoalID        int `json:"goalId"`
	AmountInCents int `json:"amountInCents"`
}

// A RecurringIncome is money that comes in on a schedule, such as a salary,
// and is split across several budgets and savings goals. Earning it books one INCOME
// transaction per share on the wallet. Frequency, DueDay and DueMonth form its
// Schedule (see schedule.go), exactly as for a Bill.
//
// It is not called Income because domain.Income is the transaction type.
type RecurringIncome struct {
	ID            int           `json:"id"`
	UserID        int           `json:"userId"`
	Description   string        `json:"description"`
	AmountInCents int           `json:"amountInCents"`
	Frequency     Frequency     `json:"frequency"`
	DueDay        int           `json:"dueDay"`
	DueMonth      int           `json:"dueMonth"`
	NextDueDate   time.Time     `json:"nextDueDate"`
	WalletID      int           `json:"walletId"`
	Shares        []IncomeShare `json:"shares"`
}

func (i RecurringIncome) Schedule() Schedule {
	return Schedule{Frequency: i.Frequency, DueDay: i.DueDay, DueMonth: i.DueMonth}
}

// Normalize puts DueMonth into its canonical form for the frequency. Call it
// before Validate.
func (i *RecurringIncome) Normalize() {
	i.DueMonth = i.Schedule().Normalized().DueMonth
}

// Validate checks the income on its own; whether the wallet and the budgets
// belong to the user is the service's job.
func (i RecurringIncome) Validate() error {
	if i.Description == "" {
		return ErrMissingDescription
	}
	if i.AmountInCents <= 0 {
		return ErrInvalidAmount
	}
	if err := i.Schedule().Validate(); err != nil {
		return err
	}
	if len(i.Shares) == 0 {
		return ErrMissingIncomeShares
	}
	seen := make(map[Envelope]bool, len(i.Shares))
	assigned := 0
	for _, share := range i.Shares {
		if share.AmountInCents <= 0 {
			return ErrInvalidAmount
		}
		target, ok := share.Target()
		if !ok {
			return ErrInvalidIncomeShare
		}
		if seen[target] {
			return ErrDuplicateIncomeShare
		}
		seen[target] = true
		assigned += share.AmountInCents
	}
	if assigned != i.AmountInCents {
		return ErrUnassignedIncome
	}
	return nil
}

// Target is the budget or goal the share goes to; ok is false unless exactly
// one of BudgetID and GoalID is set.
func (s IncomeShare) Target() (target Envelope, ok bool) {
	switch {
	case s.BudgetID > 0 && s.GoalID == 0:
		return Envelope{Kind: EnvelopeBudget, ID: s.BudgetID}, true
	case s.GoalID > 0 && s.BudgetID == 0:
		return Envelope{Kind: EnvelopeGoal, ID: s.GoalID}, true
	}
	return Envelope{}, false
}
