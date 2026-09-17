# Invoice Creation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `POST /api/v1/invoices` with idempotency enforcement so merchants can create invoices against their wallets via API key auth.

**Architecture:** Migrations create `invoices` + `idempotency_keys` tables; sqlc codegen extends `db.Querier`; `invoice.Service` owns idempotency logic and ID minting; a thin handler wires it onto the existing `RequireAPIKey`-protected `/api/v1/` route group in `main.go`.

**Tech Stack:** Go (module `server_v1`), chi router, pgx/sqlc, golang-migrate, testify, stdlib `testing`

## Global Constraints

- Module path: `server_v1`
- Invoice ID: `invoice_<uuid>` — minted in the service, not the DB (D1 Locked)
- Amount: piconeroes as `int64`; JSON field is an integer-string, stored as `int64` — no float, no fiat conversion, no currency field
- Idempotency scoped to `(org_id, idempotency_key)` — DB UNIQUE constraint must cover both columns
- Same key + same body → 201 with original invoice
- Same key + different body → 409 `{"error":{"code":"conflict","message":"..."}}`
- Missing `Idempotency-Key` header → 400
- Wrong-org invoice access → 404, never 403 (D8 Locked)
- Migration files: `backend-go_v1/migrations/<N>_<description>.up.sql` / `.down.sql`
- Query files: `backend-go_v1/queries/invoice.sql`
- New package: `backend-go_v1/internal/invoice/`
- Run tests with: `go test ./internal/invoice/... -v` (no real DB — fake querier only)

---

### Task 1: DB migrations for invoices and idempotency_keys

**Files:**
- Create: `backend-go_v1/migrations/000004_create_invoices.up.sql`
- Create: `backend-go_v1/migrations/000004_create_invoices.down.sql`
- Create: `backend-go_v1/migrations/000005_create_idempotency_keys.up.sql`
- Create: `backend-go_v1/migrations/000005_create_idempotency_keys.down.sql`

**Interfaces:**
- Consumes: nothing — plain SQL
- Produces: `invoices` and `idempotency_keys` tables consumed by Task 2 (sqlc queries)

- [ ] **Step 1: Write the up migration for invoices**

Create `backend-go_v1/migrations/000004_create_invoices.up.sql`:

```sql
-- 000004_create_invoices.up.sql
CREATE TABLE invoices (
    id          TEXT        PRIMARY KEY,
    org_id      TEXT        NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    wallet_id   TEXT        NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    amount_pico BIGINT      NOT NULL,
    memo        TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_invoices_org_id ON invoices(org_id);
```

- [ ] **Step 2: Write the down migration for invoices**

Create `backend-go_v1/migrations/000004_create_invoices.down.sql`:

```sql
DROP TABLE IF EXISTS invoices;
```

- [ ] **Step 3: Write the up migration for idempotency_keys**

Create `backend-go_v1/migrations/000005_create_idempotency_keys.up.sql`:

```sql
-- 000005_create_idempotency_keys.up.sql
CREATE TABLE idempotency_keys (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    idempotency_key TEXT        NOT NULL,
    request_hash    TEXT        NOT NULL,
    invoice_id      TEXT        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (org_id, idempotency_key)
);
```

- [ ] **Step 4: Write the down migration for idempotency_keys**

Create `backend-go_v1/migrations/000005_create_idempotency_keys.down.sql`:

```sql
DROP TABLE IF EXISTS idempotency_keys;
```

- [ ] **Step 5: Verify migration files look correct**

```bash
ls backend-go_v1/migrations/
```

Expected: all 8 migration files present (000001–000005, .up.sql and .down.sql each).

- [ ] **Step 6: Commit**

```bash
git add backend-go_v1/migrations/
git commit -m "feat: add invoices and idempotency_keys migrations"
```

---

### Task 2: sqlc queries for invoices and idempotency_keys

**Files:**
- Create: `backend-go_v1/queries/invoice.sql`
- Modify (via sqlc generate): `backend-go_v1/db/models.go`, `backend-go_v1/db/querier.go`, `backend-go_v1/db/invoice.sql.go` (new generated file)

