package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type BillHandler struct {
	service ports.BillService
}

func NewBillHandler(service ports.BillService) *BillHandler {
	return &BillHandler{service: service}
}

func writeBillError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrBillNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingDescription),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidDueDay),
		errors.Is(err, domain.ErrInvalidBillFrequency),
		errors.Is(err, domain.ErrInvalidDueMonth),
		errors.Is(err, domain.ErrWalletNotFound),
		errors.Is(err, domain.ErrBudgetNotFound):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *BillHandler) GetBills(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	bills, err := h.service.GetBills(userID)
	if err != nil {
		log.Printf("Error fetching bills for user %d: %v", userID, err)
		writeBillError(w, err, "Could not fetch bills")
		return
	}
	if bills == nil {
		bills = []domain.Bill{}
	}
	writeJSON(w, http.StatusOK, bills)
}

func (h *BillHandler) GetBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	bill, err := h.service.GetBill(userID, id)
	if err != nil {
		log.Printf("Error fetching bill %d for user %d: %v", id, userID, err)
		writeBillError(w, err, "Could not fetch bill")
		return
	}
	writeJSON(w, http.StatusOK, bill)
}

func (h *BillHandler) CreateBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var bill domain.Bill
	if err := json.NewDecoder(r.Body).Decode(&bill); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateBill(userID, bill)
	if err != nil {
		log.Printf("Error creating bill for user %d: %v", userID, err)
		writeBillError(w, err, "Could not create bill")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *BillHandler) UpdateBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var bill domain.Bill
	if err := json.NewDecoder(r.Body).Decode(&bill); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	bill.ID = id
	updated, err := h.service.UpdateBill(userID, bill)
	if err != nil {
		log.Printf("Error updating bill %d for user %d: %v", id, userID, err)
		writeBillError(w, err, "Could not update bill")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *BillHandler) DeleteBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteBill(userID, id); err != nil {
		log.Printf("Error deleting bill %d for user %d: %v", id, userID, err)
		writeBillError(w, err, "Could not delete bill")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BillHandler) PayBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	bill, err := h.service.PayBill(userID, id)
	if err != nil {
		log.Printf("Error paying bill %d for user %d: %v", id, userID, err)
		writeBillError(w, err, "Could not pay bill")
		return
	}
	writeJSON(w, http.StatusOK, bill)
}

func (h *BillHandler) SkipBill(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	bill, err := h.service.SkipBill(userID, id)
	if err != nil {
		log.Printf("Error skipping bill %d for user %d: %v", id, userID, err)
		writeBillError(w, err, "Could not skip bill")
		return
	}
	writeJSON(w, http.StatusOK, bill)
}
