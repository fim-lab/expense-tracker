package domain

import "time"

// A Pension is a retirement account the user only knows the value of from
// time to time: BalanceInCents is the last known balance, as of BalanceDate.
// It is not a wallet and moves no money; its balance counts towards total
// wealth.
type Pension struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Name   string `json:"name"`
	// BalanceInCents is the last known balance, as of BalanceDate.
	BalanceInCents int       `json:"balanceInCents"`
	BalanceDate    time.Time `json:"balanceDate"`
	// MonthlyContributionInCents is 0 when nothing is paid in any more.
	MonthlyContributionInCents int `json:"monthlyContributionInCents"`
	// ExpectedGrowthBasisPoints is the expected annual growth, 500 = 5%.
	ExpectedGrowthBasisPoints int `json:"expectedGrowthBasisPoints"`
}

// Normalize pins BalanceDate to 12:00 UTC (it is a DATE column). Call it
// before Validate.
func (p *Pension) Normalize() {
	if !p.BalanceDate.IsZero() {
		d := p.BalanceDate.UTC()
		p.BalanceDate = CalendarDate(d.Year(), d.Month(), d.Day())
	}
}

func (p Pension) Validate() error {
	if p.Name == "" {
		return ErrMissingPensionName
	}
	if p.BalanceInCents < 0 {
		return ErrInvalidPensionBalance
	}
	if p.BalanceDate.IsZero() {
		return ErrMissingPensionBalanceDate
	}
	return ValidateGrowthPlan(p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints)
}

// ProjectedValueInCents estimates the pension's value at retirementDate,
// starting from the last known balance (see ProjectValueInCents).
func (p Pension) ProjectedValueInCents(retirementDate time.Time) int {
	return ProjectValueInCents(p.BalanceInCents, p.BalanceDate, retirementDate, p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints)
}

// PensionDTO is a pension with its estimate at retirement. Both estimates are
// nil while the user has no retirement year.
type PensionDTO struct {
	Pension
	ProjectedValueInCents *int `json:"projectedValueInCents"`
	MonthlyIncomeInCents  *int `json:"monthlyIncomeInCents"`
}

// PensionOverview is everything the pensions page shows.
type PensionOverview struct {
	Pensions                  []PensionDTO `json:"pensions"`
	RetirementYear            *int         `json:"retirementYear"`
	WithdrawalRateBasisPoints int          `json:"withdrawalRateBasisPoints"`
	TotalBalanceInCents       int          `json:"totalBalanceInCents"`
	// The totals are nil, like each pension's estimate, without a retirement
	// year.
	TotalProjectedValueInCents *int `json:"totalProjectedValueInCents"`
	TotalMonthlyIncomeInCents  *int `json:"totalMonthlyIncomeInCents"`
}
