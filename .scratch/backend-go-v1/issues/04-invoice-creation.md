Status: resolved
Blocked by: 02, 03

## Codebase context

**Where the code lives:** Create `backend-go_v1/internal/invoice/` (service +
handler). Neither file exists yet. Migrations go in `backend-go_v1/migrations/`
using golang-migrate filename convention (`<N>_<description>.up.sql` /
`.down.sql`).

**What already exists:**
- `RequireAPIKey` middleware from issue 02 — the handler can read `OrgID`
  from request context via the key stashed by the middleware.
- `db.Querier` interface — you will extend it with invoice and idempotency
  queries after `sqlc generate`.
- `org.Service` and `wallet.Service` patterns to follow for the service shape.
- Router wiring in `backend-go_v1/internal/handlers/main.go`.
- Module path: `server_v1`.

**Gotchas:**
- Amount is piconeroes (integer string in JSON), stored as `int64` — no float,
  no fiat conversion, no currency field.
- Idempotency is scoped to `(org_id, idempotency_key)`, not just the key
  string alone — the DB UNIQUE constraint must include both columns.
- Reused key + same body → return original invoice (200 or 201, spec says
  201). Reused key + different body → 409 with error envelope
  `{"error":{"code":"conflict","message":"..."}}`.
- **D1 (Locked):** Invoice ID is `invoice_<uuid>` — minted in the service,
  not the DB.
- **D8 (Locked):** Don't accidentally return 403 for any access check;
  wrong-org invoices get 404.
- Idempotency rows should have a `created_at` so they can be expired after
  24 h (background job out of scope for this slice — just ensure the column
  is there).

## What to build

A merchant can create an Invoice against one of their Wallets via the public API. This slice covers: `invoices` + `idempotency_keys` migrations, sqlc codegen, invoice service `Create` method with idempotency enforcement, and the `POST /api/v1/invoices` handler. The `Idempotency-Key` header is required; reusing a key with the same body returns the original invoice (200); reusing it with a different body returns 409. Amount is passed as piconeroes (integer string) — no fiat conversion.

## Acceptance criteria

- [x] `invoices` and `idempotency_keys` tables created by migrations; `sqlc generate` produces correct types
- [x] `POST /api/v1/invoices` requires `Authorization: Bearer` — missing or invalid key returns 401
- [x] `POST /api/v1/invoices` requires `Idempotency-Key` header — missing returns 400
- [x] Reusing `Idempotency-Key` with same body returns the original invoice (idempotent, 201)
- [x] Reusing `Idempotency-Key` with different body returns 409 with error envelope `{"error":{"code":"conflict","message":"..."}}`
- [x] Created invoice ID has `invoice_` prefix
- [x] `go test ./internal/invoice/... -v` passes (service tests use fake querier; no real DB)
