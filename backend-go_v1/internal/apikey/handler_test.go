package apikey_test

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

	"server_v1/internal/apikey"
)

func newTestRouter(h *apikey.Handler) http.Handler {
	r := chi.NewRouter()
	r.Post("/internal/v1/apikey", h.CreateAPIKey)
	r.Delete("/internal/v1/apikey/{id}", h.RevokeAPIKey)
	r.Get("/internal/v1/apikeys/{orgID}", h.ListAPIKeys)
	return r
}

func TestHandler_CreateAPIKey(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	h := apikey.NewHandler(svc)
	router := newTestRouter(h)

	body := `{"org_id":"org_abc"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/apikey", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	token, ok := resp["token"].(string)
	require.True(t, ok, "response must include token")
	assert.Contains(t, token, "xmr_live_")
	assert.NotEmpty(t, resp["id"])
}

func TestHandler_CreateAPIKey_MissingOrgID(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	h := apikey.NewHandler(svc)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/apikey", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_RevokeAPIKey(t *testing.T) {
	fq := newFakeQuerier()
	svc := apikey.NewService(fq)
	_, created, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	h := apikey.NewHandler(svc)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodDelete, "/internal/v1/apikey/"+created.ID, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandler_ListAPIKeys(t *testing.T) {
	fq := newFakeQuerier()
	svc := apikey.NewService(fq)
	_, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	h := apikey.NewHandler(svc)
	router := newTestRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/apikeys/org_abc", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var resp []map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp, 1)
}
