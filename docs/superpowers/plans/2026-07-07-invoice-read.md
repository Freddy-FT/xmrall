# Invoice Read (issue 05) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `payments` table migration, `SumPaymentsForInvoice` query, derived invoice status logic, and `GET /api/v1/invoices/{id}` + `GET /api/v1/invoices` (cursor-based) endpoints.

**Architecture:** Invoice status (`pending`, `underpaid`, `paid`, `overpaid`, `expired`) is computed on every read by summing `payments.amount_atom` rows for that invoice — never stored. Cursor-based list pagination uses an opaque base64-encoded `created_at` timestamp cursor. All new code follows the established `service.go` / `handler.go` pattern in `internal/invoice/`.

**Tech Stack:** Go 1.26, chi router, sqlc-generated `db.Querier`, testify, stdlib `testing`, golang-migrate, `pgtype.Timestamptz`

## Global Constraints

- All non-2xx responses use `{"error":{"code":"snake_case","message":"..."}}` envelope (ARCHITECTURE.md)
- D8 (Locked): wrong-org access returns 404, never 403
- Auth: `Authorization: Bearer` required on `/api/v1/*` — 401 otherwise
- Invoice status is derived on read, never stored (ARCHITECTURE.md, DOMAIN-MODEL.md)
- `payments` PK is Go-internal only (no cross-boundary prefix needed per DOMAIN-MODEL.md)
- `SumPaymentsForInvoice` must use `COALESCE` to return 0 when no payments exist
- Cursor is opaque base64-encoded `created_at` RFC3339Nano string
- `next_cursor: null` when no more results exist
- Tests use fake querier; no real DB required
- Run tests: `go test ./internal/invoice/... -v`

---

### Task 1: `payments` migration + `SumPaymentsForInvoice` sqlc query + regenerate `db/`

**Files:**
- Create: `backend-go_v1/migrations/000006_create_payments.up.sql`
- Create: `backend-go_v1/migrations/000006_create_payments.down.sql`
- Modify: `backend-go_v1/queries/invoice.sql` (add `SumPaymentsForInvoice` and `ListInvoicesByOrg`)
- Regenerate (run sqlc): `backend-go_v1/db/invoice.sql.go`, `backend-go_v1/db/models.go`, `backend-go_v1/db/querier.go`
- Modify: `backend-go_v1/internal/testutil/querier.go` (add no-op stubs for new `db.Querier` methods)

**Interfaces:**
- Produces:
  - `db.Payment` struct (fields: `ID string`, `InvoiceID string`, `AmountAtom int64`, `CreatedAt pgtype.Timestamptz`)
  - `db.SumPaymentsForInvoice(ctx, invoiceID string) (int64, error)` — returns 0 when no rows
  - `db.ListInvoicesByOrg(ctx, db.ListInvoicesByOrgParams) ([]db.Invoice, error)` — cursor-based, see params below
  - `db.ListInvoicesByOrgParams` struct: `OrgID string`, `CreatedAtCursor pgtype.Timestamptz`, `Limit int32`
  - `testutil.FakeQuerier` stubs for `SumPaymentsForInvoice` and `ListInvoicesByOrg`

- [ ] **Step 1: Write the migration files**

`backend-go_v1/migrations/000006_create_payments.up.sql`:
```sql
-- 000006_create_payments.up.sql
CREATE TABLE payments (
    id          BIGSERIAL   PRIMARY KEY,
    invoice_id  TEXT        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    amount_atom BIGINT      NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
```

`backend-go_v1/migrations/000006_create_payments.down.sql`:
```sql
DROP TABLE IF EXISTS payments;
```

- [ ] **Step 2: Add SQL queries to `queries/invoice.sql`**

Append to the existing file (do not delete existing queries):
```sql
-- name: SumPaymentsForInvoice :one
SELECT COALESCE(SUM(amount_atom), 0)::BIGINT AS total
FROM payments
WHERE invoice_id = $1;

-- name: ListInvoicesByOrg :many
SELECT * FROM invoices
WHERE org_id = $1
  AND created_at < $2
ORDER BY created_at DESC
LIMIT $3;
```

- [ ] **Step 3: Run sqlc generate**

```bash
cd backend-go_v1 && sqlc generate
```

