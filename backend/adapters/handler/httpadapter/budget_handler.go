package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
	"github.com/go-chi/chi/v5"
)

type BudgetHandler struct {
	service ports.BudgetService
}

func NewBudgetHandler(service *ports.BudgetService) *BudgetHandler {
	return &BudgetHandler{service: *service}
}

func (h *BudgetHandler) GetBudgets(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgets, err := h.service.GetBudgets(userID)
	if err != nil {
		log.Printf("Error fetching budgets: %v", err)
		http.Error(w, "Could not fetch budgets", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(budgets)
}

func (h *BudgetHandler) CreateBudget(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	var budget domain.Budget

	err := json.NewDecoder(r.Body).Decode(&budget)
	if err != nil {
		log.Printf("JSON decode error: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	budget.UserID = userID

	err = h.service.CreateBudget(userID, budget)
	if err != nil {
		log.Printf("Error creating budget: %v", err)
		switch err {
		case domain.ErrMissingBudget, domain.ErrInvalidAmount, domain.ErrBudgetNotFound,
			domain.ErrInvalidBudgetParent, domain.ErrInvalidBudgetColor, domain.ErrInvalidBudgetIcon:
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "Error creating budget", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(budget)
}

func (h *BudgetHandler) GetBudget(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgetID := chi.URLParam(r, "id")
	if budgetID == "" {
		http.Error(w, "Missing budget ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(budgetID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	budget, err := h.service.GetBudget(userID, id)
	if err != nil {
		log.Printf("Error fetching budget %d for user %d: %v", id, userID, err)
		if err == domain.ErrUnauthorized {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		} else {
			http.Error(w, "Could not fetch budget", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(budget)
}

func (h *BudgetHandler) DeleteBudget(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgetID := chi.URLParam(r, "id")
	if budgetID == "" {
		http.Error(w, "Missing budget ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(budgetID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteBudget(userID, id)
	if err != nil {
		log.Printf("Error deleting budget: %v", err)
		if errors.Is(err, domain.ErrNotEmpty) || errors.Is(err, domain.ErrUsedByIncome) || errors.Is(err, domain.ErrHasChildBudgets) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Error deleting budget", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ReorderBudgets takes {"budgetIds": [...]}: sibling budgets in their new order.
func (h *BudgetHandler) ReorderBudgets(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}
	var req struct {
		BudgetIDs []int `json:"budgetIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.ReorderBudgets(userID, req.BudgetIDs); err != nil {
		log.Printf("Error reordering budgets for user %d: %v", userID, err)
		switch err {
		case domain.ErrBudgetNotFound, domain.ErrInvalidBudgetOrder:
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "Could not reorder budgets", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BudgetHandler) SetBudgetVisibility(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgetID := chi.URLParam(r, "id")
	if budgetID == "" {
		http.Error(w, "Missing budget ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(budgetID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	var req struct {
		Visible bool `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("JSON decode error: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = h.service.SetBudgetVisibility(userID, id, req.Visible)
	if err != nil {
		log.Printf("Error setting visibility for budget %d for user %d: %v", id, userID, err)
		switch err {
		case domain.ErrBudgetNotFound, domain.ErrMissingBudget:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case domain.ErrUnauthorized:
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		default:
			http.Error(w, "Could not update budget visibility", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BudgetHandler) RecalculateBudgetBalances(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgets, err := h.service.RecalculateBudgetBalances(userID)
	if err != nil {
		log.Printf("Error recalculating budget balances for user %d: %v", userID, err)
		http.Error(w, "Could not recalculate budget balances", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(budgets)
}

func (h *BudgetHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	var req struct {
		FromBudgetID int `json:"fromBudgetId"`
		ToBudgetID   int `json:"toBudgetId"`
		Amount       int `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.service.CreateBudgetTransfer(userID, req.FromBudgetID, req.ToBudgetID, req.Amount)
	if err != nil {
		if err == domain.ErrSameBudgetTransfer || err == domain.ErrInvalidAmount {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err == domain.ErrBudgetNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "Error creating transfer", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BudgetHandler) UpdateBudget(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	budgetID := chi.URLParam(r, "id")
	if budgetID == "" {
		http.Error(w, "Missing budget ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(budgetID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	var budget domain.Budget

	err = json.NewDecoder(r.Body).Decode(&budget)
	if err != nil {
		log.Printf("JSON decode error: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	budget.ID = id
	budget.UserID = userID

	err = h.service.UpdateBudget(userID, budget)
	if err != nil {
		log.Printf("Error updating budget %d for user %d: %v", id, userID, err)
		switch err {
		case domain.ErrBudgetNotFound, domain.ErrMissingBudget, domain.ErrMissingDescription, domain.ErrInvalidAmount,
			domain.ErrInvalidBudgetParent, domain.ErrInvalidBudgetColor, domain.ErrInvalidBudgetIcon:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case domain.ErrUnauthorized:
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		default:
			http.Error(w, "Could not update budget", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetBudgetInsights serves the detail panel of the budgets page: counts and
// totals over the budget and its sub-budgets plus the last twelve months.
func (h *BudgetHandler) GetBudgetInsights(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	insights, err := h.service.GetBudgetInsights(userID, id, time.Now(), 12)
	if err != nil {
		log.Printf("Error fetching insights for budget %d for user %d: %v", id, userID, err)
		switch err {
		case domain.ErrBudgetNotFound, domain.ErrMissingBudget:
			http.Error(w, err.Error(), http.StatusNotFound)
		case domain.ErrUnauthorized:
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		default:
			http.Error(w, "Could not fetch budget insights", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(insights)
}
