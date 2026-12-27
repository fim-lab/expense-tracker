package services

import (
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type billFixture struct {
	repos    ports.Repositories
	billSvc  ports.BillService
	userID   int
	walletID int
	budgetID int
	// the other user's wallet and budget
	foreignWalletID int
	foreignBudgetID int
}

func day(year int, month time.Month, d int) time.Time {
	return domain.CalendarDate(year, month, d)
}

func newBillFixture(t *testing.T, today time.Time) billFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()

	if err := repos.WalletRepository().SaveWallet(domain.Wallet{ID: 1, UserID: 1, Name: "Giro"}); err != nil {
		t.Fatalf("could not seed the wallet: %v", err)
	}
	if err := repos.BudgetRepository().SaveBudget(domain.Budget{ID: 2, UserID: 1, Name: "Living", LimitCents: 100000}); err != nil {
		t.Fatalf("could not seed the budget: %v", err)
	}
	if err := repos.WalletRepository().SaveWallet(domain.Wallet{ID: 3, UserID: 2, Name: "Other"}); err != nil {
		t.Fatalf("could not seed the foreign wallet: %v", err)
	}
	if err := repos.BudgetRepository().SaveBudget(domain.Budget{ID: 4, UserID: 2, Name: "Other", LimitCents: 100000}); err != nil {
		t.Fatalf("could not seed the foreign budget: %v", err)
	}

	txSvc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())
	svc := NewBillService(repos.BillRepository(), repos.WalletRepository(), repos.BudgetRepository(), txSvc)
	svc.(*billService).now = func() time.Time { return today }

	return billFixture{repos: repos, billSvc: svc, userID: 1, walletID: 1, budgetID: 2, foreignWalletID: 3, foreignBudgetID: 4}
}

func (f billFixture) bill(description string, dueDay int) domain.Bill {
	return domain.Bill{
		Description:   description,
		AmountInCents: 1299,
		Frequency:     domain.FrequencyMonthly,
		DueDay:        dueDay,
		BudgetID:      f.budgetID,
		WalletID:      f.walletID,
	}
}

func (f billFixture) mustCreate(t *testing.T, b domain.Bill) domain.Bill {
	t.Helper()
	created, err := f.billSvc.CreateBill(f.userID, b)
	if err != nil {
		t.Fatalf("creating bill %q failed: %v", b.Description, err)
	}
	return created
}

func (f billFixture) transactionCount(t *testing.T) int {
	t.Helper()
	count, err := f.repos.TransactionRepository().GetTransactionCount(f.userID)
	if err != nil {
		t.Fatalf("could not count transactions: %v", err)
	}
	return count
}

func monthly(dueDay int) domain.Bill {
	return domain.Bill{Frequency: domain.FrequencyMonthly, DueDay: dueDay}
}

func quarterly(dueMonth, dueDay int) domain.Bill {
	b := domain.Bill{Frequency: domain.FrequencyQuarterly, DueMonth: dueMonth, DueDay: dueDay}
	b.Normalize()
	return b
}

func yearly(dueMonth, dueDay int) domain.Bill {
	return domain.Bill{Frequency: domain.FrequencyYearly, DueMonth: dueMonth, DueDay: dueDay}
}