Expected: no errors, updated files in `db/`.

- [ ] **Step 4: Verify generated output**

```bash
grep -n "SumPaymentsForInvoice\|ListInvoicesByOrg" backend-go_v1/db/querier.go backend-go_v1/db/invoice.sql.go
```

Expected: both method names appear in `querier.go` interface and `invoice.sql.go` implementations.

- [ ] **Step 5: Add no-op stubs for new Querier methods in `testutil/querier.go`**

Add these two methods to `testutil/querier.go` (after `RevokeAPIKey`):

```go
func (FakeQuerier) SumPaymentsForInvoice(_ context.Context, _ string) (int64, error) {
	return 0, nil
}

func (FakeQuerier) ListInvoicesByOrg(_ context.Context, _ db.ListInvoicesByOrgParams) ([]db.Invoice, error) {
	return nil, nil
}
```

- [ ] **Step 6: Verify existing tests still compile and pass**

```bash
cd backend-go_v1 && go test ./... 2>&1 | head -40
```

Expected: all existing tests pass, no compile errors.

---

### Task 2: `DeriveStatus` logic in `invoice.Service`

**Files:**
- Modify: `backend-go_v1/internal/invoice/service.go` (add `DeriveStatus`, `GetWithStatus`, `Status` type)
- Modify: `backend-go_v1/internal/invoice/service_test.go` (add `TestDeriveStatus_*` tests)

**Interfaces:**
- Consumes: `db.SumPaymentsForInvoice(ctx, invoiceID string) (int64, error)` from Task 1
- Produces:
  - `type Status string` with constants: `StatusPending`, `StatusUnderpaid`, `StatusPaid`, `StatusOverpaid`, `StatusExpired`
  - `func DeriveStatus(amountDue, amountPaid int64, expiresAt time.Time) Status` — pure function, no DB
  - `type InvoiceWithStatus struct { db.Invoice; Status Status }`
  - `func (s *Service) GetWithStatus(ctx context.Context, orgID, invoiceID string) (InvoiceWithStatus, error)`

**Status derivation rules (from issue spec):**
- `amountPaid == 0` → `pending`
- `expiresAt` is past AND `amountPaid < amountDue` → `expired` (time check only when underpaid)
- `amountPaid < amountDue` → `underpaid`
- `amountPaid == amountDue` → `paid`
- `amountPaid > amountDue` → `overpaid`
- Overpaid + expired → `overpaid` (amount wins over time)

**Note on `expires_at`:** The existing `db.Invoice` struct and `invoices` table have no `expires_at` column. Issue 05 says status derivation compares to `expires_at`, but the current schema has no such column. The invoice spec in issue 04 also has no `expires_at`. For this slice, treat `expires_at` as always in the future (invoice never expires unless a future migration adds the column). Concretely: `DeriveStatus` accepts `expiresAt time.Time` and a zero `time.Time{}` means "no expiry". The `expired` state is therefore unreachable in this slice but tested via `DeriveStatus` directly.

- [ ] **Step 1: Write failing tests for `DeriveStatus`**

In `backend-go_v1/internal/invoice/service_test.go`, add after existing tests:

```go
func TestDeriveStatus_Pending(t *testing.T) {
	status := invoice.DeriveStatus(1000, 0, time.Time{})
	assert.Equal(t, invoice.StatusPending, status)
}

func TestDeriveStatus_Underpaid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 500, time.Time{})
	assert.Equal(t, invoice.StatusUnderpaid, status)
}

func TestDeriveStatus_Paid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 1000, time.Time{})
	assert.Equal(t, invoice.StatusPaid, status)
}

func TestDeriveStatus_Overpaid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 1500, time.Time{})
	assert.Equal(t, invoice.StatusOverpaid, status)
}

func TestDeriveStatus_Expired(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	status := invoice.DeriveStatus(1000, 500, past)
	assert.Equal(t, invoice.StatusExpired, status)
}

func TestDeriveStatus_OverpaidBeatsExpired(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	status := invoice.DeriveStatus(1000, 1500, past)
	assert.Equal(t, invoice.StatusOverpaid, status)
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run TestDeriveStatus 2>&1 | tail -20
```

Expected: compile error — `invoice.DeriveStatus`, `invoice.StatusPending`, etc. are undefined.

