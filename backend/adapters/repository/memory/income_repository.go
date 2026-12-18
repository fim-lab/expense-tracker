package memory

import (
	"slices"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type IncomeRepository struct {
	repo *inMemoryRepositories
}

// withOwnShares copies the shares slice so a caller changing its income can
// not change the stored one, as with a real database.
func withOwnShares(i domain.RecurringIncome) domain.RecurringIncome {
	i.Shares = slices.Clone(i.Shares)
	return i
}

func (r *IncomeRepository) SaveIncome(i domain.RecurringIncome) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	i.ID = r.repo.nextID()
	r.repo.incomes[i.ID] = withOwnShares(i)
	return i.ID, nil
}

func (r *IncomeRepository) GetIncomeByID(id int) (domain.RecurringIncome, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	i, ok := r.repo.incomes[id]
	if !ok {
		return domain.RecurringIncome{}, domain.ErrIncomeNotFound
	}
	return withOwnShares(i), nil
}

func (r *IncomeRepository) FindIncomesByUser(userID int) ([]domain.RecurringIncome, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.RecurringIncome
	for _, i := range r.repo.incomes {
		if i.UserID == userID {
			res = append(res, withOwnShares(i))
		}
	}
	return res, nil
}

func (r *IncomeRepository) UpdateIncome(i domain.RecurringIncome) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existing, ok := r.repo.incomes[i.ID]
	if !ok || existing.UserID != i.UserID {
		return domain.ErrIncomeNotFound
	}
	r.repo.incomes[i.ID] = withOwnShares(i)
	return nil
}

func (r *IncomeRepository) DeleteIncome(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.incomes[id]; !ok {
		return domain.ErrIncomeNotFound
	}
	delete(r.repo.incomes, id)
	return nil
}

func (r *IncomeRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, i := range r.repo.incomes {
		if i.UserID == userID {
			delete(r.repo.incomes, id)
		}
	}
	return nil
}

func (r *IncomeRepository) CountIncomesByBudgetID(budgetID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, i := range r.repo.incomes {
		for _, share := range i.Shares {
			if share.BudgetID == budgetID {
				count++
				break
			}
		}
	}
	return count, nil
}

func (r *IncomeRepository) CountIncomesByGoalID(goalID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, i := range r.repo.incomes {
		for _, share := range i.Shares {
			if share.GoalID == goalID {
				count++
				break
			}
		}
	}
	return count, nil
}

func (r *IncomeRepository) CountIncomesByWalletID(walletID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, i := range r.repo.incomes {
		if i.WalletID == walletID {
			count++
		}
	}
	return count, nil
}
