package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/apikey"
	appMiddleware "server_v1/internal/middleware"
)

type stubAPIKeyService struct {
	key         db.ApiKey
	rpmOverride *int
	err         error
}

func (s *stubAPIKeyService) Validate(_ context.Context, _ string) (db.ApiKey, *int, error) {
	return s.key, s.rpmOverride, s.err
}

func TestRequireAPIKey_MissingHeader(t *testing.T) {
	stub := &stubAPIKeyService{err: apikey.ErrInvalidKey}
	handler := appMiddleware.RequireAPIKey(stub)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireAPIKey_InvalidToken(t *testing.T) {
	stub := &stubAPIKeyService{err: apikey.ErrInvalidKey}
	handler := appMiddleware.RequireAPIKey(stub)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("Authorization", "Bearer xmr_live_bad")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireAPIKey_ValidToken_CallsNext(t *testing.T) {
	wantKey := db.ApiKey{ID: "apikey_123", OrgID: "org_abc"}
	stub := &stubAPIKeyService{key: wantKey}
	var gotKey db.ApiKey
	handler := appMiddleware.RequireAPIKey(stub)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k, ok := appMiddleware.APIKeyFromContext(r.Context())
		require.True(t, ok)
		gotKey = k
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("Authorization", "Bearer xmr_live_goodtoken")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, wantKey, gotKey)
}

func TestRequireAPIKey_UnexpectedDBError_Returns500(t *testing.T) {
	stub := &stubAPIKeyService{err: errors.New("connection refused")}
	handler := appMiddleware.RequireAPIKey(stub)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("Authorization", "Bearer xmr_live_any")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

