Status: resolved
Blocked by: D3

## Codebase context

**Where the code lives:** Extend `frontend-django_v1/apps/billing/` — add
API key views alongside the wallet views already in this app. Add routes
under `/dashboard/api-keys/`.

**What already exists:**
- `apps/billing/` skeleton from issue D3 — auth, org-resolution, and
  mocked `go_client` pattern are established there.
- `core/go_client.py` — `create_api_key`, `list_api_keys`, `revoke_api_key`
  already implemented.
- API keys are displayed by their 8-char prefix only (`xmr_live_...`) —
  the full token is shown **once** immediately after creation and never again.
  Go never returns the plaintext token in `list_api_keys` — only the prefix.

**Gotchas:**
- The full API key is returned by Go's `create_api_key` response exactly once
  and must be surfaced to the user in the success flash/template immediately
  after creation. After the redirect, it is gone — the template must make this
  clear ("copy this now, it will not be shown again").
- Revoke is a destructive action — use a POST form with CSRF, not a GET link.
  Confirm the intent (inline form or modal) before sending the revoke request.
- Django stores no API key data locally — no local model, no migration,
  pure live-proxy pattern same as wallets.
- A revoked key must appear as revoked in the list (Go returns a `revoked_at`
  field); render it visually distinct (greyed out, "Revoked" badge) but keep
  it in the list for audit visibility.
- Tests: mock `core.go_client`; assert the full token is rendered in the
  post-create response and absent from the list response.

## What to build

Merchants can issue and revoke API keys for their organisation from the
dashboard. The full token is shown once on creation; subsequent views show
only the display prefix. Revoked keys remain visible in the list. Django holds
no key data — pure live-proxy through `go_client`.

## Acceptance criteria

- [x] `GET /dashboard/api-keys/` — lists org's API keys with prefix and
  revoked status; no plaintext token in this view
- [x] `POST /dashboard/api-keys/create/` — calls `go_client.create_api_key`;
  response renders the full token exactly once with a "copy now" warning;
  subsequent list view does not show the token
- [x] `POST /dashboard/api-keys/{id}/revoke/` — calls
  `go_client.revoke_api_key`; revoked keys appear as such in the list
- [x] Revoke uses a POST form (CSRF-protected), not a GET link
- [x] All views require login and resolve the user's Organisation
- [x] Templates follow the design system (`DESIGN.md`)
- [x] `pytest apps/billing/tests.py -v` passes (API key tests added alongside
  existing wallet tests)
