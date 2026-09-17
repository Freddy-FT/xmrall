package wallet_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/internal/wallet"
)

func newTestHandler() *wallet.Handler {
	svc := wallet.NewService(newFakeQuerier(), &stubKMS{}, &stubLWS{})
	return wallet.NewHandler(svc)
}

// chiContext injects URL params the way chi does, so handler tests don't need
// a full router.
func chiContext(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestHandler_CreateWallet_HappyPath(t *testing.T) {
	h := newTestHandler()

	body := `{"org_id":"org_abc","address":"4Addr","view_key":"vk"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/wallet", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateWallet(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, resp["id"].(string), "wallet_")
	assert.Equal(t, "org_abc", resp["org_id"])
	assert.Equal(t, "4Addr", resp["address"])
	assert.NotEmpty(t, resp["created_at"])
}

func TestHandler_CreateWallet_MissingFields(t *testing.T) {
	h := newTestHandler()

	body := `{"org_id":"org_abc"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/wallet", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateWallet(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_CreateWallet_InvalidJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/wallet", bytes.NewBufferString(`{bad}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateWallet(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_GetWallet_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := wallet.NewService(fq, &stubKMS{}, &stubLWS{})
	h := wallet.NewHandler(svc)

	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "vk")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallet/"+w.ID+"?org_id=org_abc", nil)
	req = chiContext(req, "id", w.ID)
	rec := httptest.NewRecorder()

	h.GetWallet(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, w.ID, resp["id"])
}

func TestHandler_GetWallet_NotFound(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallet/wallet_missing?org_id=org_abc", nil)
	req = chiContext(req, "id", "wallet_missing")
	rec := httptest.NewRecorder()

	h.GetWallet(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_ListWalletsByOrg_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := wallet.NewService(fq, &stubKMS{}, &stubLWS{})
	h := wallet.NewHandler(svc)

	_, _ = svc.Create(context.Background(), "org_abc", "4Addr1", "vk1")
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr2", "vk2")

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallets/org_abc", nil)
	req = chiContext(req, "orgID", "org_abc")
	rec := httptest.NewRecorder()

	h.ListWalletsByOrg(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp []map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp, 2)
}

// newTestRouter wires h.Routes onto a chi router at the /internal/v1 prefix.
func newTestRouter(h *wallet.Handler) http.Handler {
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		h.Routes(r)
	})
	return r
}

func TestRoutes_CreateWallet_ResolvesToHandler(t *testing.T) {
	router := newTestRouter(newTestHandler())

	body := `{"org_id":"org_abc","address":"4Addr","view_key":"vk"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/wallet", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestRoutes_GetWallet_ResolvesToHandler(t *testing.T) {
	fq := newFakeQuerier()
	svc := wallet.NewService(fq, &stubKMS{}, &stubLWS{})
	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "vk")
	require.NoError(t, err)
	router := newTestRouter(wallet.NewHandler(svc))

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallet/"+w.ID+"?org_id=org_abc", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestRoutes_ListWalletsByOrg_ResolvesToHandler(t *testing.T) {
	fq := newFakeQuerier()
	svc := wallet.NewService(fq, &stubKMS{}, &stubLWS{})
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr", "vk")
	router := newTestRouter(wallet.NewHandler(svc))

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallets/org_abc", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
