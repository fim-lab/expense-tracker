package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type TagHandler struct {
	service ports.TagService
}

func NewTagHandler(service ports.TagService) *TagHandler {
	return &TagHandler{service: service}
}

func writeTagError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, domain.ErrTagNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrUnauthorized):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, domain.ErrMissingTagName),
		errors.Is(err, domain.ErrInvalidTagColor),
		errors.Is(err, domain.ErrDuplicateTagName):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, fallback, http.StatusInternalServerError)
	}
}

func (h *TagHandler) GetTags(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	tags, err := h.service.GetTags(userID)
	if err != nil {
		log.Printf("Error fetching tags for user %d: %v", userID, err)
		writeTagError(w, err, "Could not fetch tags")
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

func (h *TagHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	var tag domain.Tag
	if err := json.NewDecoder(r.Body).Decode(&tag); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	created, err := h.service.CreateTag(userID, tag)
	if err != nil {
		log.Printf("Error creating tag for user %d: %v", userID, err)
		writeTagError(w, err, "Could not create tag")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *TagHandler) UpdateTag(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	var tag domain.Tag
	if err := json.NewDecoder(r.Body).Decode(&tag); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	tag.ID = id
	updated, err := h.service.UpdateTag(userID, tag)
	if err != nil {
		log.Printf("Error updating tag %d for user %d: %v", id, userID, err)
		writeTagError(w, err, "Could not update tag")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *TagHandler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}
	id, ok := idFromURL(w, r, "id")
	if !ok {
		return
	}
	if err := h.service.DeleteTag(userID, id); err != nil {
		log.Printf("Error deleting tag %d for user %d: %v", id, userID, err)
		writeTagError(w, err, "Could not delete tag")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
