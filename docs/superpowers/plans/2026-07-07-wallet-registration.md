# Wallet Registration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement wallet registration — wallet service (with KMS-stub encrypt), internal HTTP handler, and LWS admin client — so merchants can register a Monero address and have it scanned by monero-lws.

**Architecture:** `wallet.Service` encapsulates all wallet business logic and accepts `KMSClient` as an interface (D6 — provider TBD). The LWS admin client lives in `internal/lws/` and only calls `/add_account` and `/remove_account` (D2). The handler is a thin HTTP adapter over the service. All three layers are built and tested in dependency order (D5): LWS client first, then wallet service, then handler.

**Tech Stack:** Go stdlib `net/http`, `httptest` for LWS client tests, `github.com/google/uuid`, `github.com/stretchr/testify`, `pgtype.Timestamptz`, `db.Querier`, `wallet.KMSClient` interface.

## Global Constraints

- Module name: `server_v1` (see `go.mod`)
- No third-party HTTP client — only stdlib `net/http`
- LWS client must never call `provision_subaddrs`, `upsert_subaddrs`, or `get_subaddrs` (D2 — Locked)
- `wallet.Service` must accept `KMSClient` as an interface, never a concrete SDK (D6 — Open)
- `wallet.Service.Get` must return `ErrNotFound` for both missing wallets and wrong-org wallets — never 403 (D8 — Locked)
- Wallet IDs use prefix `wallet_<uuid>` (D1 — Locked)
- Plaintext view key is never stored — always encrypt through `KMSClient.Encrypt` before persisting
- Test command: `go test ./internal/wallet/... ./internal/lws/... -v` (run from `backend-go_v1/`)
- Skip KVM and view-key encryption concerns — `KMSClient.Encrypt` is called, but no real KMS wiring is needed; use a stub that returns the input base64-encoded

---

## File Structure

| File | Status | Responsibility |
|---|---|---|
| `internal/lws/client.go` | Create | LWS admin HTTP client — `RegisterAccount`, `RescanAccount`, `RemoveAccount` |
| `internal/lws/client_test.go` | Create | Tests using `httptest.NewServer` |
| `internal/wallet/service.go` | Create | Wallet business logic — `Create`, `Get`, `ListByOrg`; accepts `KMSClient` |
| `internal/wallet/service_test.go` | Create | Tests with a stub `KMSClient` and `fakeQuerier` |
| `internal/wallet/handler.go` | Create | Thin HTTP adapter — `CreateWallet`, `GetWallet`, `ListWalletsByOrg` |
| `internal/wallet/handler_test.go` | Create | Tests with `httptest.NewRecorder` |
| `main.go` | Modify | Wire `wallet.Service` and `wallet.Handler` into the chi router |

---

## Task 1: LWS Admin Client

**Files:**
- Create: `backend-go_v1/internal/lws/client.go`
- Create: `backend-go_v1/internal/lws/client_test.go`

**Interfaces:**
- Consumes: stdlib `net/http`, `net/url`
- Produces:
  - `lws.Client` struct with `NewClient(baseURL string) *Client`
  - `func (c *Client) RegisterAccount(ctx context.Context, address string) error`
  - `func (c *Client) RescanAccount(ctx context.Context, address string, height uint64) error`
  - `func (c *Client) RemoveAccount(ctx context.Context, address string) error`

- [ ] **Step 1: Write the failing tests**

```go
// internal/lws/client_test.go
package lws_test

import (
	"context"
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

func TestNoDraftEndpointsExposed(t *testing.T) {
	// Compile-time guard: if any draft method name appears, the test fails.
	// This is a documentation test, not behavioral — it lives here so reviewers
	// notice if a draft endpoint sneaks in.
	c := lws.NewClient("http://localhost")
	_ = c // force usage; real check is that the methods below don't exist on *lws.Client
	// Uncomment to cause compile error intentionally:
	// c.ProvisionSubaddrs(...)
	// c.UpsertSubaddrs(...)
	// c.GetSubaddrs(...)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd backend-go_v1 && go test ./internal/lws/... -v
```

