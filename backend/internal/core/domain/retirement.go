package domain

import (
	"math"
	"time"
)

// WithdrawalRateBasisPoints is the share of a value at retirement that can be
// withdrawn each year (the "4% rule"). It is a global heuristic, used for
// pensions and depots alike.
const WithdrawalRateBasisPoints = 400

// Bounds for an expected annual growth, in basis points (-50% to +50%).
const (
	MinGrowthBasisPoints = -5000
	MaxGrowthBasisPoints = 5000
)

// ValidateGrowthPlan checks the monthly contribution and expected annual
// growth that pensions and depots share.
func ValidateGrowthPlan(monthlyContributionInCents, growthBasisPoints int) error {
	if monthlyContributionInCents < 0 {
		return ErrInvalidMonthlyContribution
	}
	if growthBasisPoints < MinGrowthBasisPoints || growthBasisPoints > MaxGrowthBasisPoints {
		return ErrInvalidExpectedGrowth
	}
	return nil
}

// RetirementDate is the day savings stop growing and receiving
// contributions: 1 January of the retirement year.
func RetirementDate(retirementYear int) time.Time {
	return CalendarDate(retirementYear, time.January, 1)
}

// ProjectValueInCents estimates what startInCents, held on 'from', is worth
// on 'to'. It is deliberately simple: every whole year, the year's twelve
// contributions are added and then the whole value grows once by the expected
// rate; the months of a last, incomplete year only add their contributions,
// without growth. A 'to' before 'from' returns startInCents unchanged.
func ProjectValueInCents(startInCents int, from, to time.Time, monthlyContributionInCents, growthBasisPoints int) int {
	return projectUntilStopInCents(startInCents, from, to, to, monthlyContributionInCents, growthBasisPoints)
}

// projectUntilStopInCents is ProjectValueInCents with contributions only until
// 'stop'; the value keeps growing until 'to'.
func projectUntilStopInCents(startInCents int, from, stop, to time.Time, monthlyContributionInCents, growthBasisPoints int) int {
	months := wholeMonthsBetween(from, to)
	paidMonths := min(wholeMonthsBetween(from, stop), months)
	growth := 1 + float64(growthBasisPoints)/10000
	contribution := float64(monthlyContributionInCents)

	value := float64(startInCents)
	for range months / 12 {
		paid := min(paidMonths, 12)
		value = (value + float64(paid)*contribution) * growth
		paidMonths -= paid
	}
	value += float64(paidMonths) * contribution
	return int(math.Round(value))
}

// MonthlyWithdrawalInCents is what a value at retirement pays out per month
// under the withdrawal rate.
func MonthlyWithdrawalInCents(valueInCents int) int {
	return int(math.Round(float64(valueInCents) * WithdrawalRateBasisPoints / 10000 / 12))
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

// RetirementEstimate is what some savings are expected to be worth at the
// user's retirement and the monthly income that pays.
type RetirementEstimate struct {
	RetirementYear            int `json:"retirementYear"`
	ProjectedValueInCents     int `json:"projectedValueInCents"`
	MonthlyIncomeInCents      int `json:"monthlyIncomeInCents"`
	WithdrawalRateBasisPoints int `json:"withdrawalRateBasisPoints"`
}

// EstimateAtRetirement projects startInCents, held on 'from', to the
// retirement year.
func EstimateAtRetirement(retirementYear int, startInCents int, from time.Time, monthlyContributionInCents, growthBasisPoints int) RetirementEstimate {
	projected := ProjectValueInCents(startInCents, from, RetirementDate(retirementYear), monthlyContributionInCents, growthBasisPoints)
	return RetirementEstimate{
		RetirementYear:            retirementYear,
		ProjectedValueInCents:     projected,
		MonthlyIncomeInCents:      MonthlyWithdrawalInCents(projected),
		WithdrawalRateBasisPoints: WithdrawalRateBasisPoints,
	}
}
