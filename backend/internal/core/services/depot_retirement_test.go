package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestDepotRetirementPlan(t *testing.T) {
	t.Run("contribution and growth are stored and listed", func(t *testing.T) {
		f := newStockFixture(t)
		depot, err := f.depotSvc.GetDepotByID(f.userID, f.depotID)
		if err != nil {
			t.Fatalf("GetDepotByID failed: %v", err)
		}
		depot.MonthlyContributionInCents = 25_000
		depot.ExpectedGrowthBasisPoints = 650
		if err := f.depotSvc.UpdateDepot(f.userID, depot); err != nil {
			t.Fatalf("UpdateDepot failed: %v", err)
		}
		dtos, err := f.depotSvc.GetDepots(f.userID)
		if err != nil {
			t.Fatalf("GetDepots failed: %v", err)
		}
		if len(dtos) != 1 || dtos[0].MonthlyContributionInCents != 25_000 || dtos[0].ExpectedGrowthBasisPoints != 650 {
			t.Errorf("depots = %+v, want the contribution and growth listed", dtos)
		}
	})

	t.Run("an invalid plan is refused", func(t *testing.T) {
		f := newStockFixture(t)
		depot, _ := f.depotSvc.GetDepotByID(f.userID, f.depotID)

		negative := depot
		negative.MonthlyContributionInCents = -1
		if err := f.depotSvc.UpdateDepot(f.userID, negative); !errors.Is(err, domain.ErrInvalidMonthlyContribution) {
			t.Errorf("err = %v, want ErrInvalidMonthlyContribution", err)
		}
		tooHigh := depot
		tooHigh.ExpectedGrowthBasisPoints = 5001
		if err := f.depotSvc.UpdateDepot(f.userID, tooHigh); !errors.Is(err, domain.ErrInvalidExpectedGrowth) {
			t.Errorf("err = %v, want ErrInvalidExpectedGrowth", err)
		}
		created := domain.Depot{Name: "Other", WalletID: f.walletID, BudgetID: f.budgetID, ExpectedGrowthBasisPoints: -5001}
		if err := f.depotSvc.CreateDepot(f.userID, created); !errors.Is(err, domain.ErrInvalidExpectedGrowth) {
			t.Errorf("create err = %v, want ErrInvalidExpectedGrowth", err)
		}
	})

	t.Run("the portfolio projects the current value to the retirement year", func(t *testing.T) {
		f := newStockFixture(t)
		year := 2028
		if err := f.repos.UserRepository().SaveUser(domain.User{ID: f.userID, Username: "me", RetirementYear: &year}); err != nil {
			t.Fatalf("could not seed the user: %v", err)
		}
		depot, _ := f.depotSvc.GetDepotByID(f.userID, f.depotID)
		depot.MonthlyContributionInCents = 10_000
		depot.ExpectedGrowthBasisPoints = 500
		if err := f.depotSvc.UpdateDepot(f.userID, depot); err != nil {
			t.Fatalf("UpdateDepot failed: %v", err)
		}
		f.mustBuy(t, 1, 10, 100_000)
		f.portfolioSvc.(*portfolioService).now = func() time.Time {
			return time.Date(2026, time.December, 16, 9, 0, 0, 0, time.UTC)
		}

		portfolio, err := f.portfolioSvc.GetPortfolio(f.userID, f.depotID)
		if err != nil {
			t.Fatalf("GetPortfolio failed: %v", err)
		}
		if portfolio.CurrentValueInCents <= 0 {
			t.Fatalf("current value = %d, want the bought shares valued", portfolio.CurrentValueInCents)
		}
		r := portfolio.Retirement
		if r == nil {
			t.Fatal("retirement estimate missing")
		}
		// 16 Dec 2026 to 1 Jan 2028 is one whole year and no whole month more:
		// add twelve contributions, grow by 5% once.
		want := int(float64(portfolio.CurrentValueInCents+120_000)*1.05 + 0.5)
		if r.ProjectedValueInCents != want {
			t.Errorf("projected = %d, want %d (current value %d)", r.ProjectedValueInCents, want, portfolio.CurrentValueInCents)
		}
		if r.MonthlyIncomeInCents != domain.MonthlyWithdrawalInCents(want) || r.RetirementYear != 2028 || r.WithdrawalRateBasisPoints != 400 {
			t.Errorf("estimate = %+v", r)
		}
	})

	t.Run("without a retirement year the portfolio has no estimate", func(t *testing.T) {
		f := newStockFixture(t)
		if err := f.repos.UserRepository().SaveUser(domain.User{ID: f.userID, Username: "me"}); err != nil {
			t.Fatalf("could not seed the user: %v", err)
		}
		portfolio, err := f.portfolioSvc.GetPortfolio(f.userID, f.depotID)
		if err != nil {
			t.Fatalf("GetPortfolio failed: %v", err)
		}
		if portfolio.Retirement != nil {
			t.Errorf("retirement = %+v, want nil", portfolio.Retirement)
		}
	})
}