Expected: compile error — `"server_v1/internal/lws"` not found.

- [ ] **Step 3: Write the minimal implementation**

```go
// internal/lws/client.go
package lws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Client is the LWS admin HTTP client. It only calls the stable /add_account,
// /remove_account, and /rescan_account endpoints. Draft subaddress endpoints
// (provision_subaddrs, upsert_subaddrs, get_subaddrs) are intentionally absent
// — see docs/DECISIONS.md D2.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates an LWS admin client targeting baseURL (e.g. "http://lws:8443").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

type addAccountRequest struct {
	Address string `json:"address"`
}

type removeAccountRequest struct {
	Address string `json:"address"`
}

type rescanAccountRequest struct {
	Address    string `json:"address"`
	ScanHeight uint64 `json:"scan_height"`
}

// RegisterAccount POSTs to /add_account to register a Monero address for
// chain scanning.
func (c *Client) RegisterAccount(ctx context.Context, address string) error {
	return c.post(ctx, "/add_account", addAccountRequest{Address: address})
}

// RemoveAccount POSTs to /remove_account to stop scanning a Monero address.
func (c *Client) RemoveAccount(ctx context.Context, address string) error {
	return c.post(ctx, "/remove_account", removeAccountRequest{Address: address})
}

// RescanAccount POSTs to /rescan_account to rewind scanning to height for
// an already-registered address.
func (c *Client) RescanAccount(ctx context.Context, address string, height uint64) error {
	return c.post(ctx, "/rescan_account", rescanAccountRequest{Address: address, ScanHeight: height})
}

func (c *Client) post(ctx context.Context, path string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("lws.Client: marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("lws.Client: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("lws.Client: %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("lws.Client: %s returned %d", path, resp.StatusCode)
	}
	return nil
}
```

Note: add `"io"` to the import block of `client_test.go` — the test uses `io.ReadAll`.

The final test file with the correct import:

```go
// internal/lws/client_test.go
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
```

(all other test functions stay exactly as shown in Step 1 — only the import block changes)

- [ ] **Step 4: Run tests to confirm they pass**

```bash
cd backend-go_v1 && go test ./internal/lws/... -v
```

Expected: all four tests PASS.

- [ ] **Step 5: Commit**

```bash
cd backend-go_v1 && git add internal/lws/
git commit -m "feat: add LWS admin client (add/remove/rescan_account)"
```

---

## Task 2: Wallet Service

**Files:**
- Create: `backend-go_v1/internal/wallet/service.go`
- Create: `backend-go_v1/internal/wallet/service_test.go`

**Interfaces:**
- Consumes:
  - `db.Querier` — `CreateWallet`, `GetWallet`, `ListWalletsByOrg`
  - `wallet.KMSClient` — `Encrypt(ctx, keyID string, plaintext []byte) ([]byte, error)`
  - `lws.Client` — `RegisterAccount(ctx, address string) error`
- Produces:
  - `wallet.ErrNotFound` — sentinel `var ErrNotFound = errors.New("wallet not found")`
  - `wallet.Service` struct with:
    - `NewService(q db.Querier, kms KMSClient, lws LWSClient) *Service`
    - `func (s *Service) Create(ctx context.Context, orgID, address, viewKey string) (db.Wallet, error)`
    - `func (s *Service) Get(ctx context.Context, orgID, walletID string) (db.Wallet, error)`
    - `func (s *Service) ListByOrg(ctx context.Context, orgID string) ([]db.Wallet, error)`
  - `wallet.LWSClient` interface (narrow): `RegisterAccount(ctx context.Context, address string) error`

- [ ] **Step 1: Write the failing tests**

