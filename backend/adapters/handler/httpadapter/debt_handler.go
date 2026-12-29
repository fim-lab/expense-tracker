package httpadapter

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type DebtHandler struct {
	service ports.DebtService
}

func NewDebtHandler(service ports.DebtService) *DebtHandler {
	return &DebtHandler{service: service}
}

func writeDebtError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrDebtNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingDescription),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidDebtDirection),
		errors.Is(err, domain.ErrSharedDebtExists),
		errors.Is(err, domain.ErrDebtNotShared),
		errors.Is(err, domain.ErrDebtHasExpenses),
		errors.Is(err, domain.ErrInvalidLoan),
		errors.Is(err, domain.ErrInvalidInterestRate),
		errors.Is(err, domain.ErrInstallmentTooLow),
		errors.Is(err, domain.ErrMissingPaymentDate),
		errors.Is(err, domain.ErrInvalidDueDay),
		errors.Is(err, domain.ErrNoPaymentDue),
		errors.Is(err, domain.ErrRepaymentTooHigh),
		errors.Is(err, domain.ErrLoanHasPayments),
		errors.Is(err, domain.ErrBudgetNotFound),
		errors.Is(err, domain.ErrWalletNotFound):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *DebtHandler) GetDebts(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	debts, err := h.service.GetDebts(userID)
	if err != nil {
		log.Printf("Error fetching debts for user %d: %v", userID, err)
		writeDebtError(w, err, "Could not fetch debts")
		return
	}
	writeJSON(w, http.StatusOK, debts)
}

func (h *DebtHandler) GetDebt(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	debt, err := h.service.GetDebt(userID, id)
	if err != nil {
		log.Printf("Error fetching debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not fetch debt")
		return
	}
	writeJSON(w, http.StatusOK, debt)
}

func (h *DebtHandler) CreateDebt(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var debt domain.Debt
	if err := json.NewDecoder(r.Body).Decode(&debt); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateDebt(userID, debt)
	if err != nil {
		log.Printf("Error creating debt for user %d: %v", userID, err)
		writeDebtError(w, err, "Could not create debt")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *DebtHandler) UpdateDebt(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var debt domain.Debt
	if err := json.NewDecoder(r.Body).Decode(&debt); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	debt.ID = id
	updated, err := h.service.UpdateDebt(userID, debt)
	if err != nil {
		log.Printf("Error updating debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not update debt")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *DebtHandler) DeleteDebt(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteDebt(userID, id); err != nil {
		log.Printf("Error deleting debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not delete debt")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetProjection returns how a loan is expected to continue.
func (h *DebtHandler) GetProjection(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	projection, err := h.service.GetProjection(userID, id)
	if err != nil {
		log.Printf("Error projecting debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not project debt")
		return
	}
	writeJSON(w, http.StatusOK, projection)
}

// PayInstallment books the monthly payment of a loan that is due next.
func (h *DebtHandler) PayInstallment(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Description string `json:"description"`
	}
	// The description is optional, and so is the body.
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	debt, err := h.service.PayInstallment(userID, id, body.Description)
	if err != nil {
		log.Printf("Error paying installment of debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not book the payment")
		return
	}
	writeJSON(w, http.StatusOK, debt)
}

// RepayLoan books an extra repayment on a loan.
func (h *DebtHandler) RepayLoan(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		AmountInCents int    `json:"amountInCents"`
		BudgetID      *int   `json:"budgetId"`
		Description   string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	debt, err := h.service.RepayLoan(userID, id, body.AmountInCents, body.BudgetID, body.Description)
	if err != nil {
		log.Printf("Error repaying debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not book the repayment")
		return
	}
	writeJSON(w, http.StatusOK, debt)
}

// SettleDebt books an amount the user paid or received on the shared debt.
func (h *DebtHandler) SettleDebt(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		AmountInCents int  `json:"amountInCents"`
		PaidByMe      bool `json:"paidByMe"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	settled, err := h.service.SettleDebt(userID, id, body.AmountInCents, body.PaidByMe)
	if err != nil {
		log.Printf("Error settling debt %d for user %d: %v", id, userID, err)
		writeDebtError(w, err, "Could not settle debt")
		return
	}
	writeJSON(w, http.StatusOK, settled)
}
