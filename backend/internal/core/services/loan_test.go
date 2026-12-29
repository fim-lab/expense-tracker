package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func loanDay(y int, m time.Month, d int) *time.Time {
	date := domain.CalendarDate(y, m, d)
	return &date
}

const repaymentBudgetID = 22

// newLoanFixture has a house loan of 300,000.00 at 3.6 % on wallet A, paid
// back with 1,500.00 a month from 2027-01-31 on: 900.00 of the first payment
// is interest.
func newLoanFixture(t *testing.T, change func(d *domain.Debt)) sharedFixture {
	t.Helper()
	d := newDebtFixture(t)
	f := sharedFixture{debtFixture: d, budgetID: 20}
	f.txSvc = d.svc.(*debtService).transactionService
	d.svc.(*debtService).now = func() time.Time { return time.Date(2027, 1, 15, 9, 0, 0, 0, time.UTC) }
	if err := d.repos.BudgetRepository().SaveBudget(domain.Budget{ID: f.budgetID, UserID: d.userID, Name: "Housing"}); err != nil {
		t.Fatalf("could not seed budget: %v", err)
	}
	if err := d.repos.BudgetRepository().SaveBudget(domain.Budget{ID: repaymentBudgetID, UserID: d.userID, Name: "Repayments"}); err != nil {
		t.Fatalf("could not seed budget: %v", err)
	}
	loan := f.houseLoan()
	if change != nil {
		change(&loan)
	}
	f.debt = d.mustCreate(t, loan)
	return f
}

func (f sharedFixture) houseLoan() domain.Debt {
	budgetID, repaymentID := f.budgetID, repaymentBudgetID
	return domain.Debt{
		Description: "House", WalletID: f.walletA, AmountInCents: 30000000, Direction: domain.DebtOwedByMe,
		InterestRateBasisPoints: 360, InstallmentInCents: 150000, NextPaymentDate: loanDay(2027, 1, 31),
		BudgetID: &budgetID, RepaymentBudgetID: &repaymentID, OutsideWallet: true,
	}
}

func (f sharedFixture) mustPay(t *testing.T) domain.Debt {
	t.Helper()
	d, err := f.svc.PayInstallment(f.userID, f.debt.ID, "")
	if err != nil {
		t.Fatalf("PayInstallment failed: %v", err)
	}
	return d
}

func (f sharedFixture) checkRepaymentBudget(t *testing.T, want int) {
	t.Helper()
	b, err := f.repos.BudgetRepository().GetBudgetByID(repaymentBudgetID)
	if err != nil || b.BalanceCents != want {
		t.Errorf("expected repayment budget %d, got %d (%v)", want, b.BalanceCents, err)
	}
}

func (f sharedFixture) transactions(t *testing.T) []domain.TransactionDTO {
	t.Helper()
	txs, err := f.txSvc.GetTransactions(f.userID, 100, 0)
	if err != nil {
		t.Fatalf("GetTransactions failed: %v", err)
	}
	return txs
}

