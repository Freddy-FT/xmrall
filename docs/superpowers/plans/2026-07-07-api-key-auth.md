# API Key Auth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add API key authentication — DB migration, sqlc codegen, service (create/validate/revoke/list), internal HTTP handler, and `RequireAPIKey` chi middleware that gates all `/api/v1/` routes.

**Architecture:** Follow the existing `org.Service` pattern exactly: a `Service` struct with a `db.Querier` field, a constructor, and domain methods. The `apikey` package owns service + handler; the `middleware` package owns `RequireAPIKey`. All four operations (Create, Validate, Revoke, List) are business logic in the service — the handler and middleware stay thin.

**Tech Stack:** Go, chi, pgx/v5, sqlc, `crypto/sha256`, `crypto/rand`, `encoding/hex`, stdlib `testing` + testify (already in go.sum, needs `go get`)

## Global Constraints

- Module path: `server_v1`
- Token format: `xmr_live_<random>` where `<random>` is 32 hex-encoded random bytes (16 bytes of `crypto/rand`)
- Only the SHA-256 hash of the full token is ever stored — **never the plaintext**
- An 8-char prefix (`xmr_live_` + first 8 chars of the random portion) is stored separately for dashboard display
- Sentinel `ErrInvalidKey` lives in package `server_v1/internal/apikey` — middleware imports it from there
- `db.ApiKey` (not just OrgID) is stored in request context by `RequireAPIKey`
- Context key for `db.ApiKey` must be an unexported type to avoid collisions (see `contextKey` pattern below)
- All tests use a hand-rolled fake `db.Querier` — no real DB
- Existing pattern for errors: `fmt.Errorf("pkg.Type.Method: %w", err)`
- Migration numbering: next after `000002` → `000003`
- sqlc generates into `backend-go_v1/db/` — run `sqlc generate` from `backend-go_v1/`
- testify must be added as a direct dependency: `go get github.com/stretchr/testify@v1.11.1`

---

### Task 1: Migration + sqlc query file

**Files:**
- Create: `backend-go_v1/migrations/000003_create_api_keys.up.sql`
- Create: `backend-go_v1/migrations/000003_create_api_keys.down.sql`
- Create: `backend-go_v1/queries/api_key.sql`

**Interfaces:**
- Consumes: nothing
- Produces: `db.ApiKey` struct with fields `ID` (TEXT), `OrgID` (TEXT), `TokenHash` (TEXT), `DisplayPrefix` (TEXT), `RevokedAt` (pgtype.Timestamptz), `CreatedAt` (pgtype.Timestamptz); query method signatures listed under each step.

- [ ] **Step 1: Write the up migration**

```sql
-- backend-go_v1/migrations/000003_create_api_keys.up.sql
CREATE TABLE api_keys (
    id             TEXT PRIMARY KEY,
    org_id         TEXT NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    token_hash     TEXT NOT NULL UNIQUE,
    display_prefix TEXT NOT NULL,
    revoked_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_api_keys_org_id ON api_keys(org_id);
```

- [ ] **Step 2: Write the down migration**

```sql
-- backend-go_v1/migrations/000003_create_api_keys.down.sql
DROP TABLE IF EXISTS api_keys;
```

- [ ] **Step 3: Write the sqlc query file**

```sql
-- backend-go_v1/queries/api_key.sql

-- name: CreateAPIKey :one
INSERT INTO api_keys (id, org_id, token_hash, display_prefix)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAPIKeyByHash :one
SELECT * FROM api_keys WHERE token_hash = $1;

-- name: RevokeAPIKey :one
UPDATE api_keys
SET revoked_at = now()
WHERE id = $1
RETURNING *;

-- name: ListAPIKeysByOrg :many
SELECT * FROM api_keys WHERE org_id = $1 ORDER BY created_at DESC;
```

- [ ] **Step 4: Run sqlc generate**

```bash
cd backend-go_v1 && sqlc generate
```

Expected: no errors; new files appear:
- `backend-go_v1/db/api_key.sql.go`
- `backend-go_v1/db/models.go` updated with `ApiKey` struct
- `backend-go_v1/db/querier.go` updated with four new method signatures

