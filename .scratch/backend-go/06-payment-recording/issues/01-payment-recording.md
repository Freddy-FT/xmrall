Status: resolved
Blocked by: 04

## Codebase context

**Where the code lives:** Create `backend-go_v1/internal/payment/` (service
only — no HTTP handler; this service is called internally by the LWS polling
path). The `payments` migration was already created in issue 05 — do not
create a second one.

**What already exists:**
- `payments` table migration from issue 05.
- `db.Querier` will have payment queries after you add them and run
  `sqlc generate`.
- `invoice.Service` pattern to follow for service shape.

**Gotchas:**
- One `db.Payment` row per unique `(invoice_id, tx_id)` pair. The DB UNIQUE
  constraint on those two columns makes duplicate delivery a safe no-op —
  don't add application-level deduplication on top; rely on the constraint
  and handle the unique-violation error gracefully (return nil, not an error).
- `amount_atom` is piconeroes (`int64`), same unit as `Invoice.amount_due`.
- `ListForInvoice` orders by detection time ascending — the order matters
  because issue 05's status derivation can depend on it for tiebreaking.
- No HTTP handler is needed and none should be added — this service is an
  internal domain object called by the LWS polling goroutine.
- Open decisions: **D9 (Open)** — the per-account subaddress limit in LWS is
  not yet determined, but it doesn't block this slice (depletion monitoring
  is out of scope here).

## What to build

Detected on-chain transactions are recorded as Payment rows against an Invoice. This slice adds the payment service `Record` method, called by the LWS polling path. One row per unique `(invoice_id, tx_id)` pair — the DB UNIQUE constraint makes duplicate delivery a safe no-op. No HTTP handler is needed: this service is called internally, not exposed via the API.

## Acceptance criteria

- [x] `payment.Service.Record` persists a Payment row with the correct `invoice_id`, `tx_id`, and `amount_atom`
- [x] Duplicate `(invoice_id, tx_id)` is rejected by the DB constraint (no silent double-count)
- [x] `payment.Service.ListForInvoice` returns payments ordered by detection time ascending
- [x] `go test ./internal/payment/... -v` passes using a fake querier