**Interfaces:**
- Consumes: `invoices` and `idempotency_keys` tables from Task 1
- Produces:
  - `db.Invoice` struct with fields: `ID string`, `OrgID string`, `WalletID string`, `AmountPico int64`, `Memo string`, `CreatedAt pgtype.Timestamptz`
  - `db.IdempotencyKey` struct with fields: `ID string`, `OrgID string`, `IdempotencyKey string`, `RequestHash string`, `InvoiceID string`, `CreatedAt pgtype.Timestamptz`
  - `db.Querier` extended with: `CreateInvoice`, `GetInvoice`, `CreateIdempotencyKey`, `GetIdempotencyKey`
  - `db.CreateInvoiceParams`, `db.GetInvoiceRow` (as needed by sqlc output), `db.CreateIdempotencyKeyParams`

- [ ] **Step 1: Write the invoice.sql query file**

Create `backend-go_v1/queries/invoice.sql`:

```sql
-- name: CreateInvoice :one
INSERT INTO invoices (id, org_id, wallet_id, amount_pico, memo)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetInvoice :one
SELECT * FROM invoices WHERE id = $1;

-- name: CreateIdempotencyKey :one
INSERT INTO idempotency_keys (id, org_id, idempotency_key, request_hash, invoice_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys WHERE org_id = $1 AND idempotency_key = $2;
```

- [ ] **Step 2: Run sqlc generate**

```bash
cd backend-go_v1 && sqlc generate
```

Expected: no errors. New file `db/invoice.sql.go` created. `db/models.go` and `db/querier.go` updated.

- [ ] **Step 3: Inspect generated output**

```bash
cat backend-go_v1/db/models.go
cat backend-go_v1/db/querier.go
```

Verify: `Invoice` and `IdempotencyKey` structs exist in `models.go`. `Querier` interface includes `CreateInvoice`, `GetInvoice`, `CreateIdempotencyKey`, `GetIdempotencyKey`.

- [ ] **Step 4: Verify existing tests still compile**

```bash
cd backend-go_v1 && go build ./...
```

Expected: successful build. Note: existing `fakeQuerier` structs in `*_test.go` files will now be missing the 4 new `Querier` methods — you must stub them out in the next step. Check which test files contain `fakeQuerier` implementations that implement `db.Querier`:
- `internal/apikey/service_test.go` (panics for unused methods)
- `internal/wallet/service_test.go` (no-ops for unused methods)
- `internal/org/service_test.go` (no-ops for unused methods)

Add stub methods to each — copy the pattern used in each file (panic vs no-op vs return zero value). For `apikey/service_test.go`, add panics. For `wallet/service_test.go` and `org/service_test.go`, add no-op returns:

In `backend-go_v1/internal/apikey/service_test.go`, add to `fakeQuerier`:
```go
func (f *fakeQuerier) CreateInvoice(_ context.Context, _ db.CreateInvoiceParams) (db.Invoice, error) {
    panic("not implemented")
}
func (f *fakeQuerier) GetInvoice(_ context.Context, _ string) (db.Invoice, error) {
    panic("not implemented")
}
func (f *fakeQuerier) CreateIdempotencyKey(_ context.Context, _ db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
    panic("not implemented")
}
func (f *fakeQuerier) GetIdempotencyKey(_ context.Context, _ string, _ string) (db.IdempotencyKey, error) {
    panic("not implemented")
}
```

In `backend-go_v1/internal/wallet/service_test.go`, add to `fakeQuerier`:
```go
func (f *fakeQuerier) CreateInvoice(_ context.Context, _ db.CreateInvoiceParams) (db.Invoice, error) {
    return db.Invoice{}, nil
}
func (f *fakeQuerier) GetInvoice(_ context.Context, _ string) (db.Invoice, error) {
    return db.Invoice{}, nil
}
func (f *fakeQuerier) CreateIdempotencyKey(_ context.Context, _ db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
    return db.IdempotencyKey{}, nil
}
func (f *fakeQuerier) GetIdempotencyKey(_ context.Context, _ string, _ string) (db.IdempotencyKey, error) {
    return db.IdempotencyKey{}, nil
}
```