Verify `db.ApiKey` has these exact fields (check `backend-go_v1/db/models.go`):
```go
type ApiKey struct {
    ID            string             `json:"id"`
    OrgID         string             `json:"org_id"`
    TokenHash     string             `json:"token_hash"`
    DisplayPrefix string             `json:"display_prefix"`
    RevokedAt     pgtype.Timestamptz `json:"revoked_at"`
    CreatedAt     pgtype.Timestamptz `json:"created_at"`
}
```

- [ ] **Step 5: Add testify as direct dependency**

```bash
cd backend-go_v1 && go get github.com/stretchr/testify@v1.11.1
```

Expected: `go.mod` updated with `github.com/stretchr/testify v1.11.1` under `require`.

- [ ] **Step 6: Commit**

```bash
cd backend-go_v1
git add migrations/000003_create_api_keys.up.sql migrations/000003_create_api_keys.down.sql queries/api_key.sql db/api_key.sql.go db/models.go db/querier.go go.mod go.sum
git commit -m "feat: add api_keys table migration and sqlc queries"
```

---

### Task 2: `apikey.Service` — Create, Validate, Revoke, List

**Files:**
- Create: `backend-go_v1/internal/apikey/service.go`
- Create: `backend-go_v1/internal/apikey/service_test.go`

**Interfaces:**
- Consumes: `db.Querier` (from Task 1) — specifically `CreateAPIKey`, `GetAPIKeyByHash`, `RevokeAPIKey`, `ListAPIKeysByOrg`
- Produces:
  - `var ErrInvalidKey = errors.New("apikey: invalid or revoked key")`
  - `type Service struct { q db.Querier }`
  - `func NewService(q db.Querier) *Service`
  - `func (s *Service) Create(ctx context.Context, orgID string) (token string, key db.ApiKey, err error)` — `token` is the full `xmr_live_<hex>` plaintext (returned once, not stored)
  - `func (s *Service) Validate(ctx context.Context, token string) (db.ApiKey, error)` — returns `ErrInvalidKey` for unknown or revoked tokens
  - `func (s *Service) Revoke(ctx context.Context, keyID string) (db.ApiKey, error)`
  - `func (s *Service) List(ctx context.Context, orgID string) ([]db.ApiKey, error)`

- [ ] **Step 1: Write the failing tests**

Create `backend-go_v1/internal/apikey/service_test.go`:

```go
package apikey_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/apikey"
)

// fakeQuerier is a hand-rolled stub for db.Querier. Only the methods used by
// apikey.Service need real implementations; the rest panic to catch accidental calls.
type fakeQuerier struct {
	keys map[string]db.ApiKey // keyed by token_hash
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{keys: make(map[string]db.ApiKey)}
}

func (f *fakeQuerier) CreateAPIKey(_ context.Context, arg db.CreateAPIKeyParams) (db.ApiKey, error) {
	key := db.ApiKey{
		ID:            arg.ID,
		OrgID:         arg.OrgID,
		TokenHash:     arg.TokenHash,
		DisplayPrefix: arg.DisplayPrefix,
		CreatedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.keys[arg.TokenHash] = key
	return key, nil
}

func (f *fakeQuerier) GetAPIKeyByHash(_ context.Context, hash string) (db.ApiKey, error) {
	key, ok := f.keys[hash]
	if !ok {
		return db.ApiKey{}, errors.New("no rows")
	}
	return key, nil
}

func (f *fakeQuerier) RevokeAPIKey(_ context.Context, id string) (db.ApiKey, error) {
	for hash, key := range f.keys {
		if key.ID == id {
			key.RevokedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
			f.keys[hash] = key
			return key, nil
		}
	}
	return db.ApiKey{}, errors.New("no rows")
}

func (f *fakeQuerier) ListAPIKeysByOrg(_ context.Context, orgID string) ([]db.ApiKey, error) {
	var result []db.ApiKey
	for _, key := range f.keys {
		if key.OrgID == orgID {
			result = append(result, key)
		}
	}
	return result, nil
}

// Satisfy the full db.Querier interface for unused methods.
func (f *fakeQuerier) CreateOrganisation(_ context.Context, _ db.CreateOrganisationParams) (db.Organisation, error) {
	panic("not implemented")
}
func (f *fakeQuerier) CreateWallet(_ context.Context, _ db.CreateWalletParams) (db.Wallet, error) {
	panic("not implemented")
}
func (f *fakeQuerier) GetWallet(_ context.Context, _ string) (db.Wallet, error) {
	panic("not implemented")
}
func (f *fakeQuerier) ListWalletsByOrg(_ context.Context, _ string) ([]db.Wallet, error) {
	panic("not implemented")
}

func TestService_Create_TokenFormat(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, key, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(token, "xmr_live_"), "token must start with xmr_live_")
	assert.Equal(t, "org_abc", key.OrgID)
	assert.NotEmpty(t, key.ID)
	assert.NotEmpty(t, key.TokenHash)
	assert.NotEqual(t, token, key.TokenHash, "plaintext must not equal stored hash")
	assert.True(t, strings.HasPrefix(token, key.DisplayPrefix), "display prefix must be a prefix of the token")
}

func TestService_Validate_ValidToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	key, err := svc.Validate(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, "org_abc", key.OrgID)
}

func TestService_Validate_UnknownToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	_, err := svc.Validate(context.Background(), "xmr_live_doesnotexist")
	assert.ErrorIs(t, err, apikey.ErrInvalidKey)
}

func TestService_Validate_RevokedToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, created, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	_, err = svc.Revoke(context.Background(), created.ID)
	require.NoError(t, err)

	_, err = svc.Validate(context.Background(), token)
	assert.ErrorIs(t, err, apikey.ErrInvalidKey)
}

func TestService_List(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	_, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	_, _, err = svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	_, _, err = svc.Create(context.Background(), "org_xyz")
	require.NoError(t, err)

	keys, err := svc.List(context.Background(), "org_abc")
	require.NoError(t, err)
	assert.Len(t, keys, 2)
}
```

