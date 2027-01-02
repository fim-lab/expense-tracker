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

// GoalEstimate tells how close the user is to a target income, and when it is
// reached.
type GoalEstimate struct {
	// Percent is the share of the target reached today, PlanPercent the share
	// reached at retirement when everything is paid in until then. Both are
	// rounded down, so 100 means reached.
	Percent     int `json:"percent"`
	PlanPercent int `json:"planPercent"`
	// MonthlyIncomeInCents is the income behind Percent: what the user would
	// get when stopping today, at retirement (coast, lean) or right away
	// (barista, FIRE).
	MonthlyIncomeInCents int `json:"monthlyIncomeInCents"`
	// Year is the first year in which the goal is reached; nil when it is not
	// reached until retirement.
	Year *int `json:"year"`
	// WhenReached is the income when stopping work on the day the goal is
	// reached; only set by WithIncomeWhenReached.
	WhenReached *StopIncome `json:"whenReached"`
	reachedOn   time.Time
}

// StopIncome is the monthly income of someone who stops working for good:
// first from the depots alone, then with the pensions.
type StopIncome struct {
	UntilRetirementInCents int `json:"untilRetirementInCents"`
	FromRetirementInCents  int `json:"fromRetirementInCents"`
}

// WithIncomeWhenReached adds what stopping on the day the goal is reached would
// pay. It changes nothing when there is no estimate or no such day.
func (g *GoalEstimate) WithIncomeWhenReached(depots, savingsPensions []GrowthPlan, statePensions []Pension, retirement time.Time) *GoalEstimate {
	if g == nil || g.Year == nil {
		return g
	}
	g.WhenReached = &StopIncome{
		UntilRetirementInCents: depotIncomeInCents(depots, g.reachedOn),
		FromRetirementInCents:  leanIncomeInCents(depots, savingsPensions, statePensions, g.reachedOn, retirement),
	}
	return g
}

// leanIncomeInCents is the monthly income from retirement on when working ends
// on 'stop'.
func leanIncomeInCents(depots, savingsPensions []GrowthPlan, statePensions []Pension, stop, retirement time.Time) int {
	return depotIncomeInCents(depots, stop) + coastIncomeInCents(savingsPensions, statePensions, stop, retirement)
}

// EstimateCoast answers from when on the user could stop paying in and still
// reach the target income at retirement ("coast FIRE"). All amounts are taken
// as they are, without inflation. It is nil when the retirement is not in the
// future.
func EstimateCoast(savings []GrowthPlan, statePensions []Pension, target int, today, retirement time.Time) *GoalEstimate {
	return estimateGoal(target, today, retirement, func(stop time.Time) int {
		return coastIncomeInCents(savings, statePensions, stop, retirement)
	})
}

// coastIncomeInCents is the monthly income at retirement when contributions
// end on 'stop' while the savings keep growing.
func coastIncomeInCents(savings []GrowthPlan, statePensions []Pension, stop, retirement time.Time) int {
	value, income := 0, 0
	for _, s := range savings {
		value += projectUntilStopInCents(s.ValueInCents, s.From, stop, retirement, s.MonthlyContributionInCents, s.GrowthBasisPoints)
	}
	for _, p := range statePensions {
		income += p.StateIncomeInCents(stop, retirement)
	}
	return income + MonthlyWithdrawalInCents(value)
}

// EstimateLean answers from when on the user could stop working for good and
// still have the target income from retirement on ("lean FIRE"). Until then
// they live off what the depots pay, which may be less than the target. The
// depots therefore stop growing on that day (the growth is taken out), while
// the pensions are not touched and grow on, without further contributions.
func EstimateLean(depots, savingsPensions []GrowthPlan, statePensions []Pension, target int, today, retirement time.Time) *GoalEstimate {
	return estimateGoal(target, today, retirement, func(stop time.Time) int {
		return leanIncomeInCents(depots, savingsPensions, statePensions, stop, retirement)
	})
}

// EstimateBarista is EstimateFire with a target reduced by what an easier job
// pays per month until retirement ("barista FIRE"). A job that pays the whole
// target reaches the goal at once.
func EstimateBarista(depots []GrowthPlan, target, jobIncome int, today, retirement time.Time) *GoalEstimate {
	return estimateBarista(target, jobIncome, today, retirement, func(on time.Time) int {
		return depotIncomeInCents(depots, on)
	})
}

// estimateBarista is estimateGoal for a target the job pays a part of.
func estimateBarista(target, jobIncome int, today, retirement time.Time, incomeWhen func(time.Time) int) *GoalEstimate {
	if target > 0 && jobIncome >= target && retirement.After(today) {
		year := today.Year()
		return &GoalEstimate{Percent: 100, PlanPercent: 100, MonthlyIncomeInCents: incomeWhen(today), Year: &year, reachedOn: today}
	}
	return estimateGoal(target-jobIncome, today, retirement, incomeWhen)
}

// EstimateFire answers from when on the depots alone would pay the target
// income right away, without waiting for retirement ("FIRE"). Pensions are left
// out by the caller: they do not pay out before. Like EstimateCoast, it is nil
// when the retirement is not in the future.
func EstimateFire(depots []GrowthPlan, target int, today, retirement time.Time) *GoalEstimate {
	return estimateGoal(target, today, retirement, func(on time.Time) int {
		return depotIncomeInCents(depots, on)
	})
}

// depotIncomeInCents is what the depots pay per month from 'on', when they are
// paid into as planned until then.
func depotIncomeInCents(depots []GrowthPlan, on time.Time) int {
	value := 0
	for _, d := range depots {
		value += ProjectValueInCents(d.ValueInCents, d.From, on, d.MonthlyContributionInCents, d.GrowthBasisPoints)
	}
	return MonthlyWithdrawalInCents(value)
}

// estimateGoal compares the target with the income that goes with each month
// from today until retirement.
func estimateGoal(target int, today, retirement time.Time, incomeWhen func(time.Time) int) *GoalEstimate {
	if target <= 0 || !retirement.After(today) {
		return nil
	}
	income := incomeWhen(today)
	estimate := GoalEstimate{
		Percent:              income * 100 / target,
		PlanPercent:          incomeWhen(retirement) * 100 / target,
		MonthlyIncomeInCents: income,
	}
	for month := range wholeMonthsBetween(today, retirement) + 1 {
		day := today.AddDate(0, month, 0)
		if incomeWhen(day) >= target {
			year := day.Year()
			estimate.Year, estimate.reachedOn = &year, day
			return &estimate
		}
	}
	if estimate.PlanPercent >= 100 {
		year := retirement.Year()
		estimate.Year, estimate.reachedOn = &year, retirement
	}
	return &estimate
}
