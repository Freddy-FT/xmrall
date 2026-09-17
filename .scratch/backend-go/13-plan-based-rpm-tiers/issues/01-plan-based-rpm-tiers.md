Status: resolved
Blocked by: 01

## Codebase context

**Where the code lives:** `backend-go_v1/internal/middleware/ratelimit.go`
(limit lookup) and `backend-go_v1/internal/org/` (Organisation read-mirror,
where a plan/rpm field would need to live on the Go side). Django side:
wherever `Plans`/`Subscriptions` currently live per `ARCHITECTURE.md`'s DB
split.

**What already exists:**
- Org sync from Django to Go via `POST /internal/v1/organisation` on create,
  consumed by `internal/org/service.go` - this is the existing cross-boundary
  sync path for Organisation data and is the natural place to carry a plan's
  rpm value, rather than inventing a second sync mechanism.
- `RequireAPIKey` middleware already resolves the Organisation during auth,
  before the rate limiter runs - the rpm ceiling lookup should piggyback on
  this existing resolution, not add a second query per request.
- `RATE_LIMIT_RPM` env var currently sets one global limit for every org.

**Gotchas:**
- This depends on issue 01's Redis-backed counter being in place - the
  limit *value* changing per-org is independent of *how* the count is
  tracked, but building this against the old in-process counter means
  redoing the wiring once 01 lands.
- Decide (and record in `DECISIONS.md`) whether the rpm ceiling lives
  directly on the Organisation mirror row in Go, or is fetched separately -
  don't leave this implicit in code.
- `RATE_LIMIT_RPM` becomes the fallback default for orgs with no plan
  override, not removed.
- No self-serve billing UI needed - Django admin editing a plan's rpm value
  is sufficient for this issue.

## What to build

The per-org requests-per-minute ceiling becomes configurable per
Organisation (sourced from its plan) instead of one global constant for
every org, so merchants on a higher-tier plan can have a higher rate limit.

## Acceptance criteria

- [x] Organisation's rpm ceiling is stored/synced to Go (mechanism recorded
  in `DECISIONS.md`)
- [x] `ratelimit.go` looks up the org-specific ceiling instead of the
  global `RATE_LIMIT_RPM` constant
- [x] Orgs with no explicit override fall back to `RATE_LIMIT_RPM`
- [x] Two orgs with different configured limits are throttled at their own
  threshold in a test (not a shared global one)
- [x] Django admin can edit a plan's rpm value and see it take effect
  without a Go redeploy
- [x] `go test ./internal/middleware/... -v` and `internal/org/...` pass
