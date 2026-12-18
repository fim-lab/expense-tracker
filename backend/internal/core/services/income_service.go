package services

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type incomeService struct {
	incomeRepo         ports.IncomeRepository
	walletRepo         ports.WalletRepository
	budgetRepo         ports.BudgetRepository
	goalRepo           ports.GoalRepository
	transactionService ports.TransactionService
	now                func() time.Time
}

func NewIncomeService(
	incomeRepo ports.IncomeRepository,
	walletRepo ports.WalletRepository,
	budgetRepo ports.BudgetRepository,
	goalRepo ports.GoalRepository,
	transactionService ports.TransactionService,
) ports.IncomeService {
	return &incomeService{
		incomeRepo:         incomeRepo,
		walletRepo:         walletRepo,
		budgetRepo:         budgetRepo,
		goalRepo:           goalRepo,
		transactionService: transactionService,
		now:                time.Now,
	}
}

func (s *incomeService) CreateIncome(userID int, i domain.RecurringIncome) (domain.RecurringIncome, error) {
	i.ID = 0
	i.UserID = userID
	if i.Frequency == "" {
		i.Frequency = domain.FrequencyMonthly
	}
	i.Normalize()
	if err := s.validate(userID, i); err != nil {
		return domain.RecurringIncome{}, err
	}

	if i.NextDueDate.IsZero() {
		i.NextDueDate = domain.FirstDueDate(s.now(), i)
	} else {
		i.NextDueDate = domain.AlignDueDate(i.NextDueDate.UTC(), i)
	}

	id, err := s.incomeRepo.SaveIncome(i)
	if err != nil {
		return domain.RecurringIncome{}, err
	}
	i.ID = id
	return i, nil
}

func (s *incomeService) GetIncome(userID int, id int) (domain.RecurringIncome, error) {
	return s.findOwned(userID, id)
}

func (s *incomeService) GetIncomes(userID int) ([]domain.RecurringIncome, error) {
	incomes, err := s.incomeRepo.FindIncomesByUser(userID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(incomes, func(a, b int) bool {
		x, y := incomes[a], incomes[b]
		if !x.NextDueDate.Equal(y.NextDueDate) {
			return x.NextDueDate.Before(y.NextDueDate)
		}
		if x.Description != y.Description {
			return x.Description < y.Description
		}
		return x.ID < y.ID
	})
	return incomes, nil
}

func (s *incomeService) UpdateIncome(userID int, i domain.RecurringIncome) (domain.RecurringIncome, error) {
	existing, err := s.findOwned(userID, i.ID)
	if err != nil {
		return domain.RecurringIncome{}, err
	}

	i.UserID = userID
	if i.Frequency == "" {
		i.Frequency = existing.Frequency
	}
	i.Normalize()
	if err := s.validate(userID, i); err != nil {
		return domain.RecurringIncome{}, err
	}

	// As for bills: without an explicit date the income stays in the month it
	// is due in, or moves forward to the next month that fits a changed
	// frequency or due month, on the (possibly changed) due day.
	if i.NextDueDate.IsZero() {
		i.NextDueDate = existing.NextDueDate
	}
	i.NextDueDate = domain.AlignDueDate(i.NextDueDate.UTC(), i)

	if err := s.incomeRepo.UpdateIncome(i); err != nil {
		return domain.RecurringIncome{}, err
	}
	return i, nil
}

func (s *incomeService) DeleteIncome(userID int, id int) error {
	if _, err := s.findOwned(userID, id); err != nil {
		return err
	}
	return s.incomeRepo.DeleteIncome(id)
}

func (s *incomeService) EarnIncome(userID int, id int) (domain.RecurringIncome, error) {
	income, err := s.findOwned(userID, id)
	if err != nil {
		return domain.RecurringIncome{}, err
	}
	// The budgets and goals were checked when the income was saved; check
	// again, one may have changed hands or vanished since.
	if err := s.validate(userID, income); err != nil {
		return domain.RecurringIncome{}, err
	}

	today := s.now()
	date := domain.CalendarDate(today.Year(), today.Month(), today.Day())
	transactions := make([]domain.Transaction, 0, len(income.Shares))
	for _, share := range income.Shares {
		isPending := false
		transaction := domain.Transaction{
			Date:          date,
			WalletID:      income.WalletID,
			Description:   income.Description,
			AmountInCents: share.AmountInCents,
			Type:          domain.Income,
			IsPending:     &isPending,
		}
		if share.GoalID > 0 {
			goalID := share.GoalID
			transaction.GoalID = &goalID
		} else {
			budgetID := share.BudgetID
			transaction.BudgetID = &budgetID
		}
		transactions = append(transactions, transaction)
	}
	transactionIDs, err := s.transactionService.CreateTransactions(userID, transactions)
	if err != nil {
		return domain.RecurringIncome{}, fmt.Errorf("could not book income: %w", err)
	}

	advanced, err := s.advance(income)
	if err != nil {
		// Without the advance, the income would still be due and a second
		// click would book it twice: take the transactions back.
		var rollbackErrs []error
		for _, transactionID := range transactionIDs {
			if delErr := s.transactionService.DeleteTransaction(userID, transactionID); delErr != nil {
				rollbackErrs = append(rollbackErrs, fmt.Errorf("transaction %d: %w", transactionID, delErr))
			}
		}
		if len(rollbackErrs) > 0 {
			return domain.RecurringIncome{}, fmt.Errorf("could not advance income (%v) and could not roll back: %w", err, errors.Join(rollbackErrs...))
		}
		return domain.RecurringIncome{}, err
	}
	return advanced, nil
}

func (s *incomeService) SkipIncome(userID int, id int) (domain.RecurringIncome, error) {
	income, err := s.findOwned(userID, id)
	if err != nil {
		return domain.RecurringIncome{}, err
	}
	return s.advance(income)
}

func (s *incomeService) advance(income domain.RecurringIncome) (domain.RecurringIncome, error) {
	income.NextDueDate = domain.AdvanceDueDate(income.NextDueDate.UTC(), income)
	if err := s.incomeRepo.UpdateIncome(income); err != nil {
		return domain.RecurringIncome{}, err
	}
	return income, nil
}

// validate checks the income itself, and that the wallet and every budget and
// goal of its shares belong to the user.
func (s *incomeService) validate(userID int, i domain.RecurringIncome) error {
	if err := i.Validate(); err != nil {
		return err
	}
	wallet, err := s.walletRepo.GetWalletByID(i.WalletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
	}
	for _, share := range i.Shares {
		if share.GoalID > 0 {
			goal, err := s.goalRepo.GetGoalByID(share.GoalID)
			if err != nil || goal.UserID != userID {
				return domain.ErrGoalNotFound
			}
			continue
		}
		budget, err := s.budgetRepo.GetBudgetByID(share.BudgetID)
		if err != nil || budget.UserID != userID {
			return domain.ErrBudgetNotFound
		}
	}
	return nil
}

func (s *incomeService) findOwned(userID int, id int) (domain.RecurringIncome, error) {
	income, err := s.incomeRepo.GetIncomeByID(id)
	if err != nil {
		return domain.RecurringIncome{}, err
	}
	if income.UserID != userID {
		return domain.RecurringIncome{}, domain.ErrIncomeNotFound
	}
	return income, nil
}