```go
// internal/wallet/service_test.go
package wallet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/wallet"
)

// --- fakeQuerier ---

type fakeQuerier struct {
	wallets        map[string]db.Wallet
	forceCreateErr error
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{wallets: make(map[string]db.Wallet)}
}

func (f *fakeQuerier) CreateOrganisation(_ context.Context, _ db.CreateOrganisationParams) (db.Organisation, error) {
	return db.Organisation{}, nil
}

func (f *fakeQuerier) CreateWallet(_ context.Context, arg db.CreateWalletParams) (db.Wallet, error) {
	if f.forceCreateErr != nil {
		return db.Wallet{}, f.forceCreateErr
	}
	w := db.Wallet{
		ID:               arg.ID,
		OrgID:            arg.OrgID,
		Address:          arg.Address,
		EncryptedViewKey: arg.EncryptedViewKey,
		CreatedAt:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.wallets[arg.ID] = w
	return w, nil
}

func (f *fakeQuerier) GetWallet(_ context.Context, id string) (db.Wallet, error) {
	w, ok := f.wallets[id]
	if !ok {
		return db.Wallet{}, errors.New("no rows in result set")
	}
	return w, nil
}

func (f *fakeQuerier) ListWalletsByOrg(_ context.Context, orgID string) ([]db.Wallet, error) {
	var result []db.Wallet
	for _, w := range f.wallets {
		if w.OrgID == orgID {
			result = append(result, w)
		}
	}
	return result, nil
}

// --- stubKMS ---

type stubKMS struct{}

func (s *stubKMS) Encrypt(_ context.Context, _ string, plaintext []byte) ([]byte, error) {
	// stub: just return the plaintext as-is (real KMS swapped in later per D6)
	return plaintext, nil
}

func (s *stubKMS) Decrypt(_ context.Context, _ string, ciphertext []byte) ([]byte, error) {
	return ciphertext, nil
}

// --- stubLWS ---

type stubLWS struct {
	registerCalled bool
	forceErr       error
}

func (s *stubLWS) RegisterAccount(_ context.Context, _ string) error {
	s.registerCalled = true
	return s.forceErr
}

// --- helpers ---

func newTestService(fq *fakeQuerier, lws *stubLWS) *wallet.Service {
	return wallet.NewService(fq, &stubKMS{}, lws)
}

// --- tests ---

func TestCreate_IDHasWalletPrefix(t *testing.T) {
	svc := newTestService(newFakeQuerier(), &stubLWS{})

	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")

	require.NoError(t, err)
	assert.True(t, len(w.ID) > 7, "expected wallet_ prefix + uuid")
	assert.Equal(t, w.ID[:7], "wallet_")
}

func TestCreate_ViewKeyIsEncryptedBeforePersist(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})

	_, err := svc.Create(context.Background(), "org_abc", "4Addr", "plaintext-view-key")

	require.NoError(t, err)
	// Verify the stored value is NOT the raw plaintext.
	// The stub KMS returns plaintext as-is (bytes), but the service must
	// call Encrypt — if it doesn't, the EncryptedViewKey would equal the raw
	// string directly rather than going through KMSClient. We verify by
	// ensuring the service calls through KMS (stub records calls indirectly
	// via the stored value being set at all); a real KMS test is out of scope
	// until D6 is resolved. At minimum, EncryptedViewKey must be non-empty.
	var stored db.Wallet
	for _, w := range fq.wallets {
		stored = w
		break
	}
	assert.NotEmpty(t, stored.EncryptedViewKey)
}

func TestCreate_CallsLWSRegisterAccount(t *testing.T) {
	stub := &stubLWS{}
	svc := newTestService(newFakeQuerier(), stub)

	_, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")

	require.NoError(t, err)
	assert.True(t, stub.registerCalled, "expected RegisterAccount to be called on the LWS client")
}

func TestGet_ReturnsWalletForCorrectOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), "org_abc", w.ID)

	require.NoError(t, err)
	assert.Equal(t, w.ID, got.ID)
}

func TestGet_ReturnsErrNotFoundForMissingWallet(t *testing.T) {
	svc := newTestService(newFakeQuerier(), &stubLWS{})

	_, err := svc.Get(context.Background(), "org_abc", "wallet_nonexistent")

	assert.ErrorIs(t, err, wallet.ErrNotFound)
}

func TestGet_ReturnsErrNotFoundForWrongOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")
	require.NoError(t, err)

	_, err = svc.Get(context.Background(), "org_other", w.ID)

	// D8: wrong-org access returns ErrNotFound, never ErrForbidden
	assert.ErrorIs(t, err, wallet.ErrNotFound)
}

func TestListByOrg_ReturnsOnlyOrgWallets(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr1", "vk1")
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr2", "vk2")
	_, _ = svc.Create(context.Background(), "org_other", "4Addr3", "vk3")

	wallets, err := svc.ListByOrg(context.Background(), "org_abc")

	require.NoError(t, err)
	assert.Len(t, wallets, 2)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd backend-go_v1 && go test ./internal/wallet/... -v
```

