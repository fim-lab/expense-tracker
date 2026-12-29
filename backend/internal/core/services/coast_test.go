package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestEstimateCoast(t *testing.T) {
	today := day(2026, time.January, 1)
	retirement := domain.RetirementDate(2036)
	const target = 100_000
	// Without growth, 300 * 12 / 4% = 90000.00 pays 300.00 a month.
	savings := func(value, contribution int) []domain.GrowthPlan {
		return []domain.GrowthPlan{{ValueInCents: value, From: today, MonthlyContributionInCents: contribution}}
	}

	t.Run("the target is taken as it is, without inflation", func(t *testing.T) {
		// 300000.00 pay exactly 1000.00 a month.
		got := domain.EstimateCoast(savings(30_000_000, 0), nil, target, today, retirement)
		if got == nil || got.CoastPercent != 100 || got.PlanPercent != 100 {
			t.Errorf("estimate = %+v, want exactly 100 %%", got)
		}
	})

	t.Run("nothing saved reaches nothing", func(t *testing.T) {
		got := domain.EstimateCoast(savings(0, 0), nil, target, today, retirement)
		if got == nil || got.CoastPercent != 0 || got.PlanPercent != 0 || got.CoastYear != nil {
			t.Errorf("estimate = %+v, want nothing reached", got)
		}
	})

	t.Run("finds the first year in which paying in can stop", func(t *testing.T) {
		// 300000.00 are needed; 5000.00 a month reach that after 60 months.
		got := domain.EstimateCoast(savings(0, 500_000), nil, target, today, retirement)
		if got.CoastPercent != 0 || got.PlanPercent < 100 || got.CoastYear == nil || *got.CoastYear != 2031 {
			t.Errorf("estimate = %+v, want the year 2031", got)
		}
	})

	t.Run("already reached means this year", func(t *testing.T) {
		got := domain.EstimateCoast(savings(40_000_000, 0), nil, target, today, retirement)
		if got.CoastPercent < 100 || got.CoastYear == nil || *got.CoastYear != 2026 {
			t.Errorf("estimate = %+v, want it reached in 2026", got)
		}
	})

	t.Run("stopping at once keeps the growth", func(t *testing.T) {
		grow := []domain.GrowthPlan{{ValueInCents: 1_000_000, From: today, MonthlyContributionInCents: 100, GrowthBasisPoints: 700}}
		got := domain.EstimateCoast(grow, nil, 1_000, today, retirement)
		// 10000 * 1.07^10 = 19671.51 pays 65.57 a month; the target is 10.00.
		if got.CoastPercent != 655 {
			t.Errorf("coast percent = %d, want 655", got.CoastPercent)
		}
	})

	t.Run("a state pension is interpolated between its two amounts", func(t *testing.T) {
		p := domain.Pension{Type: domain.PensionState, GuaranteedMonthlyInCents: 40_000, ProjectedMonthlyInCents: 120_000, BalanceDate: today}
		for stop, want := range map[time.Time]int{
			today:                       40_000,
			day(2031, time.January, 1):  80_000,
			retirement:                  120_000,
			retirement.AddDate(5, 0, 0): 120_000,
			day(2020, time.January, 1):  40_000,
		} {
			if got := p.StateIncomeInCents(stop, retirement); got != want {
				t.Errorf("stopping %s: income = %d, want %d", stop.Format(time.DateOnly), got, want)
			}
		}
		got := domain.EstimateCoast(nil, []domain.Pension{p}, target, today, retirement)
		// 1000 lies three quarters of the way: 7.5 years.
		if got.CoastPercent != 40 || got.PlanPercent != 120 || got.CoastYear == nil || *got.CoastYear != 2033 {
			t.Errorf("estimate = %+v, want 40 %%, 120 %% and 2033", got)
		}
	})

	t.Run("no estimate once retired", func(t *testing.T) {
		if got := domain.EstimateCoast(savings(1, 0), nil, target, today, today); got != nil {
			t.Errorf("estimate = %+v, want none", got)
		}
	})
}

