package org

import (
	"encoding/json"
	"net/http"
)

// Handler is the thin HTTP adapter for org operations. It parses the request,
// delegates to Service, and formats the response. No business logic lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createOrganisationRequest struct {
	Name string `json:"name"`
}

type createOrganisationResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// CreateOrganisation handles POST /internal/v1/organisation.
// Called by Django via go_client.py when an Organisation is created.
func (h *Handler) CreateOrganisation(w http.ResponseWriter, r *http.Request) {
	var req createOrganisationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"name is required"}}`, http.StatusBadRequest)
		return
	}

	org, err := h.svc.CreateOrganisation(r.Context(), req.Name)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to create organisation"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createOrganisationResponse{
		ID:        org.ID,
		Name:      org.Name,
		CreatedAt: org.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}
