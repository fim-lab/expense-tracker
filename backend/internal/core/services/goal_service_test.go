package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type goalFixture struct {
	repos     ports.Repositories
	goalSvc   ports.GoalService
	txSvc     ports.TransactionService
	incomeSvc ports.IncomeService
	tagSvc    ports.TagService
	walletID  int
	budgetID  int
	// the other user's budget
	foreignBudgetID int
}

const goalUser = 1

func newGoalFixture(t *testing.T) goalFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()
	seed := []error{
		repos.WalletRepository().SaveWallet(domain.Wallet{ID: 101, UserID: goalUser, Name: "Giro"}),
		repos.BudgetRepository().SaveBudget(domain.Budget{ID: 102, UserID: goalUser, Name: "Living", LimitCents: 100000, BalanceCents: 50000}),
		repos.BudgetRepository().SaveBudget(domain.Budget{ID: 103, UserID: 2, Name: "Other", LimitCents: 100000, BalanceCents: 50000}),
	}
	if err := errors.Join(seed...); err != nil {
		t.Fatalf("could not seed: %v", err)
	}
	txSvc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())
	return goalFixture{
		repos:           repos,
		goalSvc:         NewGoalService(repos.GoalRepository(), repos.BudgetRepository(), repos.IncomeRepository(), repos.TagRepository()),
		txSvc:           txSvc,
		incomeSvc:       NewIncomeService(repos.IncomeRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.GoalRepository(), txSvc),
		tagSvc:          NewTagService(repos.TagRepository(), repos.TransactionRepository()),
		walletID:        101,
		budgetID:        102,
		foreignBudgetID: 103,
	}
}

func (f goalFixture) createGoal(t *testing.T, name string) domain.Goal {
	t.Helper()
	g, err := f.goalSvc.CreateGoal(goalUser, domain.Goal{Name: name, TargetCents: 100000})
	if err != nil {
		t.Fatalf("could not create goal: %v", err)
	}
	return g
}

func (f goalFixture) balances(t *testing.T, goalID int) (budget, goal int) {
	t.Helper()
	b, err := f.repos.BudgetRepository().GetBudgetByID(f.budgetID)
	if err != nil {
		t.Fatal(err)
	}
	g, err := f.goalSvc.GetGoal(goalUser, goalID)
	if err != nil {
		t.Fatal(err)
	}
	return b.BalanceCents, g.BalanceCents
}

func budgetEnvelope(id int) domain.Envelope {
	return domain.Envelope{Kind: domain.EnvelopeBudget, ID: id}
}
func goalEnvelope(id int) domain.Envelope { return domain.Envelope{Kind: domain.EnvelopeGoal, ID: id} }