func TestLoanPayments(t *testing.T) {
	t.Run("a loan paid out elsewhere leaves the wallet alone", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		f.check(t, 0, 0, 0, -30000000)
	})

	t.Run("a loan paid out into the wallet raises it", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.OutsideWallet = false })
		f.mustPay(t)
		f.check(t, 30000000-150000, 0, -90000, -29940000)
	})

	t.Run("a payment books the interest and lowers the debt by the rest", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		paid := f.mustPay(t)
		f.check(t, -150000, 0, -90000, -29940000)

		if !paid.NextPaymentDate.Equal(*loanDay(2027, 2, 28)) {
			t.Errorf("expected the next payment on 2027-02-28, got %v", paid.NextPaymentDate)
		}
		f.checkRepaymentBudget(t, -60000)
		txs := f.transactions(t)
		if len(txs) != 2 || txs[0].AmountInCents != 90000 || txs[1].AmountInCents != 60000 {
			t.Errorf("expected 900.00 interest and 600.00 repayment, got %+v", txs)
		}

		// Interest of the second month is on the lower balance: 898.20.
		again := f.mustPay(t)
		f.check(t, -300000, 0, -90000-89820, -29940000+150000-89820)
		if !again.NextPaymentDate.Equal(*loanDay(2027, 3, 31)) {
			t.Errorf("expected the payment to return to the 31st, got %v", again.NextPaymentDate)
		}
	})

	t.Run("deleting both parts undoes a payment", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		f.mustPay(t)
		for _, tx := range f.transactions(t) {
			if err := f.txSvc.DeleteTransaction(f.userID, tx.ID); err != nil {
				t.Fatalf("DeleteTransaction failed: %v", err)
			}
		}
		f.check(t, 0, 0, 0, -30000000)
		f.checkRepaymentBudget(t, 0)
	})

	t.Run("editing the repayment moves the debt along", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		f.mustPay(t)
		tx, err := f.txSvc.GetTransactionByID(f.userID, f.transactions(t)[1].ID)
		if err != nil {
			t.Fatal(err)
		}
		tx.AmountInCents, tx.DebtShareInCents, tx.FullPriceInCents = 60100, 60100, 60100
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("UpdateTransaction failed: %v", err)
		}
		f.check(t, -150100, 0, -90000, -29939900)
		f.checkRepaymentBudget(t, -60100)

		tx.AmountInCents = 100
		if err := f.txSvc.UpdateTransaction(f.userID, tx); !errors.Is(err, domain.ErrInvalidDebtShare) {
			t.Errorf("expected a loan to refuse a shared expense, got %v", err)
		}
	})

	t.Run("both parts are one line named as asked", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		if _, err := f.svc.PayInstallment(f.userID, f.debt.ID, " House rate "); err != nil {
			t.Fatalf("PayInstallment failed: %v", err)
		}
		if _, err := f.txSvc.CreateTransaction(f.userID, domain.Transaction{
			Date: *loanDay(2027, 1, 15), Description: "House rate", Type: domain.Expense, WalletID: f.walletA, AmountInCents: 1,
		}); err != nil {
			t.Fatal(err)
		}
		walletID := f.walletA
		res, err := f.txSvc.Search(f.userID, domain.TransactionSearchCriteria{Grouped: true, WalletID: &walletID})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if res.Lines != 2 || res.Total != 3 || res.SumInCents != -150001 {
			t.Fatalf("expected 2 lines of 3 transactions over 1,500.01, got %+v", res)
		}
		other, interest, repayment := res.Transactions[0], res.Transactions[1], res.Transactions[2]
		if other.GroupID != nil || interest.GroupID == nil || repayment.GroupID == nil || *interest.GroupID != *repayment.GroupID {
			t.Errorf("expected only the two parts to be grouped, got %+v", res.Transactions)
		}
		if interest.Description != "House rate" {
			t.Errorf("expected the given description, got %q", interest.Description)
		}
	})

	t.Run("the last payment is only what is still owed", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.AmountInCents = 100000 })
		f.mustPay(t)
		f.check(t, -100300, 0, -300, 0)

		if _, err := f.svc.PayInstallment(f.userID, f.debt.ID, ""); !errors.Is(err, domain.ErrNoPaymentDue) {
			t.Errorf("expected ErrNoPaymentDue, got %v", err)
		}
		debts, _ := f.svc.GetDebts(f.userID)
		if debts[0].NextPayment != nil {
			t.Errorf("expected no next payment, got %+v", debts[0].NextPayment)
		}
	})

	t.Run("an interest-only payment leaves the debt as it is", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.InstallmentInCents = 90000 })
		f.mustPay(t)
		f.check(t, -90000, 0, -90000, -30000000)
	})

	t.Run("nothing is due after the due date", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.DueDate = loanDay(2027, 2, 1) })
		f.mustPay(t)
		if _, err := f.svc.PayInstallment(f.userID, f.debt.ID, ""); !errors.Is(err, domain.ErrNoPaymentDue) {
			t.Errorf("expected ErrNoPaymentDue, got %v", err)
		}
	})

	t.Run("an extra repayment is one transaction on its budget", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		budgetID := repaymentBudgetID
		if _, err := f.svc.RepayLoan(f.userID, f.debt.ID, 1000000, &budgetID, "House repayment"); err != nil {
			t.Fatalf("RepayLoan failed: %v", err)
		}
		f.check(t, -1000000, 0, 0, -29000000)
		f.checkRepaymentBudget(t, -1000000)
		if txs := f.transactions(t); len(txs) != 1 || txs[0].AmountInCents != 1000000 {
			t.Errorf("expected one transaction over 10,000.00, got %+v", txs)
		}

		if _, err := f.svc.RepayLoan(f.userID, f.debt.ID, 29000001, &budgetID, ""); !errors.Is(err, domain.ErrRepaymentTooHigh) {
			t.Errorf("expected ErrRepaymentTooHigh, got %v", err)
		}
		if _, err := f.svc.RepayLoan(2, f.debt.ID, 100, nil, ""); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound, got %v", err)
		}
		if _, err := f.svc.SettleDebt(f.userID, f.debt.ID, 100, true); !errors.Is(err, domain.ErrDebtNotShared) {
			t.Errorf("expected ErrDebtNotShared, got %v", err)
		}
	})

	t.Run("correcting the balance keeps the payments and the wallet", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		paid := f.mustPay(t)
		paid.AmountInCents = 29939900
		if _, err := f.svc.UpdateDebt(f.userID, paid); err != nil {
			t.Fatalf("UpdateDebt failed: %v", err)
		}
		f.check(t, -150000, 0, -90000, -29939900)
	})

	t.Run("a loan with payments stays a loan and cannot be deleted", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		paid := f.mustPay(t)
		paid.InterestRateBasisPoints, paid.InstallmentInCents, paid.OutsideWallet = 0, 0, false
		if _, err := f.svc.UpdateDebt(f.userID, paid); !errors.Is(err, domain.ErrLoanHasPayments) {
			t.Errorf("expected ErrLoanHasPayments, got %v", err)
		}
		if err := f.svc.DeleteDebt(f.userID, f.debt.ID); !errors.Is(err, domain.ErrDebtHasExpenses) {
			t.Errorf("expected ErrDebtHasExpenses, got %v", err)
		}
	})

	t.Run("another user can neither pay nor project it", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		if _, err := f.svc.PayInstallment(2, f.debt.ID, ""); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound, got %v", err)
		}
		if _, err := f.svc.GetProjection(2, f.debt.ID); !errors.Is(err, domain.ErrDebtNotFound) {
			t.Errorf("expected ErrDebtNotFound, got %v", err)
		}
	})
}