In `backend-go_v1/internal/org/service_test.go`, add to `fakeQuerier` (note: this fakeQuerier doesn't implement CreateAPIKey, GetAPIKeyByHash, etc. — only wallet methods are stubbed there; it will also need all api_key stubs and the new invoice stubs):

Check the current fakeQuerier in `org/service_test.go` — it only stubs wallet and org methods. Add the missing api_key stubs and new invoice stubs:
```go
func (f *fakeQuerier) CreateAPIKey(_ context.Context, _ db.CreateAPIKeyParams) (db.ApiKey, error) {
    return db.ApiKey{}, nil
}
func (f *fakeQuerier) GetAPIKeyByHash(_ context.Context, _ string) (db.ApiKey, error) {
    return db.ApiKey{}, nil
}
func (f *fakeQuerier) ListAPIKeysByOrg(_ context.Context, _ string) ([]db.ApiKey, error) {
    return nil, nil
}
func (f *fakeQuerier) RevokeAPIKey(_ context.Context, _ string) (db.ApiKey, error) {
    return db.ApiKey{}, nil
}
func (f *fakeQuerier) CreateInvoice(_ context.Context, _ db.CreateInvoiceParams) (db.Invoice, error) {
    return db.Invoice{}, nil
}
func (f *fakeQuerier) GetInvoice(_ context.Context, _ string) (db.Invoice, error) {
    return db.Invoice{}, nil
}
func (f *fakeQuerier) CreateIdempotencyKey(_ context.Context, _ db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
    return db.IdempotencyKey{}, nil
}
func (f *fakeQuerier) GetIdempotencyKey(_ context.Context, _ string, _ string) (db.IdempotencyKey, error) {
    return db.IdempotencyKey{}, nil
}
```

Similarly, `wallet/service_test.go` fakeQuerier implements all current Querier methods — check it doesn't already have the api_key stubs before adding. It does (`CreateAPIKey`, `GetAPIKeyByHash`, `ListAPIKeysByOrg`, `RevokeAPIKey`), so only add the 4 invoice stubs there.

- [ ] **Step 5: Verify build passes with stub additions**

```bash
cd backend-go_v1 && go build ./...
```

Expected: clean build, no undefined method errors.

- [ ] **Step 6: Run existing tests to confirm no regressions**

```bash
cd backend-go_v1 && go test ./... -v 2>&1 | tail -30
```

Expected: all existing tests PASS.

- [ ] **Step 7: Commit**

```bash
git add backend-go_v1/queries/invoice.sql backend-go_v1/db/ backend-go_v1/internal/
git commit -m "feat: add invoice and idempotency sqlc queries, update querier stubs"
```

---

### Task 3: invoice.Service with idempotency enforcement

**Files:**
- Create: `backend-go_v1/internal/invoice/service.go`
- Create: `backend-go_v1/internal/invoice/service_test.go`

**Interfaces:**
- Consumes:
  - `db.Querier` — specifically `CreateInvoice(ctx, db.CreateInvoiceParams) (db.Invoice, error)`, `GetInvoice(ctx, string) (db.Invoice, error)`, `CreateIdempotencyKey(ctx, db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error)`, `GetIdempotencyKey(ctx, string, string) (db.IdempotencyKey, error)`
  - `github.com/google/uuid`
  - `crypto/sha256`, `encoding/hex` for request-body hashing
- Produces:
  - `invoice.Service` struct with `NewService(q db.Querier) *Service`
  - `invoice.ErrNotFound` sentinel — `errors.New("invoice not found")`
  - `invoice.ErrIdempotencyConflict` sentinel — `errors.New("invoice: idempotency key reused with different body")`
  - `invoice.CreateParams` struct: `OrgID string`, `WalletID string`, `AmountPico int64`, `Memo string`, `IdempotencyKey string`, `RawBody []byte`
  - `(s *Service) Create(ctx context.Context, p CreateParams) (db.Invoice, error)`
  - `(s *Service) Get(ctx context.Context, orgID, invoiceID string) (db.Invoice, error)`

- [ ] **Step 1: Write the failing tests first**

Create `backend-go_v1/internal/invoice/service_test.go`:

```go
package invoice_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/invoice"
)

// --- fakeQuerier ---

type fakeQuerier struct {
	invoices         map[string]db.Invoice
	idempotencyKeys  map[string]db.IdempotencyKey // keyed by "orgID:key"
	forceCreateErr   error
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		invoices:        make(map[string]db.Invoice),
		idempotencyKeys: make(map[string]db.IdempotencyKey),
	}
}

func (f *fakeQuerier) CreateInvoice(_ context.Context, arg db.CreateInvoiceParams) (db.Invoice, error) {
	if f.forceCreateErr != nil {
		return db.Invoice{}, f.forceCreateErr
	}
	inv := db.Invoice{
		ID:         arg.ID,
		OrgID:      arg.OrgID,
		WalletID:   arg.WalletID,
		AmountPico: arg.AmountPico,
		Memo:       arg.Memo,
		CreatedAt:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.invoices[arg.ID] = inv
	return inv, nil
}

func (f *fakeQuerier) GetInvoice(_ context.Context, id string) (db.Invoice, error) {
	inv, ok := f.invoices[id]
	if !ok {
		return db.Invoice{}, errors.New("no rows in result set")
	}
	return inv, nil
}

func (f *fakeQuerier) CreateIdempotencyKey(_ context.Context, arg db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
	mapKey := arg.OrgID + ":" + arg.IdempotencyKey
	ik := db.IdempotencyKey{
		ID:             arg.ID,
		OrgID:          arg.OrgID,
		IdempotencyKey: arg.IdempotencyKey,
		RequestHash:    arg.RequestHash,
		InvoiceID:      arg.InvoiceID,
		CreatedAt:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.idempotencyKeys[mapKey] = ik
	return ik, nil
}

func (f *fakeQuerier) GetIdempotencyKey(_ context.Context, orgID string, key string) (db.IdempotencyKey, error) {
	mapKey := orgID + ":" + key
	ik, ok := f.idempotencyKeys[mapKey]
	if !ok {
		return db.IdempotencyKey{}, errors.New("no rows in result set")
	}
	return ik, nil
}

// Stubs for remaining Querier methods — invoice.Service never calls these.
func (f *fakeQuerier) CreateOrganisation(_ context.Context, _ db.CreateOrganisationParams) (db.Organisation, error) {
	return db.Organisation{}, nil
}
func (f *fakeQuerier) CreateWallet(_ context.Context, _ db.CreateWalletParams) (db.Wallet, error) {
	return db.Wallet{}, nil
}
func (f *fakeQuerier) GetWallet(_ context.Context, _ string) (db.Wallet, error) {
	return db.Wallet{}, nil
}
func (f *fakeQuerier) ListWalletsByOrg(_ context.Context, _ string) ([]db.Wallet, error) {
	return nil, nil
}
func (f *fakeQuerier) CreateAPIKey(_ context.Context, _ db.CreateAPIKeyParams) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}
func (f *fakeQuerier) GetAPIKeyByHash(_ context.Context, _ string) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}
func (f *fakeQuerier) ListAPIKeysByOrg(_ context.Context, _ string) ([]db.ApiKey, error) {
	return nil, nil
}
func (f *fakeQuerier) RevokeAPIKey(_ context.Context, _ string) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}

// --- tests ---

func TestCreate_IDHasInvoicePrefix(t *testing.T) {
	svc := invoice.NewService(newFakeQuerier())
	p := invoice.CreateParams{
		OrgID:          "org_abc",
		WalletID:       "wallet_xyz",
		AmountPico:     1000,
		Memo:           "test",
		IdempotencyKey: "key-1",
		RawBody:        []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`),
	}

	inv, err := svc.Create(context.Background(), p)

	require.NoError(t, err)
	assert.Equal(t, "invoice_", inv.ID[:8])
}

