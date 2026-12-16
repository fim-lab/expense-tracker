package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type pensionFixture struct {
	repos  ports.Repositories
	svc    ports.PensionService
	userID int
}

func newPensionFixture(t *testing.T, retirementYear *int) pensionFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()
	f := pensionFixture{
		repos: repos,
		svc: NewPensionService(repos.PensionRepository(), repos.UserRepository(),
			NewDepotService(repos.DepotRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.TradeRepository(),
				NewStockService(repos.StockRepository(), repos.TradeRepository(), nil))),
		userID: 1,
	}
	for _, u := range []domain.User{
		{ID: f.userID, Username: "me", RetirementYear: retirementYear},
		{ID: 2, Username: "someone else"},
	} {
		if err := repos.UserRepository().SaveUser(u); err != nil {
			t.Fatalf("could not seed user: %v", err)
		}
	}
	return f
}

func (f pensionFixture) mustCreate(t *testing.T, p domain.Pension) domain.Pension {
	t.Helper()
	created, err := f.svc.CreatePension(f.userID, p)
	if err != nil {
		t.Fatalf("CreatePension failed: %v", err)
	}
	return created
}

func intPtr(v int) *int { return &v }

func examplePension() domain.Pension {
	return domain.Pension{
		Name:                       "Company pension",
		BalanceInCents:             1_000_000,
		BalanceDate:                day(2026, time.January, 1),
		MonthlyContributionInCents: 10_000,
		ExpectedGrowthBasisPoints:  500,
	}
}

func TestPensionProjection(t *testing.T) {
	t.Run("whole years add the contributions, then grow once", func(t *testing.T) {
		p := examplePension()
		// (10000 + 1200) * 1.05 = 11760; (11760 + 1200) * 1.05 = 13608
		got := p.ProjectedValueInCents(domain.RetirementDate(2028))
		if got != 1_360_800 {
			t.Errorf("projected = %d, want 1360800", got)
		}
		if income := domain.MonthlyWithdrawalInCents(got); income != 4_536 {
			t.Errorf("monthly income = %d, want 4536 (4%% / 12)", income)
		}
	})

	t.Run("the months of an incomplete last year only add contributions", func(t *testing.T) {
		p := examplePension()
		p.BalanceDate = day(2026, time.March, 15)
		// 21 whole months to 1 Jan 2028: one year with growth, nine months without.
		got := p.ProjectedValueInCents(domain.RetirementDate(2028))
		if want := 1_176_000 + 9*10_000; got != want {
			t.Errorf("projected = %d, want %d", got, want)
		}
	})

	t.Run("without contribution and growth the balance stays", func(t *testing.T) {
		p := examplePension()
		p.MonthlyContributionInCents = 0
		p.ExpectedGrowthBasisPoints = 0
		if got := p.ProjectedValueInCents(domain.RetirementDate(2060)); got != p.BalanceInCents {
			t.Errorf("projected = %d, want the balance %d", got, p.BalanceInCents)
		}
	})

	t.Run("a retirement before the balance date returns the balance", func(t *testing.T) {
		p := examplePension()
		if got := p.ProjectedValueInCents(domain.RetirementDate(2020)); got != p.BalanceInCents {
			t.Errorf("projected = %d, want the balance %d", got, p.BalanceInCents)
		}
	})

	t.Run("negative growth shrinks the value", func(t *testing.T) {
		p := examplePension()
		p.MonthlyContributionInCents = 0
		p.ExpectedGrowthBasisPoints = -1000
		if got := p.ProjectedValueInCents(domain.RetirementDate(2027)); got != 900_000 {
			t.Errorf("projected = %d, want 900000", got)
		}
	})
}

