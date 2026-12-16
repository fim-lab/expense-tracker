package domain

import (
	"math"
	"time"
)

// PensionWithdrawalRateBasisPoints is the share of a pension's value at
// retirement that can be withdrawn each year (the "4% rule"). It is a global
// heuristic, not a per-pension setting.
const PensionWithdrawalRateBasisPoints = 400

// Bounds for the expected annual growth, in basis points (-50% to +50%).
const (
	MinPensionGrowthBasisPoints = -5000
	MaxPensionGrowthBasisPoints = 5000
)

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
	if p.MonthlyContributionInCents < 0 {
		return ErrInvalidPensionContribution
	}
	if p.ExpectedGrowthBasisPoints < MinPensionGrowthBasisPoints || p.ExpectedGrowthBasisPoints > MaxPensionGrowthBasisPoints {
		return ErrInvalidPensionGrowth
	}
	return nil
}

// RetirementDate is the day a pension stops growing and receiving
// contributions: 1 January of the retirement year.
func RetirementDate(retirementYear int) time.Time {
	return CalendarDate(retirementYear, time.January, 1)
}

// ProjectedValueInCents estimates the pension's value at retirementDate. It
// is deliberately simple: every whole year from the balance date, the year's
// twelve contributions are added and then the whole value grows once by the
// expected rate; the months of a last, incomplete year only add their
// contributions, without growth. A retirement date before the balance date
// returns the balance unchanged.
func (p Pension) ProjectedValueInCents(retirementDate time.Time) int {
	months := wholeMonthsBetween(p.BalanceDate, retirementDate)
	growth := 1 + float64(p.ExpectedGrowthBasisPoints)/10000
	contribution := float64(p.MonthlyContributionInCents)

	value := float64(p.BalanceInCents)
	for range months / 12 {
		value = (value + 12*contribution) * growth
	}
	value += float64(months%12) * contribution
	return int(math.Round(value))
}

// MonthlyPensionIncomeInCents is what a value at retirement pays out per
// month under the withdrawal rate.
func MonthlyPensionIncomeInCents(valueInCents int) int {
	return int(math.Round(float64(valueInCents) * PensionWithdrawalRateBasisPoints / 10000 / 12))
}

// wholeMonthsBetween counts the complete months from 'from' to 'to', 0 when
// 'to' is not after 'from'.
func wholeMonthsBetween(from, to time.Time) int {
	from, to = from.UTC(), to.UTC()
	months := (to.Year()-from.Year())*12 + int(to.Month()) - int(from.Month())
	if to.Day() < from.Day() {
		months--
	}
	return max(months, 0)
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