func TestLoanValidation(t *testing.T) {
	otherBudget := 21
	cases := []struct {
		name   string
		change func(d *domain.Debt)
		want   error
	}{
		{"money lent", func(d *domain.Debt) { d.Direction = domain.DebtOwedToMe }, domain.ErrInvalidLoan},
		{"the shared debt", func(d *domain.Debt) { d.IsShared = true }, domain.ErrInvalidLoan},
		{"a payment below the interest", func(d *domain.Debt) { d.InstallmentInCents = 89999 }, domain.ErrInstallmentTooLow},
		{"no payment date", func(d *domain.Debt) { d.NextPaymentDate = nil }, domain.ErrMissingPaymentDate},
		{"no budget for the interest", func(d *domain.Debt) { d.BudgetID = nil }, domain.ErrBudgetNotFound},
		{"no budget for the repayment", func(d *domain.Debt) { d.RepaymentBudgetID = nil }, domain.ErrBudgetNotFound},
		{"someone else's repayment budget", func(d *domain.Debt) { d.RepaymentBudgetID = &otherBudget }, domain.ErrBudgetNotFound},
		{"someone else's budget", func(d *domain.Debt) { d.BudgetID = &otherBudget }, domain.ErrBudgetNotFound},
		{"a negative rate", func(d *domain.Debt) { d.InterestRateBasisPoints = -1 }, domain.ErrInvalidInterestRate},
	}
	for _, c := range cases {
		t.Run("rejects "+c.name, func(t *testing.T) {
			f := newLoanFixture(t, nil)
			if err := f.repos.BudgetRepository().SaveBudget(domain.Budget{ID: otherBudget, UserID: 2, Name: "Other"}); err != nil {
				t.Fatal(err)
			}
			loan := f.houseLoan()
			c.change(&loan)
			if _, err := f.svc.CreateDebt(f.userID, loan); !errors.Is(err, c.want) {
				t.Errorf("expected %v, got %v", c.want, err)
			}
		})
	}
}