func TestBillDates(t *testing.T) {
	t.Run("advance keeps the due day across short months", func(t *testing.T) {
		d := day(2026, time.January, 31)
		d = domain.AdvanceDueDate(d, monthly(31))
		if !d.Equal(day(2026, time.February, 28)) {
			t.Fatalf("expected 28 Feb, got %s", d)
		}
		d = domain.AdvanceDueDate(d, monthly(31))
		if !d.Equal(day(2026, time.March, 31)) {
			t.Fatalf("expected 31 Mar, got %s", d)
		}
	})

	t.Run("advance crosses the year", func(t *testing.T) {
		d := domain.AdvanceDueDate(day(2026, time.December, 15), monthly(15))
		if !d.Equal(day(2027, time.January, 15)) {
			t.Fatalf("expected 15 Jan 2027, got %s", d)
		}
	})

	t.Run("quarterly advances three months, yearly twelve", func(t *testing.T) {
		if d := domain.AdvanceDueDate(day(2026, time.November, 30), quarterly(11, 30)); !d.Equal(day(2027, time.February, 28)) {
			t.Errorf("quarterly: expected 28 Feb 2027, got %s", d)
		}
		if d := domain.AdvanceDueDate(day(2028, time.February, 29), yearly(2, 29)); !d.Equal(day(2029, time.February, 28)) {
			t.Errorf("yearly: expected 28 Feb 2029, got %s", d)
		}
		if d := domain.AdvanceDueDate(day(2031, time.February, 28), yearly(2, 29)); !d.Equal(day(2032, time.February, 29)) {
			t.Errorf("yearly: expected 29 Feb 2032 (back to the due day), got %s", d)
		}
	})

	t.Run("first due date is this month when the day is still ahead or today", func(t *testing.T) {
		today := time.Date(2026, time.December, 15, 23, 30, 0, 0, time.UTC)
		if d := domain.FirstDueDate(today, monthly(20)); !d.Equal(day(2026, time.December, 20)) {
			t.Errorf("expected 20 Dec, got %s", d)
		}
		if d := domain.FirstDueDate(today, monthly(15)); !d.Equal(day(2026, time.December, 15)) {
			t.Errorf("expected 15 Dec, got %s", d)
		}
	})

	t.Run("first due date is next month when the day has passed", func(t *testing.T) {
		if d := domain.FirstDueDate(day(2026, time.December, 15), monthly(1)); !d.Equal(day(2027, time.January, 1)) {
			t.Errorf("expected 1 Jan 2027, got %s", d)
		}
	})

	t.Run("first due date of quarterly and yearly bills lands in a due month", func(t *testing.T) {
		today := day(2026, time.December, 15)
		cases := []struct {
			name string
			bill domain.Bill
			want time.Time
		}{
			{"quarterly Mar/Jun/Sep/Dec, day ahead", quarterly(3, 20), day(2026, time.December, 20)},
			{"quarterly Mar/Jun/Sep/Dec, day passed", quarterly(9, 1), day(2027, time.March, 1)},
			{"quarterly Jan/Apr/Jul/Oct", quarterly(4, 10), day(2027, time.January, 10)},
			{"quarterly Feb/May/Aug/Nov", quarterly(2, 31), day(2027, time.February, 28)},
			{"yearly in a later month", yearly(3, 5), day(2027, time.March, 5)},
			{"yearly this month, day ahead", yearly(12, 24), day(2026, time.December, 24)},
			{"yearly this month, day passed", yearly(12, 1), day(2027, time.December, 1)},
		}
		for _, c := range cases {
			if d := domain.FirstDueDate(today, c.bill); !d.Equal(c.want) {
				t.Errorf("%s: expected %s, got %s", c.name, c.want, d)
			}
		}
	})
}