func TestCreate_SameKeyAndBody_ReturnsOriginalInvoice(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)
	p := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	}

	first, err := svc.Create(context.Background(), p)
	require.NoError(t, err)

	second, err := svc.Create(context.Background(), p)
	require.NoError(t, err)

	assert.Equal(t, first.ID, second.ID, "idempotent call must return same invoice ID")
}

func TestCreate_SameKeyDifferentBody_ReturnsConflict(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	p1 := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody: []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`),
	}
	p2 := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 2000,
		Memo: "different", IdempotencyKey: "key-1",
		RawBody: []byte(`{"wallet_id":"wallet_xyz","amount_pico":"2000","memo":"different"}`),
	}

	_, err := svc.Create(context.Background(), p1)
	require.NoError(t, err)

	_, err = svc.Create(context.Background(), p2)
	assert.ErrorIs(t, err, invoice.ErrIdempotencyConflict)
}

func TestCreate_SameKeyDifferentOrg_CreatesNewInvoice(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)
	p1 := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	}
	p2 := invoice.CreateParams{
		OrgID: "org_other", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	}

	inv1, err := svc.Create(context.Background(), p1)
	require.NoError(t, err)

	inv2, err := svc.Create(context.Background(), p2)
	require.NoError(t, err)

	assert.NotEqual(t, inv1.ID, inv2.ID, "different orgs must get different invoices")
}

func TestGet_ReturnsInvoiceForCorrectOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	})
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), "org_abc", inv.ID)

	require.NoError(t, err)
	assert.Equal(t, inv.ID, got.ID)
}

func TestGet_WrongOrg_ReturnsNotFound(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	})
	require.NoError(t, err)

	_, err = svc.Get(context.Background(), "org_other", inv.ID)

	assert.ErrorIs(t, err, invoice.ErrNotFound)
}

func TestGet_MissingInvoice_ReturnsNotFound(t *testing.T) {
	svc := invoice.NewService(newFakeQuerier())

	_, err := svc.Get(context.Background(), "org_abc", "invoice_nonexistent")

	assert.ErrorIs(t, err, invoice.ErrNotFound)
}
```

- [ ] **Step 2: Run tests to confirm they fail (service doesn't exist yet)**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v 2>&1 | head -20
```

Expected: compile error — `package invoice` not found.

- [ ] **Step 3: Implement invoice.Service**

Create `backend-go_v1/internal/invoice/service.go`:

```go
package invoice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// ErrNotFound is returned by Get when the invoice does not exist or belongs to
// a different org. See docs/DECISIONS.md D8: wrong-org access is always 404.
var ErrNotFound = errors.New("invoice not found")

// ErrIdempotencyConflict is returned by Create when an Idempotency-Key is
// reused with a different request body within the same org (D8, 409).
var ErrIdempotencyConflict = errors.New("invoice: idempotency key reused with different body")

// CreateParams carries all inputs needed to create one invoice.
type CreateParams struct {
	OrgID          string
	WalletID       string
	AmountPico     int64
	Memo           string
	IdempotencyKey string
	RawBody        []byte // the raw request body, used only to hash for idempotency comparison
}

// Service handles Invoice business logic. Callers must go through Service; no
// handler or other package should call the DB query layer directly.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// Create mints an invoice_<uuid> ID and persists the record, enforcing
// idempotency per (org_id, idempotency_key). Same key + same body returns the
// original invoice. Same key + different body returns ErrIdempotencyConflict.
func (s *Service) Create(ctx context.Context, p CreateParams) (db.Invoice, error) {
	requestHash := hashBody(p.RawBody)

	existing, err := s.q.GetIdempotencyKey(ctx, p.OrgID, p.IdempotencyKey)
	if err == nil {
		// Key exists — check body hash.
		if existing.RequestHash != requestHash {
			return db.Invoice{}, ErrIdempotencyConflict
		}
		// Same body — return the original invoice.
		inv, err := s.q.GetInvoice(ctx, existing.InvoiceID)
		if err != nil {
			return db.Invoice{}, fmt.Errorf("invoice.Service.Create: fetch idempotent invoice: %w", err)
		}
		return inv, nil
	}

	// No existing key — create the invoice.
	invoiceID := "invoice_" + uuid.New().String()
	inv, err := s.q.CreateInvoice(ctx, db.CreateInvoiceParams{
		ID:         invoiceID,
		OrgID:      p.OrgID,
		WalletID:   p.WalletID,
		AmountPico: p.AmountPico,
		Memo:       p.Memo,
	})
	if err != nil {
		return db.Invoice{}, fmt.Errorf("invoice.Service.Create: db: %w", err)
	}

	// Persist the idempotency key after the invoice row, so we only store it
	// if invoice creation succeeded.
	ikID := "idemkey_" + uuid.New().String()
	_, err = s.q.CreateIdempotencyKey(ctx, db.CreateIdempotencyKeyParams{
		ID:             ikID,
		OrgID:          p.OrgID,
		IdempotencyKey: p.IdempotencyKey,
		RequestHash:    requestHash,
		InvoiceID:      invoiceID,
	})
	if err != nil {
		return db.Invoice{}, fmt.Errorf("invoice.Service.Create: idempotency key: %w", err)
	}

	return inv, nil
}

// Get returns the invoice if it exists and belongs to orgID. Returns ErrNotFound
// for both missing invoices and wrong-org access (D8 — never returns 403).
func (s *Service) Get(ctx context.Context, orgID, invoiceID string) (db.Invoice, error) {
	inv, err := s.q.GetInvoice(ctx, invoiceID)
	if err != nil {
		return db.Invoice{}, ErrNotFound
	}
	if inv.OrgID != orgID {
		return db.Invoice{}, ErrNotFound
	}
	return inv, nil
}

// hashBody returns the hex-encoded SHA-256 of body. Used to compare idempotency
// key bodies without storing the raw request payload.
func hashBody(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
```

- [ ] **Step 4: Run tests and verify they pass**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v
```

Expected output (all PASS):
```
--- PASS: TestCreate_IDHasInvoicePrefix
--- PASS: TestCreate_SameKeyAndBody_ReturnsOriginalInvoice
--- PASS: TestCreate_SameKeyDifferentBody_ReturnsConflict
--- PASS: TestCreate_SameKeyDifferentOrg_CreatesNewInvoice
--- PASS: TestGet_ReturnsInvoiceForCorrectOrg
--- PASS: TestGet_WrongOrg_ReturnsNotFound
--- PASS: TestGet_MissingInvoice_ReturnsNotFound
PASS
```

- [ ] **Step 5: Run full test suite to check no regressions**

```bash
cd backend-go_v1 && go test ./... -v 2>&1 | grep -E "^(--- PASS|--- FAIL|FAIL|ok)"
```

Expected: all packages PASS, no FAILs.

- [ ] **Step 6: Commit**

```bash
git add backend-go_v1/internal/invoice/
git commit -m "feat: add invoice service with idempotency enforcement"
```

---

### Task 4: invoice.Handler and POST /api/v1/invoices route

**Files:**
- Create: `backend-go_v1/internal/invoice/handler.go`
- Create: `backend-go_v1/internal/invoice/handler_test.go`
- Modify: `backend-go_v1/main.go`

**Interfaces:**
- Consumes:
  - `invoice.Service.Create(ctx, invoice.CreateParams) (db.Invoice, error)`
  - `invoice.Service.Get(ctx, orgID, invoiceID string) (db.Invoice, error)`
  - `invoice.ErrNotFound`, `invoice.ErrIdempotencyConflict`
  - `appMiddleware.APIKeyFromContext(ctx) (db.ApiKey, bool)` — reads `OrgID` from stashed API key
  - `io.ReadAll` to buffer raw body for hashing before decode
  - `io.NopCloser` / `bytes.NewReader` to restore body after reading
- Produces:
  - `invoice.Handler` struct with `NewHandler(svc *Service) *Handler`
  - `(h *Handler) CreateInvoice(w http.ResponseWriter, r *http.Request)` — handles `POST /api/v1/invoices`
  - Route wired: `r.Post("/api/v1/invoices", invoiceHandler.CreateInvoice)` inside the `RequireAPIKey` group in `main.go`

- [ ] **Step 1: Write the failing handler tests**

Create `backend-go_v1/internal/invoice/handler_test.go`:

```go
package invoice_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	appMiddleware "server_v1/internal/middleware"
	"server_v1/internal/invoice"
)

// injectAPIKey stubs the RequireAPIKey middleware by injecting a db.ApiKey
// into the request context directly, the same way the middleware does.
func injectAPIKey(r *http.Request, orgID string) *http.Request {
	key := db.ApiKey{ID: "apikey_test", OrgID: orgID}
	ctx := context.WithValue(r.Context(), appMiddleware.APIKeyContextKeyForTest(), key)
	return r.WithContext(ctx)
}

func newTestInvoiceHandler() *invoice.Handler {
	svc := invoice.NewService(newFakeQuerier())
	return invoice.NewHandler(svc)
}

func TestHandler_CreateInvoice_HappyPath(t *testing.T) {
	h := newTestInvoiceHandler()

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
	h := newTestInvoiceHandler()

	body := `{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.CreateInvoice(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
	errBlock := errResp["error"].(map[string]interface{})
	assert.Equal(t, "bad_request", errBlock["code"])
}

func TestHandler_CreateInvoice_IdempotentSameBody_Returns201(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	h := invoice.NewHandler(svc)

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

	assert.Equal(t, resp1["id"], resp2["id"], "idempotent call must return same invoice")
}

func TestHandler_CreateInvoice_IdempotentDifferentBody_Returns409(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	h := invoice.NewHandler(svc)

	body1 := `{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"coffee"}`
	body2 := `{"wallet_id":"wallet_xyz","amount_pico":"2000","memo":"tea"}`

	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body1))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Idempotency-Key", "shared-key")
	req1 = injectAPIKey(req1, "org_abc")
	rec1 := httptest.NewRecorder()
	h.CreateInvoice(rec1, req1)
	require.Equal(t, http.StatusCreated, rec1.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body2))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", "shared-key")
	req2 = injectAPIKey(req2, "org_abc")
	rec2 := httptest.NewRecorder()
	h.CreateInvoice(rec2, req2)

	assert.Equal(t, http.StatusConflict, rec2.Code)
	var errResp map[string]interface{}
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &errResp))
	errBlock := errResp["error"].(map[string]interface{})
	assert.Equal(t, "conflict", errBlock["code"])
}

