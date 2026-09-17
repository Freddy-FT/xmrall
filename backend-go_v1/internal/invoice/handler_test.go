package invoice_test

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

	"server_v1/db"
	appMiddleware "server_v1/internal/middleware"
	"server_v1/internal/invoice"
)

func injectAPIKey(r *http.Request, orgID string) *http.Request {
	key := db.ApiKey{ID: "apikey_test", OrgID: orgID}
	ctx := context.WithValue(r.Context(), appMiddleware.APIKeyContextKeyForTest(), key)
	return r.WithContext(ctx)
}

func newTestHandler() *invoice.Handler {
	return invoice.NewHandler(invoice.NewService(newFakeQuerier()))
}

func TestHandler_CreateInvoice_HappyPath(t *testing.T) {
	h := newTestHandler()

	body := `{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "unique-key-1")
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.CreateInvoice(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, resp["id"].(string), "invoice_")
	assert.Equal(t, "org_abc", resp["org_id"])
}

func TestHandler_CreateInvoice_MissingIdempotencyKey_Returns400(t *testing.T) {
	h := newTestHandler()

	body := `{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.CreateInvoice(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "bad_request", resp["error"].(map[string]interface{})["code"])
}

func TestHandler_CreateInvoice_IdempotentSameBody_Returns201(t *testing.T) {
	fq := newFakeQuerier()
	h := invoice.NewHandler(invoice.NewService(fq))

	body := `{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`
	makeReq := func() *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "idem-key-1")
		return injectAPIKey(req, "org_abc")
	}

	rec1 := httptest.NewRecorder()
	h.CreateInvoice(rec1, makeReq())
	require.Equal(t, http.StatusCreated, rec1.Code)
	var resp1 map[string]interface{}
	require.NoError(t, json.Unmarshal(rec1.Body.Bytes(), &resp1))

	rec2 := httptest.NewRecorder()
	h.CreateInvoice(rec2, makeReq())
	require.Equal(t, http.StatusCreated, rec2.Code)
	var resp2 map[string]interface{}
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &resp2))

	assert.Equal(t, resp1["id"], resp2["id"])
}

func TestHandler_CreateInvoice_IdempotentDifferentBody_Returns409(t *testing.T) {
	fq := newFakeQuerier()
	h := invoice.NewHandler(invoice.NewService(fq))

	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/invoices",
		bytes.NewBufferString(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Idempotency-Key", "shared-key")
	req1 = injectAPIKey(req1, "org_abc")
	rec1 := httptest.NewRecorder()
	h.CreateInvoice(rec1, req1)
	require.Equal(t, http.StatusCreated, rec1.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/invoices",
		bytes.NewBufferString(`{"wallet_id":"wallet_xyz","amount_pico":"2000","memo":"tea"}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", "shared-key")
	req2 = injectAPIKey(req2, "org_abc")
	rec2 := httptest.NewRecorder()
	h.CreateInvoice(rec2, req2)

	assert.Equal(t, http.StatusConflict, rec2.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &resp))
	assert.Equal(t, "conflict", resp["error"].(map[string]interface{})["code"])
}

func TestHandler_CreateInvoice_MissingWalletID_Returns400(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices",
		bytes.NewBufferString(`{"amount_pico":"1000","memo":"coffee"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key-x")
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.CreateInvoice(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_GetInvoice_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	h := invoice.NewHandler(svc)

	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "coffee", IdempotencyKey: "key-1", RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/"+inv.ID, nil)
	req = injectAPIKey(req, "org_abc")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", inv.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetInvoice(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, inv.ID, resp["id"])
	assert.Equal(t, "pending", resp["status"])
}

func TestHandler_GetInvoice_NotFound_Returns404(t *testing.T) {
	h := invoice.NewHandler(invoice.NewService(newFakeQuerier()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/invoice_missing", nil)
	req = injectAPIKey(req, "org_abc")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invoice_missing")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetInvoice(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_GetInvoice_WrongOrg_Returns404(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	h := invoice.NewHandler(svc)

	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "m", IdempotencyKey: "key-1", RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/"+inv.ID, nil)
	req = injectAPIKey(req, "org_other")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", inv.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetInvoice(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_ListInvoices_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	h := invoice.NewHandler(svc)

	_, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "m", IdempotencyKey: "key-1", RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.ListInvoices(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	items := resp["invoices"].([]interface{})
	assert.Len(t, items, 1)
	assert.Nil(t, resp["next_cursor"])
}

func TestHandler_ListInvoices_NoAuth_Returns401(t *testing.T) {
	h := invoice.NewHandler(invoice.NewService(newFakeQuerier()))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	rec := httptest.NewRecorder()

	h.ListInvoices(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