func TestBillService_QuarterlyAndYearly(t *testing.T) {
	t.Run("quarterly due month is stored as its cycle start and pay moves three months", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		b := f.bill("Water", 10)
		b.Frequency = domain.FrequencyQuarterly
		b.DueMonth = 11
		created := f.mustCreate(t, b)
		if created.DueMonth != 2 {
			t.Errorf("expected November to be stored as cycle 2, got %d", created.DueMonth)
		}
		if !created.NextDueDate.Equal(day(2027, time.February, 10)) {
			t.Fatalf("expected first due 10 Feb 2027, got %s", created.NextDueDate)
		}
		paid, err := f.billSvc.PayBill(f.userID, created.ID)
		if err != nil {
			t.Fatalf("PayBill failed: %v", err)
		}
		if !paid.NextDueDate.Equal(day(2027, time.May, 10)) {
			t.Errorf("expected next due 10 May 2027, got %s", paid.NextDueDate)
		}
	})

	t.Run("yearly skip moves twelve months", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		b := f.bill("Car insurance", 1)
		b.Frequency = domain.FrequencyYearly
		b.DueMonth = 3
		created := f.mustCreate(t, b)
		if !created.NextDueDate.Equal(day(2027, time.March, 1)) {
			t.Fatalf("expected first due 1 Mar 2027, got %s", created.NextDueDate)
		}
		skipped, err := f.billSvc.SkipBill(f.userID, created.ID)
		if err != nil {
			t.Fatalf("SkipBill failed: %v", err)
		}
		if !skipped.NextDueDate.Equal(day(2028, time.March, 1)) {
			t.Errorf("expected next due 1 Mar 2028, got %s", skipped.NextDueDate)
		}
	})

	t.Run("monthly bills drop a due month", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		b := f.bill("Phone", 20)
		b.DueMonth = 7
		if created := f.mustCreate(t, b); created.DueMonth != 0 {
			t.Errorf("expected due month 0, got %d", created.DueMonth)
		}
	})

	t.Run("quarterly and yearly need a due month", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		for _, freq := range []domain.Frequency{domain.FrequencyQuarterly, domain.FrequencyYearly} {
			for _, month := range []int{0, 13} {
				b := f.bill("Tax", 1)
				b.Frequency = freq
				b.DueMonth = month
				if _, err := f.billSvc.CreateBill(f.userID, b); err != domain.ErrInvalidDueMonth {
					t.Errorf("%s with month %d: expected ErrInvalidDueMonth, got %v", freq, month, err)
				}
			}
		}
	})

	t.Run("changing a monthly bill to yearly moves it to the due month", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		created := f.mustCreate(t, f.bill("Membership", 1)) // 1 Jan 2027
		change := created
		change.NextDueDate = time.Time{}
		change.Frequency = domain.FrequencyYearly
		change.DueMonth = 6
		updated, err := f.billSvc.UpdateBill(f.userID, change)
		if err != nil {
			t.Fatalf("UpdateBill failed: %v", err)
		}
		if !updated.NextDueDate.Equal(day(2027, time.June, 1)) {
			t.Errorf("expected 1 Jun 2027, got %s", updated.NextDueDate)
		}
	})
}

func TestBillService_Create(t *testing.T) {
	t.Run("derives the next due date and defaults the frequency", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		b := f.bill("Rent", 1)
		b.Frequency = ""
		created := f.mustCreate(t, b)

		if created.ID == 0 || created.UserID != f.userID {
			t.Errorf("expected a saved bill of user %d, got %+v", f.userID, created)
		}
		if created.Frequency != domain.FrequencyMonthly {
			t.Errorf("expected MONTHLY, got %q", created.Frequency)
		}
		if !created.NextDueDate.Equal(day(2027, time.January, 1)) {
			t.Errorf("expected first due 1 Jan 2027, got %s", created.NextDueDate)
		}
	})

	t.Run("keeps an explicit next due date, aligned to the due day", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		b := f.bill("Insurance", 10)
		b.NextDueDate = time.Date(2027, time.March, 3, 0, 0, 0, 0, time.UTC)
		created := f.mustCreate(t, b)
		if !created.NextDueDate.Equal(day(2027, time.March, 10)) {
			t.Errorf("expected 10 Mar 2027, got %s", created.NextDueDate)
		}
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		f := newBillFixture(t, day(2026, time.December, 15))
		cases := map[string]struct {
			mutate func(*domain.Bill)
			want   error
		}{
			"no description": {func(b *domain.Bill) { b.Description = "" }, domain.ErrMissingDescription},
			"zero amount":    {func(b *domain.Bill) { b.AmountInCents = 0 }, domain.ErrInvalidAmount},
			"due day 0":      {func(b *domain.Bill) { b.DueDay = 0 }, domain.ErrInvalidDueDay},
			"due day 32":     {func(b *domain.Bill) { b.DueDay = 32 }, domain.ErrInvalidDueDay},
			"weekly":         {func(b *domain.Bill) { b.Frequency = "WEEKLY" }, domain.ErrInvalidFrequency},
			"foreign wallet": {func(b *domain.Bill) { b.WalletID = f.foreignWalletID }, domain.ErrWalletNotFound},
			"foreign budget": {func(b *domain.Bill) { b.BudgetID = f.foreignBudgetID }, domain.ErrBudgetNotFound},
			"missing budget": {func(b *domain.Bill) { b.BudgetID = 0 }, domain.ErrBudgetNotFound},
			"missing wallet": {func(b *domain.Bill) { b.WalletID = 0 }, domain.ErrWalletNotFound},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				b := f.bill("Rent", 1)
				c.mutate(&b)
				if _, err := f.billSvc.CreateBill(f.userID, b); err != c.want {
					t.Errorf("expected %v, got %v", c.want, err)
				}
			})
		}
	})
}

