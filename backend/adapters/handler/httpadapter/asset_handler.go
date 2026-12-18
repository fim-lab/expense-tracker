package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type AssetHandler struct {
	service ports.AssetService
}

func NewAssetHandler(service ports.AssetService) *AssetHandler {
	return &AssetHandler{service: service}
}

func writeAssetError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrAssetNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingAssetDescription),
		errors.Is(err, domain.ErrInvalidAssetType),
		errors.Is(err, domain.ErrInvalidAssetValue),
		errors.Is(err, domain.ErrMissingAssetValuationDate):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *AssetHandler) GetAssets(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	assets, err := h.service.GetAssets(userID)
	if err != nil {
		log.Printf("Error fetching assets for user %d: %v", userID, err)
		writeAssetError(w, err, "Could not fetch assets")
		return
	}
	writeJSON(w, http.StatusOK, assets)
}

func (h *AssetHandler) GetAsset(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	asset, err := h.service.GetAsset(userID, id)
	if err != nil {
		log.Printf("Error fetching asset %d for user %d: %v", id, userID, err)
		writeAssetError(w, err, "Could not fetch asset")
		return
	}
	writeJSON(w, http.StatusOK, asset)
}

func (h *AssetHandler) CreateAsset(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var asset domain.Asset
	if err := json.NewDecoder(r.Body).Decode(&asset); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateAsset(userID, asset)
	if err != nil {
		log.Printf("Error creating asset for user %d: %v", userID, err)
		writeAssetError(w, err, "Could not create asset")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *AssetHandler) UpdateAsset(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var asset domain.Asset
	if err := json.NewDecoder(r.Body).Decode(&asset); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	asset.ID = id
	updated, err := h.service.UpdateAsset(userID, asset)
	if err != nil {
		log.Printf("Error updating asset %d for user %d: %v", id, userID, err)
		writeAssetError(w, err, "Could not update asset")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *AssetHandler) DeleteAsset(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteAsset(userID, id); err != nil {
		log.Printf("Error deleting asset %d for user %d: %v", id, userID, err)
		writeAssetError(w, err, "Could not delete asset")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ReorderAssets takes {"assetIds": [...]}: the user's assets in their new order.
func (h *AssetHandler) ReorderAssets(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var req struct {
		AssetIDs []int `json:"assetIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.ReorderAssets(userID, req.AssetIDs); err != nil {
		log.Printf("Error reordering assets for user %d: %v", userID, err)
		if errors.Is(err, domain.ErrAssetNotFound) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeAssetError(w, err, "Could not reorder assets")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
