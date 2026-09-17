package lws_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/internal/lws"
)

func TestRegisterAccount_POSTsToAddAccount(t *testing.T) {
	var gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	err := c.RegisterAccount(context.Background(), "4Acme...")

	require.NoError(t, err)
	assert.Equal(t, "/add_account", gotPath)
	assert.Contains(t, string(gotBody), "4Acme...")
}

func TestRegisterAccount_ReturnsErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	err := c.RegisterAccount(context.Background(), "4Acme...")

	require.Error(t, err)
}

func TestRemoveAccount_POSTsToRemoveAccount(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	err := c.RemoveAccount(context.Background(), "4Acme...")

	require.NoError(t, err)
	assert.Equal(t, "/remove_account", gotPath)
}

func TestRescanAccount_POSTsToRescanAccount(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	err := c.RescanAccount(context.Background(), "4Acme...", 3000000)

	require.NoError(t, err)
	assert.Equal(t, "/rescan_account", gotPath)
}
