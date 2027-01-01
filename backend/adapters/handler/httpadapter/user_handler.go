package httpadapter

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type UserHandler struct {
	userService ports.UserService
}

func NewUserHandler(userService *ports.UserService) *UserHandler {
	return &UserHandler{
		userService: *userService,
	}
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "invalid user ID", http.StatusUnauthorized)
		return
	}
	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateUser changes the user's retirement plan, all values at once: null (or
// leaving one out) clears it.
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "invalid user ID", http.StatusUnauthorized)
		return
	}

	var req struct {
		RetirementYear              *int `json:"retirementYear"`
		TargetMonthlyIncomeInCents  *int `json:"targetMonthlyIncomeInCents"`
		BaristaMonthlyIncomeInCents *int `json:"baristaMonthlyIncomeInCents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.SetRetirementPlan(userID, req.RetirementYear, req.TargetMonthlyIncomeInCents, req.BaristaMonthlyIncomeInCents); err != nil {
		log.Printf("Error updating user %d: %v", userID, err)
		switch err {
		case domain.ErrInvalidRetirementYear, domain.ErrInvalidTargetIncome, domain.ErrInvalidBaristaIncome:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case domain.ErrUserNotFound:
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, "Could not update the user", http.StatusInternalServerError)
		}
		return
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
