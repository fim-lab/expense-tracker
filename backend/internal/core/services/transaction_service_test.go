package services

import (
	"log"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

func TestTransactionOwnership(t *testing.T) {
	repos := memory.NewSeededRepositories()
	svc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())

	tx := domain.Transaction{
		UserID:        2,
		Description:   "Coffee",
		AmountInCents: 500,
		Date:          time.Now(),
	}
	repos.TransactionRepository().SaveTransaction(tx)

	t.Run("User 3 cannot delete User 2's transaction", func(t *testing.T) {
		tx, err := svc.GetTransactions(2, 2, 0)
		if err != nil {
			t.Errorf("expected saved transaction for testUser, got %v", err)
		}
		txId := tx[len(tx)-1].ID
		err = svc.DeleteTransaction(3, txId)
		if err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("User 2 can delete their own transaction", func(t *testing.T) {
		tx, err := svc.GetTransactions(2, 2, 0)
		if err != nil {
			t.Errorf("expected saved transaction for testUser, got %v", err)
		}
		txId := tx[len(tx)-1].ID
		err = svc.DeleteTransaction(2, txId)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})
}

func TestGetTransactions_PaginationAndMapping(t *testing.T) {
	repos := memory.NewSeededRepositories()
	svc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())

	testUsername := "testuser"
	repos.UserRepository().SaveUser(domain.User{Username: testUsername, PasswordHash: "#"})
	testUser, err := repos.UserRepository().GetUserByUsername(testUsername)
	if err != nil {
		log.Fatal("Could not save test User.")
	}

	repos.BudgetRepository().SaveBudget(domain.Budget{Name: "Food", UserID: testUser.ID})
	repos.WalletRepository().SaveWallet(domain.Wallet{Name: "Cash", UserID: testUser.ID})
	testBudget, err := repos.BudgetRepository().FindBudgetsByUser(testUser.ID)
	if err != nil {
		return
	}
	testWallet, err := repos.WalletRepository().FindWalletsByUser(testUser.ID)
	if err != nil {
		return
	}

	now := time.Now()
	txs := []domain.Transaction{
		{Date: now.Add(-3 * time.Hour), BudgetID: &testBudget[0].ID, WalletID: testWallet[0].ID, Description: "Older", UserID: testUser.ID},
		{Date: now.Add(-1 * time.Hour), BudgetID: &testBudget[0].ID, WalletID: testWallet[0].ID, Description: "Middle", UserID: testUser.ID},
		{Date: now, BudgetID: &testBudget[0].ID, WalletID: testWallet[0].ID, Description: "Newest", UserID: testUser.ID},
		{Date: now, BudgetID: &testBudget[0].ID, WalletID: testWallet[0].ID, Description: "Newest", UserID: 99},
	}
	for _, tx := range txs {
		repos.TransactionRepository().SaveTransaction(tx)
	}

	t.Run("Verify Sorting and DTO Mapping", func(t *testing.T) {
		results, err := svc.GetTransactions(testUser.ID, 1, 0)
		if err != nil {
			t.Fatalf("Failed to get transactions: %v", err)
		}

		if len(results) != 1 {
			t.Fatalf("Expected 1 result, got %d", len(results))
		}

		if results[0].Description != "Newest" {
			t.Errorf("Expected 'Newest' transaction, got %s", results[0].Description)
		}

		if results[0].BudgetName != "Food" {
			t.Errorf("Expected BudgetName 'Food', got '%s'", results[0].BudgetName)
		}
		if results[0].WalletName != "Cash" {
			t.Errorf("Expected WalletName 'Cash', got '%s'", results[0].WalletName)
		}
	})

	t.Run("Verify Pagination Offset", func(t *testing.T) {
		results, err := svc.GetTransactions(testUser.ID, 2, 1)
		if err != nil {
			t.Fatalf("Failed to get transactions: %v", err)
		}

		if len(results) != 2 {
			t.Fatalf("Expected 1 result, got %d", len(results))
		}

		if results[0].Description != "Middle" {
			t.Errorf("Expected 'Middle' transaction at offset 1, got %s", results[0].Description)
		}
	})

	t.Run("Verify Out of Bounds Offset", func(t *testing.T) {
		results, err := svc.GetTransactions(testUser.ID, 10, 100)
		if err != nil {
			t.Fatalf("Failed: %v", err)
		}
		if len(results) != 0 {
			t.Errorf("Expected 0 results for huge offset, got %d", len(results))
		}
	})

	t.Run("Verify total count of transactions", func(t *testing.T) {
		results, err := svc.GetTransactionCount(testUser.ID)
		if err != nil {
			t.Fatalf("Failed: %v", err)
		}
		if results != 3 {
			t.Errorf("Expected 3 transactions for testUser, got %d", results)
		}
	})
}

func TestSaveTransaction_RevivesHiddenBudget(t *testing.T) {
	repos := memory.NewCleanRepositories()
	budgetSvc := NewBudgetService(repos.BudgetRepository(), repos.TransactionRepository(), repos.IncomeRepository())

	userID := 1
	budgetSvc.CreateBudget(userID, domain.Budget{Name: "Groceries", LimitCents: 10000})
	budgets, _ := repos.BudgetRepository().FindBudgetsByUser(userID)
	budget := budgets[0]

	if err := budgetSvc.SetBudgetVisibility(userID, budget.ID, false); err != nil {
		t.Fatalf("Expected no error hiding budget, got %v", err)
	}

	_, err := repos.TransactionRepository().SaveTransaction(domain.Transaction{
		UserID:        userID,
		BudgetID:      &budget.ID,
		AmountInCents: 500,
		Description:   "Groceries run",
		Date:          time.Now(),
		Type:          domain.Expense,
	})
	if err != nil {
		t.Fatalf("Expected no error saving transaction, got %v", err)
	}

	fetched, err := budgetSvc.GetBudget(userID, budget.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !fetched.Visible {
		t.Errorf("Expected budget to be revived (visible) after new transaction, still hidden")
	}
}

// ownershipFixture holds two users, each with one wallet and one budget.
type ownershipFixture struct {
	repos                        ports.Repositories
	svc                          ports.TransactionService
	userID                       int
	walletID, budgetID           int // owned by userID
	otherWalletID, otherBudgetID int // owned by another user
}

func newOwnershipFixture(t *testing.T) ownershipFixture {
	t.Helper()
	const userID, otherUserID = 1, 2
	repos := memory.NewCleanRepositories()
	f := ownershipFixture{
		repos:  repos,
		svc:    NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository()),
		userID: userID,
	}
	f.walletID, f.budgetID = addWalletAndBudget(t, repos, userID)
	f.otherWalletID, f.otherBudgetID = addWalletAndBudget(t, repos, otherUserID)
	return f
}

func addWalletAndBudget(t *testing.T, repos ports.Repositories, userID int) (walletID, budgetID int) {
	t.Helper()
	repos.WalletRepository().SaveWallet(domain.Wallet{Name: "Cash", UserID: userID})
	repos.BudgetRepository().SaveBudget(domain.Budget{Name: "Food", UserID: userID})
	wallets, _ := repos.WalletRepository().FindWalletsByUser(userID)
	budgets, _ := repos.BudgetRepository().FindBudgetsByUser(userID)
	if len(wallets) != 1 || len(budgets) != 1 {
		t.Fatalf("setup for user %d: got %d wallets and %d budgets", userID, len(wallets), len(budgets))
	}
	return wallets[0].ID, budgets[0].ID
}

func (f ownershipFixture) tx(walletID, budgetID int) domain.Transaction {
	return domain.Transaction{
		WalletID:      walletID,
		BudgetID:      &budgetID,
		Description:   "Coffee",
		AmountInCents: 500,
		Date:          time.Now(),
		Type:          domain.Expense,
	}
}

// balances returns the balances of the user's own wallet and budget, then the
// other user's wallet and budget.
func (f ownershipFixture) balances(t *testing.T) [4]int {
	t.Helper()
	var out [4]int
	for i, id := range []int{f.walletID, f.otherWalletID} {
		w, err := f.repos.WalletRepository().GetWalletByID(id)
		if err != nil {
			t.Fatalf("get wallet %d: %v", id, err)
		}
		out[i*2] = w.BalanceCents
	}
	for i, id := range []int{f.budgetID, f.otherBudgetID} {
		b, err := f.repos.BudgetRepository().GetBudgetByID(id)
		if err != nil {
			t.Fatalf("get budget %d: %v", id, err)
		}
		out[i*2+1] = b.BalanceCents
	}
	return out
}

func (f ownershipFixture) count(t *testing.T, userID int) int {
	t.Helper()
	n, err := f.repos.TransactionRepository().GetTransactionCount(userID)
	if err != nil {
		t.Fatalf("count transactions: %v", err)
	}
	return n
}

func TestTransactionWalletAndBudgetOwnership(t *testing.T) {
	createCases := []struct {
		name    string
		tx      func(f ownershipFixture) domain.Transaction
		wantErr error
	}{
		{"Create with another user's wallet is rejected",
			func(f ownershipFixture) domain.Transaction { return f.tx(f.otherWalletID, f.budgetID) },
			domain.ErrWalletNotFound},
		{"Create with another user's budget is rejected",
			func(f ownershipFixture) domain.Transaction { return f.tx(f.walletID, f.otherBudgetID) },
			domain.ErrBudgetNotFound},
		{"Create with a missing wallet is rejected",
			func(f ownershipFixture) domain.Transaction { return f.tx(9999, f.budgetID) },
			domain.ErrWalletNotFound},
	}
	for _, c := range createCases {
		t.Run(c.name, func(t *testing.T) {
			f := newOwnershipFixture(t)
			if _, err := f.svc.CreateTransaction(f.userID, c.tx(f)); err != c.wantErr {
				t.Fatalf("expected %v, got %v", c.wantErr, err)
			}
			if n := f.count(t, f.userID); n != 0 {
				t.Errorf("expected no transaction written, got %d", n)
			}
			if got := f.balances(t); got != [4]int{} {
				t.Errorf("expected all balances untouched, got %v", got)
			}
		})
	}

	t.Run("Create with own wallet and budget succeeds", func(t *testing.T) {
		f := newOwnershipFixture(t)
		if _, err := f.svc.CreateTransaction(f.userID, f.tx(f.walletID, f.budgetID)); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if got := f.balances(t); got != [4]int{-500, -500, 0, 0} {
			t.Errorf("expected only own wallet and budget at -500, got %v", got)
		}
	})

	updateCases := []struct {
		name    string
		change  func(f ownershipFixture, tx *domain.Transaction)
		wantErr error
	}{
		{"Update to another user's wallet is rejected",
			func(f ownershipFixture, tx *domain.Transaction) { tx.WalletID = f.otherWalletID },
			domain.ErrWalletNotFound},
		{"Update to another user's budget is rejected",
			func(f ownershipFixture, tx *domain.Transaction) { tx.BudgetID = &f.otherBudgetID },
			domain.ErrBudgetNotFound},
	}
	for _, c := range updateCases {
		t.Run(c.name, func(t *testing.T) {
			f := newOwnershipFixture(t)
			id, err := f.svc.CreateTransaction(f.userID, f.tx(f.walletID, f.budgetID))
			if err != nil {
				t.Fatalf("create own transaction: %v", err)
			}
			before, err := f.repos.TransactionRepository().GetTransactionByID(id)
			if err != nil {
				t.Fatalf("get transaction: %v", err)
			}
			balancesBefore := f.balances(t)

			changed := before
			changed.AmountInCents = 900
			c.change(f, &changed)
			if err := f.svc.UpdateTransaction(f.userID, changed); err != c.wantErr {
				t.Fatalf("expected %v, got %v", c.wantErr, err)
			}

			after, err := f.repos.TransactionRepository().GetTransactionByID(id)
			if err != nil {
				t.Fatalf("get transaction: %v", err)
			}
			if after.WalletID != f.walletID || after.BudgetID == nil || *after.BudgetID != f.budgetID || after.AmountInCents != 500 {
				t.Errorf("expected transaction unchanged, got wallet %d, budget %v, amount %d", after.WalletID, after.BudgetID, after.AmountInCents)
			}
			if got := f.balances(t); got != balancesBefore {
				t.Errorf("expected balances %v unchanged, got %v", balancesBefore, got)
			}
		})
	}
}
