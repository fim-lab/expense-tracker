package domain

type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	// RetirementYear is the year the user plans to retire, nil when not set.
	RetirementYear *int `json:"retirementYear"`
	// TargetMonthlyIncomeInCents is what the user wants to live on per month
	// once retired, all income together, as an amount of that time; nil when not
	// set.
	TargetMonthlyIncomeInCents *int `json:"targetMonthlyIncomeInCents"`
	// BaristaMonthlyIncomeInCents is what an easier job would pay per month
	// until retirement, for the barista FIRE estimate; nil when not set.
	BaristaMonthlyIncomeInCents *int `json:"baristaMonthlyIncomeInCents"`
}

// Bounds for a plausible retirement year; past years are allowed for users
// who are already retired.
const (
	MinRetirementYear = 1950
	MaxRetirementYear = 2150
)
