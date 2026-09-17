Status: resolved
Blocked by: 07

## Codebase context

**Where the code lives:** Extend `backend-go_v1/internal/org/` — add two
new routes to `handler.go` and `Routes()`. The `organisations` table already
has `webhook_url TEXT` and `webhook_secret TEXT` columns (added in migration
`000008`). The sqlc query `SetWebhookConfig` already exists. A
`GetOrganisation` query exists for the GET route response. No new migration
is needed.

**What already exists:**
- `internal/org/handler.go` — `PUT /internal/v1/organisation/{id}/rate-limit`
  is the established pattern to follow exactly: decode body, validate, call
  service method, return 204 or error envelope.
- `db.Querier` already exposes `SetWebhookConfig(ctx, SetWebhookConfigParams)`
  and `GetOrganisation(ctx, id)`.
- `internal/testutil.FakeQuerier` — embed and override `SetWebhookConfig` /
  `GetOrganisation` for handler tests.
- `CONVENTIONS.md` — handler shape, error envelope, `Routes()` ownership.

**Gotchas:**
- The secret is stored as received — plaintext for now. This is a Known Gap
  (logged in `ARCHITECTURE.md`); encryption defers until D6 (KMS) resolves,
  same stance as view keys.
- Django generates the secret before calling this route; Go stores what it
  receives and never re-generates or re-derives it.
- `GET` returns `webhook_url` and the first 8 characters of `webhook_secret`
  as `secret_prefix` — never the full secret. If `webhook_url` is empty,
  return a 200 with `{"configured": false}`.
- Follow D11 precedent: this is an org mirror sub-resource write, not a new
  domain concept. No new `internal/<domain>/` package — lives in `internal/org/`.
- ARCHITECTURE.md must be updated in the same session to list both new routes.

## What to build

Two new internal routes on the org handler so Django can write and read back
webhook configuration stored on Go's `organisations` mirror row:

- `PUT /internal/v1/organisation/{id}/webhook` — body `{"url": "...",
  "secret": "..."}`. Writes `webhook_url` and `webhook_secret` via
  `SetWebhookConfig`. Returns 204 on success.
- `GET /internal/v1/organisation/{id}/webhook` — returns
  `{"configured": true, "url": "...", "secret_prefix": "xmrs_..."}` or
  `{"configured": false}` when unconfigured.

## Acceptance criteria

- [x] `PUT /internal/v1/organisation/{id}/webhook` — 204 on valid body;
  400 on missing/invalid fields; 404 if org does not exist
- [x] `GET /internal/v1/organisation/{id}/webhook` — 200 with
  `{"configured": true, "url": "...", "secret_prefix": "<first 8 chars>"}`;
  200 with `{"configured": false}` when `webhook_url` is empty;
  404 if org does not exist
- [x] Both routes registered in `Routes(r chi.Router)` — not hardcoded in
  `main.go`
- [x] `ARCHITECTURE.md` internal API section updated to list both routes
- [x] `go test ./internal/org/... -v` passes; handler tests cover PUT (happy
  path + missing fields + unknown org) and GET (configured + unconfigured +
  unknown org) using `FakeQuerier`
