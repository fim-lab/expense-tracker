package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type debtFixture struct {
	repos     ports.Repositories
	svc       ports.DebtService
	walletSvc ports.WalletService
	userID    int
	walletA   int
	walletB   int
}

func newDebtFixture(t *testing.T) debtFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()
	txSvc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())
	f := debtFixture{
		repos:     repos,
		svc:       NewDebtService(repos.DebtRepository(), repos.WalletRepository(), repos.BudgetRepository(), txSvc),
		walletSvc: NewWalletService(repos.WalletRepository(), repos.TransactionRepository(), repos.IncomeRepository(), repos.DebtRepository()),
		userID:    1,
		walletA:   10,
		walletB:   11,
	}
	for _, w := range []domain.Wallet{
		{ID: f.walletA, UserID: f.userID, Name: "Checking"},
		{ID: f.walletB, UserID: f.userID, Name: "Cash"},
		{ID: 12, UserID: 2, Name: "Someone else's"},
	} {
		if err := repos.WalletRepository().SaveWallet(w); err != nil {
			t.Fatalf("could not seed wallet: %v", err)
		}
	}
	return f
}

func (f debtFixture) balance(t *testing.T, walletID int) int {
	t.Helper()
	w, err := f.repos.WalletRepository().GetWalletByID(walletID)
	if err != nil {
		t.Fatalf("could not read wallet %d: %v", walletID, err)
	}
	return w.BalanceCents
}

func (f debtFixture) mustCreate(t *testing.T, d domain.Debt) domain.Debt {
	t.Helper()
	created, err := f.svc.CreateDebt(f.userID, d)
	if err != nil {
		t.Fatalf("CreateDebt failed: %v", err)
	}
	return created
}