func TestPensionOverviewWithRetirementDepots(t *testing.T) {
	f := newStockFixture(t)
	year := 2028
	if err := f.repos.UserRepository().SaveUser(domain.User{ID: f.userID, Username: "me", RetirementYear: &year}); err != nil {
		t.Fatalf("could not seed the user: %v", err)
	}
	f.mustBuy(t, 1, 10, 100_000)
	other := domain.Depot{Name: "Play money", WalletID: f.walletID, BudgetID: f.budgetID}
	if err := f.depotSvc.CreateDepot(f.userID, other); err != nil {
		t.Fatalf("CreateDepot failed: %v", err)
	}

	pensionSvc := NewPensionService(f.repos.PensionRepository(), f.repos.UserRepository(), f.depotSvc)
	pensionSvc.(*pensionService).now = func() time.Time {
		return time.Date(2026, time.December, 16, 9, 0, 0, 0, time.UTC)
	}
	if _, err := pensionSvc.CreatePension(f.userID, examplePension()); err != nil {
		t.Fatalf("CreatePension failed: %v", err)
	}

	t.Run("depots are left out until marked", func(t *testing.T) {
		overview, err := pensionSvc.GetPensionOverview(f.userID)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if overview.Depots == nil || len(overview.Depots) != 0 {
			t.Errorf("depots = %#v, want an empty list", overview.Depots)
		}
		if *overview.TotalProjectedValueInCents != 1_360_800 {
			t.Errorf("total projected = %d, want the pension alone", *overview.TotalProjectedValueInCents)
		}
	})

	t.Run("a marked depot is listed and counted in the estimated totals only", func(t *testing.T) {
		depot, _ := f.depotSvc.GetDepotByID(f.userID, f.depotID)
		depot.CountsTowardsRetirement = true
		depot.MonthlyContributionInCents = 10_000
		depot.ExpectedGrowthBasisPoints = 500
		if err := f.depotSvc.UpdateDepot(f.userID, depot); err != nil {
			t.Fatalf("UpdateDepot failed: %v", err)
		}

		overview, err := pensionSvc.GetPensionOverview(f.userID)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if len(overview.Depots) != 1 || overview.Depots[0].ID != f.depotID {
			t.Fatalf("depots = %+v, want only the marked depot", overview.Depots)
		}
		d := overview.Depots[0]
		if d.CurrentValueInCents <= 0 || overview.TotalDepotValueInCents != d.CurrentValueInCents {
			t.Errorf("depot value = %d, total depot value = %d", d.CurrentValueInCents, overview.TotalDepotValueInCents)
		}
		// One whole year from 16 Dec 2026 to 1 Jan 2028.
		want := int(float64(d.CurrentValueInCents+120_000)*1.05 + 0.5)
		if d.ProjectedValueInCents == nil || *d.ProjectedValueInCents != want {
			t.Errorf("depot projected = %v, want %d", d.ProjectedValueInCents, want)
		}
		if got := *overview.TotalProjectedValueInCents; got != 1_360_800+want {
			t.Errorf("total projected = %d, want pension + depot = %d", got, 1_360_800+want)
		}
		if got := *overview.TotalMonthlyIncomeInCents; got != domain.MonthlyWithdrawalInCents(1_360_800+want) {
			t.Errorf("total monthly income = %d", got)
		}
		// Total wealth counts the depot already: the pension balance stays
		// the pensions' alone.
		if overview.TotalBalanceInCents != 1_000_000 {
			t.Errorf("total balance = %d, want the pension alone", overview.TotalBalanceInCents)
		}
	})

	t.Run("another user's marked depot does not show up", func(t *testing.T) {
		overview, err := pensionSvc.GetPensionOverview(2)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if len(overview.Depots) != 0 || len(overview.Pensions) != 0 {
			t.Errorf("overview = %+v, want nothing of user 1", overview)
		}
	})
}
