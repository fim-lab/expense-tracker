package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type incomeFixture struct {
	repos     ports.Repositories
	incomeSvc ports.IncomeService
	txSvc     ports.TransactionService
	userID    int
	walletID  int
	livingID  int
	carID     int
	// the other user's wallet and budget
	foreignWalletID int
	foreignBudgetID int
}

func newIncomeFixture(t *testing.T, today time.Time) incomeFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()
	return newIncomeFixtureWith(t, repos, repos.IncomeRepository(), today)
}

// newIncomeFixtureWith lets a test hand the service a different income
// repository, e.g. one whose writes fail.
func newIncomeFixtureWith(t *testing.T, repos ports.Repositories, incomeRepo ports.IncomeRepository, today time.Time) incomeFixture {
	t.Helper()
	seed := []error{
		repos.WalletRepository().SaveWallet(domain.Wallet{ID: 1, UserID: 1, Name: "Giro"}),
		repos.BudgetRepository().SaveBudget(domain.Budget{ID: 2, UserID: 1, Name: "Living", LimitCents: 100000}),
		repos.BudgetRepository().SaveBudget(domain.Budget{ID: 5, UserID: 1, Name: "Car", LimitCents: 100000}),
		repos.WalletRepository().SaveWallet(domain.Wallet{ID: 3, UserID: 2, Name: "Other"}),
		repos.BudgetRepository().SaveBudget(domain.Budget{ID: 4, UserID: 2, Name: "Other", LimitCents: 100000}),
	}
	if err := errors.Join(seed...); err != nil {
		t.Fatalf("could not seed: %v", err)
	}

	txSvc := NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository())
	svc := NewIncomeService(incomeRepo, repos.WalletRepository(), repos.BudgetRepository(), repos.GoalRepository(), txSvc)
	svc.(*incomeService).now = func() time.Time { return today }

	return incomeFixture{repos: repos, incomeSvc: svc, txSvc: txSvc, userID: 1, walletID: 1, livingID: 2, carID: 5, foreignWalletID: 3, foreignBudgetID: 4}
}

// salary is 1000.00 split 700.00 to Living and 300.00 to Car.
func (f incomeFixture) salary(dueDay int) domain.RecurringIncome {
	return domain.RecurringIncome{
		Description:   "Salary",
		AmountInCents: 100000,
		Frequency:     domain.FrequencyMonthly,
		DueDay:        dueDay,
		WalletID:      f.walletID,
		Shares: []domain.IncomeShare{
			{BudgetID: f.livingID, AmountInCents: 70000},
			{BudgetID: f.carID, AmountInCents: 30000},
		},
	}
}

func (f incomeFixture) mustCreate(t *testing.T, i domain.RecurringIncome) domain.RecurringIncome {
	t.Helper()
	created, err := f.incomeSvc.CreateIncome(f.userID, i)
	if err != nil {
		t.Fatalf("creating income %q failed: %v", i.Description, err)
	}
	return created
}

func (f incomeFixture) transactionCount(t *testing.T) int {
	t.Helper()
	count, err := f.repos.TransactionRepository().GetTransactionCount(f.userID)
	if err != nil {
		t.Fatalf("could not count transactions: %v", err)
	}
	return count
}

func (f incomeFixture) balances(t *testing.T) (wallet, living, car int) {
	t.Helper()
	w, err1 := f.repos.WalletRepository().GetWalletByID(f.walletID)
	l, err2 := f.repos.BudgetRepository().GetBudgetByID(f.livingID)
	c, err3 := f.repos.BudgetRepository().GetBudgetByID(f.carID)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatalf("could not load balances: %v", err)
	}
	return w.BalanceCents, l.BalanceCents, c.BalanceCents
}

