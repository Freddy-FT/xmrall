Status: resolved
Blocked by: D1

## Codebase context

**Where the code lives:** Create `frontend-django_v1/core/go_client.py`. The
`core/` directory does not yet exist — create it with an `__init__.py`.
Also add `GO_SERVICE_URL` to `config/settings/base.py` (read from env via
`django-environ` or `os.environ`).

**What already exists:**
- `sync_org_to_go` stub in `apps/accounts/services.py` — replace its body
  with a call to `go_client.sync_organisation`.
- `django-environ` may or may not be in `pyproject.toml` — check before
  adding; use `os.environ` if it's absent.
- The Go internal API surface (all calls go to `/internal/v1/`):
  - `POST /internal/v1/organisation` — `{id, name}`
  - `POST /internal/v1/wallet` — `{org_id, address, view_key}`
  - `GET  /internal/v1/wallet/{id}?org_id=<org_id>`
  - `GET  /internal/v1/wallets/{orgID}`
  - `POST /internal/v1/apikey` — create API key; body `{org_id}`
  - `DELETE /internal/v1/apikey/{id}` — revoke API key
  - `GET  /internal/v1/apikeys/{orgID}` — list API keys for org
  - `GET  /api/v1/invoices` — list (public API; org is inferred from the
    Bearer API key set in `Authorization` header — no `org_id` param needed)
  - `GET  /api/v1/invoices/{id}` — get
  - `DELETE /internal/v1/organisation/{id}` — org mirror cleanup on Django delete
  - `PUT /internal/v1/organisation/{id}/rate-limit` — per-org RPM override; body `{"rpm": <int|null>}`
- No auth middleware on the Go internal API currently (network-isolated
  trusted caller per `ARCHITECTURE.md`).

**Gotchas:**
- **D4 (Locked):** This module is the **only** place in Django that calls Go.
  No other file may import `requests` and call the Go service — all calls must
  go through `go_client`.
- Retries: wrap each call with a simple retry (2 attempts, 500ms sleep) for
  transient 5xx/network errors. Do not use an external retry library — stdlib
  `time.sleep` + a loop is sufficient.
- Error translation: all Go errors surface as a single `GoServiceError`
  exception class with a `code` attribute. Callers only ever catch
  `GoServiceError`, never `requests.HTTPError` or `ConnectionError`.
- Timeouts: 5 s connect + read timeout on every request.
- The module must be importable when `GO_SERVICE_URL` is not set (development
  without Go running) — raise `GoServiceError` at call time, not at import
  time.
- Tests: mock `requests.Session.request` (or use `responses` library if
  already in `pyproject.toml`); no real Go service required.
- The `requests` library is likely already installed (check `pyproject.toml`
  / `uv.lock`); add it if absent.
- Invoice calls use the **public** `/api/v1/invoices` endpoint which requires a
  Bearer API key — org is inferred from the key, not passed as a param.
  `list_invoices(org_id, cursor, limit)` and `get_invoice(invoice_id, org_id)`
  must internally call `list_api_keys(org_id)` to pick a non-revoked key, then
  pass it as `Authorization: Bearer <token>`. This detail is hidden inside
  `go_client` — callers only pass `org_id`. See `docs/DECISIONS.md` D13.

## What to build

`core/go_client.py` is the deep module (D4) that hides all HTTP mechanics —
retries, timeouts, auth headers, error translation — behind a simple
function-per-operation interface. Every other Django module that needs Go data
calls one function here and gets back either a plain dict/dataclass result or
a `GoServiceError`. No other Django file ever constructs an HTTP request to Go.

## Acceptance criteria

- [x] `core/go_client.py` exists with `GoServiceError` exception class
- [x] Module exposes: `sync_organisation(org_id, name)`,
  `create_wallet(org_id, address, view_key)`, `get_wallet(wallet_id, org_id)`,
  `list_wallets(org_id)`, `create_api_key(org_id)`, `list_api_keys(org_id)`,
  `revoke_api_key(key_id)`, `list_invoices(org_id, cursor, limit)`,
  `get_invoice(invoice_id, org_id)`, `delete_organisation(org_id)`,
  `set_rate_limit_rpm(org_id, rpm)`
- [x] All calls enforce a 5 s timeout and retry once on 5xx/network error
- [x] All non-2xx responses (after retries) raise `GoServiceError` with a
  `code` attribute matching the Go error envelope's `error.code` field
- [x] `sync_org_to_go` in `apps/accounts/services.py` calls
  `go_client.sync_organisation` (no longer a stub)
- [x] Module is importable when `GO_SERVICE_URL` is unset — raises
  `GoServiceError` only at call time
- [x] `pytest core/test_go_client.py -v` passes using mocked HTTP responses;
  no real Go service required