func TestBillService_GetBillsSortedByDueDate(t *testing.T) {
	f := newBillFixture(t, day(2026, time.December, 15))
	f.mustCreate(t, f.bill("Rent", 1))      // 1 Jan
	f.mustCreate(t, f.bill("Phone", 20))    // 20 Dec
	f.mustCreate(t, f.bill("Internet", 20)) // 20 Dec, sorts before Phone by name
	f.mustCreate(t, f.bill("Gym", 16))      // 16 Dec

	bills, err := f.billSvc.GetBills(f.userID)
	if err != nil {
		t.Fatalf("GetBills failed: %v", err)
	}
	var got []string
	for _, b := range bills {
		got = append(got, b.Description)
	}
	want := []string{"Gym", "Internet", "Phone", "Rent"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}

	others, err := f.billSvc.GetBills(2)
	if err != nil || len(others) != 0 {
		t.Errorf("expected no bills for another user, got %v (err %v)", others, err)
	}
}

func TestBillService_Pay(t *testing.T) {
	f := newBillFixture(t, time.Date(2026, time.December, 18, 8, 0, 0, 0, time.UTC))
	b := f.bill("Rent", 31)
	b.NextDueDate = day(2026, time.December, 31)
	created := f.mustCreate(t, b)

	paid, err := f.billSvc.PayBill(f.userID, created.ID)
	if err != nil {
		t.Fatalf("PayBill failed: %v", err)
	}
	if !paid.NextDueDate.Equal(day(2027, time.January, 31)) {
		t.Errorf("expected next due 31 Jan 2027, got %s", paid.NextDueDate)
	}
	stored, _ := f.billSvc.GetBill(f.userID, created.ID)
	if !stored.NextDueDate.Equal(paid.NextDueDate) {
		t.Errorf("expected the advanced date to be stored, got %s", stored.NextDueDate)
	}

	txs, err := f.repos.TransactionRepository().FindTransactionsByUser(f.userID, 10, 0)
	if err != nil || len(txs) != 1 {
		t.Fatalf("expected exactly one transaction, got %d (err %v)", len(txs), err)
	}
	tx, err := f.repos.TransactionRepository().GetTransactionByID(txs[0].ID)
	if err != nil {
		t.Fatalf("could not load the transaction: %v", err)
	}
	if tx.Type != domain.Expense || tx.AmountInCents != 1299 || tx.Description != "Rent" {
		t.Errorf("expected an expense 'Rent' of 1299, got %+v", tx)
	}
	if tx.WalletID != f.walletID || tx.BudgetID == nil || *tx.BudgetID != f.budgetID {
		t.Errorf("expected wallet %d and budget %d, got %+v", f.walletID, f.budgetID, tx)
	}
	if !tx.Date.Equal(day(2026, time.December, 18)) {
		t.Errorf("expected the transaction to be dated on the day it was paid, got %s", tx.Date)
	}

	wallet, _ := f.repos.WalletRepository().GetWalletByID(f.walletID)
	if wallet.BalanceCents != -1299 {
		t.Errorf("expected the wallet to be debited by 1299, got %d", wallet.BalanceCents)
	}
}