- [ ] **Step 3: Add `Status` type, constants, `DeriveStatus`, `InvoiceWithStatus`, and `GetWithStatus` to `service.go`**

Add to `backend-go_v1/internal/invoice/service.go` (after the `hashBody` function):

```go
// Status is the derived state of an Invoice based on its summed Payments.
// It is never stored — computed fresh on every read.
type Status string

const (
	StatusPending   Status = "pending"
	StatusUnderpaid Status = "underpaid"
	StatusPaid      Status = "paid"
	StatusOverpaid  Status = "overpaid"
	StatusExpired   Status = "expired"
)

// InvoiceWithStatus pairs an Invoice with its derived status.
type InvoiceWithStatus struct {
	db.Invoice
	Status Status
}

// DeriveStatus computes an invoice's status from the amount due, the total
// amount received so far, and the expiry time. A zero expiresAt means the
// invoice never expires. Overpaid always wins over expired.
func DeriveStatus(amountDue, amountPaid int64, expiresAt time.Time) Status {
	if amountPaid > amountDue {
		return StatusOverpaid
	}
	if amountPaid == amountDue {
		return StatusPaid
	}
	// amountPaid < amountDue from here
	if amountPaid == 0 {
		return StatusPending
	}
	if !expiresAt.IsZero() && time.Now().After(expiresAt) {
		return StatusExpired
	}
	return StatusUnderpaid
}

// GetWithStatus returns the invoice with its derived status. Returns ErrNotFound
// for both missing invoices and wrong-org access (D8 — never returns 403).
func (s *Service) GetWithStatus(ctx context.Context, orgID, invoiceID string) (InvoiceWithStatus, error) {
	inv, err := s.Get(ctx, orgID, invoiceID)
	if err != nil {
		return InvoiceWithStatus{}, err
	}
	paid, err := s.q.SumPaymentsForInvoice(ctx, invoiceID)
	if err != nil {
		return InvoiceWithStatus{}, fmt.Errorf("invoice.Service.GetWithStatus: sum payments: %w", err)
	}
	return InvoiceWithStatus{
		Invoice: inv,
		Status:  DeriveStatus(inv.AmountPico, paid, time.Time{}),
	}, nil
}
```

Also add `"time"` to the import block in `service.go`.

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run TestDeriveStatus 2>&1 | tail -20
```

Expected: all 6 `TestDeriveStatus_*` tests PASS.

- [ ] **Step 5: Run all invoice tests to verify no regressions**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v 2>&1 | tail -30
```

Expected: all tests PASS.

---

### Task 3: `ListWithStatus` on `invoice.Service` (cursor-based, for the list endpoint)

**Files:**
- Modify: `backend-go_v1/internal/invoice/service.go` (add `ListWithStatus`, `ListParams`, `ListResult`)
- Modify: `backend-go_v1/internal/invoice/service_test.go` (add `TestListWithStatus_*` tests)

**Interfaces:**
- Consumes: `db.ListInvoicesByOrg`, `db.SumPaymentsForInvoice` from Task 1; `DeriveStatus`, `InvoiceWithStatus` from Task 2
- Produces:
  - `type ListParams struct { OrgID string; Cursor string; Limit int }` — Cursor is opaque (base64 of RFC3339Nano timestamp); empty string means "from the start" (use `time.Now().Add(time.Second)` as the initial cursor so all existing invoices are included)
  - `type ListResult struct { Items []InvoiceWithStatus; NextCursor string }` — NextCursor is "" when no more results
  - `func (s *Service) ListWithStatus(ctx context.Context, p ListParams) (ListResult, error)`

**Cursor design:** The cursor encodes a `created_at` timestamp. The SQL query fetches rows WHERE `created_at < cursor_time ORDER BY created_at DESC LIMIT limit+1`. If `len(rows) == limit+1`, there are more results: return the last row's `created_at` encoded as the next cursor, and return only the first `limit` rows. If `len(rows) <= limit`, return NextCursor = "".

Encoding: `base64.StdEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano)))`. Decoding: reverse.

- [ ] **Step 1: Write failing tests for `ListWithStatus`**

Add to `backend-go_v1/internal/invoice/service_test.go`:

