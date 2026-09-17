package apikey

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes registers all API key routes onto r. Call inside the /internal/v1 sub-router.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/apikey", h.CreateAPIKey)
	r.Delete("/apikey/{id}", h.RevokeAPIKey)
	r.Get("/apikeys/{orgID}", h.ListAPIKeys)
}

// Handler is the thin HTTP adapter for API key operations. It parses the
// request, delegates to Service, and formats the response. No business logic
// lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createAPIKeyRequest struct {
	OrgID string `json:"org_id"`
}

type createAPIKeyResponse struct {
	ID            string `json:"id"`
	OrgID         string `json:"org_id"`
	Token         string `json:"token"`
	DisplayPrefix string `json:"display_prefix"`
	CreatedAt     string `json:"created_at"`
}

type apiKeyResponse struct {
	ID            string  `json:"id"`
	OrgID         string  `json:"org_id"`
	DisplayPrefix string  `json:"display_prefix"`
	RevokedAt     *string `json:"revoked_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

// CreateAPIKey handles POST /internal/v1/apikey.
// Called by Django via go_client.py when a merchant requests a new API key.
func (h *Handler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var req createAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.OrgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"org_id is required"}}`, http.StatusBadRequest)
		return
	}

	token, key, err := h.svc.Create(r.Context(), req.OrgID)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to create API key"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createAPIKeyResponse{
		ID:            key.ID,
		OrgID:         key.OrgID,
		Token:         token,
		DisplayPrefix: key.DisplayPrefix,
		CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// RevokeAPIKey handles DELETE /internal/v1/apikey/{id}.
func (h *Handler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	key, err := h.svc.Revoke(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to revoke API key"}}`, http.StatusInternalServerError)
		return
	}

	resp := apiKeyResponse{
		ID:            key.ID,
		OrgID:         key.OrgID,
		DisplayPrefix: key.DisplayPrefix,
		CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	}
	if key.RevokedAt.Valid {
		s := key.RevokedAt.Time.Format("2006-01-02T15:04:05Z07:00")
		resp.RevokedAt = &s
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ListAPIKeys handles GET /internal/v1/apikeys/{orgID}.
func (h *Handler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	if orgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"orgID is required"}}`, http.StatusBadRequest)
		return
	}

	keys, err := h.svc.List(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to list API keys"}}`, http.StatusInternalServerError)
		return
	}

	resp := make([]apiKeyResponse, 0, len(keys))
	for _, key := range keys {
		entry := apiKeyResponse{
			ID:            key.ID,
			OrgID:         key.OrgID,
			DisplayPrefix: key.DisplayPrefix,
			CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		}
		if key.RevokedAt.Valid {
			s := key.RevokedAt.Time.Format("2006-01-02T15:04:05Z07:00")
			entry.RevokedAt = &s
		}
		resp = append(resp, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