func TestHandler_CreateInvoice_MissingWalletID_Returns400(t *testing.T) {
	h := newTestInvoiceHandler()

	body := `{"amount_pico":"1000","memo":"coffee"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key-x")
	req = injectAPIKey(req, "org_abc")
	rec := httptest.NewRecorder()

	h.CreateInvoice(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
```

Note: the handler test calls `appMiddleware.APIKeyContextKeyForTest()` — a package-level accessor that exposes the private `apiKeyContextKey` for test injection. You must add this function to the middleware package in Step 3 of this task.

- [ ] **Step 2: Run tests to confirm they fail (handler doesn't exist yet)**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v 2>&1 | head -20
```

Expected: compile errors about missing `Handler`, `NewHandler`, and `APIKeyContextKeyForTest`.

- [ ] **Step 3: Add APIKeyContextKeyForTest to middleware package**

The handler test needs to inject a `db.ApiKey` into the request context using the same key the real middleware uses, but `apiKeyContextKey` is unexported. Add an exported test-only accessor to `backend-go_v1/internal/middleware/auth.go`:

```go
// APIKeyContextKeyForTest returns the context key used by RequireAPIKey. Use
// this only in tests that need to inject a db.ApiKey without running the
// middleware stack.
func APIKeyContextKeyForTest() any {
	return apiKeyContextKey
}
```

- [ ] **Step 4: Implement invoice.Handler**

Create `backend-go_v1/internal/invoice/handler.go`:

```go
package invoice

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	appMiddleware "server_v1/internal/middleware"
)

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
	WalletID   string `json:"wallet_id"`
	AmountPico string `json:"amount_pico"` // integer string in JSON per spec
	Memo       string `json:"memo"`
}

