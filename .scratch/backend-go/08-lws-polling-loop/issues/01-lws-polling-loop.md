Status: resolved
Blocked by: 07

## Codebase context

**Where the code lives:** Create `backend-go_v1/internal/lws/poller.go` (and
`poller_test.go`). Also extend `backend-go_v1/internal/payment/service.go`
to call `webhook.Service.Enqueue` after a new payment is recorded — wire the
two services together in `main.go`.

**What already exists:**
- `lws.Client` — `RegisterAccount`, `RemoveAccount`, `RescanAccount` already
  implemented.
- `payment.Service.Record` — persists one payment row; returns `nil, nil` on
  duplicate.
- `webhook.Service.Enqueue` — persists the webhook row and enqueues the River
  job (from issue 07).
- `invoice.Service.Get` — fetches invoice + derived status; use this to
  determine which lifecycle event to fire.
- `db.Querier` — all payment and invoice queries are already generated.
- Router and DI wiring: `backend-go_v1/main.go`.
- Module path: `server_v1`.

**Gotchas:**
- LWS exposes a streaming `/get_unconfirmed_txs` or equivalent polling
  endpoint — read the actual LWS admin REST API surface before designing the
  poll cycle. The `lws.Client` currently only has `add/remove/rescan_account`;
  the tx-fetch method must be added here.
- The poller is a **goroutine** started alongside the HTTP server in `main.go`.
  Use `context.Context` cancellation for clean shutdown — the poller must
  honour `ctx.Done()` and exit cleanly.
- Invoice status is derived on read (not stored); after recording a payment,
  re-derive status by calling `payment.Service.ListForInvoice` + the same
  derivation logic from issue 05. Fire the webhook only if the new status
  differs from the status that would have been derived before this payment.
- The poller must be idempotent: `payment.Service.Record` already handles
  duplicate tx delivery as a no-op, so re-polling the same block is safe.
- Tests: use `httptest.NewServer` for the LWS side; use a stub
  `webhook.Service` (narrow interface) for the enqueue side so tests don't
  require River. No real DB required.
- Open decisions: **D6 (Open)** — no view-key dependency here, not blocked.
- Open decisions: **D9 (Open)** — depletion monitoring is out of scope.

## What to build

The LWS polling goroutine is the runtime glue between chain detection and
payment recording. It polls the LWS admin API for newly detected transactions,
calls `payment.Service.Record` for each, derives the updated invoice status,
and calls `webhook.Service.Enqueue` when a lifecycle event occurs. This is
the piece that makes invoice state move from `pending` to `paid`/`underpaid`/
`overpaid`/`expired` in production.

## Acceptance criteria

- [x] `lws.Client` gains a method to fetch pending/detected transactions for
  a registered address (the LWS polling endpoint)
- [x] `lws.Poller` runs as a goroutine, polls LWS on a configurable interval,
  and calls `payment.Service.Record` for each detected tx
- [x] After recording a payment, the poller derives the new invoice status and
  calls `webhook.Service.Enqueue` if the status has changed
- [x] Poller exits cleanly on context cancellation (used during server shutdown)
- [x] Duplicate tx delivery is a safe no-op end-to-end (relies on
  `payment.Service.Record`'s existing unique-constraint handling)
- [x] `go test ./internal/lws/... -v` passes; LWS interactions use
  `httptest.Server`, webhook enqueue uses a stub interface
