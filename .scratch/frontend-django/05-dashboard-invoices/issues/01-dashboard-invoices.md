Status: resolved
Blocked by: D4

## Codebase context

**Where the code lives:** Extend `frontend-django_v1/apps/billing/` — add
invoice views under `/dashboard/invoices/`. No new app needed.

**What already exists:**
- `apps/billing/` with wallets and API keys from issues D3/D4.
- `core/go_client.py` — `list_invoices(org_id, cursor, limit)` and
  `get_invoice(invoice_id, org_id)` already implemented.
- Invoice status is derived by Go on read (`pending`, `underpaid`, `paid`,
  `overpaid`, `expired`) — Django just displays what Go returns.
- Go returns cursor-based pagination (`next_cursor: null` when exhausted).

**Gotchas:**
- Django stores no invoice data — pure live-proxy. No `Invoice` model, no
  local table, no migration.
- `go_client.list_invoices` and `go_client.get_invoice` call Go's public
  `/api/v1/invoices` endpoint, which requires a Bearer API key (org is inferred
  from the key, not passed as a query param). The auth detail is hidden inside
  `go_client` — these views just call `go_client.list_invoices(org_id, cursor,
  limit)` as documented.
- The list view must support cursor-based pagination: pass `cursor` and
  `limit` as query params to `go_client.list_invoices`; render a "next page"
  link when `next_cursor` is not null.
- Invoice status should be rendered with a visual badge keyed to the five
  states: `pending` (neutral), `underpaid` (warning), `paid` (success),
  `overpaid` (info), `expired` (muted). Use the design token palette from
  `DESIGN.md` — no raw Tailwind color classes.
- `amount_pico` is in piconeroes — display as XMR with a helper that divides
  by 10^12. Keep the helper in a template tag or a utility function, not
  inline in the view.
- The detail view (`GET /dashboard/invoices/{id}/`) shows full invoice data
  including status and amount; it does not allow editing (invoices are
  immutable once created via the API).
- Tests: mock `go_client`; test pagination link rendering with and without
  `next_cursor`; test each status badge renders correctly.

## What to build

Merchants can browse their invoice history and view individual invoice
details — including derived payment status — from the dashboard. Django
proxies all data live from Go; no invoice state is stored locally.

## Acceptance criteria

- [x] `GET /dashboard/invoices/` — lists org's invoices with status badge,
  amount in XMR, and created date; supports `?cursor=` pagination; renders
  "next page" link when `next_cursor` is not null
- [x] `GET /dashboard/invoices/{id}/` — shows full invoice detail including
  status, `amount_pico` displayed as XMR, memo, wallet, and created date
- [x] Status rendered as a colour-coded badge for all five states (`pending`,
  `underpaid`, `paid`, `overpaid`, `expired`) using design-system tokens
- [x] `amount_pico` → XMR conversion lives in a reusable template filter or
  utility, not inline in the view or template
- [x] All views require login and resolve the user's Organisation
- [x] Templates follow the design system (`DESIGN.md`)
- [x] `pytest apps/billing/tests.py -v` passes (invoice tests added to
  existing billing test file)