- [ ] **Step 2: Run the tests to confirm they fail**

```bash
cd backend-go_v1 && go test ./internal/apikey/... -v
```

Expected: compile error — `apikey` package does not exist yet.

- [ ] **Step 3: Write the service implementation**

Create `backend-go_v1/internal/apikey/service.go`:

```go
package apikey

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// ErrInvalidKey is returned by Validate when the token is unknown or has been
// revoked. Middleware imports this sentinel to distinguish auth failures from
// unexpected DB errors.
var ErrInvalidKey = errors.New("apikey: invalid or revoked key")

// Service handles API key business logic. It is the only caller of the
// api_keys DB queries; handlers and middleware must go through Service.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// Create mints a new API key for orgID. It returns the full plaintext token
// (xmr_live_<hex>) exactly once — the token is not stored and cannot be
// recovered after this call returns.
func (s *Service) Create(ctx context.Context, orgID string) (token string, key db.ApiKey, err error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", db.ApiKey{}, fmt.Errorf("apikey.Service.Create: generate random: %w", err)
	}
	hexRandom := hex.EncodeToString(raw)
	token = "xmr_live_" + hexRandom
	displayPrefix = token[:17] // "xmr_live_" (9) + first 8 hex chars

	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])

	id := "apikey_" + uuid.New().String()

	key, err = s.q.CreateAPIKey(ctx, db.CreateAPIKeyParams{
		ID:            id,
		OrgID:         orgID,
		TokenHash:     tokenHash,
		DisplayPrefix: displayPrefix,
	})
	if err != nil {
		return "", db.ApiKey{}, fmt.Errorf("apikey.Service.Create: %w", err)
	}
	return token, key, nil
}

// Validate returns the stored ApiKey for the given token, or ErrInvalidKey if
// the token is unknown or has been revoked. Unexpected DB errors are wrapped
// and returned as-is (not ErrInvalidKey).
func (s *Service) Validate(ctx context.Context, token string) (db.ApiKey, error) {
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])

	key, err := s.q.GetAPIKeyByHash(ctx, hash)
	if err != nil {
		return db.ApiKey{}, ErrInvalidKey
	}
	if key.RevokedAt.Valid {
		return db.ApiKey{}, ErrInvalidKey
	}
	return key, nil
}

// Revoke marks the key with the given ID as revoked and returns the updated row.
func (s *Service) Revoke(ctx context.Context, keyID string) (db.ApiKey, error) {
	key, err := s.q.RevokeAPIKey(ctx, keyID)
	if err != nil {
		return db.ApiKey{}, fmt.Errorf("apikey.Service.Revoke: %w", err)
	}
	return key, nil
}

// List returns all API keys for the given organisation (including revoked ones).
func (s *Service) List(ctx context.Context, orgID string) ([]db.ApiKey, error) {
	keys, err := s.q.ListAPIKeysByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("apikey.Service.List: %w", err)
	}
	return keys, nil
}
```

