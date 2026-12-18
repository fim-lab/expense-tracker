package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type GoalHandler struct {
	service ports.GoalService
}

func NewGoalHandler(service ports.GoalService) *GoalHandler {
	return &GoalHandler{service: service}
}

func writeGoalError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrGoalNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingGoalName),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidGoalColor),
		errors.Is(err, domain.ErrTagNotFound),
		errors.Is(err, domain.ErrGoalNotEmpty),
		errors.Is(err, domain.ErrUsedByIncome),
		errors.Is(err, domain.ErrInvalidEnvelope),
		errors.Is(err, domain.ErrSameEnvelopeTransfer),
		errors.Is(err, domain.ErrBudgetNotFound):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *GoalHandler) GetGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	goals, err := h.service.GetGoals(userID)
	if err != nil {
		log.Printf("Error fetching goals for user %d: %v", userID, err)
		writeGoalError(w, err, "Could not fetch savings goals")
		return
	}
	writeJSON(w, http.StatusOK, goals)
}

func (h *GoalHandler) GetGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	goal, err := h.service.GetGoal(userID, id)
	if err != nil {
		log.Printf("Error fetching goal %d for user %d: %v", id, userID, err)
		writeGoalError(w, err, "Could not fetch savings goal")
		return
	}
	writeJSON(w, http.StatusOK, goal)
}

func (h *GoalHandler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var goal domain.Goal
	if err := json.NewDecoder(r.Body).Decode(&goal); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateGoal(userID, goal)
	if err != nil {
		log.Printf("Error creating goal for user %d: %v", userID, err)
		writeGoalError(w, err, "Could not create savings goal")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *GoalHandler) UpdateGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var goal domain.Goal
	if err := json.NewDecoder(r.Body).Decode(&goal); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	goal.ID = id
	updated, err := h.service.UpdateGoal(userID, goal)
	if err != nil {
		log.Printf("Error updating goal %d for user %d: %v", id, userID, err)
		writeGoalError(w, err, "Could not update savings goal")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *GoalHandler) DeleteGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteGoal(userID, id); err != nil {
		log.Printf("Error deleting goal %d for user %d: %v", id, userID, err)
		writeGoalError(w, err, "Could not delete savings goal")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type envelopeTransferRequest struct {
	From   domain.Envelope `json:"from"`
	To     domain.Envelope `json:"to"`
	Amount int             `json:"amount"`
}

// Transfer moves money between budgets and savings goals, in any combination.
func (h *GoalHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var req envelopeTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.Transfer(userID, req.From, req.To, req.Amount); err != nil {
		log.Printf("Error transferring between envelopes for user %d: %v", userID, err)
		writeGoalError(w, err, "Could not transfer")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