func TestGoalService(t *testing.T) {
	t.Run("a new goal starts empty, whatever balance it is sent with", func(t *testing.T) {
		f := newGoalFixture(t)
		g, err := f.goalSvc.CreateGoal(goalUser, domain.Goal{Name: "  Bike ", TargetCents: 120000, BalanceCents: 99999})
		if err != nil {
			t.Fatal(err)
		}
		if g.BalanceCents != 0 || g.Name != "Bike" || g.Color != domain.DefaultGoalColor || !g.CanDelete {
			t.Errorf("unexpected goal %+v", g)
		}
	})

	t.Run("validation", func(t *testing.T) {
		f := newGoalFixture(t)
		cases := map[string]struct {
			goal domain.Goal
			want error
		}{
			"no name":     {domain.Goal{TargetCents: 100}, domain.ErrMissingGoalName},
			"no target":   {domain.Goal{Name: "x"}, domain.ErrInvalidAmount},
			"bad color":   {domain.Goal{Name: "x", TargetCents: 100, Color: "red"}, domain.ErrInvalidGoalColor},
			"foreign tag": {domain.Goal{Name: "x", TargetCents: 100, TagIDs: []int{999}}, domain.ErrTagNotFound},
		}
		for name, c := range cases {
			if _, err := f.goalSvc.CreateGoal(goalUser, c.goal); !errors.Is(err, c.want) {
				t.Errorf("%s: got %v, want %v", name, err, c.want)
			}
		}
	})

	t.Run("the target date is pinned to noon UTC and goals with one come first", func(t *testing.T) {
		f := newGoalFixture(t)
		late := time.Date(2027, 5, 1, 23, 30, 0, 0, time.UTC)
		early := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, g := range []domain.Goal{
			{Name: "Anytime", TargetCents: 100},
			{Name: "Late", TargetCents: 100, TargetDate: &late},
			{Name: "Early", TargetCents: 100, TargetDate: &early},
		} {
			if _, err := f.goalSvc.CreateGoal(goalUser, g); err != nil {
				t.Fatal(err)
			}
		}
		goals, err := f.goalSvc.GetGoals(goalUser)
		if err != nil {
			t.Fatal(err)
		}
		if len(goals) != 3 || goals[0].Name != "Early" || goals[1].Name != "Late" || goals[2].Name != "Anytime" {
			t.Fatalf("wrong order: %+v", goals)
		}
		if got := *goals[1].TargetDate; !got.Equal(domain.CalendarDate(2027, time.May, 1)) {
			t.Errorf("target date not pinned: %v", got)
		}
	})

	t.Run("transfers move money between budget and goal in both directions", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		if err := f.goalSvc.Transfer(goalUser, budgetEnvelope(f.budgetID), goalEnvelope(g.ID), 20000); err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 30000 || gb != 20000 {
			t.Fatalf("after budget→goal: budget %d, goal %d", b, gb)
		}
		if err := f.goalSvc.Transfer(goalUser, goalEnvelope(g.ID), budgetEnvelope(f.budgetID), 5000); err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 35000 || gb != 15000 {
			t.Fatalf("after goal→budget: budget %d, goal %d", b, gb)
		}
	})

	t.Run("transfers between two goals", func(t *testing.T) {
		f := newGoalFixture(t)
		a, b := f.createGoal(t, "A"), f.createGoal(t, "B")
		if err := f.goalSvc.Transfer(goalUser, budgetEnvelope(f.budgetID), goalEnvelope(a.ID), 1000); err != nil {
			t.Fatal(err)
		}
		if err := f.goalSvc.Transfer(goalUser, goalEnvelope(a.ID), goalEnvelope(b.ID), 400); err != nil {
			t.Fatal(err)
		}
		_, ga := f.balances(t, a.ID)
		_, gb := f.balances(t, b.ID)
		if ga != 600 || gb != 400 {
			t.Errorf("goal balances %d / %d", ga, gb)
		}
	})

	t.Run("refused transfers change nothing", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		cases := map[string]struct {
			from, to domain.Envelope
			amount   int
			want     error
		}{
			"foreign budget": {budgetEnvelope(f.foreignBudgetID), goalEnvelope(g.ID), 100, domain.ErrBudgetNotFound},
			"missing goal":   {budgetEnvelope(f.budgetID), goalEnvelope(9999), 100, domain.ErrGoalNotFound},
			"same goal":      {goalEnvelope(g.ID), goalEnvelope(g.ID), 100, domain.ErrSameEnvelopeTransfer},
			"zero amount":    {budgetEnvelope(f.budgetID), goalEnvelope(g.ID), 0, domain.ErrInvalidAmount},
			"unknown kind":   {domain.Envelope{Kind: "WALLET", ID: f.walletID}, goalEnvelope(g.ID), 100, domain.ErrInvalidEnvelope},
		}
		for name, c := range cases {
			if err := f.goalSvc.Transfer(goalUser, c.from, c.to, c.amount); !errors.Is(err, c.want) {
				t.Errorf("%s: got %v, want %v", name, err, c.want)
			}
		}
		if b, gb := f.balances(t, g.ID); b != 50000 || gb != 0 {
			t.Errorf("balances changed: budget %d, goal %d", b, gb)
		}
		other, _ := f.repos.BudgetRepository().GetBudgetByID(f.foreignBudgetID)
		if other.BalanceCents != 50000 {
			t.Errorf("foreign budget changed: %d", other.BalanceCents)
		}
	})

	t.Run("another user's goal is not found", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		if _, err := f.goalSvc.GetGoal(2, g.ID); !errors.Is(err, domain.ErrGoalNotFound) {
			t.Errorf("get: %v", err)
		}
		if _, err := f.goalSvc.UpdateGoal(2, domain.Goal{ID: g.ID, Name: "x", TargetCents: 1}); !errors.Is(err, domain.ErrGoalNotFound) {
			t.Errorf("update: %v", err)
		}
		if err := f.goalSvc.DeleteGoal(2, g.ID); !errors.Is(err, domain.ErrGoalNotFound) {
			t.Errorf("delete: %v", err)
		}
		if err := f.goalSvc.Transfer(2, budgetEnvelope(f.foreignBudgetID), goalEnvelope(g.ID), 1); !errors.Is(err, domain.ErrGoalNotFound) {
			t.Errorf("transfer: %v", err)
		}
	})

	t.Run("an update keeps the balance", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		if err := f.goalSvc.Transfer(goalUser, budgetEnvelope(f.budgetID), goalEnvelope(g.ID), 700); err != nil {
			t.Fatal(err)
		}
		updated, err := f.goalSvc.UpdateGoal(goalUser, domain.Goal{ID: g.ID, Name: "E-Bike", TargetCents: 300000, BalanceCents: 1})
		if err != nil {
			t.Fatal(err)
		}
		if updated.BalanceCents != 700 || updated.Name != "E-Bike" || updated.TargetCents != 300000 {
			t.Errorf("unexpected %+v", updated)
		}
	})

	t.Run("transactions on a goal move its balance and the wallet's, not a budget's", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		goalID := g.ID
		id, err := f.txSvc.CreateTransaction(goalUser, domain.Transaction{
			Date: time.Now(), WalletID: f.walletID, GoalID: &goalID, Description: "Bonus", AmountInCents: 3000, Type: domain.Income,
		})
		if err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 50000 || gb != 3000 {
			t.Fatalf("after income: budget %d, goal %d", b, gb)
		}

		tx, _ := f.txSvc.GetTransactionByID(goalUser, id)
		tx.AmountInCents = 1000
		tx.Type = domain.Expense
		if err := f.txSvc.UpdateTransaction(goalUser, tx); err != nil {
			t.Fatal(err)
		}
		if _, gb := f.balances(t, g.ID); gb != -1000 {
			t.Fatalf("after update: goal %d", gb)
		}

		// Moving it to the budget takes it off the goal.
		budgetID := f.budgetID
		tx.GoalID = nil
		tx.BudgetID = &budgetID
		if err := f.txSvc.UpdateTransaction(goalUser, tx); err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 49000 || gb != 0 {
			t.Fatalf("after move to budget: budget %d, goal %d", b, gb)
		}

		tx.BudgetID = nil
		tx.GoalID = &goalID
		if err := f.txSvc.UpdateTransaction(goalUser, tx); err != nil {
			t.Fatal(err)
		}
		if err := f.txSvc.DeleteTransaction(goalUser, id); err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 50000 || gb != 0 {
			t.Fatalf("after delete: budget %d, goal %d", b, gb)
		}
		w, _ := f.repos.WalletRepository().GetWalletByID(f.walletID)
		if w.BalanceCents != 0 {
			t.Errorf("wallet balance %d", w.BalanceCents)
		}
	})

	t.Run("search filters by goal and names it", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		goalID, budgetID := g.ID, f.budgetID
		for _, tx := range []domain.Transaction{
			{Date: time.Now(), WalletID: f.walletID, GoalID: &goalID, Description: "to goal", AmountInCents: 1, Type: domain.Income},
			{Date: time.Now(), WalletID: f.walletID, BudgetID: &budgetID, Description: "to budget", AmountInCents: 1, Type: domain.Income},
		} {
			if _, err := f.txSvc.CreateTransaction(goalUser, tx); err != nil {
				t.Fatal(err)
			}
		}
		res, err := f.txSvc.Search(goalUser, domain.TransactionSearchCriteria{GoalID: &goalID})
		if err != nil {
			t.Fatal(err)
		}
		if res.Total != 1 || res.Transactions[0].GoalName != "Bike" || res.Transactions[0].BudgetName != "" {
			t.Errorf("unexpected %+v", res)
		}
	})

	t.Run("a transaction cannot be on a budget and a goal, nor on another user's goal", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		goalID, budgetID := g.ID, f.budgetID
		_, err := f.txSvc.CreateTransaction(goalUser, domain.Transaction{
			Date: time.Now(), WalletID: f.walletID, BudgetID: &budgetID, GoalID: &goalID, Description: "x", AmountInCents: 1, Type: domain.Income,
		})
		if !errors.Is(err, domain.ErrBudgetAndGoal) {
			t.Errorf("both: %v", err)
		}
		if err := f.repos.WalletRepository().SaveWallet(domain.Wallet{ID: 200, UserID: 2, Name: "Theirs"}); err != nil {
			t.Fatal(err)
		}
		_, err = f.txSvc.CreateTransaction(2, domain.Transaction{
			Date: time.Now(), WalletID: 200, GoalID: &goalID, Description: "x", AmountInCents: 1, Type: domain.Income,
		})
		if !errors.Is(err, domain.ErrGoalNotFound) {
			t.Errorf("foreign goal: %v", err)
		}
	})

	t.Run("an income share can pay into a goal", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		income, err := f.incomeSvc.CreateIncome(goalUser, domain.RecurringIncome{
			Description: "Salary", AmountInCents: 100000, Frequency: domain.FrequencyMonthly, DueDay: 1, WalletID: f.walletID,
			Shares: []domain.IncomeShare{
				{BudgetID: f.budgetID, AmountInCents: 80000},
				{GoalID: g.ID, AmountInCents: 20000},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.incomeSvc.EarnIncome(goalUser, income.ID); err != nil {
			t.Fatal(err)
		}
		if b, gb := f.balances(t, g.ID); b != 130000 || gb != 20000 {
			t.Errorf("after earning: budget %d, goal %d", b, gb)
		}

		// While the income pays into it, the goal cannot be deleted.
		got, _ := f.goalSvc.GetGoal(goalUser, g.ID)
		if got.CanDelete {
			t.Error("CanDelete should be false")
		}
	})

	t.Run("income shares must name exactly one budget or goal, once", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		base := domain.RecurringIncome{Description: "Salary", AmountInCents: 100, Frequency: domain.FrequencyMonthly, DueDay: 1, WalletID: f.walletID}
		cases := map[string]struct {
			shares []domain.IncomeShare
			want   error
		}{
			"both":         {[]domain.IncomeShare{{BudgetID: f.budgetID, GoalID: g.ID, AmountInCents: 100}}, domain.ErrInvalidIncomeShare},
			"neither":      {[]domain.IncomeShare{{AmountInCents: 100}}, domain.ErrInvalidIncomeShare},
			"goal twice":   {[]domain.IncomeShare{{GoalID: g.ID, AmountInCents: 50}, {GoalID: g.ID, AmountInCents: 50}}, domain.ErrDuplicateIncomeShare},
			"missing goal": {[]domain.IncomeShare{{GoalID: 9999, AmountInCents: 100}}, domain.ErrGoalNotFound},
		}
		for name, c := range cases {
			i := base
			i.Shares = c.shares
			if _, err := f.incomeSvc.CreateIncome(goalUser, i); !errors.Is(err, c.want) {
				t.Errorf("%s: got %v, want %v", name, err, c.want)
			}
		}
		// A budget and a goal with the same id are different targets.
		i := base
		i.Shares = []domain.IncomeShare{{BudgetID: f.budgetID, AmountInCents: 50}, {GoalID: g.ID, AmountInCents: 50}}
		if _, err := f.incomeSvc.CreateIncome(goalUser, i); err != nil {
			t.Errorf("budget and goal share: %v", err)
		}
	})

	t.Run("delete is refused while the goal holds money or an income pays into it", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		if err := f.goalSvc.Transfer(goalUser, budgetEnvelope(f.budgetID), goalEnvelope(g.ID), 100); err != nil {
			t.Fatal(err)
		}
		if err := f.goalSvc.DeleteGoal(goalUser, g.ID); !errors.Is(err, domain.ErrGoalNotEmpty) {
			t.Errorf("with money: %v", err)
		}
		if err := f.goalSvc.Transfer(goalUser, goalEnvelope(g.ID), budgetEnvelope(f.budgetID), 100); err != nil {
			t.Fatal(err)
		}
		if _, err := f.incomeSvc.CreateIncome(goalUser, domain.RecurringIncome{
			Description: "Salary", AmountInCents: 100, Frequency: domain.FrequencyMonthly, DueDay: 1, WalletID: f.walletID,
			Shares: []domain.IncomeShare{{GoalID: g.ID, AmountInCents: 100}},
		}); err != nil {
			t.Fatal(err)
		}
		if err := f.goalSvc.DeleteGoal(goalUser, g.ID); !errors.Is(err, domain.ErrUsedByIncome) {
			t.Errorf("with income: %v", err)
		}
	})

	t.Run("deleting a spent goal keeps its transactions on the wallet", func(t *testing.T) {
		f := newGoalFixture(t)
		g := f.createGoal(t, "Bike")
		goalID := g.ID
		if err := f.goalSvc.Transfer(goalUser, budgetEnvelope(f.budgetID), goalEnvelope(g.ID), 500); err != nil {
			t.Fatal(err)
		}
		id, err := f.txSvc.CreateTransaction(goalUser, domain.Transaction{
			Date: time.Now(), WalletID: f.walletID, GoalID: &goalID, Description: "Bike shop", AmountInCents: 500, Type: domain.Expense,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := f.goalSvc.DeleteGoal(goalUser, g.ID); err != nil {
			t.Fatal(err)
		}
		tx, err := f.txSvc.GetTransactionByID(goalUser, id)
		if err != nil {
			t.Fatal(err)
		}
		if tx.GoalID != nil {
			t.Errorf("transaction still on the goal: %v", *tx.GoalID)
		}
		// Deleting the transaction afterwards must not fail on the gone goal.
		if err := f.txSvc.DeleteTransaction(goalUser, id); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("deleting a tag removes it from goals", func(t *testing.T) {
		f := newGoalFixture(t)
		tag, err := f.tagSvc.CreateTag(goalUser, domain.Tag{Name: "Travel", Color: "#123456"})
		if err != nil {
			t.Fatal(err)
		}
		g, err := f.goalSvc.CreateGoal(goalUser, domain.Goal{Name: "Trip", TargetCents: 100, TagIDs: []int{tag.ID, tag.ID}})
		if err != nil {
			t.Fatal(err)
		}
		if len(g.TagIDs) != 1 {
			t.Fatalf("tags not deduplicated: %v", g.TagIDs)
		}
		if err := f.tagSvc.DeleteTag(goalUser, tag.ID); err != nil {
			t.Fatal(err)
		}
		got, _ := f.goalSvc.GetGoal(goalUser, g.ID)
		if len(got.TagIDs) != 0 {
			t.Errorf("tag still on goal: %v", got.TagIDs)
		}
	})
}
