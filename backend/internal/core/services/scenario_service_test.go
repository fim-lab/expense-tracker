package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

// scenarioBase is a salary of 3000, a rent of 1000, 500 of everyday spending
// and a depot plan of 200, until 1 January 2037.
func scenarioBase() domain.ScenarioBase {
	return domain.ScenarioBase{
		Today:          day(2026, time.January, 1),
		WalletsInCents: 1_000_000,
		AssetsInCents:  500_000,
		Savings: []domain.ScenarioSavings{
			{DepotID: 1, CountsTowardsRetirement: true, GrowthPlan: domain.GrowthPlan{ValueInCents: 2_000_000, From: day(2026, time.January, 1), MonthlyContributionInCents: 20_000, GrowthBasisPoints: 500}},
			{PensionID: 2, CountsTowardsRetirement: true, GrowthPlan: domain.GrowthPlan{ValueInCents: 1_000_000, From: day(2025, time.September, 15), MonthlyContributionInCents: 10_000, GrowthBasisPoints: 300}},
		},
		Incomes:                     []domain.RecurringIncome{{AmountInCents: 300_000, Frequency: domain.FrequencyMonthly, DueDay: 28, NextDueDate: day(2026, time.January, 28)}},
		Bills:                       []domain.Bill{{AmountInCents: 100_000, Frequency: domain.FrequencyMonthly, DueDay: 3, NextDueDate: day(2026, time.January, 3)}},
		EverydaySpendingInCents:     50_000,
		RetirementYear:              intPtr(2037),
		TargetMonthlyIncomeInCents:  intPtr(20_000),
		BaristaMonthlyIncomeInCents: intPtr(8_000),
	}
}

func scenarioLoanDebt() domain.Debt {
	next := day(2026, time.February, 1)
	return domain.Debt{ID: 7, Description: "House", Direction: domain.DebtOwedByMe, AmountInCents: 5_000_000,
		InterestRateBasisPoints: 400, InstallmentInCents: 60_000, PaymentDay: 1, NextPaymentDate: &next, OutsideWallet: true}
}

func mustCompare(t *testing.T, base domain.ScenarioBase, changes ...domain.ScenarioChange) domain.ScenarioComparison {
	t.Helper()
	c, err := domain.CompareScenario(base, domain.ScenarioRequest{Changes: changes})
	if err != nil {
		t.Fatalf("CompareScenario failed: %v", err)
	}
	return c
}

func lastPoint(o domain.ScenarioOutcome) domain.ScenarioPoint { return o.Points[len(o.Points)-1] }

func TestScenarioUnchangedAgreesWithTheOtherPages(t *testing.T) {
	base := scenarioBase()
	base.Debts = []domain.Debt{scenarioLoanDebt()}
	c := mustCompare(t, base)
	retirement := domain.RetirementDate(2037)

	first, last := c.Current.Points[0], lastPoint(c.Current)
	if !first.Date.Equal(base.Today) || first.WalletsInCents != 1_000_000 || first.DepotsInCents != 2_000_000 || first.DebtsInCents != -5_000_000 || first.AssetsInCents != 500_000 {
		t.Errorf("unexpected first point %+v", first)
	}
	var plans []domain.GrowthPlan
	total := 0
	for _, s := range base.Savings {
		plans = append(plans, s.GrowthPlan)
		total += domain.ProjectValueInCents(s.ValueInCents, s.From, retirement, s.MonthlyContributionInCents, s.GrowthBasisPoints)
	}
	if !last.Date.Equal(retirement) || last.DepotsInCents+last.PensionsInCents != total {
		t.Errorf("savings at retirement = %d, want %d", last.DepotsInCents+last.PensionsInCents, total)
	}
	if got, want := *c.Current.MonthlyIncomeInCents, domain.MonthlyWithdrawalInCents(total); got != want {
		t.Errorf("monthly income = %d, want %d", got, want)
	}

	assertGoal := func(name string, got, want *domain.GoalEstimate) {
		t.Helper()
		if got == nil || want == nil || got.Percent != want.Percent || got.PlanPercent != want.PlanPercent || got.MonthlyIncomeInCents != want.MonthlyIncomeInCents ||
			(got.Year == nil) != (want.Year == nil) || (got.Year != nil && *got.Year != *want.Year) {
			t.Errorf("%s = %+v, want %+v", name, got, want)
		}
	}
	assertGoal("coast", c.Current.Coast, domain.EstimateCoast(plans, nil, 20_000, base.Today, retirement))
	assertGoal("barista", c.Current.Barista, domain.EstimateBarista(plans[:1], 20_000, 8_000, base.Today, retirement))
	assertGoal("lean", c.Current.Lean, domain.EstimateLean(plans[:1], plans[1:], nil, 20_000, base.Today, retirement))
	assertGoal("fire", c.Current.Fire, domain.EstimateFire(plans[:1], 20_000, base.Today, retirement))

	outcome := base.Debts[0].Projection(base.Today).LoanOutcome
	loan := c.Current.Loans[0]
	if loan.PayoffDate == nil || !loan.PayoffDate.Equal(*outcome.PayoffDate) || loan.InterestInCents != outcome.InterestInCents {
		t.Errorf("loan = %+v, want payoff %v and interest %d", loan, outcome.PayoffDate, outcome.InterestInCents)
	}
	if lastPoint(c.Changed) != last {
		t.Errorf("without changes both versions must agree")
	}
}

