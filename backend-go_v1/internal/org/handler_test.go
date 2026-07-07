package org_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
