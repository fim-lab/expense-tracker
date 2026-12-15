package services

import (
	"fmt"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type billService struct {
	billRepo           ports.BillRepository
	walletRepo         ports.WalletRepository
	budgetRepo         ports.BudgetRepository
	transactionService ports.TransactionService
	now                func() time.Time
}

func NewBillService(
	billRepo ports.BillRepository,
	walletRepo ports.WalletRepository,
	budgetRepo ports.BudgetRepository,
	transactionService ports.TransactionService,
) ports.BillService {
	return &billService{
		billRepo:           billRepo,
		walletRepo:         walletRepo,
		budgetRepo:         budgetRepo,
		transactionService: transactionService,
		now:                time.Now,
	}
}

func (s *billService) CreateBill(userID int, b domain.Bill) (domain.Bill, error) {
	b.ID = 0
	b.UserID = userID
	if b.Frequency == "" {
		b.Frequency = domain.FrequencyMonthly
	}
	b.Normalize()
	if err := s.validate(userID, b); err != nil {
		return domain.Bill{}, err
	}

	if b.NextDueDate.IsZero() {
		b.NextDueDate = domain.FirstDueDate(s.now(), b)
	} else {
		b.NextDueDate = domain.AlignDueDate(b.NextDueDate.UTC(), b)
	}

	id, err := s.billRepo.SaveBill(b)
	if err != nil {
		return domain.Bill{}, err
	}
	b.ID = id
	return b, nil
}

func (s *billService) GetBill(userID int, id int) (domain.Bill, error) {
	return s.findOwned(userID, id)
}

func (s *billService) GetBills(userID int) ([]domain.Bill, error) {
	bills, err := s.billRepo.FindBillsByUser(userID)
	if err != nil {
		return nil, err
	}
	sortBillsByDueDate(bills)
	return bills, nil
}

func (s *billService) UpdateBill(userID int, b domain.Bill) (domain.Bill, error) {
	existing, err := s.findOwned(userID, b.ID)
	if err != nil {
		return domain.Bill{}, err
	}

	b.UserID = userID
	if b.Frequency == "" {
		b.Frequency = existing.Frequency
	}
	b.Normalize()
	if err := s.validate(userID, b); err != nil {
		return domain.Bill{}, err
	}

	// Without an explicit date the bill stays in the month it is due in, or
	// moves forward to the next month that fits a changed frequency or due
	// month, on the (possibly changed) due day.
	if b.NextDueDate.IsZero() {
		b.NextDueDate = existing.NextDueDate
	}
	b.NextDueDate = domain.AlignDueDate(b.NextDueDate.UTC(), b)

	if err := s.billRepo.UpdateBill(b); err != nil {
		return domain.Bill{}, err
	}
	return b, nil
}

func (s *billService) DeleteBill(userID int, id int) error {
	if _, err := s.findOwned(userID, id); err != nil {
		return err
	}
	return s.billRepo.DeleteBill(id)
}

func (s *billService) PayBill(userID int, id int) (domain.Bill, error) {
	bill, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Bill{}, err
	}

	budgetID := bill.BudgetID
	isPending := false
	isDebt := false
	today := s.now()
	transaction := domain.Transaction{
		Date:          domain.CalendarDate(today.Year(), today.Month(), today.Day()),
		BudgetID:      &budgetID,
		WalletID:      bill.WalletID,
		Description:   bill.Description,
		AmountInCents: bill.AmountInCents,
		Type:          domain.Expense,
		IsPending:     &isPending,
		IsDebt:        &isDebt,
	}
	transactionID, err := s.transactionService.CreateTransaction(userID, transaction)
	if err != nil {
		return domain.Bill{}, fmt.Errorf("could not book bill: %w", err)
	}

	advanced, err := s.advance(bill)
	if err != nil {
		// Without the advance, the bill would still be due and a second click
		// would book it twice: take the transaction back.
		if delErr := s.transactionService.DeleteTransaction(userID, transactionID); delErr != nil {
			return domain.Bill{}, fmt.Errorf("could not advance bill (%v) and could not roll back transaction %d: %w", err, transactionID, delErr)
		}
		return domain.Bill{}, err
	}
	return advanced, nil
}

func (s *billService) SkipBill(userID int, id int) (domain.Bill, error) {
	bill, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Bill{}, err
	}
	return s.advance(bill)
}

func (s *billService) advance(bill domain.Bill) (domain.Bill, error) {
	bill.NextDueDate = domain.AdvanceDueDate(bill.NextDueDate.UTC(), bill)
	if err := s.billRepo.UpdateBill(bill); err != nil {
		return domain.Bill{}, err
	}
	return bill, nil
}

func (s *billService) validate(userID int, b domain.Bill) error {
	if err := b.Validate(); err != nil {
		return err
	}
	wallet, err := s.walletRepo.GetWalletByID(b.WalletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
	}
	budget, err := s.budgetRepo.GetBudgetByID(b.BudgetID)
	if err != nil || budget.UserID != userID {
		return domain.ErrBudgetNotFound
	}
	return nil
}

func (s *billService) findOwned(userID int, id int) (domain.Bill, error) {
	bill, err := s.billRepo.GetBillByID(id)
	if err != nil {
		return domain.Bill{}, err
	}
	if bill.UserID != userID {
		return domain.Bill{}, domain.ErrBillNotFound
	}
	return bill, nil
}

func sortBillsByDueDate(bills []domain.Bill) {
	sort.SliceStable(bills, func(i, j int) bool {
		a, b := bills[i], bills[j]
		if !a.NextDueDate.Equal(b.NextDueDate) {
			return a.NextDueDate.Before(b.NextDueDate)
		}
		if a.Description != b.Description {
			return a.Description < b.Description
		}
		return a.ID < b.ID
	})
}