func TestBillService_SkipAdvancesWithoutTransaction(t *testing.T) {
	f := newBillFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.bill("Gym", 16))

	skipped, err := f.billSvc.SkipBill(f.userID, created.ID)
	if err != nil {
		t.Fatalf("SkipBill failed: %v", err)
	}
	if !skipped.NextDueDate.Equal(day(2027, time.January, 16)) {
		t.Errorf("expected next due 16 Jan 2027, got %s", skipped.NextDueDate)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected no transaction, got %d", n)
	}
}

func TestBillService_Update(t *testing.T) {
	f := newBillFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.bill("Phone", 20))

	t.Run("moves the due date to the new due day within its month", func(t *testing.T) {
		change := created
		change.NextDueDate = time.Time{}
		change.DueDay = 5
		change.AmountInCents = 1999
		updated, err := f.billSvc.UpdateBill(f.userID, change)
		if err != nil {
			t.Fatalf("UpdateBill failed: %v", err)
		}
		if !updated.NextDueDate.Equal(day(2026, time.December, 5)) || updated.AmountInCents != 1999 {
			t.Errorf("expected 5 Dec and 1999, got %s and %d", updated.NextDueDate, updated.AmountInCents)
		}
	})

	t.Run("rejects a foreign wallet", func(t *testing.T) {
		change := created
		change.WalletID = f.foreignWalletID
		if _, err := f.billSvc.UpdateBill(f.userID, change); err != domain.ErrWalletNotFound {
			t.Errorf("expected ErrWalletNotFound, got %v", err)
		}
	})
}

func TestBillService_OtherUserCannotTouchBill(t *testing.T) {
	f := newBillFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.bill("Rent", 1))
	other := 2

	if _, err := f.billSvc.GetBill(other, created.ID); err != domain.ErrBillNotFound {
		t.Errorf("get: expected ErrBillNotFound, got %v", err)
	}
	if _, err := f.billSvc.PayBill(other, created.ID); err != domain.ErrBillNotFound {
		t.Errorf("pay: expected ErrBillNotFound, got %v", err)
	}
	if _, err := f.billSvc.SkipBill(other, created.ID); err != domain.ErrBillNotFound {
		t.Errorf("skip: expected ErrBillNotFound, got %v", err)
	}
	change := created
	change.Description = "Hijacked"
	if _, err := f.billSvc.UpdateBill(other, change); err != domain.ErrBillNotFound {
		t.Errorf("update: expected ErrBillNotFound, got %v", err)
	}
	if err := f.billSvc.DeleteBill(other, created.ID); err != domain.ErrBillNotFound {
		t.Errorf("delete: expected ErrBillNotFound, got %v", err)
	}

	stored, err := f.billSvc.GetBill(f.userID, created.ID)
	if err != nil || stored.Description != "Rent" || !stored.NextDueDate.Equal(created.NextDueDate) {
		t.Errorf("expected the bill untouched, got %+v (err %v)", stored, err)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected no transaction, got %d", n)
	}
}

func TestBillService_Delete(t *testing.T) {
	f := newBillFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.bill("Rent", 1))

	if err := f.billSvc.DeleteBill(f.userID, created.ID); err != nil {
		t.Fatalf("DeleteBill failed: %v", err)
	}
	if _, err := f.billSvc.GetBill(f.userID, created.ID); err != domain.ErrBillNotFound {
		t.Errorf("expected ErrBillNotFound after delete, got %v", err)
	}
}