func TestStatePension(t *testing.T) {
	state := domain.Pension{
		Name: "State pension", Type: domain.PensionState, BalanceDate: day(2026, time.January, 1),
		GuaranteedMonthlyInCents: 40_000, ProjectedMonthlyInCents: 120_000,
		BalanceInCents: 999, MonthlyContributionInCents: 999, ExpectedGrowthBasisPoints: 999,
	}

	t.Run("has no balance and adds to the monthly income only", func(t *testing.T) {
		f := newPensionFixture(t, intPtr(2028))
		f.mustCreate(t, examplePension())
		if created := f.mustCreate(t, state); created.BalanceInCents != 0 || created.MonthlyContributionInCents != 0 || created.ExpectedGrowthBasisPoints != 0 {
			t.Errorf("created = %+v, want the savings fields cleared", created)
		}
		overview, err := f.svc.GetPensionOverview(f.userID)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if overview.TotalBalanceInCents != 1_000_000 || *overview.TotalProjectedValueInCents != 1_360_800 {
			t.Errorf("overview = %+v, want the savings alone in the values", overview)
		}
		// 45.36 from the savings plus the projected 1200.00 as they are.
		if got := *overview.TotalMonthlyIncomeInCents; got != 4_536+120_000 {
			t.Errorf("total monthly income = %d, want %d", got, 4_536+120_000)
		}
		// 10000.00 * 4 % / 12 plus the 400.00 earned so far.
		if got := overview.CurrentMonthlyIncomeInCents; got != 3_333+40_000 {
			t.Errorf("current monthly income = %d, want %d", got, 3_333+40_000)
		}
		if p := overview.Pensions[1]; p.ProjectedValueInCents != nil || p.MonthlyIncomeInCents == nil {
			t.Errorf("state pension = %+v, want an income without a value", p)
		}
		if overview.Coast != nil {
			t.Errorf("coast = %+v, want none without a target income", overview.Coast)
		}
	})

	t.Run("the overview has a coast estimate with a target income", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		svc := f.svc.(*pensionService)
		svc.now = func() time.Time { return day(2026, time.January, 1) }
		if err := f.repos.UserRepository().UpdateRetirementPlan(f.userID, intPtr(2036), intPtr(100_000)); err != nil {
			t.Fatalf("could not set the plan: %v", err)
		}
		if overview, _ := svc.GetPensionOverview(f.userID); overview.Coast != nil {
			t.Errorf("coast = %+v, want none without any pension", overview.Coast)
		}
		f.mustCreate(t, state)
		overview, err := svc.GetPensionOverview(f.userID)
		if err != nil || overview.Coast == nil || overview.Coast.CoastPercent != 40 {
			t.Errorf("coast = %+v (%v), want 40 %%", overview.Coast, err)
		}
	})

	t.Run("invalid ones are refused", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		for name, c := range map[string]struct {
			mutate func(*domain.Pension)
			want   error
		}{
			"projected below guaranteed": {func(p *domain.Pension) { p.ProjectedMonthlyInCents = 39_999 }, domain.ErrInvalidStatePension},
			"negative guaranteed":        {func(p *domain.Pension) { p.GuaranteedMonthlyInCents = -1 }, domain.ErrInvalidStatePension},
			"nothing projected":          {func(p *domain.Pension) { p.GuaranteedMonthlyInCents, p.ProjectedMonthlyInCents = 0, 0 }, domain.ErrInvalidStatePension},
			"unknown type":               {func(p *domain.Pension) { p.Type = "X" }, domain.ErrInvalidPensionType},
		} {
			p := state
			c.mutate(&p)
			if _, err := f.svc.CreatePension(f.userID, p); !errors.Is(err, c.want) {
				t.Errorf("%s: err = %v, want %v", name, err, c.want)
			}
		}
	})

	t.Run("a target income must be positive", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		if err := NewUserService(f.repos.UserRepository()).SetRetirementPlan(f.userID, nil, intPtr(0)); !errors.Is(err, domain.ErrInvalidTargetIncome) {
			t.Errorf("err = %v, want ErrInvalidTargetIncome", err)
		}
	})
}
