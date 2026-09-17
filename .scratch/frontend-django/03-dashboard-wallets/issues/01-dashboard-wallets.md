Status: resolved
Blocked by: D2

## Codebase context

**Where the code lives:** Create `frontend-django_v1/apps/billing/` Django
app. Register it in `INSTALLED_APPS`. Add wallet routes under
`/dashboard/wallets/`. The `billing` app will eventually own wallets, API
keys, invoices, and webhook config — this slice covers wallets only.

**What already exists:**
- `core/go_client.py` from issue D2 — `create_wallet`, `get_wallet`,
  `list_wallets` are already implemented.
- `apps/organisations/models.py` — `Organisation` model with correct
  `org_<uuid>` PK (from issue D1); `Membership` provides the
  `request.user → org` lookup.
- `common/mixins.py` — check if an `OrgRequiredMixin` or similar exists;
  if not, create one to DRY the "get the user's active org" pattern.
- Templates: `base.html` exists; match the design tokens from `DESIGN.md`
  (no `rounded-xl`, no `shadow-xl`, semantic CSS variables only).

**Gotchas:**
- Django stores **no** wallet data locally — every wallet view proxies live
  to Go via `go_client`. There is no `Wallet` Django model, no local table,
  no local migration for wallets.
- The view key is entered once on wallet creation and never shown again after
  submission — Go encrypts it; Django never stores or re-displays it.
- `create_wallet` must POST to Go inside the form submission handler; if
  `GoServiceError` is raised, render the form again with the error message —
  do not let it bubble to a 500.
- The wallet list page should show address and `wallet_<uuid>` ID; no
  sensitive fields.
- Auth: all dashboard views require `@login_required` (or `LoginRequiredMixin`)
  and must look up the user's `Organisation` via `Membership`.
- Templates: use the design system from `DESIGN.md` — no banned patterns.
- Tests: use Django test client + `unittest.mock.patch` to mock
  `core.go_client`; no real Go service required.

## What to build

Merchants can register a Monero address and view key as a Wallet from the
dashboard. The wallet list and create pages proxy entirely through
`go_client` — Django holds no wallet state. This slice creates the `billing`
app skeleton and the wallet pages.

## Acceptance criteria

- [x] `apps/billing` app created and registered in `INSTALLED_APPS`
- [x] `GET /dashboard/wallets/` — lists the org's wallets (live proxy via
  `go_client.list_wallets`)
- [x] `POST /dashboard/wallets/create/` — submits address + view key to Go;
  on `GoServiceError` re-renders form with error message; on success
  redirects to wallet list
- [x] View key field is `type="password"` and not echoed back after submission
- [x] All views require login and resolve the user's Organisation via
  `Membership`; a user with no Membership sees a clear error, not a 500
- [x] Templates follow the design system (`DESIGN.md`) — no banned CSS patterns
- [x] `pytest apps/billing/tests.py -v` passes with mocked `go_client`