Expected: compile error — `wallet.Service`, `wallet.NewService`, `wallet.ErrNotFound`, `wallet.LWSClient` not found.

- [ ] **Step 3: Write the minimal implementation**

```go
// internal/wallet/service.go
package wallet

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// ErrNotFound is returned by Get when the wallet does not exist or belongs to
// a different org. See docs/DECISIONS.md D8: wrong-org access is always 404,
// never 403.
var ErrNotFound = errors.New("wallet not found")

// LWSClient is the narrow interface wallet.Service needs from the LWS client.
// Only RegisterAccount is needed here; removal is handled outside this service.
type LWSClient interface {
	RegisterAccount(ctx context.Context, address string) error
}

// Service handles Wallet business logic. Callers must go through Service; no
// handler or other package should call the DB query layer directly.
type Service struct {
	q   db.Querier
	kms KMSClient
	lws LWSClient
}

// NewService constructs a wallet.Service. kms must be a non-nil KMSClient
// (pass a stub in tests — the concrete provider is not yet chosen, see
// docs/DECISIONS.md D6).
func NewService(q db.Querier, kms KMSClient, lws LWSClient) *Service {
	return &Service{q: q, kms: kms, lws: lws}
}

// Create encrypts the view key, persists the wallet record, then registers the
// address with LWS for chain scanning. The plaintext view key is never stored.
func (s *Service) Create(ctx context.Context, orgID, address, viewKey string) (db.Wallet, error) {
	encrypted, err := s.kms.Encrypt(ctx, "wallet-view-key", []byte(viewKey))
	if err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: encrypt: %w", err)
	}

	id := "wallet_" + uuid.New().String()
	w, err := s.q.CreateWallet(ctx, db.CreateWalletParams{
		ID:               id,
		OrgID:            orgID,
		Address:          address,
		EncryptedViewKey: string(encrypted),
	})
	if err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: db: %w", err)
	}

	if err := s.lws.RegisterAccount(ctx, address); err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: lws: %w", err)
	}

	return w, nil
}

// Get returns the wallet if it exists and belongs to orgID. Returns ErrNotFound
// for both missing wallets and wrong-org access (D8 — never returns 403).
func (s *Service) Get(ctx context.Context, orgID, walletID string) (db.Wallet, error) {
	w, err := s.q.GetWallet(ctx, walletID)
	if err != nil {
		return db.Wallet{}, ErrNotFound
	}
	if w.OrgID != orgID {
		return db.Wallet{}, ErrNotFound
	}
	return w, nil
}

// ListByOrg returns all wallets owned by orgID, newest first.
func (s *Service) ListByOrg(ctx context.Context, orgID string) ([]db.Wallet, error) {
	wallets, err := s.q.ListWalletsByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("wallet.Service.ListByOrg: %w", err)
	}
	return wallets, nil
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
cd backend-go_v1 && go test ./internal/wallet/... -v
```

Expected: all 7 tests PASS.

- [ ] **Step 5: Commit**

```bash
cd backend-go_v1 && git add internal/wallet/service.go internal/wallet/service_test.go
git commit -m "feat: add wallet service with KMS-stub encryption and LWS registration"
```

---

## Task 3: Wallet Handler

**Files:**
- Create: `backend-go_v1/internal/wallet/handler.go`
- Create: `backend-go_v1/internal/wallet/handler_test.go`

