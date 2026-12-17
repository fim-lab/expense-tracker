package services

import (
	"errors"
	"testing"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestBudgetOrder(t *testing.T) {
	repos := memory.NewCleanRepositories()
	svc := NewBudgetService(repos.BudgetRepository(), repos.TransactionRepository(), repos.IncomeRepository())
	userID := 1

	create := func(name string, parentID *int) domain.Budget {
		t.Helper()
		if err := svc.CreateBudget(userID, domain.Budget{Name: name, LimitCents: 100, ParentID: parentID}); err != nil {
			t.Fatalf("could not create %q: %v", name, err)
		}
		budgets, _ := svc.GetBudgets(userID)
		for _, b := range budgets {
			if b.Name == name {
				return b
			}
		}
		t.Fatalf("%q not found", name)
		return domain.Budget{}
	}
	orderOf := func(id int) int {
		t.Helper()
		b, err := svc.GetBudget(userID, id)
		if err != nil {
			t.Fatalf("could not load budget %d: %v", id, err)
		}
		return b.SortOrder
	}

	food := create("Food", nil)
	rent := create("Rent", nil)
	fun := create("Fun", nil)
	snacks := create("Snacks", &food.ID)

	t.Run("new budgets go last among their siblings", func(t *testing.T) {
		if food.SortOrder != 0 || rent.SortOrder != 1 || fun.SortOrder != 2 || snacks.SortOrder != 0 {
			t.Errorf("unexpected orders %d %d %d %d", food.SortOrder, rent.SortOrder, fun.SortOrder, snacks.SortOrder)
		}
	})

	t.Run("reorder sets the positions of the list", func(t *testing.T) {
		if err := svc.ReorderBudgets(userID, []int{fun.ID, food.ID, rent.ID}); err != nil {
			t.Fatalf("reorder failed: %v", err)
		}
		if orderOf(fun.ID) != 0 || orderOf(food.ID) != 1 || orderOf(rent.ID) != 2 {
			t.Errorf("unexpected order %d %d %d", orderOf(fun.ID), orderOf(food.ID), orderOf(rent.ID))
		}
	})

	t.Run("an edit keeps the position, a new parent moves it to the end", func(t *testing.T) {
		b, _ := svc.GetBudget(userID, fun.ID)
		b.LimitCents = 200
		if err := svc.UpdateBudget(userID, b); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if orderOf(fun.ID) != 0 {
			t.Errorf("expected the position to stay, got %d", orderOf(fun.ID))
		}
		b.ParentID = &food.ID
		if err := svc.UpdateBudget(userID, b); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if orderOf(fun.ID) != 1 {
			t.Errorf("expected it after Snacks, got %d", orderOf(fun.ID))
		}
	})

	t.Run("budgets of different parents or users are refused", func(t *testing.T) {
		if err := svc.ReorderBudgets(userID, []int{rent.ID, snacks.ID}); !errors.Is(err, domain.ErrInvalidBudgetOrder) {
			t.Errorf("expected ErrInvalidBudgetOrder, got %v", err)
		}
		if err := svc.ReorderBudgets(2, []int{rent.ID}); !errors.Is(err, domain.ErrBudgetNotFound) {
			t.Errorf("expected ErrBudgetNotFound, got %v", err)
		}
	})
}
