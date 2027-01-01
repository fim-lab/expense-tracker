package domain

import (
	"math"
	"time"
)

type PensionType string

const (
	// PensionSavings is an account with a balance.
	PensionSavings PensionType = "SAVINGS"
	// PensionState is an entitlement to a monthly payment, without a balance:
	// it never counts towards total wealth.
	PensionState PensionType = "STATE"
)

// A Pension is a retirement account the user only knows the value of from
// time to time: BalanceInCents is the last known balance, as of BalanceDate.
// It is not a wallet and moves no money; its balance counts towards total
// wealth.
type Pension struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Name   string `json:"name"`
	// Type is PensionSavings when left out.
	Type PensionType `json:"type"`
	// GuaranteedMonthlyInCents and ProjectedMonthlyInCents are only set on a
	// state pension and come from its yearly statement, as of BalanceDate: the
	// monthly payment earned so far, and the one expected when contributions
	// go on until retirement. They are used as they are, never raised.
	GuaranteedMonthlyInCents int `json:"guaranteedMonthlyInCents"`
	ProjectedMonthlyInCents  int `json:"projectedMonthlyInCents"`
	// BalanceInCents is the last known balance, as of BalanceDate.
	BalanceInCents int       `json:"balanceInCents"`
	BalanceDate    time.Time `json:"balanceDate"`
	// MonthlyContributionInCents is 0 when nothing is paid in any more.
	MonthlyContributionInCents int `json:"monthlyContributionInCents"`
	// ExpectedGrowthBasisPoints is the expected annual growth, 500 = 5%.
	ExpectedGrowthBasisPoints int `json:"expectedGrowthBasisPoints"`
}

// Normalize pins BalanceDate to 12:00 UTC (it is a DATE column), and clears
// what the type does not use. Call it before Validate.
func (p *Pension) Normalize() {
	if p.Type == "" {
		p.Type = PensionSavings
	}
	if p.Type == PensionState {
		p.BalanceInCents, p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints = 0, 0, 0
	} else {
		p.GuaranteedMonthlyInCents, p.ProjectedMonthlyInCents = 0, 0
	}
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
	switch p.Type {
	case PensionSavings:
	case PensionState:
		if p.GuaranteedMonthlyInCents < 0 || p.ProjectedMonthlyInCents <= 0 || p.ProjectedMonthlyInCents < p.GuaranteedMonthlyInCents {
			return ErrInvalidStatePension
		}
	default:
		return ErrInvalidPensionType
	}
	return ValidateGrowthPlan(p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints)
}

// ProjectedValueInCents estimates the pension's value at retirementDate,
// starting from the last known balance (see ProjectValueInCents).
func (p Pension) ProjectedValueInCents(retirementDate time.Time) int {
	return ProjectValueInCents(p.BalanceInCents, p.BalanceDate, retirementDate, p.MonthlyContributionInCents, p.ExpectedGrowthBasisPoints)
}

// StateIncomeInCents estimates the monthly payment of a state pension at
// retirement when contributions stop on 'stop': between the guaranteed and the
// projected amount, in proportion to the time paid in since the statement.
func (p Pension) StateIncomeInCents(stop, retirement time.Time) int {
	share := 1.0
	if total := wholeMonthsBetween(p.BalanceDate, retirement); total > 0 {
		share = min(float64(wholeMonthsBetween(p.BalanceDate, stop))/float64(total), 1)
	}
	missing := float64(p.ProjectedMonthlyInCents - p.GuaranteedMonthlyInCents)
	return p.GuaranteedMonthlyInCents + int(math.Round(missing*share))
}

// PensionDTO is a pension with its estimate at retirement. Both estimates are
// nil while the user has no retirement year; a state pension never has a
// projected value.
type PensionDTO struct {
	Pension
	ProjectedValueInCents *int `json:"projectedValueInCents"`
	MonthlyIncomeInCents  *int `json:"monthlyIncomeInCents"`
}

// RetirementDepotDTO is a depot marked CountsTowardsRetirement, as the
// pensions page shows it: its current market value and its estimate, nil
// without a retirement year.
type RetirementDepotDTO struct {
	ID                         int    `json:"id"`
	Name                       string `json:"name"`
	CurrentValueInCents        int    `json:"currentValueInCents"`
	MonthlyContributionInCents int    `json:"monthlyContributionInCents"`
	ExpectedGrowthBasisPoints  int    `json:"expectedGrowthBasisPoints"`
	ProjectedValueInCents      *int   `json:"projectedValueInCents"`
	MonthlyIncomeInCents       *int   `json:"monthlyIncomeInCents"`
}

// PensionOverview is everything the pensions page shows.
type PensionOverview struct {
	Pensions []PensionDTO `json:"pensions"`
	// Depots are the depots that count towards retirement.
	Depots                    []RetirementDepotDTO `json:"depots"`
	RetirementYear            *int                 `json:"retirementYear"`
	WithdrawalRateBasisPoints int                  `json:"withdrawalRateBasisPoints"`
	// TargetMonthlyIncomeInCents is the user's setting, nil without one.
	TargetMonthlyIncomeInCents *int `json:"targetMonthlyIncomeInCents"`
	// Coast is nil without a target income, a retirement year in the future
	// and at least one pension or depot.
	Coast *GoalEstimate `json:"coast"`
	// Fire counts the depots alone; nil like Coast.
	Fire *GoalEstimate `json:"fire"`
	// Lean is nil like Coast. Its monthly income is also what someone living
	// off the depots from today gets from retirement on.
	Lean *GoalEstimate `json:"lean"`
	// Barista is nil like Coast, and without a BaristaMonthlyIncomeInCents.
	Barista *GoalEstimate `json:"barista"`
	// BaristaMonthlyIncomeInCents is the user's setting, nil without one.
	BaristaMonthlyIncomeInCents *int `json:"baristaMonthlyIncomeInCents"`
	// TotalBalanceInCents is the pensions alone: total wealth already counts
	// the depots.
	TotalBalanceInCents    int `json:"totalBalanceInCents"`
	TotalDepotValueInCents int `json:"totalDepotValueInCents"`
	// CurrentMonthlyIncomeInCents is what everything would pay as it stands
	// today, without further growth or contributions: the withdrawal rate on
	// the pensions and depots, plus the state pension earned so far.
	CurrentMonthlyIncomeInCents int `json:"currentMonthlyIncomeInCents"`
	// The totals cover pensions and depots. They are nil, like each estimate,
	// without a retirement year.
	TotalProjectedValueInCents *int `json:"totalProjectedValueInCents"`
	TotalMonthlyIncomeInCents  *int `json:"totalMonthlyIncomeInCents"`
}
