package services

import (
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestBudgetInsights(t *testing.T) {
	const userID = 1
	repos := memory.NewCleanRepositories()
	svc := NewBudgetService(repos.BudgetRepository(), repos.TransactionRepository(), repos.IncomeRepository())
	txSvc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())

	repos.WalletRepository().SaveWallet(domain.Wallet{Name: "Cash", UserID: userID})
	wallets, _ := repos.WalletRepository().FindWalletsByUser(userID)
	walletID := wallets[0].ID

	id := func(name string) int {
		budgets, _ := svc.GetBudgets(userID)
		for _, b := range budgets {
			if b.Name == name {
				return b.ID
			}
		}
		t.Fatalf("budget %q not found", name)
		return 0
	}
	svc.CreateBudget(userID, domain.Budget{Name: "Shared", LimitCents: 1000})
	parent := id("Shared")
	svc.CreateBudget(userID, domain.Budget{Name: "Rent", LimitCents: 50000, ParentID: &parent})
	svc.CreateBudget(userID, domain.Budget{Name: "Other", LimitCents: 7000})
	rent, other := id("Rent"), id("Other")

	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC) }
	book := func(budgetID int, date time.Time, cents int, typ domain.TransactionType) {
		t.Helper()
		_, err := repos.TransactionRepository().SaveTransaction(domain.Transaction{
			UserID: userID, BudgetID: &budgetID, WalletID: walletID, Date: date,
			Description: "x", AmountInCents: cents, Type: typ,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	book(parent, day(2026, 10, 31), 1500, domain.Expense) // last day of a month
	book(rent, day(2026, 11, 1), 50000, domain.Expense)
	book(rent, day(2026, 12, 1), 50000, domain.Expense)
	book(parent, day(2026, 12, 2), 60000, domain.Income) // not spending
	book(other, day(2026, 12, 3), 999, domain.Expense)   // other budget

	now := day(2026, 12, 16)

	t.Run("Covers the budget and its sub-budgets", func(t *testing.T) {
		got, err := svc.GetBudgetInsights(userID, parent, now, 6)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if got.TransactionCount != 4 {
			t.Errorf("expected 4 transactions, got %d", got.TransactionCount)
		}
		if got.TotalSpentInCents != 101500 {
			t.Errorf("expected 101500 spent, got %d", got.TotalSpentInCents)
		}
		if got.FirstMonth == nil || *got.FirstMonth != "2026-10" {
			t.Errorf("expected first month 2026-10, got %v", got.FirstMonth)
		}
		// October to December: three months.
		if got.AveragePerMonthInCents != 101500/3 {
			t.Errorf("expected average %d, got %d", 101500/3, got.AveragePerMonthInCents)
		}
		if got.LimitCents != 51000 {
			t.Errorf("expected rolled-up limit 51000, got %d", got.LimitCents)
		}
		if len(got.Months) != 6 || got.Months[0].Month != "2026-07" || got.Months[5].Month != "2026-12" {
			t.Fatalf("unexpected months %+v", got.Months)
		}
		want := []int{0, 0, 0, 1500, 50000, 50000}
		for i, m := range got.Months {
			if m.SpentInCents != want[i] {
				t.Errorf("month %s: expected %d, got %d", m.Month, want[i], m.SpentInCents)
			}
		}
		if len(got.Recent) != 4 || got.Recent[0].Date != day(2026, 12, 2) {
			t.Errorf("expected 4 recent transactions newest first, got %+v", got.Recent)
		}
	})

	t.Run("A leaf covers only itself", func(t *testing.T) {
		got, _ := svc.GetBudgetInsights(userID, rent, now, 6)
		if got.TransactionCount != 2 || got.TotalSpentInCents != 100000 || got.LimitCents != 50000 {
			t.Errorf("unexpected leaf insights %+v", got)
		}
	})

	t.Run("The average covers only the requested months", func(t *testing.T) {
		got, err := svc.GetBudgetInsights(userID, parent, now, 2)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		// October is older than the two months, but still part of the total.
		if got.AveragePerMonthInCents != 50000 {
			t.Errorf("expected average 50000, got %d", got.AveragePerMonthInCents)
		}
		if got.TotalSpentInCents != 101500 || got.FirstMonth == nil || *got.FirstMonth != "2026-10" {
			t.Errorf("expected the total and first month to cover everything, got %+v", got)
		}
	})

	t.Run("Empty budget", func(t *testing.T) {
		svc.CreateBudget(userID, domain.Budget{Name: "Empty", LimitCents: 100})
		got, err := svc.GetBudgetInsights(userID, id("Empty"), now, 6)
		if err != nil || got.TransactionCount != 0 || got.FirstMonth != nil || got.AveragePerMonthInCents != 0 || len(got.Recent) != 0 {
			t.Errorf("unexpected empty insights %+v, %v", got, err)
		}
	})

	t.Run("Another user's budget is refused", func(t *testing.T) {
		if _, err := svc.GetBudgetInsights(2, parent, now, 6); err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("Transaction search on a parent includes its sub-budgets", func(t *testing.T) {
		res, err := txSvc.Search(userID, domain.TransactionSearchCriteria{BudgetID: &parent})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if res.Total != 4 {
			t.Errorf("expected 4 transactions, got %d", res.Total)
		}
		res, _ = txSvc.Search(userID, domain.TransactionSearchCriteria{BudgetID: &rent})
		if res.Total != 2 {
			t.Errorf("expected 2 transactions for the leaf, got %d", res.Total)
		}
	})
}
