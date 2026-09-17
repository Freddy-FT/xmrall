Status: resolved
Blocked by: None

## Codebase context

**Where the code lives:** `backend-go_v1/internal/org/` — `service.go` and
`handler.go` already exist. The handler is wired at
`POST /internal/v1/organisation` (see `backend-go_v1/internal/handlers/`).

**What already exists:**
- `org.Service.CreateOrganisation` — mints `org_<uuid>` and calls
  `db.Querier.CreateOrganisation`; no duplicate-ID guard yet.
- `org.Handler.CreateOrganisation` — 400 on missing `name` / invalid JSON,
  201 on success; already handles both error branches.
- `db.Querier` interface (`backend-go_v1/db/querier.go`) — use a hand-rolled
  fake (implement the interface in `_test.go`) to keep tests DB-free.
- `db.Organisation` struct (`backend-go_v1/db/models.go`) — `ID`, `Name`,
  `CreatedAt pgtype.Timestamptz`.

**Gotchas:**
- The duplicate-ID case is the DB returning a unique-constraint error — the
  service should wrap and surface it, not swallow it.
- Test files go in `backend-go_v1/internal/org/` (same package or `org_test`).
- Module path is `server_v1` (`backend-go_v1/go.mod`), so imports are
  `server_v1/db`, `server_v1/internal/org`, etc.
- Open decisions that affect this slice: none — org sync has no KMS or LWS
  dependency.

## What to build

Harden the existing internal organisation sync endpoint so it is tested and production-ready. The endpoint (`POST /internal/v1/organisation`) already exists but has no tests and no guard against duplicate IDs. This slice adds unit tests for `org.Service` using a fake `db.Querier`, and a test for the handler covering the happy path, missing `name`, and invalid JSON. No new routes or schema changes.

## Acceptance criteria

- [x] `org.Service.CreateOrganisation` has a unit test that asserts the returned ID has the `org_` prefix
- [x] Handler returns 400 for missing `name` and invalid JSON body
- [x] Handler returns 201 with correct JSON shape on success
- [x] `go test ./internal/org/... -v` passes
