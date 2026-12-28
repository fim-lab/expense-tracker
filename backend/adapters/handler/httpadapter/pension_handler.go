package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type PensionHandler struct {
	service ports.PensionService
}

func NewPensionHandler(service ports.PensionService) *PensionHandler {
	return &PensionHandler{service: service}
}

func writePensionError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrPensionNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingPensionName),
		errors.Is(err, domain.ErrInvalidPensionBalance),
		errors.Is(err, domain.ErrInvalidPensionType),
		errors.Is(err, domain.ErrInvalidStatePension),
		errors.Is(err, domain.ErrMissingPensionBalanceDate),
		errors.Is(err, domain.ErrInvalidMonthlyContribution),
		errors.Is(err, domain.ErrInvalidExpectedGrowth):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *PensionHandler) GetPensions(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	overview, err := h.service.GetPensionOverview(userID)
	if err != nil {
		log.Printf("Error fetching pensions for user %d: %v", userID, err)
		writePensionError(w, err, "Could not fetch pensions")
		return
	}
	writeJSON(w, http.StatusOK, overview)
}

func (h *PensionHandler) GetPension(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	pension, err := h.service.GetPension(userID, id)
	if err != nil {
		log.Printf("Error fetching pension %d for user %d: %v", id, userID, err)
		writePensionError(w, err, "Could not fetch pension")
		return
	}
	writeJSON(w, http.StatusOK, pension)
}

func (h *PensionHandler) CreatePension(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var pension domain.Pension
	if err := json.NewDecoder(r.Body).Decode(&pension); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreatePension(userID, pension)
	if err != nil {
		log.Printf("Error creating pension for user %d: %v", userID, err)
		writePensionError(w, err, "Could not create pension")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *PensionHandler) UpdatePension(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var pension domain.Pension
	if err := json.NewDecoder(r.Body).Decode(&pension); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	pension.ID = id
	updated, err := h.service.UpdatePension(userID, pension)
	if err != nil {
		log.Printf("Error updating pension %d for user %d: %v", id, userID, err)
		writePensionError(w, err, "Could not update pension")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *PensionHandler) DeletePension(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeletePension(userID, id); err != nil {
		log.Printf("Error deleting pension %d for user %d: %v", id, userID, err)
		writePensionError(w, err, "Could not delete pension")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
