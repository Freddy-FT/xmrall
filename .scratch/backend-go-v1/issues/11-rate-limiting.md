Status: resolved
Blocked by: 02

## Codebase context

**Where the code lives:** `backend-go_v1/internal/middleware/` — add
`ratelimit.go` alongside the existing `auth.go`. Wire it in `main.go` on the
`/api/v1/` sub-router only (public API only — internal endpoints are
network-isolated and not rate limited).

**What already exists:**
- `RequireAPIKey` middleware in `internal/middleware/auth.go` — stashes the
  `db.ApiKey` (including `OrgID`) in context. The rate limiter runs after
  this and keys off `OrgID`.
- chi router sub-router structure in `main.go` — the `/api/v1/` group already
  applies `RequireAPIKey`; add the rate limit middleware in the same group,
  after auth.
- No external rate-limit library is in `go.mod` — use a simple in-process
  token-bucket or sliding-window per org, implemented with stdlib
  `sync.Map` + `time`. Do not add a Redis dependency; in-process is
  acceptable for v1 (horizontal scale resets per-instance counters, which is a
  known gap to document).
- Module path: `server_v1`.

**Gotchas:**
- Rate limit is **per org** (keyed by `OrgID` from the stashed API key), not
  per IP or per token — one org's burst does not affect another's.
- Required response headers on every public API response (not just 429):
  `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`
  (Unix timestamp of next window reset).
- On 429: also include `Retry-After` (seconds until reset) and the standard
  error envelope `{"error":{"code":"rate_limited","message":"..."}}`.
- Pick a concrete limit for v1 — e.g. 60 requests/minute per org — and make
  it configurable via an env var so it can be tuned without a redeploy. Log
  the chosen default in `DECISIONS.md` as a new entry.
- In-process counters reset on restart and diverge across instances — document
  this as a Known Gap in `ARCHITECTURE.md` (acceptable for v1, Redis-backed
  solution deferred).
- Tests: use the chi test pattern (`httptest.NewRecorder` + handler chain);
  assert headers are present on 200 responses and 429 fires after the limit
  is exceeded; assert `Retry-After` is present on 429.

## What to build

The public API enforces a per-org request rate limit. Requests within the
limit receive `X-RateLimit-*` headers on every response. Requests over the
limit receive 429 with a `Retry-After` header and the standard error envelope.
The limiter is in-process for v1 (known gap: resets on restart, not shared
across instances).

## Acceptance criteria

- [x] `RateLimit` middleware added in `internal/middleware/ratelimit.go`,
  keyed by `OrgID` from context
- [x] Middleware wired on `/api/v1/` sub-router in `main.go`, after
  `RequireAPIKey`
- [x] Every public API response includes `X-RateLimit-Limit`,
  `X-RateLimit-Remaining`, `X-RateLimit-Reset` headers
- [x] Requests exceeding the limit return 429 with `Retry-After` header and
  `{"error":{"code":"rate_limited","message":"..."}}`
- [x] Limit is configurable via env var (e.g. `RATE_LIMIT_RPM`); default
  documented in `DECISIONS.md` as a new entry
- [x] In-process limitation (not shared across instances) documented as a
  Known Gap in `ARCHITECTURE.md`
- [x] `go test ./internal/middleware/... -v` passes including rate-limit tests