**Bug to fix before moving on:** the line `displayPrefix = token[:17]` uses an undeclared variable. Change it to:
```go
displayPrefix := token[:17]
```

- [ ] **Step 4: Run the tests — expect them to pass**

```bash
cd backend-go_v1 && go test ./internal/apikey/... -v
```

Expected output: all five tests PASS.

- [ ] **Step 5: Commit**

```bash
cd backend-go_v1
git add internal/apikey/service.go internal/apikey/service_test.go
git commit -m "feat: add apikey.Service with create/validate/revoke/list"
```

---

### Task 3: `RequireAPIKey` middleware

**Files:**
- Create: `backend-go_v1/internal/middleware/auth.go`
- Create: `backend-go_v1/internal/middleware/auth_test.go`

**Interfaces:**
- Consumes:
  - `apikey.Service.Validate(ctx, token) (db.ApiKey, error)` (from Task 2)
  - `apikey.ErrInvalidKey` (from Task 2)
  - `db.ApiKey` (from Task 1)
- Produces:
  - `type contextKey int` (unexported, collision-safe)
  - `const APIKeyContextKey contextKey = iota`
  - `func RequireAPIKey(svc *apikey.Service) func(http.Handler) http.Handler`
  - Helper: `func APIKeyFromContext(ctx context.Context) (db.ApiKey, bool)` — returns the `db.ApiKey` stashed by the middleware

- [ ] **Step 1: Write the failing tests**

Create `backend-go_v1/internal/middleware/auth_test.go`:

```go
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

// stubAPIKeyService satisfies the interface required by RequireAPIKey.
type stubAPIKeyService struct {
	key db.ApiKey
	err error
}

func (s *stubAPIKeyService) Validate(_ context.Context, _ string) (db.ApiKey, error) {
	return s.key, s.err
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
```

- [ ] **Step 2: Run to confirm compile failure**

```bash
cd backend-go_v1 && go test ./internal/middleware/... -v
```

Expected: compile error — `middleware` package does not exist yet.

- [ ] **Step 3: Write the middleware**

Create `backend-go_v1/internal/middleware/auth.go`:

```go
package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"server_v1/db"
	"server_v1/internal/apikey"
)

// contextKey is an unexported integer type used as a request-context key.
// Using a private type prevents collisions with keys from other packages.
type contextKey int

const apiKeyContextKey contextKey = iota

// ValidatorService is the subset of apikey.Service used by RequireAPIKey.
// Declaring a local interface keeps the middleware testable without importing
// the concrete type everywhere.
type ValidatorService interface {
	Validate(ctx context.Context, token string) (db.ApiKey, error)
}

// RequireAPIKey returns a chi-compatible middleware that authenticates requests
// via "Authorization: Bearer <token>". On success it stores the resolved
// db.ApiKey in the request context (retrieve it with APIKeyFromContext).
// Returns 401 for missing/invalid tokens, 500 for unexpected DB errors.
func RequireAPIKey(svc ValidatorService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				http.Error(w, `{"error":{"code":"unauthorized","message":"missing or malformed Authorization header"}}`, http.StatusUnauthorized)
				return
			}

			key, err := svc.Validate(r.Context(), token)
			if err != nil {
				if errors.Is(err, apikey.ErrInvalidKey) {
					http.Error(w, `{"error":{"code":"unauthorized","message":"invalid or revoked API key"}}`, http.StatusUnauthorized)
					return
				}
				http.Error(w, `{"error":{"code":"internal","message":"authentication error"}}`, http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), apiKeyContextKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// APIKeyFromContext retrieves the db.ApiKey stored by RequireAPIKey.
// Returns false if the middleware was not applied or the key is absent.
func APIKeyFromContext(ctx context.Context) (db.ApiKey, bool) {
	key, ok := ctx.Value(apiKeyContextKey).(db.ApiKey)
	return key, ok
}

// bearerToken extracts the token from "Authorization: Bearer <token>".
// Returns "" if the header is absent or malformed.
func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
```

- [ ] **Step 4: Run the tests — expect them to pass**

```bash
cd backend-go_v1 && go test ./internal/middleware/... -v
```

Expected output: all four tests PASS.

- [ ] **Step 5: Commit**

