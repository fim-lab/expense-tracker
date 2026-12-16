package domain

// BudgetInsights summarizes the transactions of a budget and all its
// sub-budgets, matching the rolled-up figures of the budgets table.
type BudgetInsights struct {
	BudgetID         int `json:"budgetId"`
	TransactionCount int `json:"transactionCount"`
	// TotalSpentInCents is the sum of all expenses, as a positive number.
	TotalSpentInCents int `json:"totalSpentInCents"`
	// AveragePerMonthInCents spreads TotalSpentInCents over the months from
	// FirstMonth up to the current month.
	AveragePerMonthInCents int `json:"averagePerMonthInCents"`
	// FirstMonth is the month ("2006-01") of the oldest transaction, nil when
	// there is none.
	FirstMonth *string `json:"firstMonth"`
	// LimitCents is the monthly limit of the budget plus its sub-budgets.
	LimitCents int `json:"limitCents"`
	// Months are the last months, oldest first, the current one included.
	Months []BudgetMonth    `json:"months"`
	Recent []TransactionDTO `json:"recent"`
}

type BudgetMonth struct {
	Month        string `json:"month"` // "2006-01"
	SpentInCents int    `json:"spentInCents"`
}
