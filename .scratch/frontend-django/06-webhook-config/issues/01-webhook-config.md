Status: resolved
Blocked by: D5

## Codebase context

**Where the code lives:** Extend `frontend-django_v1/apps/organisations/` —
add webhook config views there. Routes under `/dashboard/settings/webhook/`.

**What already exists:**
- `apps/billing/` — established live-proxy pattern (API keys, invoices). Webhook
  config follows the same pattern: Django stores nothing locally, all reads and
  writes go through `go_client`.
- `core/go_client.py` — add `push_webhook_config(org_id, url, secret)` and
  `get_webhook_config(org_id)` here (D4: single deep module for all Django→Go
  traffic).
- Go internal routes `PUT` and `GET /internal/v1/organisation/{id}/webhook`
  land in backend-go-v1 issue 15 — this issue is blocked until those exist.

**Gotchas:**
- Django does **not** add `webhook_url` or `webhook_secret` fields to its
  `Organisation` model. No Django migration. Config is stored solely in Go's
  `organisations` row (D11 pattern for org-scoped runtime config).
- Django generates the secret using `secrets.token_hex(32)` before calling
  `go_client.push_webhook_config`. After the call succeeds, the secret is
  shown once in the response template and discarded — Django never persists it.
- Subsequent page loads call `go_client.get_webhook_config` to retrieve the
  URL and `secret_prefix` (first 8 chars). The full secret is never shown again.
- Secret regeneration requires a CSRF-protected POST confirmation step. The UI
  must warn that regeneration invalidates in-flight webhooks.
- `GoServiceError` from `push_webhook_config` must surface as a form error
  (same pattern as existing billing views).
- `DECISIONS.md` must be updated in the same session to log the push-on-save
  vs. pull-at-delivery decision (D12).

## What to build

Merchants configure the HTTPS endpoint and HMAC signing secret xmrall uses to
deliver webhook notifications. Config is stored exclusively in Go's
`organisations` row; Django is a pure live-proxy (no local model fields, no
migration). Django generates the secret, shows it exactly once, then discards
it. Go is written on every save via `go_client.push_webhook_config`.

## Acceptance criteria

- [x] No `webhook_url` or `webhook_secret` fields added to Django's
  `Organisation` model — no new Django migration
- [x] `core/go_client.py` gains `push_webhook_config(org_id, url, secret)`
  (calls `PUT /internal/v1/organisation/{id}/webhook`) and
  `get_webhook_config(org_id)` (calls `GET /internal/v1/organisation/{id}/webhook`)
- [x] `GET /dashboard/settings/webhook/` — calls `get_webhook_config`; shows
  current endpoint URL and `secret_prefix` (or "not configured"); renders a
  form to update the URL and regenerate the secret
- [x] On first save or secret regeneration, Django generates a fresh
  `secrets.token_hex(32)` secret, calls `push_webhook_config`, and on
  success renders the full secret exactly once with a "copy now" warning;
  subsequent page loads show only the prefix from `get_webhook_config`
- [x] Saving the URL alone (without regenerating) calls `push_webhook_config`
  with the existing secret — `get_webhook_config` returns the current secret
  prefix to confirm the existing secret is in use
- [x] Secret regeneration requires a CSRF-protected POST confirmation step;
  UI warns that regenerating invalidates in-flight webhooks
- [x] `GoServiceError` from `push_webhook_config` is caught and shown as a
  form error (not a 500)
- [x] New decision D12 logged in `docs/DECISIONS.md` explaining push-on-save
  vs. pull-at-delivery and why push was chosen
- [x] `pytest apps/organisations/tests.py -v` passes with mocked `go_client`;
  tests assert full secret never appears in any response except the one-time
  post-save template
