Status: resolved
Blocked by: 04, 05

## Codebase context

**Where the code lives:**
- `backend-go_v1/migrations/` — add `expires_at` column to the `invoices`
  table in a new migration (do not edit the existing 000004 migration).
- `backend-go_v1/queries/invoice.sql` — update `CreateInvoice` and
  `ListInvoicesByOrg`/`GetInvoice` to include `expires_at`; re-run
  `sqlc generate`.
- `backend-go_v1/internal/invoice/service.go` — `CreateParams` gains
  `ExpiresAt *time.Time` (pointer — nil means no expiry); `DeriveStatus`
  already accepts `expiresAt time.Time` so the derivation logic is untouched,
  but callers must now pass the real value instead of `time.Time{}`.
- `backend-go_v1/internal/invoice/handler.go` — `createInvoiceRequest` gains
  optional `expires_at` field (RFC3339 string, nullable); parse it and pass
  to `CreateParams`.

**What already exists:**
- `DeriveStatus(amountDue, amountPaid int64, expiresAt time.Time) Status` in
  `service.go` — already handles `expiresAt`; it is currently always called
  with `time.Time{}` (zero = no expiry). This issue makes it real.
- `invoices` table migration (000004) — do not edit; add a new migration.
- `SumPaymentsForInvoice`, `ListInvoicesByOrg`, `GetWithStatus`,
  `ListWithStatus` — all exist; update their callers once `expires_at` is on
  the model.
- `db.Invoice` struct — sqlc-generated; will gain `ExpiresAt
  pgtype.Timestamptz` after codegen.
- `testutil.FakeQuerier` — update `CreateInvoice` no-op if the params struct
  changes.

**Gotchas:**
- `expires_at` is nullable (`TIMESTAMPTZ NULL`) — a nil/NULL means the invoice
  never expires. The `expired` status must only fire when `expires_at IS NOT
  NULL AND now() > expires_at AND sum < amount_due`.
- The new migration must be additive (`ALTER TABLE invoices ADD COLUMN
  expires_at TIMESTAMPTZ NULL`) — existing rows get NULL, which is correct
  (they never expire).
- `DeriveStatus` receives `time.Time`; a zero `time.Time` already means "no
  expiry" in the existing logic — map NULL DB value → zero `time.Time` when
  calling it.
- `createInvoiceRequest.expires_at` is optional; absent means no expiry.
  Parse RFC3339 format; return 400 on malformed input.
- `GetWithStatus` and `ListWithStatus` pass `time.Time{}` today — update both
  to pass `inv.ExpiresAt.Time` (zero when `!Valid`, which is the no-expiry
  case).
- Tests: add cases for `expired` status (invoice with past `expires_at` and
  underpaid) and `underpaid` (invoice with future `expires_at` and partial
  payment).

## What to build

Invoices can optionally carry an expiry timestamp. When `expires_at` is set,
an invoice with insufficient payment past that time transitions to `expired`
instead of remaining `underpaid`. This makes the `expired` status reachable
in production — it currently exists in `DeriveStatus` but is never triggered
because no expiry is persisted.

## Acceptance criteria

- [x] New migration adds `expires_at TIMESTAMPTZ NULL` to `invoices`; existing
  rows default to NULL (no expiry)
- [x] `sqlc generate` produces updated `CreateInvoiceParams` and `db.Invoice`
  with `ExpiresAt pgtype.Timestamptz`
- [x] `POST /api/v1/invoices` accepts optional `expires_at` (RFC3339); absent
  → NULL; malformed → 400
- [x] `GET /api/v1/invoices/{id}` and `GET /api/v1/invoices` include
  `expires_at` in the response (null when not set)
- [x] `GetWithStatus` and `ListWithStatus` pass `inv.ExpiresAt.Time` to
  `DeriveStatus`; zero value when NULL (no expiry)
- [x] `DeriveStatus` returns `expired` for a past `expires_at` with sum <
  `amount_due`; returns `underpaid` for a future `expires_at` with partial
  payment
- [x] `go test ./internal/invoice/... -v` passes including new `expired` and
  updated `underpaid` test cases