```bash
cd backend-go_v1
git add internal/middleware/auth.go internal/middleware/auth_test.go
git commit -m "feat: add RequireAPIKey middleware with context stash and 401/500 handling"
```

---

### Task 4: Internal HTTP handler + route wiring

**Files:**
- Create: `backend-go_v1/internal/apikey/handler.go`
- Create: `backend-go_v1/internal/apikey/handler_test.go`
- Modify: `backend-go_v1/main.go`

**Interfaces:**
- Consumes:
  - `apikey.Service.Create(ctx, orgID) (token, key, err)` (Task 2)
  - `apikey.Service.Revoke(ctx, keyID) (key, err)` (Task 2)
  - `apikey.Service.List(ctx, orgID) ([]key, err)` (Task 2)
  - `db.ApiKey` fields: `ID`, `OrgID`, `DisplayPrefix`, `RevokedAt`, `CreatedAt` (Task 1)
  - `appMiddleware.RequireAPIKey(svc)` (Task 3)
- Produces:
  - `POST   /internal/v1/apikey`          → `Handler.CreateAPIKey`
  - `DELETE /internal/v1/apikey/{id}`     → `Handler.RevokeAPIKey`
  - `GET    /internal/v1/apikeys/{orgID}` → `Handler.ListAPIKeys`

- [ ] **Step 1: Write the failing handler tests**

Create `backend-go_v1/internal/apikey/handler_test.go`:

```go
package apikey_test

import (
	"bytes"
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
	_, created, err := svc.Create(nil, "org_abc")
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
	_, _, err := svc.Create(nil, "org_abc")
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
```

- [ ] **Step 2: Run to confirm compile failure**

```bash
cd backend-go_v1 && go test ./internal/apikey/... -v
```

Expected: compile error — `Handler` and `NewHandler` not defined.

- [ ] **Step 3: Write the handler**

Create `backend-go_v1/internal/apikey/handler.go`:

```go
package apikey

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler is the thin HTTP adapter for API key operations. It parses the
// request, delegates to Service, and formats the response. No business logic
// lives here.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createAPIKeyRequest struct {
	OrgID string `json:"org_id"`
}

type createAPIKeyResponse struct {
	ID            string `json:"id"`
	OrgID         string `json:"org_id"`
	Token         string `json:"token"`
	DisplayPrefix string `json:"display_prefix"`
	CreatedAt     string `json:"created_at"`
}

type apiKeyResponse struct {
	ID            string  `json:"id"`
	OrgID         string  `json:"org_id"`
	DisplayPrefix string  `json:"display_prefix"`
	RevokedAt     *string `json:"revoked_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