func TestIncomeService_Create(t *testing.T) {
	t.Run("derives the next due date, defaults the frequency and keeps the shares", func(t *testing.T) {
		f := newIncomeFixture(t, day(2026, time.December, 15))
		i := f.salary(28)
		i.Frequency = ""
		created := f.mustCreate(t, i)

		if created.ID == 0 || created.UserID != f.userID || created.Frequency != domain.FrequencyMonthly {
			t.Errorf("expected an id, the user and MONTHLY, got %+v", created)
		}
		if !created.NextDueDate.Equal(day(2026, time.December, 28)) {
			t.Errorf("expected next due 28 Dec, got %s", created.NextDueDate)
		}
		stored, err := f.incomeSvc.GetIncome(f.userID, created.ID)
		if err != nil {
			t.Fatalf("GetIncome failed: %v", err)
		}
		if len(stored.Shares) != 2 || stored.Shares[0] != i.Shares[0] || stored.Shares[1] != i.Shares[1] {
			t.Errorf("expected the shares in the order given, got %+v", stored.Shares)
		}
	})

	t.Run("quarterly due month is stored as its cycle start", func(t *testing.T) {
		f := newIncomeFixture(t, day(2026, time.December, 15))
		i := f.salary(1)
		i.Frequency = domain.FrequencyQuarterly
		i.DueMonth = 11
		created := f.mustCreate(t, i)
		if created.DueMonth != 2 || !created.NextDueDate.Equal(day(2027, time.February, 1)) {
			t.Errorf("expected cycle 2 and 1 Feb 2027, got %d and %s", created.DueMonth, created.NextDueDate)
		}
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		f := newIncomeFixture(t, day(2026, time.December, 15))
		cases := map[string]struct {
			change func(*domain.RecurringIncome)
			want   error
		}{
			"no description":  {func(i *domain.RecurringIncome) { i.Description = "" }, domain.ErrMissingDescription},
			"zero amount":     {func(i *domain.RecurringIncome) { i.AmountInCents = 0 }, domain.ErrInvalidAmount},
			"weekly":          {func(i *domain.RecurringIncome) { i.Frequency = "WEEKLY" }, domain.ErrInvalidFrequency},
			"due day 32":      {func(i *domain.RecurringIncome) { i.DueDay = 32 }, domain.ErrInvalidDueDay},
			"yearly no month": {func(i *domain.RecurringIncome) { i.Frequency = domain.FrequencyYearly }, domain.ErrInvalidDueMonth},
			"no shares":       {func(i *domain.RecurringIncome) { i.Shares = nil }, domain.ErrMissingIncomeShares},
			"money left over": {func(i *domain.RecurringIncome) { i.Shares[1].AmountInCents = 29999 }, domain.ErrUnassignedIncome},
			"over-assigned":   {func(i *domain.RecurringIncome) { i.Shares[1].AmountInCents = 30001 }, domain.ErrUnassignedIncome},
			"zero share": {func(i *domain.RecurringIncome) {
				i.Shares = append(i.Shares, domain.IncomeShare{BudgetID: 99, AmountInCents: 0})
			}, domain.ErrInvalidAmount},
			"negative share": {func(i *domain.RecurringIncome) {
				i.Shares[0].AmountInCents = 110000
				i.Shares[1].AmountInCents = -10000
			}, domain.ErrInvalidAmount},
			"same budget twice": {func(i *domain.RecurringIncome) { i.Shares[1].BudgetID = f.livingID }, domain.ErrDuplicateIncomeShare},
			"foreign wallet":    {func(i *domain.RecurringIncome) { i.WalletID = f.foreignWalletID }, domain.ErrWalletNotFound},
			"foreign budget":    {func(i *domain.RecurringIncome) { i.Shares[1].BudgetID = f.foreignBudgetID }, domain.ErrBudgetNotFound},
			"unknown budget":    {func(i *domain.RecurringIncome) { i.Shares[1].BudgetID = 999 }, domain.ErrBudgetNotFound},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				i := f.salary(1)
				c.change(&i)
				if _, err := f.incomeSvc.CreateIncome(f.userID, i); err != c.want {
					t.Errorf("expected %v, got %v", c.want, err)
				}
			})
		}
		if incomes, _ := f.incomeSvc.GetIncomes(f.userID); len(incomes) != 0 {
			t.Errorf("expected nothing saved, got %d incomes", len(incomes))
		}
	})
}

func TestIncomeService_GetIncomesSortedByDueDate(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	f.mustCreate(t, func() domain.RecurringIncome { i := f.salary(20); i.Description = "Late"; return i }())
	f.mustCreate(t, func() domain.RecurringIncome { i := f.salary(16); i.Description = "Soon"; return i }())
	f.mustCreate(t, func() domain.RecurringIncome { i := f.salary(1); i.Description = "Next year"; return i }())

	incomes, err := f.incomeSvc.GetIncomes(f.userID)
	if err != nil {
		t.Fatalf("GetIncomes failed: %v", err)
	}
	var got []string
	for _, i := range incomes {
		got = append(got, i.Description)
	}
	if len(got) != 3 || got[0] != "Soon" || got[1] != "Late" || got[2] != "Next year" {
		t.Errorf("expected Soon, Late, Next year, got %v", got)
	}
	if others, _ := f.incomeSvc.GetIncomes(2); len(others) != 0 {
		t.Errorf("expected the other user to see no incomes, got %d", len(others))
	}
}

