package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type IncomeHandler struct {
	service ports.IncomeService
}

func NewIncomeHandler(service ports.IncomeService) *IncomeHandler {
	return &IncomeHandler{service: service}
}

func writeIncomeError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrIncomeNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingDescription),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidDueDay),
		errors.Is(err, domain.ErrInvalidFrequency),
		errors.Is(err, domain.ErrInvalidDueMonth),
		errors.Is(err, domain.ErrMissingIncomeShares),
		errors.Is(err, domain.ErrDuplicateIncomeShare),
		errors.Is(err, domain.ErrInvalidIncomeShare),
		errors.Is(err, domain.ErrGoalNotFound),
		errors.Is(err, domain.ErrUnassignedIncome),
		errors.Is(err, domain.ErrWalletNotFound),
		errors.Is(err, domain.ErrBudgetNotFound):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *IncomeHandler) GetIncomes(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	incomes, err := h.service.GetIncomes(userID)
	if err != nil {
		log.Printf("Error fetching incomes for user %d: %v", userID, err)
		writeIncomeError(w, err, "Could not fetch incomes")
		return
	}
	if incomes == nil {
		incomes = []domain.RecurringIncome{}
	}
	writeJSON(w, http.StatusOK, incomes)
}

func (h *IncomeHandler) GetIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	income, err := h.service.GetIncome(userID, id)
	if err != nil {
		log.Printf("Error fetching income %d for user %d: %v", id, userID, err)
		writeIncomeError(w, err, "Could not fetch income")
		return
	}
	writeJSON(w, http.StatusOK, income)
}

func (h *IncomeHandler) CreateIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var income domain.RecurringIncome
	if err := json.NewDecoder(r.Body).Decode(&income); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateIncome(userID, income)
	if err != nil {
		log.Printf("Error creating income for user %d: %v", userID, err)
		writeIncomeError(w, err, "Could not create income")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *IncomeHandler) UpdateIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var income domain.RecurringIncome
	if err := json.NewDecoder(r.Body).Decode(&income); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	income.ID = id
	updated, err := h.service.UpdateIncome(userID, income)
	if err != nil {
		log.Printf("Error updating income %d for user %d: %v", id, userID, err)
		writeIncomeError(w, err, "Could not update income")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *IncomeHandler) DeleteIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteIncome(userID, id); err != nil {
		log.Printf("Error deleting income %d for user %d: %v", id, userID, err)
		writeIncomeError(w, err, "Could not delete income")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *IncomeHandler) EarnIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	income, err := h.service.EarnIncome(userID, id)
	if err != nil {
		log.Printf("Error earning income %d for user %d: %v", id, userID, err)
		writeIncomeError(w, err, "Could not book income")
		return
	}
	writeJSON(w, http.StatusOK, income)
}

func (h *IncomeHandler) SkipIncome(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	income, err := h.service.SkipIncome(userID, id)
	if err != nil {
		log.Printf("Error skipping income %d for user %d: %v", id, userID, err)
		writeIncomeError(w, err, "Could not skip income")
		return
	}
	writeJSON(w, http.StatusOK, income)
}
