package services

import (
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type budgetService struct {
	budgetRepo      ports.BudgetRepository
	transactionRepo ports.TransactionRepository
	incomeRepo      ports.IncomeRepository
}

func NewBudgetService(budgetRepo ports.BudgetRepository, transactionRepo ports.TransactionRepository, incomeRepo ports.IncomeRepository) ports.BudgetService {
	return &budgetService{budgetRepo: budgetRepo, transactionRepo: transactionRepo, incomeRepo: incomeRepo}
}

func (s *budgetService) CreateBudget(userID int, b domain.Budget) error {
	b.UserID = userID
	b.Visible = true

	if strings.TrimSpace(b.Name) == "" {
		return domain.ErrMissingBudget
	}

	if b.LimitCents <= 0 {
		return domain.ErrInvalidAmount
	}

	return s.budgetRepo.SaveBudget(b)
}

func (s *budgetService) GetBudget(userID int, id int) (domain.Budget, error) {
	budget, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return domain.Budget{}, err
	}

	if budget.UserID != userID {
		return domain.Budget{}, domain.ErrUnauthorized
	}

	if budget.CanDelete, err = s.canDelete(budget); err != nil {
		return domain.Budget{}, err
	}

	return budget, nil
}

func (s *budgetService) GetBudgets(userID int) ([]domain.Budget, error) {
	budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return nil, err
	}

	for i := range budgets {
		if budgets[i].CanDelete, err = s.canDelete(budgets[i]); err != nil {
			return nil, err
		}
	}

	return budgets, nil
}

func (s *budgetService) GetTotalOfBudgets(userID int) (int, error) {
	budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return 0, err
	}

	var totalBalance int
	for _, b := range budgets {
		totalBalance += b.BalanceCents
	}

	return totalBalance, nil
}

func (s *budgetService) UpdateBudget(userID int, budget domain.Budget) error {
	existingBudget, err := s.budgetRepo.GetBudgetByID(budget.ID)
	if err != nil {
		return err
	}

	if existingBudget.UserID != userID {
		return domain.ErrUnauthorized
	}

	if strings.TrimSpace(budget.Name) == "" {
		return domain.ErrMissingDescription
	}
	if budget.LimitCents <= 0 {
		return domain.ErrInvalidAmount
	}

	return s.budgetRepo.UpdateBudget(budget)
}

func (s *budgetService) SetBudgetVisibility(userID, id int, visible bool) error {
	existing, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}

	return s.budgetRepo.SetBudgetVisibility(id, visible)
}

func (s *budgetService) CreateBudgetTransfer(userID, fromBudgetID, toBudgetID, amount int) error {
	if fromBudgetID == toBudgetID {
		return domain.ErrSameBudgetTransfer
	}

	if amount <= 0 {
		return domain.ErrInvalidAmount
	}

	fromBudget, err := s.budgetRepo.GetBudgetByID(fromBudgetID)
	if err != nil || fromBudget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	toBudget, err := s.budgetRepo.GetBudgetByID(toBudgetID)
	if err != nil || toBudget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	return s.budgetRepo.CreateBudgetTransfer(fromBudgetID, toBudgetID, amount)
}

func (s *budgetService) RecalculateBudgetBalances(userID int) ([]domain.Budget, error) {
	budgets, err := s.budgetRepo.RecalculateBudgetBalances(userID)
	if err != nil {
		return nil, err
	}

	for i := range budgets {
		if budgets[i].CanDelete, err = s.canDelete(budgets[i]); err != nil {
			return nil, err
		}
	}

	return budgets, nil
}

func (s *budgetService) DeleteBudget(userID int, id int) error {
	existing, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	transactionCount, err := s.transactionRepo.CountTransactionsByBudgetID(id)
	if err != nil {
		return err
	}
	if transactionCount > 0 {
		return domain.ErrNotEmpty
	}
	incomeCount, err := s.incomeRepo.CountIncomesByBudgetID(id)
	if err != nil {
		return err
	}
	if incomeCount > 0 {
		return domain.ErrUsedByIncome
	}

	return s.budgetRepo.DeleteBudget(id)
}

// canDelete mirrors DeleteBudget: a budget can only go when it is empty, has no
// transactions and no recurring income uses it.
func (s *budgetService) canDelete(budget domain.Budget) (bool, error) {
	if budget.BalanceCents != 0 {
		return false, nil
	}
	count, err := s.transactionRepo.CountTransactionsByBudgetID(budget.ID)
	if err != nil || count > 0 {
		return false, err
	}
	count, err = s.incomeRepo.CountIncomesByBudgetID(budget.ID)
	if err != nil || count > 0 {
		return false, err
	}
	return true, nil
}