func TestIncomeService_Earn(t *testing.T) {
	f := newIncomeFixture(t, time.Date(2026, time.December, 18, 8, 0, 0, 0, time.UTC))
	i := f.salary(31)
	i.NextDueDate = day(2026, time.December, 31)
	created := f.mustCreate(t, i)

	earned, err := f.incomeSvc.EarnIncome(f.userID, created.ID)
	if err != nil {
		t.Fatalf("EarnIncome failed: %v", err)
	}
	if !earned.NextDueDate.Equal(day(2027, time.January, 31)) {
		t.Errorf("expected next due 31 Jan 2027, got %s", earned.NextDueDate)
	}
	stored, _ := f.incomeSvc.GetIncome(f.userID, created.ID)
	if !stored.NextDueDate.Equal(earned.NextDueDate) {
		t.Errorf("expected the advanced date to be stored, got %s", stored.NextDueDate)
	}

	txs, err := f.repos.TransactionRepository().FindTransactionsByUser(f.userID, 10, 0)
	if err != nil || len(txs) != 2 {
		t.Fatalf("expected one transaction per share (2), got %d (err %v)", len(txs), err)
	}
	byBudget := map[int]int{}
	for _, dto := range txs {
		tx, err := f.repos.TransactionRepository().GetTransactionByID(dto.ID)
		if err != nil {
			t.Fatalf("could not load transaction %d: %v", dto.ID, err)
		}
		if tx.Type != domain.Income || tx.Description != "Salary" || tx.WalletID != f.walletID || tx.BudgetID == nil {
			t.Errorf("expected an income 'Salary' on the wallet with a budget, got %+v", tx)
			continue
		}
		if !tx.Date.Equal(day(2026, time.December, 18)) {
			t.Errorf("expected the transaction dated on the day it was earned, got %s", tx.Date)
		}
		byBudget[*tx.BudgetID] = tx.AmountInCents
	}
	if byBudget[f.livingID] != 70000 || byBudget[f.carID] != 30000 {
		t.Errorf("expected 70000 to Living and 30000 to Car, got %v", byBudget)
	}

	wallet, living, car := f.balances(t)
	if wallet != 100000 || living != 70000 || car != 30000 {
		t.Errorf("expected balances 100000/70000/30000, got %d/%d/%d", wallet, living, car)
	}
}

func TestIncomeService_EarnQuarterlyMovesThreeMonths(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	i := f.salary(30)
	i.Frequency = domain.FrequencyQuarterly
	i.DueMonth = 11
	i.NextDueDate = day(2026, time.November, 30)
	created := f.mustCreate(t, i)

	earned, err := f.incomeSvc.EarnIncome(f.userID, created.ID)
	if err != nil {
		t.Fatalf("EarnIncome failed: %v", err)
	}
	if !earned.NextDueDate.Equal(day(2027, time.February, 28)) {
		t.Errorf("expected next due 28 Feb 2027, got %s", earned.NextDueDate)
	}
}

// failingUpdates is the memory income repository with UpdateIncome broken,
// to see EarnIncome take its transactions back when it cannot advance.
type failingUpdates struct {
	ports.IncomeRepository
}

var errUpdateFailed = errors.New("update failed")

func (failingUpdates) UpdateIncome(domain.RecurringIncome) error {
	return errUpdateFailed
}

func TestIncomeService_EarnRollsBackWhenTheAdvanceFails(t *testing.T) {
	repos := memory.NewCleanRepositories()
	f := newIncomeFixtureWith(t, repos, failingUpdates{repos.IncomeRepository()}, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(20))

	if _, err := f.incomeSvc.EarnIncome(f.userID, created.ID); !errors.Is(err, errUpdateFailed) {
		t.Fatalf("expected the update error, got %v", err)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected the transactions to be rolled back, got %d", n)
	}
	wallet, living, car := f.balances(t)
	if wallet != 0 || living != 0 || car != 0 {
		t.Errorf("expected all balances back at 0, got %d/%d/%d", wallet, living, car)
	}
	stored, _ := f.incomeSvc.GetIncome(f.userID, created.ID)
	if !stored.NextDueDate.Equal(created.NextDueDate) {
		t.Errorf("expected the due date unchanged, got %s", stored.NextDueDate)
	}
}

