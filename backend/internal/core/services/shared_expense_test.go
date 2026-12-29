package services

import (
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type sharedFixture struct {
	debtFixture
	txSvc    ports.TransactionService
	budgetID int
	debt     domain.Debt
}

// newSharedFixture has a shared debt on wallet B that starts with 45.00 owed
// to the user.
func newSharedFixture(t *testing.T) sharedFixture {
	t.Helper()
	d := newDebtFixture(t)
	f := sharedFixture{
		debtFixture: d,
		txSvc:       NewTransactionService(d.repos.TransactionRepository(), d.repos.BudgetRepository(), d.repos.WalletRepository(), d.repos.TagRepository(), d.repos.GoalRepository(), d.repos.DebtRepository()),
		budgetID:    20,
	}
	if err := d.repos.BudgetRepository().SaveBudget(domain.Budget{ID: f.budgetID, UserID: d.userID, Name: "Groceries"}); err != nil {
		t.Fatalf("could not seed budget: %v", err)
	}
	f.debt = d.mustCreate(t, domain.Debt{Description: "Shared", WalletID: d.walletB, AmountInCents: 4500, Direction: domain.DebtOwedToMe, IsShared: true})
	return f
}

// expense is a shared expense paid from wallet A, split evenly.
func (f sharedFixture) expense(amount, share int) domain.Transaction {
	price := 2 * amount
	if share > 0 {
		price = amount + share
	}
	return domain.Transaction{
		Date: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC), Description: "Groceries", Type: domain.Expense,
		WalletID: f.walletA, BudgetID: &f.budgetID, AmountInCents: amount, DebtID: &f.debt.ID, DebtShareInCents: share, FullPriceInCents: price,
	}
}

func (f sharedFixture) mustBook(t *testing.T, tx domain.Transaction) domain.Transaction {
	t.Helper()
	id, err := f.txSvc.CreateTransaction(f.userID, tx)
	if err != nil {
		t.Fatalf("CreateTransaction failed: %v", err)
	}
	tx.ID = id
	return tx
}

// check compares the wallets, the budget and the signed balance of the debt,
// and that a recalculation comes to the same wallet balances.
func (f sharedFixture) check(t *testing.T, walletA, walletB, budget, debtNet int) {
	t.Helper()
	compare := func(when string) {
		t.Helper()
		if a, b := f.balance(t, f.walletA), f.balance(t, f.walletB); a != walletA || b != walletB {
			t.Errorf("%s: expected wallets %d and %d, got %d and %d", when, walletA, walletB, a, b)
		}
	}
	compare("after the write")
	b, err := f.repos.BudgetRepository().GetBudgetByID(f.budgetID)
	if err != nil || b.BalanceCents != budget {
		t.Errorf("expected budget %d, got %d (%v)", budget, b.BalanceCents, err)
	}
	debt, err := f.svc.GetDebt(f.userID, f.debt.ID)
	if err != nil || debt.NetInCents() != debtNet {
		t.Errorf("expected debt %d, got %d (%v)", debtNet, debt.NetInCents(), err)
	}
	if _, err := f.walletSvc.RecalculateWalletBalances(f.userID); err != nil {
		t.Fatalf("RecalculateWalletBalances failed: %v", err)
	}
	compare("after recalculating")
}