func TestScenarioBaristaIncome(t *testing.T) {
	compare := func(base domain.ScenarioBase, job int) (domain.ScenarioComparison, error) {
		return domain.CompareScenario(base, domain.ScenarioRequest{BaristaMonthlyIncomeInCents: &job})
	}
	t.Run("a better paid job changes barista FIRE only", func(t *testing.T) {
		c, err := compare(scenarioBase(), 15_000)
		if err != nil {
			t.Fatal(err)
		}
		if c.Current.Barista.Percent >= c.Changed.Barista.Percent {
			t.Errorf("barista = %+v, then %+v", c.Current.Barista, c.Changed.Barista)
		}
		if c.Current.Fire.Percent != c.Changed.Fire.Percent || c.Current.Lean.Percent != c.Changed.Lean.Percent {
			t.Errorf("lean and FIRE must not change")
		}
	})
	t.Run("a job that pays the whole target reaches it at once", func(t *testing.T) {
		c, err := compare(scenarioBase(), 20_000)
		if err != nil || c.Changed.Barista.Percent != 100 || *c.Changed.Barista.Year != 2026 {
			t.Errorf("barista = %+v, %v", c.Changed.Barista, err)
		}
	})
	t.Run("without one in the real data only the scenario has the goal", func(t *testing.T) {
		base := scenarioBase()
		base.BaristaMonthlyIncomeInCents = nil
		c, err := compare(base, 8_000)
		if err != nil || c.Current.Barista != nil || c.Changed.Barista == nil {
			t.Errorf("barista = %+v, then %+v, %v", c.Current.Barista, c.Changed.Barista, err)
		}
	})
	t.Run("it must be positive", func(t *testing.T) {
		if _, err := compare(scenarioBase(), 0); !errors.Is(err, domain.ErrInvalidBaristaIncome) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestScenarioCashFlow(t *testing.T) {
	t.Run("the depot plan is paid from the wallets, the pension is not", func(t *testing.T) {
		c := mustCompare(t, scenarioBase())
		if c.Current.LeftOverInCents != 130_000 {
			t.Errorf("left over = %d, want 130000", c.Current.LeftOverInCents)
		}
		if got := c.Current.Points[1].WalletsInCents; got != 1_000_000+12*130_000 {
			t.Errorf("wallets after a year = %d", got)
		}
		// The first rent is due before the first salary.
		if c.Current.LowestInCents != 900_000 || !c.Current.LowestDate.Equal(day(2026, time.January, 3)) {
			t.Errorf("lowest = %d on %v", c.Current.LowestInCents, c.Current.LowestDate)
		}
	})

	t.Run("overdue items are still to come", func(t *testing.T) {
		base := scenarioBase()
		base.Bills[0].NextDueDate = day(2025, time.December, 3)
		c := mustCompare(t, base)
		if c.Current.Points[0].WalletsInCents != 1_000_000 {
			t.Errorf("today's balance must not contain them")
		}
		if got := c.Current.Points[1].WalletsInCents; got != 1_000_000+12*130_000-100_000 {
			t.Errorf("wallets after a year = %d", got)
		}
	})

	t.Run("a monthly change ends", func(t *testing.T) {
		until := day(2027, time.June, 30)
		c := mustCompare(t, scenarioBase(), domain.ScenarioChange{Type: domain.ScenarioMonthly, Date: day(2027, time.January, 1), Until: &until, AmountInCents: -200_000})
		if diff := lastPoint(c.Changed).WalletsInCents - lastPoint(c.Current).WalletsInCents; diff != -6*200_000 {
			t.Errorf("difference = %d, want six months", diff)
		}
		if !c.LeftOverFrom.Equal(day(2027, time.January, 1)) {
			t.Errorf("left over from %v", c.LeftOverFrom)
		}
	})

	t.Run("a higher savings rate is paid from the wallets, for pensions too", func(t *testing.T) {
		for _, target := range []domain.ScenarioChange{{DepotID: intPtr(1), AmountInCents: 50_000}, {PensionID: intPtr(2), AmountInCents: 40_000}} {
			target.Type, target.Date = domain.ScenarioSavingsRate, day(2026, time.January, 1)
			c := mustCompare(t, scenarioBase(), target)
			if diff := c.Changed.LeftOverInCents - c.Current.LeftOverInCents; diff != -30_000 {
				t.Errorf("left over changed by %d, want -30000", diff)
			}
			if *c.Changed.MonthlyIncomeInCents <= *c.Current.MonthlyIncomeInCents {
				t.Errorf("saving more must raise the income")
			}
		}
	})

	t.Run("a purchase that keeps its value leaves the wealth alone", func(t *testing.T) {
		c := mustCompare(t, scenarioBase(), domain.ScenarioChange{Type: domain.ScenarioOneOff, Date: day(2028, time.May, 1), AmountInCents: -800_000, KeepsValue: true})
		a, b := lastPoint(c.Current), lastPoint(c.Changed)
		if b.WalletsInCents-a.WalletsInCents != -800_000 || b.AssetsInCents-a.AssetsInCents != 800_000 {
			t.Errorf("got %+v", b)
		}
	})

	t.Run("a debt is settled on its due date", func(t *testing.T) {
		base := scenarioBase()
		due := day(2026, time.June, 1)
		base.Debts = []domain.Debt{{ID: 1, Direction: domain.DebtOwedByMe, AmountInCents: 70_000, DueDate: &due}}
		c := mustCompare(t, base)
		if p := c.Current.Points[1]; p.DebtsInCents != 0 || p.WalletsInCents != 1_000_000+12*130_000-70_000 {
			t.Errorf("got %+v", p)
		}
		if len(c.Current.Loans) != 0 {
			t.Errorf("a simple debt is no loan")
		}
	})
}

func TestScenarioSavings(t *testing.T) {
	flat := scenarioBase()
	flat.Savings = flat.Savings[:1]
	flat.Savings[0].GrowthBasisPoints, flat.Savings[0].MonthlyContributionInCents = 0, 0

	t.Run("no more can be taken out than there is", func(t *testing.T) {
		c := mustCompare(t, flat, domain.ScenarioChange{Type: domain.ScenarioTransfer, DepotID: intPtr(1), Date: day(2027, time.March, 1), AmountInCents: -5_000_000})
		a, b := lastPoint(c.Current), lastPoint(c.Changed)
		if b.DepotsInCents != 0 || b.WalletsInCents-a.WalletsInCents != 2_000_000 {
			t.Errorf("got %+v", b)
		}
	})

	t.Run("a crash takes its share without moving money", func(t *testing.T) {
		c := mustCompare(t, flat, domain.ScenarioChange{Type: domain.ScenarioCrash, Date: day(2027, time.March, 1), RateBasisPoints: 3000})
		a, b := lastPoint(c.Current), lastPoint(c.Changed)
		if b.DepotsInCents != 1_400_000 || a.WalletsInCents != b.WalletsInCents {
			t.Errorf("got %+v", b)
		}
		if !c.LeftOverFrom.Equal(flat.Today) {
			t.Errorf("a crash changes nothing per month, but left over is from %v", c.LeftOverFrom)
		}
	})

	t.Run("growth counts from its date on", func(t *testing.T) {
		c := mustCompare(t, flat, domain.ScenarioChange{Type: domain.ScenarioGrowth, Date: day(2035, time.June, 1), RateBasisPoints: 1000})
		// Grown on 1 January 2036 and 2037.
		if got := lastPoint(c.Changed).DepotsInCents; got != 2_420_000 {
			t.Errorf("depots = %d, want 2420000", got)
		}
	})
}

func TestScenarioLoans(t *testing.T) {
	base := scenarioBase()
	base.Debts = []domain.Debt{scenarioLoanDebt()}

	t.Run("repaying early saves interest and time", func(t *testing.T) {
		for _, change := range []domain.ScenarioChange{
			{Type: domain.ScenarioLoanExtra, AmountInCents: 1_000_000},
			{Type: domain.ScenarioLoanMonthly, AmountInCents: 20_000},
		} {
			change.Date, change.DebtID = day(2026, time.March, 10), intPtr(7)
			c := mustCompare(t, base, change)
			a, b := c.Current.Loans[0], c.Changed.Loans[0]
			if b.PayoffDate == nil || !b.PayoffDate.Before(*a.PayoffDate) || b.InterestInCents >= a.InterestInCents {
				t.Errorf("%s: got %+v, was %+v", change.Type, b, a)
			}
			wealth := func(p domain.ScenarioPoint) int { return p.WalletsInCents + p.DebtsInCents }
			if gained := wealth(lastPoint(c.Changed)) - wealth(lastPoint(c.Current)); gained != a.InterestInCents-b.InterestInCents {
				t.Errorf("%s: wealth grew by %d, want the interest saved %d", change.Type, gained, a.InterestInCents-b.InterestInCents)
			}
		}
	})

	t.Run("a new loan pays out and is paid off", func(t *testing.T) {
		c := mustCompare(t, scenarioBase(), domain.ScenarioChange{Type: domain.ScenarioNewLoan, Date: day(2027, time.January, 1), AmountInCents: 1_200_000, InstallmentInCents: 100_000})
		at := func(when time.Time) domain.ScenarioPoint {
			for _, p := range c.Changed.Points {
				if p.Date.Equal(when) {
					return p
				}
			}
			t.Fatalf("no point on %v", when)
			return domain.ScenarioPoint{}
		}
		if p := at(day(2027, time.January, 1)); p.DebtsInCents != -1_200_000 || p.WalletsInCents != 1_000_000+12*130_000+1_200_000 {
			t.Errorf("got %+v", p)
		}
		if p := at(day(2028, time.January, 1)); p.DebtsInCents != 0 {
			t.Errorf("got %+v", p)
		}
	})
}

func TestScenarioRetirement(t *testing.T) {
	c, err := domain.CompareScenario(scenarioBase(), domain.ScenarioRequest{RetirementYear: intPtr(2032)})
	if err != nil {
		t.Fatal(err)
	}
	if !c.CompareDate.Equal(domain.RetirementDate(2032)) || !lastPoint(c.Changed).Date.Equal(c.CompareDate) || !lastPoint(c.Current).Date.Equal(domain.RetirementDate(2037)) {
		t.Errorf("unexpected dates: %v", c.CompareDate)
	}
	if *c.Changed.MonthlyIncomeInCents >= *c.Current.MonthlyIncomeInCents {
		t.Errorf("retiring earlier must lower the income")
	}

	base := scenarioBase()
	base.RetirementYear = nil
	c = mustCompare(t, base)
	if c.Current.MonthlyIncomeInCents != nil || !c.CompareDate.Equal(day(2056, time.January, 1)) {
		t.Errorf("without a retirement year: %v %v", c.Current.MonthlyIncomeInCents, c.CompareDate)
	}
}

func TestScenarioValidation(t *testing.T) {
	base := scenarioBase()
	base.Debts = []domain.Debt{scenarioLoanDebt()}
	now := base.Today
	for name, tc := range map[string]struct {
		change domain.ScenarioChange
		want   error
	}{
		"unknown type":    {domain.ScenarioChange{Type: "X", Date: now}, domain.ErrInvalidScenarioChange},
		"no date":         {domain.ScenarioChange{Type: domain.ScenarioMonthly, AmountInCents: 1}, domain.ErrInvalidScenarioDate},
		"foreign depot":   {domain.ScenarioChange{Type: domain.ScenarioTransfer, Date: now, AmountInCents: 1, DepotID: intPtr(99)}, domain.ErrInvalidScenarioTarget},
		"foreign loan":    {domain.ScenarioChange{Type: domain.ScenarioLoanExtra, Date: now, AmountInCents: 1, DebtID: intPtr(99)}, domain.ErrInvalidScenarioTarget},
		"no savings":      {domain.ScenarioChange{Type: domain.ScenarioSavingsRate, Date: now, AmountInCents: 1}, domain.ErrInvalidScenarioTarget},
		"endless loan":    {domain.ScenarioChange{Type: domain.ScenarioNewLoan, Date: now, AmountInCents: 1_200_000, RateBasisPoints: 1000, InstallmentInCents: 10_000}, domain.ErrInstallmentTooLow},
		"excessive money": {domain.ScenarioChange{Type: domain.ScenarioOneOff, Date: now, AmountInCents: 1 << 60}, domain.ErrInvalidAmount},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := domain.CompareScenario(base, domain.ScenarioRequest{Changes: []domain.ScenarioChange{tc.change}}); !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestScenarioService(t *testing.T) {
	const userID = 1
	repos := memory.NewCleanRepositories()
	depotSvc := NewDepotService(repos.DepotRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.TradeRepository(), NewStockService(repos.StockRepository(), repos.TradeRepository(), nil))
	svc := NewScenarioService(repos.UserRepository(), repos.WalletRepository(), repos.IncomeRepository(), repos.BillRepository(), repos.DebtRepository(), repos.PensionRepository(), repos.AssetRepository(), repos.TransactionRepository(), repos.TradeRepository(), depotSvc)
	svc.(*scenarioService).now = func() time.Time { return day(2026, time.December, 16) }

	repos.WalletRepository().SaveWallet(domain.Wallet{Name: "Cash", UserID: userID})
	repos.BudgetRepository().SaveBudget(domain.Budget{Name: "Food", UserID: userID})
	wallets, _ := repos.WalletRepository().FindWalletsByUser(userID)
	budgets, _ := repos.BudgetRepository().FindBudgetsByUser(userID)
	walletID, budgetID := wallets[0].ID, budgets[0].ID
	book := func(date time.Time, cents int, change func(*domain.Transaction)) int {
		t.Helper()
		tx := domain.Transaction{UserID: userID, WalletID: walletID, BudgetID: &budgetID, Date: date, Description: "x", AmountInCents: cents, Type: domain.Expense}
		if change != nil {
			change(&tx)
		}
		id, err := repos.TransactionRepository().SaveTransaction(tx)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	repos.BillRepository().SaveBill(domain.Bill{UserID: userID, WalletID: walletID, BudgetID: budgetID, AmountInCents: 120_000, Frequency: domain.FrequencyYearly, DueDay: 1, DueMonth: 3, NextDueDate: day(2027, time.March, 1)})
	book(day(2026, time.October, 1), 100_000, nil)
	book(day(2026, time.November, 30), 60_000, nil)
	book(day(2026, time.December, 5), 999_999, nil)                                                    // the month is not over
	book(day(2025, time.November, 30), 999_999, nil)                                                   // too long ago
	book(day(2026, time.November, 2), 999_999, func(t *domain.Transaction) { t.Type = domain.Income }) // no expense
	book(day(2026, time.November, 2), 999_999, func(t *domain.Transaction) { t.BudgetID = nil })       // a transfer
	tradeTx := book(day(2026, time.November, 3), 999_999, nil)                                         // a buy
	repos.DepotRepository().SaveDepot(domain.Depot{UserID: userID, Name: "D", WalletID: walletID, BudgetID: budgetID})
	depots, _ := repos.DepotRepository().FindDepotsByUser(userID)
	repos.TradeRepository().SaveTrade(domain.Trade{DepotID: depots[0].ID, WalletTransactionID: &tradeTx, Type: domain.TradeTypeBuy, Quantity: 1, TotalInCents: 999_999, Timestamp: day(2026, time.November, 3)})

	before := snapshot(t, repos, userID)
	c, err := svc.Compare(userID, domain.ScenarioRequest{Changes: []domain.ScenarioChange{{Type: domain.ScenarioOneOff, Date: day(2027, time.January, 1), AmountInCents: 500}}})
	if err != nil {
		t.Fatal(err)
	}
	want := domain.EverydaySpending{Months: 2, ExpensesInCents: 80_000, BillsInCents: 10_000, EstimateInCents: 70_000}
	if c.EverydaySpending != want {
		t.Errorf("everyday spending = %+v, want %+v", c.EverydaySpending, want)
	}
	if after := snapshot(t, repos, userID); after != before {
		t.Errorf("a scenario must not change anything: %v, was %v", after, before)
	}

	t.Run("another user's depot cannot be used", func(t *testing.T) {
		_, err := svc.Compare(2, domain.ScenarioRequest{Changes: []domain.ScenarioChange{{Type: domain.ScenarioTransfer, Date: day(2027, time.January, 1), AmountInCents: 500, DepotID: &depots[0].ID}}})
		if !errors.Is(err, domain.ErrInvalidScenarioTarget) {
			t.Errorf("got %v", err)
		}
	})
}

// snapshot is the wallet balance and the number of transactions.
func snapshot(t *testing.T, repos ports.Repositories, userID int) [2]int {
	t.Helper()
	wallets, err := repos.WalletRepository().FindWalletsByUser(userID)
	if err != nil {
		t.Fatal(err)
	}
	count, err := repos.TransactionRepository().GetTransactionCount(userID)
	if err != nil {
		t.Fatal(err)
	}
	return [2]int{wallets[0].BalanceCents, count}
}
