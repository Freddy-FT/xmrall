Status: resolved

## Codebase context

**Where the code lives:** Extends `backend-go_v1/internal/invoice/` (service
+ handler from issue 04). Also adds the `payments` migration and
`SumPaymentsForInvoice` sqlc query — the `payments` table is created here
even though payment recording (issue 06) comes next.

**What already exists:**
- `invoice.Service` and `invoice.Handler` from issue 04.
- `RequireAPIKey` middleware placing `OrgID` in context.
- Router wiring in `backend-go_v1/internal/handlers/main.go`.

**Gotchas:**
- **Invoice status is derived on read, never stored** — sum the `amount_atom`
  values of all `payments` rows for the invoice, compare to `amount_due` and
  `expires_at`. The five states: `pending` (no payments), `underpaid`,
  `paid` (exact), `overpaid`, `expired` (`expires_at` passed with sum <
  `amount_due`). Overpaid + expired is `overpaid` (amount wins over time).
- **D8 (Locked):** Both endpoints return 404 for wrong-org access — never 403.
- Cursor-based pagination: the cursor is an opaque encoded `invoice_id` or
  `created_at` timestamp (your choice — pick one and be consistent). Response
  must include `next_cursor: null` when there are no more results.
- `SumPaymentsForInvoice` query returns `0` (not NULL) when the payments table
  is empty — use `COALESCE` in SQL.
- Tests can use a fake querier; no real DB required.

## What to build

A merchant can fetch a single Invoice or page through their Invoice list via the public API. Invoice status is derived on read by summing Payment rows — it is never stored. This slice adds the `payments` migration (needed to support the sum query), `SumPaymentsForInvoice` query, `DeriveStatus` logic, and the `GET /api/v1/invoices/{id}` and `GET /api/v1/invoices` (cursor-based) handlers. The `payments` table itself is empty at this point — payment recording is the next slice.

## Acceptance criteria

- [x] `payments` table created by migration
- [x] `GET /api/v1/invoices/{id}` returns 404 for a missing invoice **and** for an invoice belonging to a different org (D8: 404 not 403)
- [x] Returned invoice JSON includes a `status` field derived from summed payments: `pending` (0 received), `underpaid`, `paid` (exact), `overpaid`, `expired` (past `expires_at` with insufficient payment)
- [x] `GET /api/v1/invoices` supports `cursor` and `limit` query params; response includes `next_cursor` when more results exist
- [x] Both endpoints require valid `Authorization: Bearer` — 401 otherwise
- [x] `go test ./internal/invoice/... -v` passes including status-derivation tests