func TestTransactionService_CreateTransactionsIsAllOrNothing(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	living, foreign := f.livingID, f.foreignBudgetID
	ts := []domain.Transaction{
		{WalletID: f.walletID, BudgetID: &living, AmountInCents: 100, Type: domain.Income, Description: "ok"},
		{WalletID: f.walletID, BudgetID: &foreign, AmountInCents: 100, Type: domain.Income, Description: "foreign"},
	}
	if _, err := f.txSvc.CreateTransactions(f.userID, ts); err != domain.ErrBudgetNotFound {
		t.Fatalf("expected ErrBudgetNotFound, got %v", err)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected nothing booked, got %d transactions", n)
	}
	if wallet, _, _ := f.balances(t); wallet != 0 {
		t.Errorf("expected the wallet untouched, got %d", wallet)
	}
}

func TestIncomeService_SkipAdvancesWithoutTransaction(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(16))

	skipped, err := f.incomeSvc.SkipIncome(f.userID, created.ID)
	if err != nil {
		t.Fatalf("SkipIncome failed: %v", err)
	}
	if !skipped.NextDueDate.Equal(day(2027, time.January, 16)) {
		t.Errorf("expected next due 16 Jan 2027, got %s", skipped.NextDueDate)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected no transaction, got %d", n)
	}
}

func TestIncomeService_Update(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(20))

	t.Run("replaces the shares and moves to the new due day", func(t *testing.T) {
		change := created
		change.NextDueDate = time.Time{}
		change.DueDay = 25
		change.AmountInCents = 120000
		change.Shares = []domain.IncomeShare{{BudgetID: f.carID, AmountInCents: 120000}}
		updated, err := f.incomeSvc.UpdateIncome(f.userID, change)
		if err != nil {
			t.Fatalf("UpdateIncome failed: %v", err)
		}
		if !updated.NextDueDate.Equal(day(2026, time.December, 25)) {
			t.Errorf("expected 25 Dec, got %s", updated.NextDueDate)
		}
		stored, _ := f.incomeSvc.GetIncome(f.userID, created.ID)
		if stored.AmountInCents != 120000 || len(stored.Shares) != 1 || stored.Shares[0].BudgetID != f.carID {
			t.Errorf("expected one share of 120000 to Car, got %+v", stored)
		}
	})

	t.Run("rejects unassigned money and a foreign budget", func(t *testing.T) {
		change := created
		change.AmountInCents = 200000
		if _, err := f.incomeSvc.UpdateIncome(f.userID, change); err != domain.ErrUnassignedIncome {
			t.Errorf("expected ErrUnassignedIncome, got %v", err)
		}
		change = created
		change.Shares = []domain.IncomeShare{{BudgetID: f.foreignBudgetID, AmountInCents: 100000}}
		if _, err := f.incomeSvc.UpdateIncome(f.userID, change); err != domain.ErrBudgetNotFound {
			t.Errorf("expected ErrBudgetNotFound, got %v", err)
		}
	})

	t.Run("changing a returned income does not change the stored one", func(t *testing.T) {
		got, _ := f.incomeSvc.GetIncome(f.userID, created.ID)
		got.Shares[0].AmountInCents = 1
		again, _ := f.incomeSvc.GetIncome(f.userID, created.ID)
		if again.Shares[0].AmountInCents == 1 {
			t.Errorf("expected the stored shares to be a copy")
		}
	})
}

