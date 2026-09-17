package org

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes registers all org routes onto r. Call inside the /internal/v1 sub-router.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/organisation", h.CreateOrganisation)
	r.Delete("/organisation/{id}", h.DeleteOrganisation)
	r.Put("/organisation/{id}/webhook", h.PutWebhookConfig)
	r.Get("/organisation/{id}/webhook", h.GetWebhookConfig)
	r.Put("/organisation/{id}/rate-limit", h.PutRateLimit)
}

// Handler is the thin HTTP adapter for org operations. It parses the request,
// delegates to Service, and formats the response. No business logic lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createOrganisationRequest struct {
	ID   string `json:"id"`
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

	org, err := h.svc.CreateOrganisation(r.Context(), req.ID, req.Name)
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

// DeleteOrganisation handles DELETE /internal/v1/organisation/{id}.
// Called by Django via go_client.py on_commit after an Organisation is deleted.
// Idempotent: if the org is absent the response is still 204.
func (h *Handler) DeleteOrganisation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to delete organisation"}}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type putWebhookConfigRequest struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

// PutWebhookConfig handles PUT /internal/v1/organisation/{id}/webhook.
// Called by Django to write webhook_url and webhook_secret to the org mirror.
// The secret is stored as-is (see ARCHITECTURE.md Known Gaps).
func (h *Handler) PutWebhookConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	var req putWebhookConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"url is required"}}`, http.StatusBadRequest)
		return
	}
	if req.Secret == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"secret is required"}}`, http.StatusBadRequest)
		return
	}

	if err := h.svc.SetWebhookConfig(r.Context(), id, req.URL, req.Secret); err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, `{"error":{"code":"not_found","message":"organisation not found"}}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":{"code":"internal","message":"failed to set webhook config"}}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type getWebhookConfigResponse struct {
	Configured   bool   `json:"configured"`
	URL          string `json:"url,omitempty"`
	SecretPrefix string `json:"secret_prefix,omitempty"`
}

// GetWebhookConfig handles GET /internal/v1/organisation/{id}/webhook.
// Returns {"configured":true,"url":"...","secret_prefix":"<first 8 chars>"} or
// {"configured":false} if no webhook has been set.
func (h *Handler) GetWebhookConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	cfg, err := h.svc.GetWebhookConfig(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, `{"error":{"code":"not_found","message":"organisation not found"}}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":{"code":"internal","message":"failed to get webhook config"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(getWebhookConfigResponse{
		Configured:   cfg.Configured,
		URL:          cfg.URL,
		SecretPrefix: cfg.SecretPrefix,
	})
}

type putRateLimitRequest struct {
	RPM *int `json:"rpm"`
}

// PutRateLimit handles PUT /internal/v1/organisation/{id}/rate-limit.
// Called by Django when a plan's rpm changes. Body {"rpm": <int|null>} —
// null clears the override and restores the global RATE_LIMIT_RPM default.
func (h *Handler) PutRateLimit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	var req putRateLimitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.RPM != nil && *req.RPM <= 0 {
		http.Error(w, `{"error":{"code":"bad_request","message":"rpm must be a positive integer or null"}}`, http.StatusBadRequest)
		return
	}

	if err := h.svc.SetRateLimit(r.Context(), id, req.RPM); err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, `{"error":{"code":"not_found","message":"organisation not found"}}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":{"code":"internal","message":"failed to set rate limit"}}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
