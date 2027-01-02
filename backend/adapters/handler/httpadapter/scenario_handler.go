package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

// maxScenarioBody is far more than a scenario with all its changes takes.
const maxScenarioBody = 1 << 20

type ScenarioHandler struct {
	service ports.ScenarioService
}

func NewScenarioHandler(service ports.ScenarioService) *ScenarioHandler {
	return &ScenarioHandler{service: service}
}

func writeScenarioError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidTargetIncome),
		errors.Is(err, domain.ErrInvalidBaristaIncome),
		errors.Is(err, domain.ErrInvalidMonthlyContribution),
		errors.Is(err, domain.ErrInvalidExpectedGrowth),
		errors.Is(err, domain.ErrInvalidInterestRate),
		errors.Is(err, domain.ErrInstallmentTooLow),
		errors.Is(err, domain.ErrInvalidScenarioChange),
		errors.Is(err, domain.ErrInvalidScenarioTarget),
		errors.Is(err, domain.ErrInvalidScenarioDate),
		errors.Is(err, domain.ErrInvalidScenarioCrash),
		errors.Is(err, domain.ErrInvalidScenarioRetirement),
		errors.Is(err, domain.ErrTooManyScenarioChanges):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "Could not calculate the scenario", http.StatusInternalServerError)
	}
}

// Compare is a POST because of its body; it changes nothing.
func (h *ScenarioHandler) Compare(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var request domain.ScenarioRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxScenarioBody)).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	comparison, err := h.service.Compare(userID, request)
	if err != nil {
		log.Printf("Error calculating a scenario for user %d: %v", userID, err)
		writeScenarioError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comparison)
}