func TestIncomeService_OtherUserCannotTouchIncome(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(20))
	other := 2

	if _, err := f.incomeSvc.GetIncome(other, created.ID); err != domain.ErrIncomeNotFound {
		t.Errorf("get: expected ErrIncomeNotFound, got %v", err)
	}
	if _, err := f.incomeSvc.EarnIncome(other, created.ID); err != domain.ErrIncomeNotFound {
		t.Errorf("earn: expected ErrIncomeNotFound, got %v", err)
	}
	if _, err := f.incomeSvc.SkipIncome(other, created.ID); err != domain.ErrIncomeNotFound {
		t.Errorf("skip: expected ErrIncomeNotFound, got %v", err)
	}
	change := created
	change.Description = "Hijacked"
	if _, err := f.incomeSvc.UpdateIncome(other, change); err != domain.ErrIncomeNotFound {
		t.Errorf("update: expected ErrIncomeNotFound, got %v", err)
	}
	if err := f.incomeSvc.DeleteIncome(other, created.ID); err != domain.ErrIncomeNotFound {
		t.Errorf("delete: expected ErrIncomeNotFound, got %v", err)
	}

	stored, err := f.incomeSvc.GetIncome(f.userID, created.ID)
	if err != nil || stored.Description != "Salary" || !stored.NextDueDate.Equal(created.NextDueDate) {
		t.Errorf("expected the income untouched, got %+v (err %v)", stored, err)
	}
	if n := f.transactionCount(t); n != 0 {
		t.Errorf("expected no transaction, got %d", n)
	}
}

func TestIncomeService_Delete(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(1))

	if err := f.incomeSvc.DeleteIncome(f.userID, created.ID); err != nil {
		t.Fatalf("DeleteIncome failed: %v", err)
	}
	if _, err := f.incomeSvc.GetIncome(f.userID, created.ID); err != domain.ErrIncomeNotFound {
		t.Errorf("expected ErrIncomeNotFound after delete, got %v", err)
	}
}

func TestIncomeService_BudgetAndWalletInUseCannotBeDeleted(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	created := f.mustCreate(t, f.salary(1))
	budgetSvc := NewBudgetService(f.repos.BudgetRepository(), f.repos.TransactionRepository(), f.repos.IncomeRepository())
	walletSvc := NewWalletService(f.repos.WalletRepository(), f.repos.TransactionRepository(), f.repos.IncomeRepository(), f.repos.DebtRepository())

	if err := budgetSvc.DeleteBudget(f.userID, f.carID); err != domain.ErrUsedByIncome {
		t.Errorf("budget: expected ErrUsedByIncome, got %v", err)
	}
	if b, _ := budgetSvc.GetBudget(f.userID, f.carID); b.CanDelete {
		t.Errorf("budget: expected CanDelete false")
	}
	if err := walletSvc.DeleteWallet(f.userID, f.walletID); err != domain.ErrUsedByIncome {
		t.Errorf("wallet: expected ErrUsedByIncome, got %v", err)
	}
	if w, _ := walletSvc.GetWallet(f.userID, f.walletID); w.CanDelete {
		t.Errorf("wallet: expected CanDelete false")
	}

	if err := f.incomeSvc.DeleteIncome(f.userID, created.ID); err != nil {
		t.Fatalf("DeleteIncome failed: %v", err)
	}
	if b, _ := budgetSvc.GetBudget(f.userID, f.carID); !b.CanDelete {
		t.Errorf("budget: expected CanDelete once the income is gone")
	}
	if err := budgetSvc.DeleteBudget(f.userID, f.carID); err != nil {
		t.Errorf("budget: expected delete to work once the income is gone, got %v", err)
	}
}

func TestDeleteAllUserDataRemovesIncomes(t *testing.T) {
	f := newIncomeFixture(t, day(2026, time.December, 15))
	f.mustCreate(t, f.salary(1))
	importSvc := NewImportService(
		f.repos.UserRepository(),
		f.repos.BudgetRepository(),
		f.repos.BudgetGroupRepository(),
		f.repos.WalletRepository(),
		f.repos.DepotRepository(),
		f.repos.TransactionRepository(),
		f.repos.TradeRepository(),
		f.repos.BillRepository(),
		f.repos.IncomeRepository(),
		f.repos.DebtRepository(),
		f.repos.PensionRepository(),
		f.repos.AssetRepository(),
		f.repos.GoalRepository(),
		f.repos.TagRepository(),
		NewStockService(f.repos.StockRepository(), f.repos.TradeRepository(), nil),
	)
	if err := importSvc.DeleteAllUserData(f.userID); err != nil {
		t.Fatalf("DeleteAllUserData failed: %v", err)
	}
	if incomes, _ := f.incomeSvc.GetIncomes(f.userID); len(incomes) != 0 {
		t.Errorf("expected no incomes left, got %d", len(incomes))
	}
}