func TestDebtService(t *testing.T) {
	t.Run("lending takes the amount out of the wallet, borrowing puts it in", func(t *testing.T) {
		f := newDebtFixture(t)
		f.mustCreate(t, domain.Debt{Description: "Concert tickets for Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})
		f.mustCreate(t, domain.Debt{Description: "Loan from Tom", WalletID: f.walletB, AmountInCents: 2000, Direction: domain.DebtOwedByMe})

		if got := f.balance(t, f.walletA); got != -5000 {
			t.Errorf("expected lending to leave -5000 on the wallet, got %d", got)
		}
		if got := f.balance(t, f.walletB); got != 2000 {
			t.Errorf("expected borrowing to put 2000 on the wallet, got %d", got)
		}
	})

	t.Run("an update swaps the old wallet effect for the new one", func(t *testing.T) {
		f := newDebtFixture(t)
		d := f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})

		// Partly paid back, into the other wallet, and the direction was wrong.
		d.AmountInCents = 3000
		d.WalletID = f.walletB
		d.Direction = domain.DebtOwedByMe
		if _, err := f.svc.UpdateDebt(f.userID, d); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}

		if got := f.balance(t, f.walletA); got != 0 {
			t.Errorf("expected the old wallet to be back at 0, got %d", got)
		}
		if got := f.balance(t, f.walletB); got != 3000 {
			t.Errorf("expected the new wallet to hold the borrowed 3000, got %d", got)
		}
	})

	t.Run("deleting settles the debt: the wallet effect is undone", func(t *testing.T) {
		f := newDebtFixture(t)
		d := f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})

		if err := f.svc.DeleteDebt(f.userID, d.ID); err != nil {
			t.Fatalf("DeleteDebt failed: %v", err)
		}
		if got := f.balance(t, f.walletA); got != 0 {
			t.Errorf("expected the repaid amount back on the wallet, got %d", got)
		}
		if _, err := f.svc.GetDebt(f.userID, d.ID); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected the debt to be gone, got %v", err)
		}
	})

	t.Run("recalculating wallet balances keeps the debts", func(t *testing.T) {
		f := newDebtFixture(t)
		f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})

		if _, err := f.walletSvc.RecalculateWalletBalances(f.userID); err != nil {
			t.Fatalf("RecalculateWalletBalances failed: %v", err)
		}
		if got := f.balance(t, f.walletA); got != -5000 {
			t.Errorf("expected the recalculated balance to include the debt, got %d", got)
		}
	})

	t.Run("a wallet with an open debt cannot be deleted", func(t *testing.T) {
		f := newDebtFixture(t)
		// Two debts that cancel out, so the balance alone would allow it.
		f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})
		f.mustCreate(t, domain.Debt{Description: "Tom", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedByMe})

		wallet, err := f.walletSvc.GetWallet(f.userID, f.walletA)
		if err != nil {
			t.Fatalf("GetWallet failed: %v", err)
		}
		if wallet.CanDelete {
			t.Errorf("expected CanDelete to be false while debts use the wallet")
		}
		if err := f.walletSvc.DeleteWallet(f.userID, f.walletA); !errors.Is(err, domain.ErrUsedByDebt) {
			t.Errorf("expected ErrUsedByDebt, got %v", err)
		}
	})

	t.Run("debts of other users are not visible or changeable", func(t *testing.T) {
		f := newDebtFixture(t)
		d := f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 5000, Direction: domain.DebtOwedToMe})
		other := 2

		if _, err := f.svc.GetDebt(other, d.ID); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound on get, got %v", err)
		}
		d.AmountInCents = 1
		if _, err := f.svc.UpdateDebt(other, d); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound on update, got %v", err)
		}
		if err := f.svc.DeleteDebt(other, d.ID); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound on delete, got %v", err)
		}
		if debts, _ := f.svc.GetDebts(other); len(debts) != 0 {
			t.Errorf("expected no debts for the other user, got %d", len(debts))
		}
		if got := f.balance(t, f.walletA); got != -5000 {
			t.Errorf("expected the wallet to be untouched, got %d", got)
		}
	})

	t.Run("a debt cannot use another user's wallet", func(t *testing.T) {
		f := newDebtFixture(t)
		_, err := f.svc.CreateDebt(f.userID, domain.Debt{Description: "Julia", WalletID: 12, AmountInCents: 5000, Direction: domain.DebtOwedToMe})
		if !errors.Is(err, domain.ErrWalletNotFound) {
			t.Errorf("expected ErrWalletNotFound, got %v", err)
		}
		if got := f.balance(t, 12); got != 0 {
			t.Errorf("expected the foreign wallet to be untouched, got %d", got)
		}
	})

	t.Run("invalid debts are refused", func(t *testing.T) {
		f := newDebtFixture(t)
		cases := []struct {
			name string
			debt domain.Debt
			want error
		}{
			{"no description", domain.Debt{Description: "  ", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe}, domain.ErrMissingDescription},
			{"zero amount", domain.Debt{Description: "x", WalletID: f.walletA, AmountInCents: 0, Direction: domain.DebtOwedToMe}, domain.ErrInvalidAmount},
			{"no direction", domain.Debt{Description: "x", WalletID: f.walletA, AmountInCents: 100}, domain.ErrInvalidDebtDirection},
			{"no wallet", domain.Debt{Description: "x", AmountInCents: 100, Direction: domain.DebtOwedByMe}, domain.ErrWalletNotFound},
		}
		for _, c := range cases {
			if _, err := f.svc.CreateDebt(f.userID, c.debt); !errors.Is(err, c.want) {
				t.Errorf("%s: expected %v, got %v", c.name, c.want, err)
			}
		}
		if got := f.balance(t, f.walletA); got != 0 {
			t.Errorf("expected no refused debt to touch the wallet, got %d", got)
		}
	})

	t.Run("the due date is optional and pinned to noon UTC", func(t *testing.T) {
		f := newDebtFixture(t)
		due := time.Date(2027, time.January, 31, 23, 30, 0, 0, time.UTC)
		withDue := f.mustCreate(t, domain.Debt{Description: "Julia", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe, DueDate: &due})
		without := f.mustCreate(t, domain.Debt{Description: "Tom", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedByMe})

		if want := domain.CalendarDate(2027, time.January, 31); withDue.DueDate == nil || !withDue.DueDate.Equal(want) {
			t.Errorf("expected due date %v, got %v", want, withDue.DueDate)
		}
		if without.DueDate != nil {
			t.Errorf("expected no due date, got %v", without.DueDate)
		}
	})

	t.Run("debts with a due date come first, soonest first", func(t *testing.T) {
		f := newDebtFixture(t)
		later := domain.CalendarDate(2027, time.March, 1)
		sooner := domain.CalendarDate(2027, time.February, 1)
		f.mustCreate(t, domain.Debt{Description: "A no date", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe})
		f.mustCreate(t, domain.Debt{Description: "B later", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe, DueDate: &later})
		f.mustCreate(t, domain.Debt{Description: "C sooner", WalletID: f.walletA, AmountInCents: 100, Direction: domain.DebtOwedToMe, DueDate: &sooner})

		debts, err := f.svc.GetDebts(f.userID)
		if err != nil {
			t.Fatalf("GetDebts failed: %v", err)
		}
		var got []string
		for _, d := range debts {
			got = append(got, d.Description)
		}
		want := []string{"C sooner", "B later", "A no date"}
		if len(got) != len(want) {
			t.Fatalf("expected %v, got %v", want, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("expected %v, got %v", want, got)
			}
		}
	})
}
