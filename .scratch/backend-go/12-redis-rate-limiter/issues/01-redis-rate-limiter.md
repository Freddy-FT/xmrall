Status: resolved
Blocked by: None - can start immediately

## Codebase context

**Where the code lives:** `backend-go_v1/internal/middleware/ratelimit.go`
already implements the v1 in-process limiter (per D10) - this issue replaces
its internal counting mechanism, not its external contract.

**What already exists:**
- `RateLimit` middleware in `internal/middleware/ratelimit.go`, wired on the
  `/api/v1/` sub-router in `main.go`, after `RequireAPIKey`. Keys off `OrgID`
  from the stashed `db.ApiKey` in context.
- In-process counter (stdlib `sync.Map` + `time`, fixed-window), default
  `RATE_LIMIT_RPM` env var, `X-RateLimit-Limit/Remaining/Reset` headers on
  every response, 429 + `Retry-After` + standard error envelope on breach.
- Known Gap already documented in `ARCHITECTURE.md`: counters reset on
  restart and diverge across instances - this issue closes that gap.
- No Redis client currently in `go.mod`.

**Gotchas:**
- External contract must not change: same headers, same 429 body shape,
  same per-org (not per-IP/per-token) semantics. Only the storage backend
  for the count moves from `sync.Map` to Redis.
- Increment + expire is two operations - either use a single atomic
  primitive (e.g. Lua script via `EVAL`, or a library that wraps this) or
  explicitly accept and comment the narrow missed-expire race window rather
  than silently leaving it unhandled.
- Add the Redis client as a dependency scoped to this package only - do not
  let other packages import it just because it's now in `go.mod`.
- New env var needed for the Redis connection string, following the
  existing `caarlos0/env` + `godotenv` pattern used elsewhere.
- Update D10 in `DECISIONS.md` in the same PR: flip the "in-process" framing
  to describe the Redis-backed implementation and why the switch happened.

## What to build

Replace `ratelimit.go`'s internal counter with a Redis-backed shared counter
(INCR + EXPIRE on an OrgID+minute key) so the per-org limit is enforced
correctly across multiple running Go instances, not just per-instance.

## Acceptance criteria

- [x] `ratelimit.go`'s counter reads/writes Redis instead of `sync.Map`
- [x] Response headers and 429 body shape are byte-identical to the current
  implementation from the caller's perspective
- [x] A test simulates two middleware instances sharing one backing counter
  and confirms the limit enforces on the combined count, not per-instance
- [x] Existing header/429 tests pass unmodified
- [x] `RATE_LIMIT_RPM` env var still sets the limit value (unchanged meaning)
- [x] `DECISIONS.md` D10 updated to describe Redis-backed counting + why
- [x] `ARCHITECTURE.md` Known Gap entry for in-process counters removed
- [x] `go test ./internal/middleware/... -v` passes including new tests