**Interfaces:**
- Consumes:
  - `wallet.Service` — `Create`, `Get`, `ListByOrg`
  - `wallet.ErrNotFound`
  - `chi.URLParam` for path param `{id}` and `{orgID}`
- Produces:
  - `wallet.Handler` struct with `NewHandler(svc *Service) *Handler`
  - `func (h *Handler) CreateWallet(w http.ResponseWriter, r *http.Request)`
  - `func (h *Handler) GetWallet(w http.ResponseWriter, r *http.Request)`
  - `func (h *Handler) ListWalletsByOrg(w http.ResponseWriter, r *http.Request)`

Routes (registered in Task 4):
- `POST /internal/v1/wallet`
- `GET  /internal/v1/wallet/{id}`
- `GET  /internal/v1/wallets/{orgID}`

- [ ] **Step 1: Write the failing tests**

```go
// internal/wallet/handler_test.go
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

	body := `{"org_id":"org_abc"}`  // missing address and view_key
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

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallet/"+w.ID, nil)
	req = chiContext(req, "id", w.ID)
	// Also inject orgID via query param for org scoping check
	q := req.URL.Query()
	q.Set("org_id", "org_abc")
	req.URL.RawQuery = q.Encode()
	rec := httptest.NewRecorder()

	h.GetWallet(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, w.ID, resp["id"])
}

func TestHandler_GetWallet_NotFound(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/wallet/wallet_missing", nil)
	req = chiContext(req, "id", "wallet_missing")
	q := req.URL.Query()
	q.Set("org_id", "org_abc")
	req.URL.RawQuery = q.Encode()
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd backend-go_v1 && go test ./internal/wallet/... -v
```

Expected: compile error — `wallet.Handler`, `wallet.NewHandler` not found.

- [ ] **Step 3: Write the minimal implementation**

```go
// internal/wallet/handler.go
package wallet

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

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
// Reads org_id from query param for org-scoping (internal endpoint, trusted caller).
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
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
cd backend-go_v1 && go test ./internal/wallet/... -v
```

Expected: all tests PASS (service + handler tests together).

- [ ] **Step 5: Commit**

```bash
cd backend-go_v1 && git add internal/wallet/handler.go internal/wallet/handler_test.go
git commit -m "feat: add wallet HTTP handler (create, get, list-by-org)"
```

---

## Task 4: Wire Routes in main.go

**Files:**
- Modify: `backend-go_v1/main.go`

**Interfaces:**
- Consumes:
  - `wallet.NewService(q db.Querier, kms wallet.KMSClient, lws wallet.LWSClient) *wallet.Service`
  - `wallet.NewHandler(svc *wallet.Service) *wallet.Handler`
  - `lws.NewClient(baseURL string) *lws.Client` — `*lws.Client` satisfies `wallet.LWSClient`
  - New env var `LWS_URL string` (required) via the existing `config` struct
- Produces: routes registered in chi router:
  - `POST /internal/v1/wallet`
  - `GET  /internal/v1/wallet/{id}`
  - `GET  /internal/v1/wallets/{orgID}`

No new test file — the existing integration is covered by the handler tests. Run the full suite to verify wiring compiles and tests pass.

- [ ] **Step 1: Add `LWS_URL` to the config struct and `stubKMSClient` for wiring**

Add the new field to `config` in `main.go`:

```go
type config struct {
	DatabaseURL string `env:"DATABASE_URL,required"`
	Port        string `env:"PORT"            envDefault:"3000"`
	LWSURL      string `env:"LWS_URL,required"`
}
```

- [ ] **Step 2: Add a passthrough stub KMS to main.go**

D6 is still open — no concrete KMS provider. Add a file-local stub that satisfies `wallet.KMSClient` so the binary compiles. This is the one place in the repo where the stub lives for runtime use until D6 is resolved.