func TestPensionService(t *testing.T) {
	t.Run("create pins the balance date and trims the name", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		p := examplePension()
		p.Name = "  Riester  "
		p.BalanceDate = time.Date(2026, time.May, 3, 23, 30, 0, 0, time.UTC)
		created := f.mustCreate(t, p)
		if created.Name != "Riester" {
			t.Errorf("name = %q, want trimmed", created.Name)
		}
		if !created.BalanceDate.Equal(day(2026, time.May, 3)) {
			t.Errorf("balance date = %v, want 2026-05-03 12:00 UTC", created.BalanceDate)
		}
		if created.UserID != f.userID || created.ID == 0 {
			t.Errorf("created = %+v, want an id and the caller as owner", created)
		}
	})

	t.Run("invalid pensions are refused", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		cases := map[string]struct {
			mutate func(*domain.Pension)
			want   error
		}{
			"no name":               {func(p *domain.Pension) { p.Name = " " }, domain.ErrMissingPensionName},
			"negative balance":      {func(p *domain.Pension) { p.BalanceInCents = -1 }, domain.ErrInvalidPensionBalance},
			"no balance date":       {func(p *domain.Pension) { p.BalanceDate = time.Time{} }, domain.ErrMissingPensionBalanceDate},
			"negative contribution": {func(p *domain.Pension) { p.MonthlyContributionInCents = -1 }, domain.ErrInvalidMonthlyContribution},
			"growth too high":       {func(p *domain.Pension) { p.ExpectedGrowthBasisPoints = 5001 }, domain.ErrInvalidExpectedGrowth},
			"growth too low":        {func(p *domain.Pension) { p.ExpectedGrowthBasisPoints = -5001 }, domain.ErrInvalidExpectedGrowth},
		}
		for name, c := range cases {
			p := examplePension()
			c.mutate(&p)
			if _, err := f.svc.CreatePension(f.userID, p); !errors.Is(err, c.want) {
				t.Errorf("%s: err = %v, want %v", name, err, c.want)
			}
		}
	})

	t.Run("another user's pension cannot be read, changed or deleted", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		created := f.mustCreate(t, examplePension())
		const other = 2

		if _, err := f.svc.GetPension(other, created.ID); !errors.Is(err, domain.ErrPensionNotFound) {
			t.Errorf("GetPension err = %v, want ErrPensionNotFound", err)
		}
		changed := created
		changed.BalanceInCents = 1
		if _, err := f.svc.UpdatePension(other, changed); !errors.Is(err, domain.ErrPensionNotFound) {
			t.Errorf("UpdatePension err = %v, want ErrPensionNotFound", err)
		}
		if err := f.svc.DeletePension(other, created.ID); !errors.Is(err, domain.ErrPensionNotFound) {
			t.Errorf("DeletePension err = %v, want ErrPensionNotFound", err)
		}
		overview, err := f.svc.GetPensionOverview(other)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if len(overview.Pensions) != 0 {
			t.Errorf("other user sees %d pensions, want 0", len(overview.Pensions))
		}
		stored, _ := f.svc.GetPension(f.userID, created.ID)
		if stored.BalanceInCents != created.BalanceInCents {
			t.Errorf("balance changed to %d by another user", stored.BalanceInCents)
		}
	})

	t.Run("update stores the new balance", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		created := f.mustCreate(t, examplePension())
		created.BalanceInCents = 1_250_000
		created.BalanceDate = day(2026, time.December, 1)
		created.MonthlyContributionInCents = 0
		if _, err := f.svc.UpdatePension(f.userID, created); err != nil {
			t.Fatalf("UpdatePension failed: %v", err)
		}
		stored, err := f.svc.GetPension(f.userID, created.ID)
		if err != nil {
			t.Fatalf("GetPension failed: %v", err)
		}
		if stored != created {
			t.Errorf("stored = %+v, want %+v", stored, created)
		}
	})

	t.Run("delete removes the pension", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		created := f.mustCreate(t, examplePension())
		if err := f.svc.DeletePension(f.userID, created.ID); err != nil {
			t.Fatalf("DeletePension failed: %v", err)
		}
		if _, err := f.svc.GetPension(f.userID, created.ID); !errors.Is(err, domain.ErrPensionNotFound) {
			t.Errorf("err = %v, want ErrPensionNotFound", err)
		}
	})

	t.Run("overview estimates each pension and sums them at the retirement year", func(t *testing.T) {
		f := newPensionFixture(t, intPtr(2028))
		f.mustCreate(t, examplePension())
		second := examplePension()
		second.Name = "basic pension"
		second.BalanceInCents = 500_000
		second.MonthlyContributionInCents = 0
		second.ExpectedGrowthBasisPoints = 0
		f.mustCreate(t, second)

		overview, err := f.svc.GetPensionOverview(f.userID)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if len(overview.Pensions) != 2 || overview.Pensions[0].Name != "basic pension" {
			t.Fatalf("pensions = %+v, want two, sorted by name ignoring case", overview.Pensions)
		}
		if overview.WithdrawalRateBasisPoints != 400 {
			t.Errorf("withdrawal rate = %d, want 400", overview.WithdrawalRateBasisPoints)
		}
		if overview.TotalBalanceInCents != 1_500_000 {
			t.Errorf("total balance = %d, want 1500000", overview.TotalBalanceInCents)
		}
		if p := overview.Pensions[1].ProjectedValueInCents; p == nil || *p != 1_360_800 {
			t.Errorf("projected = %v, want 1360800", p)
		}
		if got := overview.TotalProjectedValueInCents; got == nil || *got != 1_860_800 {
			t.Errorf("total projected = %v, want 1860800", got)
		}
		// 1860800 * 4% / 12 = 6202.67
		if got := overview.TotalMonthlyIncomeInCents; got == nil || *got != 6_203 {
			t.Errorf("total monthly income = %v, want 6203", got)
		}
	})

	t.Run("without a retirement year there are no estimates", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		f.mustCreate(t, examplePension())
		overview, err := f.svc.GetPensionOverview(f.userID)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if overview.TotalBalanceInCents != 1_000_000 {
			t.Errorf("total balance = %d, want 1000000", overview.TotalBalanceInCents)
		}
		if overview.Pensions[0].ProjectedValueInCents != nil || overview.TotalProjectedValueInCents != nil || overview.TotalMonthlyIncomeInCents != nil {
			t.Errorf("overview = %+v, want no estimates", overview)
		}
	})

	t.Run("a user without a user row (demo mode) gets an overview", func(t *testing.T) {
		f := newPensionFixture(t, nil)
		overview, err := f.svc.GetPensionOverview(99)
		if err != nil {
			t.Fatalf("GetPensionOverview failed: %v", err)
		}
		if overview.Pensions == nil || len(overview.Pensions) != 0 {
			t.Errorf("pensions = %#v, want an empty list", overview.Pensions)
		}
	})
}
