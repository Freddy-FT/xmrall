Status: resolved
Blocked by: 06

## Codebase context

**Where the code lives:** Create `backend-go_v1/internal/webhook/` (service +
River worker). Migration goes in `backend-go_v1/migrations/`. River is not yet
in `go.mod` — add `riverqueue/river` (and `riverqueue/river/riverdriver/riverpgxv5`)
as part of this slice.

**What already exists:**
- `payment.Service` and `invoice.Service` from earlier slices — the webhook
  service is triggered when `payment.Service.Record` causes an invoice status
  change; wire that call in the appropriate service.
- `db.Querier` will need webhook queries; extend after `sqlc generate`.
- `backend-go_v1/internal/handlers/main.go` — River worker startup wiring
  goes here alongside the chi router.
- Module path: `server_v1`.

**Gotchas:**
- **D3 (Locked):** Retries via River, not an in-process ticker. River's
  transactional enqueue (same Postgres tx as the `webhooks` row insert) is
  the whole point — don't split the insert and enqueue into separate
  transactions.
- Retry schedule is exactly: 5 s → 30 s → 2 min → 10 min → 30 min → 2 h →
  8 h (7 attempts). Encode this as a custom River `NextAttempt` schedule, not
  River's default exponential backoff.
- The `Webhook` row is updated in place each attempt (`attempt_count`,
  `status`, `next_retry_at`) — it is **not** append-only.
- HMAC signature: `X-XMRAll-Signature: sha256=<hex(hmac-sha256(secret, body))>`.
  The secret is the per-org webhook secret (stored in the DB — add it to the
  schema).
- Delivery tests use `httptest.NewServer` to simulate the merchant endpoint;
  test non-2xx responses to confirm River retry is triggered.
- Open decisions: **D6 (Open)** — KMS is unresolved, but webhook delivery has
  no view-key dependency; this slice is not blocked by D6.
- Open decisions: **D9 (Open)** — doesn't affect this slice.

## What to build

When an Invoice lifecycle event occurs (paid, underpaid, overpaid, expired), xmrall delivers a signed HTTP notification to the merchant's configured webhook endpoint. This slice covers: `webhooks` migration, sqlc codegen, webhook service `Enqueue` (persists row + enqueues River job), and the River worker that POSTs the HMAC-SHA256-signed payload. River is used for retries so delivery is correct under horizontal scale (D3). The retry schedule is: 5 s → 30 s → 2 min → 10 min → 30 min → 2 h → 8 h (7 attempts). The Webhook row is updated in place across retries — not append-only. River must be added to `go.mod`.

## Acceptance criteria

- [x] `webhooks` table created by migration; one row per lifecycle event
- [x] `webhook.Service.Enqueue` creates the DB row and enqueues a River job in the same operation
- [x] Worker POSTs to the merchant endpoint with `X-XMRAll-Signature: sha256=<hmac>` and `X-XMRAll-Event` headers
- [x] Non-2xx merchant response causes River to retry; the Webhook row's `attempt_count`, `status`, and `next_retry_at` are updated each attempt
- [x] After 7 failed attempts the job is not retried further
- [x] `go test ./internal/webhook/... -v` passes; delivery tests use `httptest.Server`