type invoiceResponse struct {
	ID         string `json:"id"`
	OrgID      string `json:"org_id"`
	WalletID   string `json:"wallet_id"`
	AmountPico int64  `json:"amount_pico"`
	Memo       string `json:"memo"`
	CreatedAt  string `json:"created_at"`
}

// CreateInvoice handles POST /api/v1/invoices.
// Requires RequireAPIKey middleware (org_id read from stashed key).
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

	// Buffer the raw body so we can hash it for idempotency AND decode it.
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

	inv, err := h.svc.Create(r.Context(), CreateParams{
		OrgID:          apiKey.OrgID,
		WalletID:       req.WalletID,
		AmountPico:     amountPico,
		Memo:           req.Memo,
		IdempotencyKey: idemKey,
		RawBody:        rawBody,
	})
	if err != nil {
		if errors.Is(err, ErrIdempotencyConflict) {
			writeError(w, http.StatusConflict, "conflict", "idempotency key reused with different request body")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to create invoice")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(invoiceResponse{
		ID:         inv.ID,
		OrgID:      inv.OrgID,
		WalletID:   inv.WalletID,
		AmountPico: inv.AmountPico,
		Memo:       inv.Memo,
		CreatedAt:  inv.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// writeError writes a consistent JSON error envelope.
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
```

- [ ] **Step 5: Wire the route in main.go**

In `backend-go_v1/main.go`, import the invoice package and register the route inside the `RequireAPIKey`-protected group.

Add import: `"server_v1/internal/invoice"` to the import block.

In `newRouter`, after `apiKeyHandler := apikey.NewHandler(apiKeySvc)`, add:

```go
invoiceSvc := invoice.NewService(queries)
invoiceHandler := invoice.NewHandler(invoiceSvc)
```

Replace the `/api/v1` route group:

```go
r.Route("/api", func(r chi.Router) {
    r.Route("/v1", func(r chi.Router) {
        r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
        r.Post("/invoices", invoiceHandler.CreateInvoice)
    })
})
```

(Remove the `/hello` test route added in earlier slices.)

- [ ] **Step 6: Run all tests**

```bash
cd backend-go_v1 && go test ./... -v 2>&1 | grep -E "^(--- PASS|--- FAIL|FAIL|ok)"
```

Expected: all packages PASS. Specifically verify `internal/invoice` shows all 7 service tests and 5 handler tests passing.

- [ ] **Step 7: Build to confirm no compile errors in main.go wiring**

```bash
cd backend-go_v1 && go build ./...
```

Expected: clean build.

- [ ] **Step 8: Commit**

```bash
git add backend-go_v1/internal/invoice/ backend-go_v1/internal/middleware/auth.go backend-go_v1/main.go
git commit -m "feat: add POST /api/v1/invoices handler and wire route"
```

---

## Self-Review

**Spec coverage check:**

| Acceptance criterion | Task |
|---|---|
| `invoices` and `idempotency_keys` tables created by migrations | Task 1 |
| `sqlc generate` produces correct types | Task 2 |
| `POST /api/v1/invoices` requires `Authorization: Bearer` — missing/invalid → 401 | Task 4 (middleware already handles this; handler test covers missing header) |
| `POST /api/v1/invoices` requires `Idempotency-Key` — missing → 400 | Task 4 (`TestHandler_CreateInvoice_MissingIdempotencyKey_Returns400`) |
| Reusing key with same body returns original invoice (201) | Tasks 3 + 4 (`TestCreate_SameKeyAndBody_ReturnsOriginalInvoice`, `TestHandler_CreateInvoice_IdempotentSameBody_Returns201`) |
| Reusing key with different body returns 409 with error envelope | Tasks 3 + 4 (`TestCreate_SameKeyDifferentBody_ReturnsConflict`, `TestHandler_CreateInvoice_IdempotentDifferentBody_Returns409`) |
| Invoice ID has `invoice_` prefix | Tasks 3 + 4 (`TestCreate_IDHasInvoicePrefix`) |
| `go test ./internal/invoice/... -v` passes (no real DB) | Tasks 3 + 4 — all tests use fakeQuerier |
| `idempotency_keys.created_at` column exists (for future 24h expiry) | Task 1 (column in migration) |
| Idempotency scoped per `(org_id, idempotency_key)` | Task 1 (UNIQUE constraint), Task 3 (GetIdempotencyKey takes orgID + key) |

**Placeholder scan:** No TBDs or incomplete steps.

**Type consistency check:**
- `db.CreateInvoiceParams` fields: `ID`, `OrgID`, `WalletID`, `AmountPico`, `Memo` — used consistently in Task 2 (sqlc), Task 3 (service), Task 4 (handler)
- `db.CreateIdempotencyKeyParams` fields: `ID`, `OrgID`, `IdempotencyKey`, `RequestHash`, `InvoiceID` — used consistently in Tasks 2, 3
- `GetIdempotencyKey(ctx, orgID string, key string)` — matches Task 2 query `WHERE org_id = $1 AND idempotency_key = $2` and the fakeQuerier in Tasks 3+4
- `invoice.CreateParams.RawBody []byte` — passed from handler in Task 4, consumed in service Task 3
- `appMiddleware.APIKeyContextKeyForTest()` — added to middleware in Task 4 Step 3, used in handler_test

**Known gotcha:** sqlc generates `GetIdempotencyKey` with two positional parameters (`orgID string, idempotency_key string`) from the `WHERE org_id = $1 AND idempotency_key = $2` query. The actual generated signature depends on sqlc's codegen. After running `sqlc generate` (Task 2), inspect `db/invoice.sql.go` to confirm the exact parameter names and adjust the fakeQuerier and service accordingly if sqlc collapses them into a params struct.
