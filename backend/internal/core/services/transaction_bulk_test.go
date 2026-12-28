package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestTransactionService_BulkUpdate(t *testing.T) {
	const goalID, otherBudgetID, foreignBudgetID, foreignWalletID = 30, 21, 22, 900

	setup := func(t *testing.T) sharedFixture {
		t.Helper()
		f := newSharedFixture(t)
		for _, b := range []domain.Budget{
			{ID: otherBudgetID, UserID: f.userID, Name: "Auto"},
			{ID: foreignBudgetID, UserID: 2, Name: "Foreign"},
		} {
			if err := f.repos.BudgetRepository().SaveBudget(b); err != nil {
				t.Fatalf("could not seed budget: %v", err)
			}
		}
		if err := f.repos.WalletRepository().SaveWallet(domain.Wallet{ID: foreignWalletID, UserID: 2, Name: "Foreign"}); err != nil {
			t.Fatalf("could not seed wallet: %v", err)
		}
		return f
	}
	plain := func(f sharedFixture, amount int, typ domain.TransactionType) domain.Transaction {
		return domain.Transaction{Date: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC), Description: "x", Type: typ, WalletID: f.walletA, BudgetID: &f.budgetID, AmountInCents: amount}
	}
	budgetOf := func(t *testing.T, f sharedFixture, id int) domain.Budget {
		t.Helper()
		b, err := f.repos.BudgetRepository().GetBudgetByID(id)
		if err != nil {
			t.Fatalf("could not load budget: %v", err)
		}
		return b
	}

	t.Run("moves budget and wallet with their balances and keeps the rest", func(t *testing.T) {
		f := setup(t)
		beforeA, beforeB := f.balance(t, f.walletA), f.balance(t, f.walletB)
		a := f.mustBook(t, plain(f, 1000, domain.Expense))
		b := f.mustBook(t, plain(f, 300, domain.Income))

		budget, wallet := otherBudgetID, f.walletB
		err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID, b.ID, a.ID}, BudgetID: &budget, WalletID: &wallet})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		f.check(t, beforeA, beforeB-700, 0, 4500)
		if got := budgetOf(t, f, otherBudgetID); got.BalanceCents != -700 || !got.Visible {
			t.Errorf("expected a visible budget with -700, got %+v", got)
		}
		got, _ := f.txSvc.GetTransactionByID(f.userID, a.ID)
		if got.AmountInCents != 1000 || got.Description != "x" || !got.Date.Equal(a.Date) {
			t.Errorf("expected the other fields to stay, got %+v", got)
		}
	})

	t.Run("a goal replaces the budget", func(t *testing.T) {
		f := setup(t)
		goal, err := f.repos.GoalRepository().SaveGoal(domain.Goal{ID: goalID, UserID: f.userID, Name: "Holiday"})
		if err != nil {
			t.Fatalf("could not seed goal: %v", err)
		}
		a := f.mustBook(t, plain(f, 1000, domain.Expense))
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, GoalID: &goal}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, _ := f.txSvc.GetTransactionByID(f.userID, a.ID)
		if got.BudgetID != nil || got.GoalID == nil || *got.GoalID != goal {
			t.Errorf("expected only the goal, got %+v", got)
		}
		if g, _ := f.repos.GoalRepository().GetGoalByID(goal); g.BalanceCents != -1000 {
			t.Errorf("expected goal balance -1000, got %d", g.BalanceCents)
		}
	})

	t.Run("a shared expense the other person paid stays off the wallet", func(t *testing.T) {
		f := setup(t)
		paidByMe := f.mustBook(t, f.expense(500, 500))
		paidByOther := f.mustBook(t, f.expense(500, -500))
		beforeA, beforeB := f.balance(t, f.walletA), f.balance(t, f.walletB)

		wallet := f.walletB
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{paidByMe.ID, paidByOther.ID}, WalletID: &wallet}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		f.check(t, beforeA+1000, beforeB-1000, -1000, 4500)
		if got, _ := f.txSvc.GetTransactionByID(f.userID, paidByOther.ID); got.WalletID != f.walletA {
			t.Errorf("expected the wallet to stay %d, got %d", f.walletA, got.WalletID)
		}
	})

	t.Run("changing only tags keeps a hidden budget hidden", func(t *testing.T) {
		f := setup(t)
		a := f.mustBook(t, plain(f, 1000, domain.Expense))
		if err := f.repos.BudgetRepository().SetBudgetVisibility(f.budgetID, false); err != nil {
			t.Fatalf("could not hide the budget: %v", err)
		}
		tag, err := f.repos.TagRepository().SaveTag(domain.Tag{UserID: f.userID, Name: "Fun", Color: "#22c55e"})
		if err != nil {
			t.Fatalf("could not seed tag: %v", err)
		}
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, AddTagIDs: []int{tag}}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := budgetOf(t, f, f.budgetID); got.Visible || got.BalanceCents != -1000 {
			t.Errorf("expected a hidden budget with -1000, got %+v", got)
		}
	})

	t.Run("refuses what is not the user's and changes nothing", func(t *testing.T) {
		f := setup(t)
		a := f.mustBook(t, plain(f, 1000, domain.Expense))
		own, foreignBudget, foreignWallet, goal := otherBudgetID, foreignBudgetID, foreignWalletID, goalID
		beforeA, beforeB := f.balance(t, f.walletA), f.balance(t, f.walletB)

		cases := []struct {
			userID int
			change domain.TransactionBulkChange
			want   error
		}{
			{f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, BudgetID: &foreignBudget}, domain.ErrBudgetNotFound},
			{f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, WalletID: &foreignWallet}, domain.ErrWalletNotFound},
			{f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, GoalID: &goal}, domain.ErrGoalNotFound},
			{f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, BudgetID: &own, GoalID: &goal}, domain.ErrBudgetAndGoal},
			{f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a.ID, 99999}, BudgetID: &own}, domain.ErrTransactionNotFound},
			{2, domain.TransactionBulkChange{TransactionIDs: []int{a.ID}, BudgetID: &foreignBudget}, domain.ErrTransactionNotFound},
		}
		for _, c := range cases {
			if err := f.txSvc.BulkUpdateTransactions(c.userID, c.change); !errors.Is(err, c.want) {
				t.Errorf("expected %v, got %v", c.want, err)
			}
		}
		f.check(t, beforeA, beforeB, -1000, 4500)
	})
}
