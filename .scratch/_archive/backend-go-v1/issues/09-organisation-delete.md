Status: resolved
Blocked by: 01

## Codebase context

**Where the code lives:** `backend-go_v1/internal/org/` — extend `service.go`
and `handler.go` (both exist from issue 01). Add
`DELETE /internal/v1/organisation/{id}` to the existing `Routes` method.

**What already exists:**
- `org.Service.CreateOrganisation` and `org.Handler.CreateOrganisation` from
  issue 01.
- `db.Querier` — add a `DeleteOrganisation` sqlc query and re-run
  `sqlc generate`.
- `organisations` table has `ON DELETE CASCADE` on child tables (wallets,
  invoices) — confirm this is in the existing migration before relying on it.
- `testutil.FakeQuerier` — add the new no-op stub method there after codegen.
- Module path: `server_v1`.

**Gotchas:**
- Django calls this endpoint `on_commit` after deleting an Organisation — the
  Go mirror must be cleaned up so orphaned wallets/invoices don't accumulate.
- If the org doesn't exist in Go's DB (e.g. the create-sync failed), the
  delete should be idempotent — return 200/204, not 404. The mirror may
  legitimately be absent.
- Cascade: wallets and invoices FK to organisations with `ON DELETE CASCADE`;
  verify the existing migration has that clause before adding application-level
  cleanup. If it does, no extra queries are needed — the DB handles it.
- No auth middleware on internal endpoints (network-isolated trusted caller,
  same as issue 01).
- Tests: fake querier; assert idempotent delete (org not found → still 200/204,
  not error).

## What to build

When Django deletes an Organisation, it notifies Go so the local read-mirror
is removed. Cascading FK deletes in the DB clean up dependent wallets and
invoices automatically. The endpoint is idempotent — deleting a non-existent
org is not an error.

## Acceptance criteria

- [x] `DELETE /internal/v1/organisation/{id}` route registered and wired
- [x] `org.Service.Delete` removes the org row; returns nil (not an error) when
  the org does not exist
- [x] Cascading deletes of wallets and invoices confirmed via migration check
  (no extra application-level queries needed if CASCADE is present)
- [x] `DeleteOrganisation` sqlc query added; `sqlc generate` re-run; 
  `testutil.FakeQuerier` updated
- [x] `go test ./internal/org/... -v` passes including idempotent-delete test
