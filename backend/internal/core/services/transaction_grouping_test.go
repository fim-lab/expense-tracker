package services

import (
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestSearch_Grouped(t *testing.T) {
	today := day(2026, time.December, 23)

	// book saves a transaction on the fixture's wallet and returns its id.
	book := func(t *testing.T, f incomeFixture, date time.Time, description string, kind domain.TransactionType, budgetID int) int {
		t.Helper()
		id, err := f.repos.TransactionRepository().SaveTransaction(domain.Transaction{
			UserID: f.userID, WalletID: f.walletID, BudgetID: &budgetID,
			Date: date, Description: description, AmountInCents: 100, Type: kind,
		})
		if err != nil {
			t.Fatalf("booking %q failed: %v", description, err)
		}
		return id
	}
	search := func(t *testing.T, f incomeFixture, criteria domain.TransactionSearchCriteria) *domain.PaginatedTransactions {
		t.Helper()
		res, err := f.txSvc.Search(f.userID, criteria)
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		return res
	}
	expectIDs := func(t *testing.T, res *domain.PaginatedTransactions, want ...int) {
		t.Helper()
		got := []int{}
		for _, tx := range res.Transactions {
			got = append(got, tx.ID)
		}
		if len(got) != len(want) {
			t.Fatalf("expected transactions %v, got %v", want, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("expected transactions %v, got %v", want, got)
			}
		}
	}

	t.Run("an earned income is one line and is not split across pages", func(t *testing.T) {
		f := newIncomeFixture(t, today)
		older := book(t, f, day(2026, time.December, 1), "Rent", domain.Expense, f.livingID)
		income := f.mustCreate(t, f.salary(23))
		if _, err := f.incomeSvc.EarnIncome(f.userID, income.ID); err != nil {
			t.Fatalf("EarnIncome failed: %v", err)
		}
		newest := book(t, f, day(2026, time.December, 24), "Presents", domain.Expense, f.livingID)

		first := search(t, f, domain.TransactionSearchCriteria{Grouped: true, Page: 1, PageSize: 2})
		if len(first.Transactions) != 3 || first.Transactions[0].ID != newest {
			t.Fatalf("expected the newest expense and both shares, got %+v", first.Transactions)
		}
		if first.Transactions[0].GroupID != nil {
			t.Error("expected a line of its own to have no group")
		}
		a, b := first.Transactions[1], first.Transactions[2]
		if a.GroupID == nil || b.GroupID == nil || *a.GroupID != *b.GroupID {
			t.Errorf("expected both shares in one group, got %v and %v", a.GroupID, b.GroupID)
		}
		if first.Total != 4 || first.Lines != 3 {
			t.Errorf("expected 4 transactions on 3 lines, got %d on %d", first.Total, first.Lines)
		}
		expectIDs(t, search(t, f, domain.TransactionSearchCriteria{Grouped: true, Page: 2, PageSize: 2}), older)
		expectIDs(t, search(t, f, domain.TransactionSearchCriteria{Grouped: true, Page: 3, PageSize: 2}))
	})

	t.Run("a booking in between does not break the group", func(t *testing.T) {
		f := newIncomeFixture(t, today)
		one := book(t, f, today, "Salary", domain.Income, f.livingID)
		between := book(t, f, today, "Groceries", domain.Expense, f.livingID)
		two := book(t, f, today, "Salary", domain.Income, f.carID)
		expectIDs(t, search(t, f, domain.TransactionSearchCriteria{Grouped: true}), two, one, between)
	})

	t.Run("expenses and incomes that differ stay on their own", func(t *testing.T) {
		f := newIncomeFixture(t, today)
		book(t, f, today, "Rewe", domain.Expense, f.livingID)
		book(t, f, today, "Rewe", domain.Expense, f.livingID)
		book(t, f, today, "Rewe", domain.Income, f.livingID)
		book(t, f, today, "Refund", domain.Income, f.livingID)
		book(t, f, day(2026, time.December, 22), "Refund", domain.Income, f.livingID)
		if err := f.repos.WalletRepository().SaveWallet(domain.Wallet{ID: 9, UserID: f.userID, Name: "Cash"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.repos.TransactionRepository().SaveTransaction(domain.Transaction{
			UserID: f.userID, WalletID: 9, Date: today, Description: "Refund", AmountInCents: 100, Type: domain.Income,
		}); err != nil {
			t.Fatal(err)
		}
		res := search(t, f, domain.TransactionSearchCriteria{Grouped: true})
		if res.Lines != 6 {
			t.Errorf("expected 6 lines, got %d", res.Lines)
		}
		for _, tx := range res.Transactions {
			if tx.GroupID != nil {
				t.Errorf("expected %q (%d) to have no group", tx.Description, tx.ID)
			}
		}
	})

	t.Run("a filter that leaves one share shows it as a plain line", func(t *testing.T) {
		f := newIncomeFixture(t, today)
		book(t, f, today, "Salary", domain.Income, f.livingID)
		car := book(t, f, today, "Salary", domain.Income, f.carID)
		res := search(t, f, domain.TransactionSearchCriteria{Grouped: true, BudgetID: &f.carID})
		expectIDs(t, res, car)
		if res.Transactions[0].GroupID != nil || res.Lines != 1 {
			t.Errorf("expected a single plain line, got %+v", res)
		}
	})

	t.Run("without grouping pages count transactions", func(t *testing.T) {
		f := newIncomeFixture(t, today)
		book(t, f, today, "Salary", domain.Income, f.livingID)
		car := book(t, f, today, "Salary", domain.Income, f.carID)
		res := search(t, f, domain.TransactionSearchCriteria{PageSize: 1})
		expectIDs(t, res, car)
		if res.Transactions[0].GroupID != nil || res.Total != 2 || res.Lines != 2 {
			t.Errorf("expected ungrouped paging, got %+v", res)
		}
	})
}