```go
func TestListWithStatus_ReturnsInvoicesForOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	// Create 2 invoices
	for i, key := range []string{"key-1", "key-2"} {
		_, err := svc.Create(context.Background(), invoice.CreateParams{
			OrgID: "org_abc", WalletID: "wallet_xyz",
			AmountPico: int64(1000 * (i + 1)), Memo: "m",
			IdempotencyKey: key,
			RawBody:        []byte(`{}`),
		})
		require.NoError(t, err)
	}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 10,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, "", result.NextCursor)
}

func TestListWithStatus_PaginationNextCursorSet(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	for i := 0; i < 3; i++ {
		_, err := svc.Create(context.Background(), invoice.CreateParams{
			OrgID: "org_abc", WalletID: "wallet_xyz",
			AmountPico: 1000, Memo: "m",
			IdempotencyKey: fmt.Sprintf("key-%d", i),
			RawBody:        []byte(`{}`),
		})
		require.NoError(t, err)
	}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 2,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.NotEmpty(t, result.NextCursor)
}

func TestListWithStatus_WrongOrgSeesNothing(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	_, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "m", IdempotencyKey: "key-1", RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_other", Limit: 10,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 0)
	assert.Equal(t, "", result.NextCursor)
}
```

Also add `"fmt"` to the test file imports if not already present.

- [ ] **Step 2: Update `fakeQuerier` in `service_test.go` to handle `ListInvoicesByOrg` and `SumPaymentsForInvoice`**

Add these two override methods to the `fakeQuerier` struct in `service_test.go` (the struct already has `invoices map[string]db.Invoice`):

```go
func (f *fakeQuerier) ListInvoicesByOrg(_ context.Context, arg db.ListInvoicesByOrgParams) ([]db.Invoice, error) {
	var results []db.Invoice
	for _, inv := range f.invoices {
		if inv.OrgID != arg.OrgID {
			continue
		}
		if arg.CreatedAtCursor.Valid && !inv.CreatedAt.Time.Before(arg.CreatedAtCursor.Time) {
			continue
		}
		results = append(results, inv)
	}
	// Sort descending by created_at to mimic ORDER BY created_at DESC
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.Time.After(results[j].CreatedAt.Time)
	})
	if int(arg.Limit) < len(results) {
		results = results[:arg.Limit]
	}
	return results, nil
}

func (f *fakeQuerier) SumPaymentsForInvoice(_ context.Context, _ string) (int64, error) {
	return 0, nil
}
```

Add `"sort"` to the `service_test.go` imports.

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run TestListWithStatus 2>&1 | tail -20
```

Expected: compile error — `invoice.ListParams`, `invoice.ListResult`, `svc.ListWithStatus` undefined.

- [ ] **Step 4: Add `ListParams`, `ListResult`, and `ListWithStatus` to `service.go`**

Add to `backend-go_v1/internal/invoice/service.go` (after `GetWithStatus`):

```go
// ListParams configures a cursor-based invoice list query.
// Cursor is an opaque base64-encoded RFC3339Nano timestamp. Empty means "from now"
// (all invoices). Limit is the page size; defaults to 20 if zero.
type ListParams struct {
	OrgID  string
	Cursor string
	Limit  int
}

// ListResult is the response from ListWithStatus.
// NextCursor is empty when no further pages exist.
type ListResult struct {
	Items      []InvoiceWithStatus
	NextCursor string
}

// ListWithStatus returns a page of invoices for orgID with derived statuses,
// ordered newest-first. Cursor pagination: pass NextCursor from the previous
// result to get the next page.
func (s *Service) ListWithStatus(ctx context.Context, p ListParams) (ListResult, error) {
	limit := p.Limit
	if limit <= 0 {
		limit = 20
	}

	cursor, err := decodeCursor(p.Cursor)
	if err != nil {
		return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: bad cursor: %w", err)
	}

	rows, err := s.q.ListInvoicesByOrg(ctx, db.ListInvoicesByOrgParams{
		OrgID:           p.OrgID,
		CreatedAtCursor: pgtype.Timestamptz{Time: cursor, Valid: true},
		Limit:           int32(limit + 1),
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: db: %w", err)
	}

	var nextCursor string
	if len(rows) > limit {
		rows = rows[:limit]
		nextCursor = encodeCursor(rows[len(rows)-1].CreatedAt.Time)
	}

	items := make([]InvoiceWithStatus, 0, len(rows))
	for _, inv := range rows {
		paid, err := s.q.SumPaymentsForInvoice(ctx, inv.ID)
		if err != nil {
			return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: sum payments: %w", err)
		}
		items = append(items, InvoiceWithStatus{
			Invoice: inv,
			Status:  DeriveStatus(inv.AmountPico, paid, time.Time{}),
		})
	}

	return ListResult{Items: items, NextCursor: nextCursor}, nil
}

// encodeCursor base64-encodes a timestamp as an opaque pagination cursor.
func encodeCursor(t time.Time) string {
	return base64.StdEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano)))
}

