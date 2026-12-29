package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
	"github.com/go-chi/chi/v5"
)

type DepotHandler struct {
	service ports.DepotService
}

func NewDepotHandler(service *ports.DepotService) *DepotHandler {
	return &DepotHandler{service: *service}
}

func (h *DepotHandler) GetDepots(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	depots, err := h.service.GetDepots(userID)
	if err != nil {
		log.Printf("Error fetching depots: %v", err)
		http.Error(w, "Could not fetch depots", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(depots)
}

func (h *DepotHandler) GetDepot(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}

	depot, err := h.service.GetDepotByID(userID, id)
	if err != nil {
		log.Printf("Error fetching depot %d for user %d: %v", id, userID, err)
		writeStockError(w, err, "Could not fetch depot")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(depot)
}

// writeDepotError answers an invalid retirement plan, tax rate or color with 400; everything
// else stays a 500, as before.
func writeDepotError(w http.ResponseWriter, err error, fallback string) {
	if errors.Is(err, domain.ErrInvalidTaxRate) || errors.Is(err, domain.ErrInvalidMonthlyContribution) || errors.Is(err, domain.ErrInvalidExpectedGrowth) || errors.Is(err, domain.ErrInvalidAccountColor) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Error(w, fallback, http.StatusInternalServerError)
}

func (h *DepotHandler) CreateDepot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	var depot domain.Depot

	err := json.NewDecoder(r.Body).Decode(&depot)
	if err != nil {
		log.Printf("JSON decode error: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	depot.UserID = userID

	err = h.service.CreateDepot(userID, depot)
	if err != nil {
		log.Printf("Error creating depot: %v", err)
		writeDepotError(w, err, "Error creating depot")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(depot)
}

func (h *DepotHandler) UpdateDepot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	depotID := chi.URLParam(r, "id")
	if depotID == "" {
		http.Error(w, "Missing depot ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(depotID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	var depot domain.Depot
	err = json.NewDecoder(r.Body).Decode(&depot)
	if err != nil {
		log.Printf("JSON decode error: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	depot.ID = id
	depot.UserID = userID

	err = h.service.UpdateDepot(userID, depot)
	if err != nil {
		log.Printf("Error updating depot: %v", err)
		writeDepotError(w, err, "Error updating depot")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(depot)
}

func (h *DepotHandler) DeleteDepot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}

	depotID := chi.URLParam(r, "id")
	if depotID == "" {
		http.Error(w, "Missing depot ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(depotID)
	if err != nil {
		http.Error(w, "Id is not valid", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteDepot(userID, id)
	if err != nil {
		log.Printf("Error deleting depot: %v", err)
		writeStockError(w, err, "Error deleting depot")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ReorderDepots takes {"depotIds": [...]}: the user's depots in their new order.
func (h *DepotHandler) ReorderDepots(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized: Invalid user ID session", http.StatusUnauthorized)
		return
	}
	var req struct {
		DepotIDs []int `json:"depotIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.ReorderDepots(userID, req.DepotIDs); err != nil {
		log.Printf("Error reordering depots for user %d: %v", userID, err)
		switch err {
		case domain.ErrDepotNotFound:
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "Could not reorder depots", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
