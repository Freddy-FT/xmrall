package org_test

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

	"server_v1/internal/org"
)

func newTestHandler() *org.Handler {
	svc := org.NewService(newFakeQuerier())
	return org.NewHandler(svc)
}

func TestHandler_CreateOrganisation_HappyPath(t *testing.T) {
	h := newTestHandler()

	body := `{"name":"Acme Corp"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/organisation", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateOrganisation(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, resp["id"].(string), "org_")
	assert.Equal(t, "Acme Corp", resp["name"])
	assert.NotEmpty(t, resp["created_at"])
}

func TestHandler_CreateOrganisation_MissingName(t *testing.T) {
	h := newTestHandler()

	body := `{"name":""}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/organisation", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateOrganisation(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_CreateOrganisation_InvalidJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/organisation", bytes.NewBufferString(`{not json}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateOrganisation(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// chiRequest wires a chi URL param into the request context so handler tests
// can exercise path-parameter extraction without spinning up a full router.
func chiRequest(method, path, paramKey, paramVal string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(paramKey, paramVal)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestHandler_DeleteOrganisation_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	req := chiRequest(http.MethodDelete, "/internal/v1/organisation/"+created.ID, "id", created.ID)
	rec := httptest.NewRecorder()

	h.DeleteOrganisation(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestHandler_DeleteOrganisation_NonExistent_IsIdempotent(t *testing.T) {
	h := newTestHandler()

	req := chiRequest(http.MethodDelete, "/internal/v1/organisation/org_ghost", "id", "org_ghost")
	rec := httptest.NewRecorder()

	h.DeleteOrganisation(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestHandler_PutWebhookConfig_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	body := `{"url":"https://example.com/hook","secret":"xmrs_abc123"}`
	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/"+created.ID+"/webhook", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", created.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.PutWebhookConfig(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestHandler_PutWebhookConfig_MissingURL(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	body := `{"secret":"xmrs_abc123"}`
	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/"+created.ID+"/webhook", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", created.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.PutWebhookConfig(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_PutWebhookConfig_MissingSecret(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	body := `{"url":"https://example.com/hook"}`
	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/"+created.ID+"/webhook", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", created.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.PutWebhookConfig(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_PutWebhookConfig_UnknownOrg(t *testing.T) {
	h := newTestHandler()

	body := `{"url":"https://example.com/hook","secret":"xmrs_abc123"}`
	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/org_ghost/webhook", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "org_ghost")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.PutWebhookConfig(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_GetWebhookConfig_Configured(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	_ = svc.SetWebhookConfig(context.Background(), created.ID, "https://example.com/hook", "xmrs_1234567890")
	h := org.NewHandler(svc)

	req := chiRequest(http.MethodGet, "/internal/v1/organisation/"+created.ID+"/webhook", "id", created.ID)
	rec := httptest.NewRecorder()

	h.GetWebhookConfig(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["configured"])
	assert.Equal(t, "https://example.com/hook", resp["url"])
	assert.Equal(t, "xmrs_123", resp["secret_prefix"])
}

func TestHandler_GetWebhookConfig_Unconfigured(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	req := chiRequest(http.MethodGet, "/internal/v1/organisation/"+created.ID+"/webhook", "id", created.ID)
	rec := httptest.NewRecorder()

	h.GetWebhookConfig(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, false, resp["configured"])
	assert.Nil(t, resp["url"])
	assert.Nil(t, resp["secret_prefix"])
}

func TestHandler_GetWebhookConfig_UnknownOrg(t *testing.T) {
	h := newTestHandler()

	req := chiRequest(http.MethodGet, "/internal/v1/organisation/org_ghost/webhook", "id", "org_ghost")
	rec := httptest.NewRecorder()

	h.GetWebhookConfig(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func putRateLimitRequest(t *testing.T, h *org.Handler, orgID, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/"+orgID+"/rate-limit", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", orgID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()
	h.PutRateLimit(rec, req)
	return rec
}

func TestHandler_PutRateLimit_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	rec := putRateLimitRequest(t, h, created.ID, `{"rpm":120}`)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	o := fq.orgs[created.ID]
	require.True(t, o.RateLimitRpm.Valid)
	assert.Equal(t, int32(120), o.RateLimitRpm.Int32)
}

func TestHandler_PutRateLimit_NullClearsOverride(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	rpm := 120
	require.NoError(t, svc.SetRateLimit(context.Background(), created.ID, &rpm))
	h := org.NewHandler(svc)

	rec := putRateLimitRequest(t, h, created.ID, `{"rpm":null}`)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.False(t, fq.orgs[created.ID].RateLimitRpm.Valid)
}

func TestHandler_PutRateLimit_ZeroRejected(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	rec := putRateLimitRequest(t, h, created.ID, `{"rpm":0}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_PutRateLimit_NegativeRejected(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	h := org.NewHandler(svc)

	rec := putRateLimitRequest(t, h, created.ID, `{"rpm":-5}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_PutRateLimit_InvalidJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPut, "/internal/v1/organisation/org_x/rate-limit", bytes.NewBufferString(`{not json}`))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "org_x")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.PutRateLimit(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_PutRateLimit_UnknownOrg(t *testing.T) {
	h := newTestHandler()

	rec := putRateLimitRequest(t, h, "org_ghost", `{"rpm":60}`)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