// decodeCursor decodes an opaque cursor back to a time. An empty cursor
// returns a far-future time so the first page fetches the newest invoices.
func decodeCursor(cursor string) (time.Time, error) {
	if cursor == "" {
		return time.Now().UTC().Add(time.Second), nil
	}
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid cursor encoding: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, string(b))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid cursor timestamp: %w", err)
	}
	return t, nil
}
```

Add `"encoding/base64"` and `"github.com/jackc/pgx/v5/pgtype"` to the imports in `service.go`.

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run TestListWithStatus 2>&1 | tail -20
```

Expected: all 3 `TestListWithStatus_*` tests PASS.

- [ ] **Step 6: Run all invoice tests**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v 2>&1 | tail -30
```

Expected: all tests PASS.

---

### Task 4: `GetInvoice` and `ListInvoices` HTTP handlers

**Files:**
- Modify: `backend-go_v1/internal/invoice/handler.go` (add `GetInvoice`, `ListInvoices` methods; extend `invoiceResponse` with `status` field)
- Modify: `backend-go_v1/internal/invoice/handler_test.go` (add handler tests for both endpoints)
- Modify: `backend-go_v1/main.go` (register routes `GET /api/v1/invoices/{id}` and `GET /api/v1/invoices`)

**Interfaces:**
- Consumes: `Service.GetWithStatus`, `Service.ListWithStatus` from Tasks 2 & 3; `appMiddleware.APIKeyFromContext`
- Produces: HTTP handlers `Handler.GetInvoice`, `Handler.ListInvoices` (no new exported types)

**Response shapes:**

`GET /api/v1/invoices/{id}` → 200:
```json
{
  "id": "invoice_...",
  "org_id": "org_...",
  "wallet_id": "wallet_...",
  "amount_pico": 1000,
  "memo": "...",
  "status": "pending",
  "created_at": "2026-01-01T00:00:00Z"
}
```

`GET /api/v1/invoices?cursor=...&limit=20` → 200:
```json
{
  "invoices": [...],
  "next_cursor": null
}
```

- [ ] **Step 1: Write failing handler tests**

Add to `backend-go_v1/internal/invoice/handler_test.go`:

```go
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
	// chi URL params must be injected manually in tests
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
	// No API key injected
	rec := httptest.NewRecorder()

	h.ListInvoices(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
```

Add `"github.com/go-chi/chi/v5"` to the imports in `handler_test.go`.

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run "TestHandler_GetInvoice|TestHandler_ListInvoices" 2>&1 | tail -20
```

Expected: compile error — `h.GetInvoice` and `h.ListInvoices` undefined.

- [ ] **Step 3: Extend `invoiceResponse` and add handler methods in `handler.go`**

Update `invoiceResponse` struct in `handler.go` to include `Status`:
```go
type invoiceResponse struct {
	ID         string `json:"id"`
	OrgID      string `json:"org_id"`
	WalletID   string `json:"wallet_id"`
	AmountPico int64  `json:"amount_pico"`
	Memo       string `json:"memo"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}
```

Add a `listInvoicesResponse` struct and the two new handler methods to `handler.go`:

```go
type listInvoicesResponse struct {
	Invoices   []invoiceResponse `json:"invoices"`
	NextCursor *string           `json:"next_cursor"`
}

