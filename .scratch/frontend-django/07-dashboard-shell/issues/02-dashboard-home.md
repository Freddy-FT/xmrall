Status: resolved

# 02 — Dashboard home

**What to build:** The authenticated landing page at `/dashboard/`. A merchant arriving after login sees two layers in a single response: (1) a setup checklist banner listing any missing prerequisites (wallet, API key, webhook URL), each with a direct link — the banner disappears automatically once all three are satisfied; (2) a payment activity section showing total/paid/pending invoice counts and a table of the 5 most recent invoices. If Go is unreachable, counts show "—" and the table is empty, but the page still renders.

**Blocked by:** 01 (dashboard layout shell)



- [x] `GET /dashboard/` renders for a logged-in merchant without error
- [x] Setup banner appears when any of wallet count = 0, API key count = 0, or webhook URL unconfigured; each missing item is a checklist row with a direct link to the relevant page
- [x] Setup banner absent when all three conditions are satisfied — no manual dismiss, no session state
- [x] Payment activity shows total invoice count, count of `paid` invoices, count of `pending` invoices
- [x] Recent invoices table shows last 5 invoices: Invoice ID, Amount (XMR), Status, Created At; each row links to its detail page
- [x] Empty state shown when no invoices exist
- [x] If Go is unreachable, counts show "—", table is empty, and an inline error is displayed; setup banner still renders correctly (separate error handling per data source)
- [x] Template extends `dashboard_base.html`
- [x] Tests cover: fully-configured merchant (no banner), missing wallet (banner shown with wallet link), Go unreachable (graceful degradation — banner still renders)
