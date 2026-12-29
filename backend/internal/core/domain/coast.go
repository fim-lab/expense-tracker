package domain

import "time"

// GrowthPlan is savings with a value on a day, a monthly contribution and an
// expected growth: a pension or a depot.
type GrowthPlan struct {
	ValueInCents               int
	From                       time.Time
	MonthlyContributionInCents int
	GrowthBasisPoints          int
}

// CoastEstimate answers from when on the user could stop paying in and still
// reach the target income at retirement ("coast FIRE").
type CoastEstimate struct {
	// CoastPercent is the share of the target reached when nothing is paid in
	// from today on, PlanPercent when everything is paid in until retirement.
	// Both are rounded down, so 100 means reached.
	CoastPercent int `json:"coastPercent"`
	PlanPercent  int `json:"planPercent"`
	// CoastYear is the first year in which paying in can stop; nil when the
	// target is not even reached by paying in until retirement.
	CoastYear *int `json:"coastYear"`
}

// EstimateCoast works out the coast estimate for a target income. All
// amounts are taken as they are, without inflation. It is nil when the
// retirement is not in the future.
func EstimateCoast(savings []GrowthPlan, statePensions []Pension, target int, today, retirement time.Time) *CoastEstimate {
	if target <= 0 || !retirement.After(today) {
		return nil
	}

	incomeWhenStopping := func(stop time.Time) int {
		value, income := 0, 0
		for _, s := range savings {
			value += projectUntilStopInCents(s.ValueInCents, s.From, stop, retirement, s.MonthlyContributionInCents, s.GrowthBasisPoints)
		}
		for _, p := range statePensions {
			income += p.StateIncomeInCents(stop, retirement)
		}
		return income + MonthlyWithdrawalInCents(value)
	}

	estimate := CoastEstimate{
		CoastPercent: incomeWhenStopping(today) * 100 / target,
		PlanPercent:  incomeWhenStopping(retirement) * 100 / target,
	}
	if estimate.PlanPercent < 100 {
		return &estimate
	}
	year := retirement.Year()
	for month := range wholeMonthsBetween(today, retirement) + 1 {
		stop := today.AddDate(0, month, 0)
		if incomeWhenStopping(stop) >= target {
			year = stop.Year()
			break
		}
	}
	estimate.CoastYear = &year
	return &estimate
}
