package wallet

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes registers all wallet routes onto r. Call inside the /internal/v1 sub-router.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/wallet", h.CreateWallet)
	r.Get("/wallet/{id}", h.GetWallet)
	r.Get("/wallets/{orgID}", h.ListWalletsByOrg)
}

// Handler is the thin HTTP adapter for wallet operations. It parses the
// request, delegates to Service, and formats the response. No business logic
// lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createWalletRequest struct {
	OrgID   string `json:"org_id"`
	Address string `json:"address"`
	ViewKey string `json:"view_key"`
}

type walletResponse struct {
	ID        string `json:"id"`
	OrgID     string `json:"org_id"`
	Address   string `json:"address"`
	CreatedAt string `json:"created_at"`
}

// CreateWallet handles POST /internal/v1/wallet.
func (h *Handler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	var req createWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.OrgID == "" || req.Address == "" || req.ViewKey == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"org_id, address, and view_key are required"}}`, http.StatusBadRequest)
		return
	}

	wallet, err := h.svc.Create(r.Context(), req.OrgID, req.Address, req.ViewKey)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to create wallet"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(walletResponse{
		ID:        wallet.ID,
		OrgID:     wallet.OrgID,
		Address:   wallet.Address,
		CreatedAt: wallet.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// GetWallet handles GET /internal/v1/wallet/{id}.
// org_id is read from the query param — this is an internal endpoint called
// by trusted Django code via go_client.py, so query-param org scoping is fine.
func (h *Handler) GetWallet(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	orgID := r.URL.Query().Get("org_id")
	if id == "" || orgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id and org_id are required"}}`, http.StatusBadRequest)
		return
	}

	wallet, err := h.svc.Get(r.Context(), orgID, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, `{"error":{"code":"not_found","message":"wallet not found"}}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":{"code":"internal","message":"failed to get wallet"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(walletResponse{
		ID:        wallet.ID,
		OrgID:     wallet.OrgID,
		Address:   wallet.Address,
		CreatedAt: wallet.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// ListWalletsByOrg handles GET /internal/v1/wallets/{orgID}.
func (h *Handler) ListWalletsByOrg(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	if orgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"orgID is required"}}`, http.StatusBadRequest)
		return
	}

	wallets, err := h.svc.ListByOrg(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to list wallets"}}`, http.StatusInternalServerError)
		return
	}

	resp := make([]walletResponse, len(wallets))
	for i, wallet := range wallets {
		resp[i] = walletResponse{
			ID:        wallet.ID,
			OrgID:     wallet.OrgID,
			Address:   wallet.Address,
			CreatedAt: wallet.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
