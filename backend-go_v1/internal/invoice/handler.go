package invoice

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	appMiddleware "server_v1/internal/middleware"
)

// Routes registers all invoice routes onto r. Call inside the /api/v1 sub-router
// (after RequireAPIKey middleware is applied).
func (h *Handler) Routes(r chi.Router) {
	r.Post("/invoices", h.CreateInvoice)
	r.Get("/invoices/{id}", h.GetInvoice)
	r.Get("/invoices", h.ListInvoices)
}

// Handler is the thin HTTP adapter for invoice operations. It parses the
// request, delegates to Service, and formats the response. No business logic
// lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createInvoiceRequest struct {
	WalletID   string  `json:"wallet_id"`
	AmountPico string  `json:"amount_pico"` // integer string per spec
	Memo       string  `json:"memo"`
	ExpiresAt  *string `json:"expires_at"` // RFC3339; null/absent means no expiry
}

type invoiceResponse struct {
	ID         string  `json:"id"`
	OrgID      string  `json:"org_id"`
	WalletID   string  `json:"wallet_id"`
	AmountPico int64   `json:"amount_pico"`
	Memo       string  `json:"memo"`
	Status     string  `json:"status"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  *string `json:"expires_at"`
}

type listInvoicesResponse struct {
	Invoices   []invoiceResponse `json:"invoices"`
	NextCursor *string           `json:"next_cursor"`
}

// CreateInvoice handles POST /api/v1/invoices.
// Requires RequireAPIKey middleware upstream (OrgID read from stashed key).
// Requires Idempotency-Key header.
func (h *Handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Idempotency-Key header is required")
		return
	}

	apiKey, ok := appMiddleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header")
		return
	}

	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "failed to read request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(rawBody))

	var req createInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if req.WalletID == "" || req.AmountPico == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "wallet_id and amount_pico are required")
		return
	}

	amountPico, err := strconv.ParseInt(req.AmountPico, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "amount_pico must be an integer string")
		return
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "expires_at must be RFC3339 format")
			return
		}
		expiresAt = &t
	}

	inv, err := h.svc.Create(r.Context(), CreateParams{
		OrgID:          apiKey.OrgID,
		WalletID:       req.WalletID,
		AmountPico:     amountPico,
		Memo:           req.Memo,
		IdempotencyKey: idemKey,
		RawBody:        rawBody,
		ExpiresAt:      expiresAt,
	})
	if err != nil {
		if errors.Is(err, ErrIdempotencyConflict) {
			writeError(w, http.StatusConflict, "conflict", "idempotency key reused with different request body")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to create invoice")
		return
	}

	iws := InvoiceWithStatus{Invoice: inv, Status: DeriveStatus(inv.AmountPico, 0, inv.ExpiresAt.Time)}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toInvoiceResponse(iws))
}

// GetInvoice handles GET /api/v1/invoices/{id}.
// Returns 404 for both missing invoices and wrong-org access (D8).
func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	apiKey, ok := appMiddleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invoice id is required")
		return
	}

	iws, err := h.svc.GetWithStatus(r.Context(), apiKey.OrgID, invoiceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "invoice not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to get invoice")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toInvoiceResponse(iws))
}

// ListInvoices handles GET /api/v1/invoices.
// Supports cursor and limit query params for cursor-based pagination.
func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	apiKey, ok := appMiddleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header")
		return
	}

	cursor := r.URL.Query().Get("cursor")
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	result, err := h.svc.ListWithStatus(r.Context(), ListParams{
		OrgID:  apiKey.OrgID,
		Cursor: cursor,
		Limit:  limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list invoices")
		return
	}

	resp := listInvoicesResponse{
		Invoices: make([]invoiceResponse, 0, len(result.Items)),
	}
	for _, iws := range result.Items {
		resp.Invoices = append(resp.Invoices, toInvoiceResponse(iws))
	}
	if result.NextCursor != "" {
		resp.NextCursor = &result.NextCursor
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func toInvoiceResponse(iws InvoiceWithStatus) invoiceResponse {
	var expiresAt *string
	if iws.ExpiresAt.Valid {
		s := iws.ExpiresAt.Time.UTC().Format(time.RFC3339)
		expiresAt = &s
	}
	return invoiceResponse{
		ID:         iws.ID,
		OrgID:      iws.OrgID,
		WalletID:   iws.WalletID,
		AmountPico: iws.AmountPico,
		Memo:       iws.Memo,
		Status:     string(iws.Status),
		CreatedAt:  iws.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		ExpiresAt:  expiresAt,
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
