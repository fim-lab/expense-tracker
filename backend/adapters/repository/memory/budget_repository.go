package memory

import (
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type BudgetRepository struct {
	repo *inMemoryRepositories
}

func (r *BudgetRepository) SaveBudget(b domain.Budget) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if b.ID == 0 {
		b.ID = r.repo.nextID()
	}
	r.repo.budgets[b.ID] = b
	return nil
}

func (r *BudgetRepository) GetBudgetByID(id int) (domain.Budget, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	b, ok := r.repo.budgets[id]
	if !ok {
		return domain.Budget{}, domain.ErrBudgetNotFound
	}
	return b, nil
}

func (r *BudgetRepository) FindBudgetsByUser(userID int) ([]domain.Budget, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Budget
	for _, b := range r.repo.budgets {
		if b.UserID == userID {
			res = append(res, b)
		}
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	return res, nil
}

func (r *BudgetRepository) DeleteBudget(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	delete(r.repo.budgets, id)
	// Like ON DELETE SET NULL on the budgets of a debt.
	for debtID, d := range r.repo.debts {
		if d.BudgetID != nil && *d.BudgetID == id {
			d.BudgetID = nil
		}
		if d.RepaymentBudgetID != nil && *d.RepaymentBudgetID == id {
			d.RepaymentBudgetID = nil
		}
		r.repo.debts[debtID] = d
	}
	return nil
}

func (r *BudgetRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, b := range r.repo.budgets {
		if b.UserID == userID {
			delete(r.repo.budgets, id)
		}
	}
	return nil
}

func (r *BudgetRepository) CreateBudgetTransfer(fromID, toID, amount int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	fromBudget, ok := r.repo.budgets[fromID]
	if !ok {
		return domain.ErrBudgetNotFound
	}
	toBudget, ok := r.repo.budgets[toID]
	if !ok {
		return domain.ErrBudgetNotFound
	}

	fromBudget.BalanceCents -= amount
	toBudget.BalanceCents += amount
	r.repo.budgets[fromID] = fromBudget
	r.repo.budgets[toID] = toBudget

	return nil
}

func (r *BudgetRepository) UpdateBudget(b domain.Budget) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existingBudget, ok := r.repo.budgets[b.ID]
	if !ok {
		return domain.ErrBudgetNotFound
	}
	existingBudget.Name = b.Name
	existingBudget.LimitCents = b.LimitCents
	existingBudget.GroupID = b.GroupID
	existingBudget.ParentID = b.ParentID
	existingBudget.Color = b.Color
	existingBudget.Icon = b.Icon
	existingBudget.SortOrder = b.SortOrder
	r.repo.budgets[b.ID] = existingBudget
	return nil
}

func (r *BudgetRepository) SetBudgetVisibility(id int, visible bool) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existingBudget, ok := r.repo.budgets[id]
	if !ok {
		return domain.ErrBudgetNotFound
	}
	existingBudget.Visible = visible
	r.repo.budgets[id] = existingBudget
	return nil
}

func (r *BudgetRepository) RecalculateBudgetBalances(userID int) ([]domain.Budget, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	sums := make(map[int]int)
	for _, t := range r.repo.transactions {
		if t.BudgetID == nil {
			continue
		}
		amount := t.AmountInCents
		if t.Type == domain.Expense {
			amount = -amount
		}
		sums[*t.BudgetID] += amount
	}

	var res []domain.Budget
	for id, b := range r.repo.budgets {
		if b.UserID != userID {
			continue
		}
		b.BalanceCents = sums[id]
		r.repo.budgets[id] = b
		res = append(res, b)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	return res, nil
}

func (r *BudgetRepository) SetBudgetOrder(ids []int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for i, id := range ids {
		if b, ok := r.repo.budgets[id]; ok {
			b.SortOrder = i
			r.repo.budgets[id] = b
		}
	}
	return nil
}