func TestSharedExpenses(t *testing.T) {
	t.Run("paid by me takes both halves from the wallet and only mine from the budget", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(2000, 2000))
		f.check(t, -4000, -4500, -2000, 6500)
	})

	t.Run("paid by the other person moves no money but the budget and the debt", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(2000, -2000))
		f.check(t, 0, -4500, -2000, 2500)
	})

	t.Run("an odd amount paid by the other person keeps its full price", func(t *testing.T) {
		for _, own := range []int{500, 501} {
			f := newSharedFixture(t)
			tx := f.expense(own, -own)
			tx.FullPriceInCents = 1001
			tx = f.mustBook(t, tx)
			f.check(t, 0, -4500, -own, 4500-own)
			got, err := f.txSvc.GetTransactionByID(f.userID, tx.ID)
			if err != nil || got.FullPriceInCents != 1001 {
				t.Errorf("expected a full price of 1001, got %+v (%v)", got, err)
			}
		}
	})

	t.Run("paid by me entirely for the other person is only a debt", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.expense(0, 4000)
		tx.BudgetID = nil
		tx = f.mustBook(t, tx)
		f.check(t, -4000, -4500, 0, 8500)
		if err := f.txSvc.DeleteTransaction(f.userID, tx.ID); err != nil {
			t.Fatalf("DeleteTransaction failed: %v", err)
		}
		f.check(t, 0, -4500, 0, 4500)
	})

	t.Run("paid by the other person entirely for me is owed in full", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.expense(4000, -4000)
		tx.FullPriceInCents = 4000
		f.mustBook(t, tx)
		f.check(t, 0, -4500, -4000, 500)
	})

	t.Run("uneven parts are booked as entered", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.mustBook(t, f.expense(1234, 2766))
		f.check(t, -4000, -4500, -1234, 7266)

		tx.DebtShareInCents = -1234
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		f.check(t, 0, -4500, -1234, 3266)
	})

	t.Run("the debt changes direction when the balance crosses zero", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(6000, -6000))
		f.check(t, 0, -4500, -6000, -1500)
		debt, _ := f.svc.GetDebt(f.userID, f.debt.ID)
		if debt.Direction != domain.DebtOwedByMe || debt.AmountInCents != 1500 {
			t.Errorf("expected to owe 1500, got %+v", debt)
		}
	})

	t.Run("editing, unlinking and deleting correct the debt and the wallet", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.mustBook(t, f.expense(2000, 2000))

		tx.AmountInCents, tx.DebtShareInCents, tx.FullPriceInCents = 1500, 1500, 3000
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		f.check(t, -3000, -4500, -1500, 6000)

		tx.DebtShareInCents = -1500
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		f.check(t, 0, -4500, -1500, 3000)

		plain := tx
		plain.DebtID, plain.DebtShareInCents, plain.FullPriceInCents, plain.AmountInCents = nil, 0, 0, 3000
		if err := f.txSvc.UpdateTransaction(f.userID, plain); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		f.check(t, -3000, -4500, -3000, 4500)

		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		if err := f.txSvc.DeleteTransaction(f.userID, tx.ID); err != nil {
			t.Fatalf("DeleteTransaction failed: %v", err)
		}
		f.check(t, 0, -4500, 0, 4500)
	})

	t.Run("settling up pays the balance and keeps debt and expenses", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.mustBook(t, f.expense(2000, 2000))
		settled, err := f.svc.SettleDebt(f.userID, f.debt.ID, 6500, false)
		if err != nil || settled.AmountInCents != 0 {
			t.Fatalf("expected a settled debt, got %+v (%v)", settled, err)
		}
		// 65.00 come in on wallet B, which had lent 45.00.
		f.check(t, -4000, 2000, -2000, 0)

		f.mustBook(t, f.expense(1000, 1000))
		f.check(t, -6000, 2000, -3000, 1000)

		// An expense deleted after it was settled leaves the difference open.
		if err := f.txSvc.DeleteTransaction(f.userID, tx.ID); err != nil {
			t.Fatalf("DeleteTransaction failed: %v", err)
		}
		f.check(t, -2000, 2000, -1000, -1000)
	})

	t.Run("editing the debt sets the whole balance", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(2000, 2000))
		d, _ := f.svc.GetDebt(f.userID, f.debt.ID)
		d.AmountInCents = 5000 // 15.00 paid back
		d.LinkedInCents, d.LinkedCount = 999, 0
		if _, err := f.svc.UpdateDebt(f.userID, d); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}
		f.check(t, -4000, -3000, -2000, 5000)
	})

	t.Run("a debt with linked expenses cannot be deleted", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.mustBook(t, f.expense(2000, 2000))
		if err := f.svc.DeleteDebt(f.userID, f.debt.ID); err != domain.ErrDebtHasExpenses {
			t.Errorf("expected ErrDebtHasExpenses, got %v", err)
		}
		if err := f.txSvc.DeleteTransaction(f.userID, tx.ID); err != nil {
			t.Fatalf("DeleteTransaction failed: %v", err)
		}
		if err := f.svc.DeleteDebt(f.userID, f.debt.ID); err != nil {
			t.Errorf("expected the debt to be deletable again, got %v", err)
		}
	})

	t.Run("settling a part leaves the rest open, and more than all turns the debt around", func(t *testing.T) {
		f := newSharedFixture(t)
		due := time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC)
		d, _ := f.svc.GetDebt(f.userID, f.debt.ID)
		d.DueDate = &due
		if _, err := f.svc.UpdateDebt(f.userID, d); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}
		f.mustBook(t, f.expense(2000, 2000))

		settle := func(amount int, paidByMe bool) domain.Debt {
			t.Helper()
			settled, err := f.svc.SettleDebt(f.userID, f.debt.ID, amount, paidByMe)
			if err != nil {
				t.Fatalf("SettleDebt(%d) failed: %v", amount, err)
			}
			return settled
		}
		if got := settle(5000, false); got.DueDate == nil {
			t.Error("expected the due date to stay while something is open")
		}
		f.check(t, -4000, 500, -2000, 1500)
		if got := settle(2000, false); got.DueDate != nil {
			t.Error("expected the due date to be gone")
		}
		f.check(t, -4000, 2500, -2000, -500)
		// Now the user owes, so paying takes money out.
		settle(200, true)
		f.check(t, -4000, 2300, -2000, -300)
		settle(300, true)
		f.check(t, -4000, 2000, -2000, 0)
	})

	t.Run("money paid in the other direction raises the balance", func(t *testing.T) {
		f := newSharedFixture(t)
		due := time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC)
		d, _ := f.svc.GetDebt(f.userID, f.debt.ID)
		d.DueDate = &due
		if _, err := f.svc.UpdateDebt(f.userID, d); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}
		pay := func(amount int, paidByMe bool) domain.Debt {
			t.Helper()
			got, err := f.svc.SettleDebt(f.userID, f.debt.ID, amount, paidByMe)
			if err != nil {
				t.Fatalf("SettleDebt(%d, %v) failed: %v", amount, paidByMe, err)
			}
			return got
		}
		// Owed 45.00 and lending 10.00 more.
		if got := pay(1000, true); got.DueDate == nil {
			t.Error("expected the due date to stay when the balance grows")
		}
		f.check(t, 0, -5500, 0, 5500)
		// Owing 5.00 after this, and borrowing 30.00 more.
		pay(6000, false)
		f.check(t, 0, 500, 0, -500)
		pay(3000, false)
		f.check(t, 0, 3500, 0, -3500)
		// Paying back more than is owed.
		pay(5000, true)
		f.check(t, 0, -1500, 0, 1500)
	})

	t.Run("zero or less cannot be settled", func(t *testing.T) {
		f := newSharedFixture(t)
		for _, amount := range []int{0, -100} {
			if _, err := f.svc.SettleDebt(f.userID, f.debt.ID, amount, false); err != domain.ErrInvalidAmount {
				t.Errorf("settling %d: expected ErrInvalidAmount, got %v", amount, err)
			}
		}
		f.check(t, 0, -4500, 0, 4500)
	})

	t.Run("only one shared debt, and only it can be settled up", func(t *testing.T) {
		f := newSharedFixture(t)
		other := domain.Debt{Description: "Tom", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe}
		plain := f.mustCreate(t, other)
		if _, err := f.svc.SettleDebt(f.userID, plain.ID, 100, false); err != domain.ErrDebtNotShared {
			t.Errorf("expected ErrDebtNotShared, got %v", err)
		}
		plain.IsShared = true
		if _, err := f.svc.UpdateDebt(f.userID, plain); err != domain.ErrSharedDebtExists {
			t.Errorf("expected ErrSharedDebtExists, got %v", err)
		}
		if _, err := f.svc.SettleDebt(2, f.debt.ID, 100, false); err != domain.ErrDebtNotFound {
			t.Errorf("expected another user's settle to fail, got %v", err)
		}
	})

	t.Run("an expense stays linked after the debt stops being shared", func(t *testing.T) {
		f := newSharedFixture(t)
		tx := f.mustBook(t, f.expense(2000, 2000))
		d, _ := f.svc.GetDebt(f.userID, f.debt.ID)
		d.IsShared = false
		if _, err := f.svc.UpdateDebt(f.userID, d); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Errorf("expected the linked expense to stay editable, got %v", err)
		}
		if _, err := f.txSvc.CreateTransaction(f.userID, f.expense(100, 100)); err != domain.ErrDebtNotShared {
			t.Errorf("expected ErrDebtNotShared, got %v", err)
		}
	})

	t.Run("invalid shares are refused", func(t *testing.T) {
		f := newSharedFixture(t)
		income := f.expense(2000, 2000)
		income.Type = domain.Income
		noDebt := f.expense(2000, 2000)
		noDebt.DebtID = nil
		wrongPrice := f.expense(2000, 2000)
		wrongPrice.FullPriceInCents = 4001
		noPrice := f.expense(2000, -2000)
		noPrice.FullPriceInCents = 0
		tooCheap := f.expense(2000, -2000)
		tooCheap.FullPriceInCents = 1999
		negative := f.expense(-100, 2100)
		plainZero := f.expense(0, 0)
		plainZero.DebtID, plainZero.FullPriceInCents = nil, 0
		missing := f.expense(2000, 2000)
		missingID := 9999
		missing.DebtID = &missingID
		for name, c := range map[string]struct {
			tx   domain.Transaction
			want error
		}{
			"income":                      {income, domain.ErrInvalidDebtShare},
			"share without a debt":        {noDebt, domain.ErrInvalidDebtShare},
			"parts not adding up":         {wrongPrice, domain.ErrInvalidDebtShare},
			"no full price":               {noPrice, domain.ErrInvalidDebtShare},
			"no share":                    {f.expense(2000, 0), domain.ErrInvalidDebtShare},
			"owes more than the own part": {f.expense(2000, -2001), domain.ErrInvalidDebtShare},
			"own part above the price":    {tooCheap, domain.ErrInvalidDebtShare},
			"negative own part":           {negative, domain.ErrInvalidAmount},
			"zero without a debt":         {plainZero, domain.ErrInvalidAmount},
			"nothing of it is the user's": {f.expense(0, 0), domain.ErrInvalidDebtShare},
			"unknown debt":                {missing, domain.ErrDebtNotFound},
		} {
			if _, err := f.txSvc.CreateTransaction(f.userID, c.tx); err != c.want {
				t.Errorf("%s: expected %v, got %v", name, c.want, err)
			}
		}
		// Another user's debt, on their own wallet.
		foreign := f.expense(2000, 2000)
		foreign.WalletID, foreign.BudgetID = 12, nil
		if _, err := f.txSvc.CreateTransaction(2, foreign); err != domain.ErrDebtNotFound {
			t.Errorf("expected ErrDebtNotFound for another user's debt, got %v", err)
		}
	})

	t.Run("the wallet filter shows only what moved on the wallet", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(2000, 2000))
		partnerPaid := f.expense(7500, -7500)
		partnerPaid.WalletID = f.walletB
		f.mustBook(t, partnerPaid)
		for name, c := range map[string]struct {
			criteria   domain.TransactionSearchCriteria
			total, sum int
		}{
			"no filter":     {domain.TransactionSearchCriteria{}, 2, -9500},
			"budget":        {domain.TransactionSearchCriteria{BudgetID: &f.budgetID}, 2, -9500},
			"paying wallet": {domain.TransactionSearchCriteria{WalletID: &f.walletA}, 1, -4000},
			"debt's wallet": {domain.TransactionSearchCriteria{WalletID: &f.walletB}, 0, 0},
		} {
			for _, grouped := range []bool{false, true} {
				c.criteria.Grouped = grouped
				res, err := f.txSvc.Search(f.userID, c.criteria)
				if err != nil {
					t.Fatalf("%s: Search failed: %v", name, err)
				}
				if res.Total != c.total || res.Lines != c.total || len(res.Transactions) != c.total || res.SumInCents != c.sum {
					t.Errorf("%s (grouped %v): expected %d transactions summing to %d, got %+v", name, grouped, c.total, c.sum, res)
				}
			}
		}
	})

	t.Run("the search shows the share and the debt's name", func(t *testing.T) {
		f := newSharedFixture(t)
		f.mustBook(t, f.expense(2000, 2000))
		res, err := f.txSvc.Search(f.userID, domain.TransactionSearchCriteria{})
		if err != nil || len(res.Transactions) != 1 {
			t.Fatalf("expected one transaction, got %+v (%v)", res, err)
		}
		if got := res.Transactions[0]; got.DebtShareInCents != 2000 || got.FullPriceInCents != 4000 || got.DebtName != "Shared" || res.SumInCents != -2000 {
			t.Errorf("unexpected line %+v, sum %d", got, res.SumInCents)
		}
	})
}