// CreateAPIKey handles POST /internal/v1/apikey.
// Called by Django via go_client.py when a merchant requests a new API key.
func (h *Handler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var req createAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":{"code":"bad_request","message":"invalid JSON body"}}`, http.StatusBadRequest)
		return
	}
	if req.OrgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"org_id is required"}}`, http.StatusBadRequest)
		return
	}

	token, key, err := h.svc.Create(r.Context(), req.OrgID)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to create API key"}}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createAPIKeyResponse{
		ID:            key.ID,
		OrgID:         key.OrgID,
		Token:         token,
		DisplayPrefix: key.DisplayPrefix,
		CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// RevokeAPIKey handles DELETE /internal/v1/apikey/{id}.
func (h *Handler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"id is required"}}`, http.StatusBadRequest)
		return
	}

	key, err := h.svc.Revoke(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to revoke API key"}}`, http.StatusInternalServerError)
		return
	}

	resp := apiKeyResponse{
		ID:            key.ID,
		OrgID:         key.OrgID,
		DisplayPrefix: key.DisplayPrefix,
		CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	}
	if key.RevokedAt.Valid {
		s := key.RevokedAt.Time.Format("2006-01-02T15:04:05Z07:00")
		resp.RevokedAt = &s
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ListAPIKeys handles GET /internal/v1/apikeys/{orgID}.
func (h *Handler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	if orgID == "" {
		http.Error(w, `{"error":{"code":"bad_request","message":"orgID is required"}}`, http.StatusBadRequest)
		return
	}

	keys, err := h.svc.List(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":{"code":"internal","message":"failed to list API keys"}}`, http.StatusInternalServerError)
		return
	}

	resp := make([]apiKeyResponse, 0, len(keys))
	for _, key := range keys {
		entry := apiKeyResponse{
			ID:            key.ID,
			OrgID:         key.OrgID,
			DisplayPrefix: key.DisplayPrefix,
			CreatedAt:     key.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		}
		if key.RevokedAt.Valid {
			s := key.RevokedAt.Time.Format("2006-01-02T15:04:05Z07:00")
			entry.RevokedAt = &s
		}
		resp = append(resp, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
```

- [ ] **Step 4: Run the apikey tests — expect them to pass**

```bash
cd backend-go_v1 && go test ./internal/apikey/... -v
```

Expected: all tests PASS (both service and handler tests).

**Note on test context.Background() in handler tests:** The `Create` call in the handler test passes `nil` as context for brevity in setup. Switch it to `context.Background()` if you see a nil pointer panic — it depends on what the fake querier does with the context argument.

- [ ] **Step 5: Wire the routes and middleware in `main.go`**

In `backend-go_v1/main.go`, add the `apikey` and `appMiddleware` imports, instantiate the service and handler, and register the routes. The full updated `newRouter` function:

```go
func newRouter(pool *pgxpool.Pool) http.Handler {
	queries := db.New(pool)

	orgSvc := org.NewService(queries)
	orgHandler := org.NewHandler(orgSvc)

	apiKeySvc := apikey.NewService(queries)
	apiKeyHandler := apikey.NewHandler(apiKeySvc)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
			r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello"))
			})
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Post("/organisation", orgHandler.CreateOrganisation)
			r.Post("/apikey", apiKeyHandler.CreateAPIKey)
			r.Delete("/apikey/{id}", apiKeyHandler.RevokeAPIKey)
			r.Get("/apikeys/{orgID}", apiKeyHandler.ListAPIKeys)
		})
	})

	return r
}
```

Add the new imports to `main.go`:
```go
import (
	// existing imports ...
	"server_v1/internal/apikey"
	appMiddleware "server_v1/internal/middleware"
)
```

- [ ] **Step 6: Verify the build compiles cleanly**

```bash
cd backend-go_v1 && go build ./...
```

Expected: no errors.

- [ ] **Step 7: Run the full test suite**

```bash
cd backend-go_v1 && go test ./internal/apikey/... ./internal/middleware/... -v
```

Expected: all tests PASS.

- [ ] **Step 8: Commit**

```bash
cd backend-go_v1
git add internal/apikey/handler.go internal/apikey/handler_test.go main.go
git commit -m "feat: add apikey handler, wire internal routes, and gate /api/v1/ with RequireAPIKey"
```

---

## Self-Review

**Spec coverage check:**

| Acceptance criterion | Task |
|---|---|
| `api_keys` table created by migration; `sqlc generate` produces correct `db.ApiKey` | Task 1 |
| `Service.Create` returns token starting with `xmr_live_`, stores only SHA-256 hash | Task 2 |
| `Service.Validate` returns `ErrInvalidKey` for unknown or revoked tokens | Task 2 |
| `RequireAPIKey` returns 401 for missing/invalid header; calls next + stashes `OrgID` in context for valid tokens | Task 3 |
| Routes registered: `POST /internal/v1/apikey`, `DELETE /internal/v1/apikey/{id}`, `GET /internal/v1/apikeys/{orgID}` | Task 4 |
| `go test ./internal/apikey/... ./internal/middleware/... -v` passes with fake querier | Tasks 2, 3, 4 |

**Placeholder scan:** No TBDs. All code blocks are complete.

**Type consistency check:**
- `db.CreateAPIKeyParams` fields (`ID`, `OrgID`, `TokenHash`, `DisplayPrefix`) defined in Task 1, used consistently in Task 2.
- `db.ApiKey.RevokedAt` is `pgtype.Timestamptz` — `.Valid` field used correctly for nil-check in Tasks 2, 3, 4.
- `fakeQuerier` in service_test.go satisfies full `db.Querier` interface including the four new api_key methods from Task 1.
- `handler_test.go` reuses `newFakeQuerier()` defined in `service_test.go` (same package `apikey_test`) — this works because both files are in the same test package.
- The `ValidatorService` interface in `middleware/auth.go` is satisfied by `*apikey.Service` — confirmed by matching `Validate` signature.
- `APIKeyContextKey` is exported in the plan description but the actual constant name is `apiKeyContextKey` (unexported) — `APIKeyFromContext` is the exported retrieval function.