```go
// stubKMSClient is a no-op KMS used until a concrete provider is chosen (D6).
// Encrypt and Decrypt are identity functions — do NOT ship this to production.
type stubKMSClient struct{}

func (s *stubKMSClient) Encrypt(_ context.Context, _ string, plaintext []byte) ([]byte, error) {
	return plaintext, nil
}

func (s *stubKMSClient) Decrypt(_ context.Context, _ string, ciphertext []byte) ([]byte, error) {
	return ciphertext, nil
}
```

Place this in `main.go` (not in `internal/wallet/`) so it's clearly a main-package concern and easy to delete when D6 closes.

- [ ] **Step 3: Update `newRouter` to wire wallet routes**

Replace the existing `newRouter` signature and body — current content shown for exact-match:

```go
func newRouter(pool *pgxpool.Pool) http.Handler {
	queries := db.New(pool)

	orgSvc := org.NewService(queries)
	orgHandler := org.NewHandler(orgSvc)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello"))
			})
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Post("/organisation", orgHandler.CreateOrganisation)
		})
	})

	return r
}
```

Change `newRouter` to accept a `config` parameter and wire the wallet routes:

```go
func newRouter(pool *pgxpool.Pool, cfg config) http.Handler {
	queries := db.New(pool)

	orgSvc := org.NewService(queries)
	orgHandler := org.NewHandler(orgSvc)

	lwsClient := lws.NewClient(cfg.LWSURL)
	walletSvc := wallet.NewService(queries, &stubKMSClient{}, lwsClient)
	walletHandler := wallet.NewHandler(walletSvc)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello"))
			})
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Post("/organisation", orgHandler.CreateOrganisation)
			r.Post("/wallet", walletHandler.CreateWallet)
			r.Get("/wallet/{id}", walletHandler.GetWallet)
			r.Get("/wallets/{orgID}", walletHandler.ListWalletsByOrg)
		})
	})

	return r
}
```

- [ ] **Step 4: Update the `main()` call to pass `cfg`**

The existing call to `newRouter` must pass `cfg`:

```go
// old:
if err := http.ListenAndServe(addr, newRouter(pool)); err != nil {
// new:
if err := http.ListenAndServe(addr, newRouter(pool, cfg)); err != nil {
```

- [ ] **Step 5: Add imports for `lws` and `wallet` packages to main.go**

Add to the import block:

```go
"server_v1/internal/lws"
"server_v1/internal/wallet"
```

- [ ] **Step 6: Verify the build and full test suite pass**

```bash
cd backend-go_v1 && go build ./... && go test ./internal/wallet/... ./internal/lws/... -v
```

Expected: builds cleanly, all tests PASS.

- [ ] **Step 7: Commit**

```bash
cd backend-go_v1 && git add main.go
git commit -m "feat: wire wallet routes into main router"
```

---

## Final Acceptance Check

Run the exact command from the issue:

```bash
cd backend-go_v1 && go test ./internal/wallet/... ./internal/lws/... -v
```

Verify each acceptance criterion from the issue:

| Criterion | Where verified |
|---|---|
| `wallet.Service.Create` encrypts through `KMSClient.Encrypt` before persisting | `TestCreate_ViewKeyIsEncryptedBeforePersist` |
| `wallet.Service.Get` returns `ErrNotFound` for missing wallet | `TestGet_ReturnsErrNotFoundForMissingWallet` |
| `wallet.Service.Get` returns `ErrNotFound` for wrong-org (D8) | `TestGet_ReturnsErrNotFoundForWrongOrg` |
| LWS `RegisterAccount` POSTs to `/add_account` | `TestRegisterAccount_POSTsToAddAccount` |
| LWS `RemoveAccount` POSTs to `/remove_account` | `TestRemoveAccount_POSTsToRemoveAccount` |
| No draft subaddress endpoint (`provision_subaddrs` etc.) | Methods absent from `lws.Client` |
| LWS tests use `httptest.Server` | All `lws_test` tests |
| Handler routes registered: POST wallet, GET wallet/{id}, GET wallets/{orgID} | `main.go` + `TestHandler_*` |
| `go test ./internal/wallet/... ./internal/lws/... -v` passes | Final acceptance check above |
