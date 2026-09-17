Status: resolved
Blocked by: None

## Codebase context

**Where the code lives:** Create `backend-go_v1/internal/apikey/` (service +
handler) and `backend-go_v1/internal/middleware/` (auth middleware). No files
exist yet in either package.

**What already exists:**
- `db.Querier` interface (`backend-go_v1/db/querier.go`) — you will add
  `api_keys` queries here after running `sqlc generate`.
- Router wiring lives in `backend-go_v1/internal/handlers/main.go` (currently
  empty skeleton — add route registration there).
- `org.Service` pattern (`backend-go_v1/internal/org/service.go`) — follow
  the same shape: struct with `q db.Querier`, constructor, methods.
- Module path: `server_v1`.

**Gotchas:**
- The plaintext token must never be stored — SHA-256 hash only. Return the
  full token once from `Service.Create`, then discard it.
- `RequireAPIKey` middleware must stash `db.ApiKey` (not just `OrgID`) in
  request context — downstream handlers may need fields beyond `OrgID`.
- Sentinel `ErrInvalidKey` must be defined in the `apikey` package so
  middleware can distinguish "key not found / revoked" from an unexpected DB
  error without importing a shared errors package.
- Open decisions that affect this slice: none.

## What to build

A merchant can generate an API key scoped to their Organisation and use it to authenticate requests to the public API. This slice covers the full vertical: `api_keys` migration, sqlc codegen, service (create / validate / revoke / list), internal handler wired at `/internal/v1/apikey`, and the `RequireAPIKey` chi middleware that gates all `/api/v1/` routes. The plaintext token (`xmr_live_<random>`) is returned once on creation; only its SHA-256 hash is ever stored. The middleware stores the resolved `db.ApiKey` in request context so downstream handlers can read `OrgID` without re-querying.

## Acceptance criteria

- [x] `api_keys` table created by migration; `sqlc generate` produces a correct `db.ApiKey` type
- [x] `apikey.Service.Create` returns a token starting with `xmr_live_` and stores only the SHA-256 hash
- [x] `apikey.Service.Validate` returns `ErrInvalidKey` (sentinel) for unknown or revoked tokens
- [x] `RequireAPIKey` middleware returns 401 for missing/invalid `Authorization: Bearer` header and calls next for valid tokens, placing `OrgID` in context
- [x] Internal handler routes registered: `POST /internal/v1/apikey`, `DELETE /internal/v1/apikey/{id}`, `GET /internal/v1/apikeys/{orgID}`
- [x] `go test ./internal/apikey/... ./internal/middleware/... -v` passes; all tests use fake querier (no real DB)