// GetInvoice handles GET /api/v1/invoices/{id}.
// Returns 404 for both missing invoices and wrong-org access (D8).
func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	apiKey, ok := appMiddleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header")
		return
	}

	invoiceID := chi.URLParam(r, "id")
	if invoiceID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invoice id is required")
		return
	}

	iws, err := h.svc.GetWithStatus(r.Context(), apiKey.OrgID, invoiceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "invoice not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to get invoice")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(toInvoiceResponse(iws))
}

// ListInvoices handles GET /api/v1/invoices.
// Supports cursor and limit query params for cursor-based pagination.
func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	apiKey, ok := appMiddleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header")
		return
	}

	cursor := r.URL.Query().Get("cursor")
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	result, err := h.svc.ListWithStatus(r.Context(), ListParams{
		OrgID:  apiKey.OrgID,
		Cursor: cursor,
		Limit:  limit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list invoices")
		return
	}

	resp := listInvoicesResponse{
		Invoices: make([]invoiceResponse, 0, len(result.Items)),
	}
	for _, iws := range result.Items {
		resp.Invoices = append(resp.Invoices, toInvoiceResponse(iws))
	}
	if result.NextCursor != "" {
		resp.NextCursor = &result.NextCursor
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func toInvoiceResponse(iws InvoiceWithStatus) invoiceResponse {
	return invoiceResponse{
		ID:         iws.ID,
		OrgID:      iws.OrgID,
		WalletID:   iws.WalletID,
		AmountPico: iws.AmountPico,
		Memo:       iws.Memo,
		Status:     string(iws.Status),
		CreatedAt:  iws.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	}
}
```

Also update `CreateInvoice` to use `toInvoiceResponse`. Replace the `json.NewEncoder(w).Encode(invoiceResponse{...})` block in `CreateInvoice` with:
```go
iws := InvoiceWithStatus{Invoice: inv, Status: DeriveStatus(inv.AmountPico, 0, time.Time{})}
json.NewEncoder(w).Encode(toInvoiceResponse(iws))
```

Add to imports in `handler.go`: `"github.com/go-chi/chi/v5"` and `"time"`.

- [ ] **Step 4: Register the new routes in `main.go`**

In `backend-go_v1/main.go`, update the `/api/v1` route group to add the two new GET routes:

```go
r.Route("/api", func(r chi.Router) {
    r.Route("/v1", func(r chi.Router) {
        r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
        r.Post("/invoices", invoiceHandler.CreateInvoice)
        r.Get("/invoices/{id}", invoiceHandler.GetInvoice)
        r.Get("/invoices", invoiceHandler.ListInvoices)
    })
})
```

- [ ] **Step 5: Run the new handler tests**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v -run "TestHandler_GetInvoice|TestHandler_ListInvoices" 2>&1 | tail -30
```

Expected: all 5 new handler tests PASS.

- [ ] **Step 6: Run all invoice tests**

```bash
cd backend-go_v1 && go test ./internal/invoice/... -v 2>&1
```

Expected: all tests PASS.

- [ ] **Step 7: Build to catch any wiring errors**

```bash
cd backend-go_v1 && go build ./... 2>&1
```

Expected: no errors.

---

## Self-Review

**Spec coverage check:**
- ✅ `payments` table created by migration (Task 1)
- ✅ `GET /api/v1/invoices/{id}` 404 for missing and wrong-org (Task 4 tests `TestHandler_GetInvoice_NotFound_Returns404`, `TestHandler_GetInvoice_WrongOrg_Returns404`)
- ✅ `status` field derived from summed payments (Task 2 `DeriveStatus`, Task 3 `GetWithStatus`)
- ✅ All 5 status values covered: pending, underpaid, paid, overpaid, expired (Task 2 tests)
- ✅ `GET /api/v1/invoices` cursor + limit params; `next_cursor` in response (Task 3, Task 4)
- ✅ Both endpoints require valid Bearer — 401 otherwise (`TestHandler_ListInvoices_NoAuth_Returns401`, middleware wired in Task 4)
- ✅ `SumPaymentsForInvoice` uses `COALESCE` (Task 1 SQL)
- ✅ Tests use fake querier (no real DB)

**Placeholder scan:** None found.

**Type consistency:** `InvoiceWithStatus`, `ListParams`, `ListResult`, `DeriveStatus` — all defined in Task 2/3, consumed consistently in Tasks 3/4.