func TestLoanProjection(t *testing.T) {
	project := func(t *testing.T, f sharedFixture) domain.LoanProjection {
		t.Helper()
		p, err := f.svc.GetProjection(f.userID, f.debt.ID)
		if err != nil {
			t.Fatalf("GetProjection failed: %v", err)
		}
		return p
	}

	t.Run("runs until the loan is paid off", func(t *testing.T) {
		f := newLoanFixture(t, nil)
		p := project(t, f)
		// n = -ln(1 - 300000*0.003/1500) / ln(1.003) = 305.9 payments.
		if len(p.Points) != 307 || p.PayoffDate == nil || !p.PayoffDate.Equal(*loanDay(2052, 6, 30)) || p.RemainingInCents != 0 {
			t.Fatalf("expected 306 payments until 2052-06-30, got %d until %v", len(p.Points)-1, p.PayoffDate)
		}
		if !p.Points[0].Date.Equal(*loanDay(2027, 1, 15)) || p.Points[0].BalanceInCents != 30000000 {
			t.Errorf("expected to start with today's balance, got %+v", p.Points[0])
		}
		debts, _ := f.svc.GetDebts(f.userID)
		if next := debts[0].NextPayment; next == nil || !next.LastDate.Equal(*p.PayoffDate) {
			t.Errorf("expected the payments to end with the payoff, got %+v", next)
		}
		if o := debts[0].Outcome; o == nil || !o.PayoffDate.Equal(*p.PayoffDate) || !o.EndDate.Equal(*p.PayoffDate) {
			t.Errorf("expected the list to tell the payoff, got %+v", o)
		}
	})

	t.Run("tells what is left at the due date", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.DueDate = loanDay(2037, 1, 15) })
		p := project(t, f)
		last := p.Points[len(p.Points)-1]
		if p.PayoffDate != nil || !last.Date.Equal(*loanDay(2037, 1, 15)) || last.BalanceInCents != p.RemainingInCents {
			t.Fatalf("expected the due date to end it, got %+v", last)
		}
		// 120 payments: 300000*1.003^120 - 1500*(1.003^120-1)/0.003 = 213,489.
		if p.RemainingInCents < 21348800 || p.RemainingInCents > 21348900 {
			t.Errorf("expected about 213,489.00 to be left, got %d", p.RemainingInCents)
		}
		if paid := 120 * 150000; p.InterestInCents != paid-(30000000-p.RemainingInCents) {
			t.Errorf("interest %d does not add up with the payments", p.InterestInCents)
		}
	})

	t.Run("an interest-only loan without a due date has no end", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) { d.InstallmentInCents = 90000 })
		if p := project(t, f); len(p.Points) != 1 || p.PayoffDate != nil || p.EndDate != nil {
			t.Errorf("expected no course, got %d points", len(p.Points))
		}
	})

	t.Run("adds simple interest when nothing is paid monthly", func(t *testing.T) {
		f := newLoanFixture(t, func(d *domain.Debt) {
			d.InstallmentInCents, d.AmountInCents, d.InterestRateBasisPoints = 0, 100000, 500
			d.DueDate = loanDay(2028, 1, 15)
		})
		p := project(t, f)
		if len(p.Points) != 13 || p.RemainingInCents != 105000 || p.InterestInCents != 5000 {
			t.Errorf("expected 1,050.00 after a year, got %d after %d months", p.RemainingInCents, len(p.Points)-1)
		}
	})
}
