Status: resolved
Blocked by: None - can start immediately

## Codebase context

**Where the code lives:** each `internal/<domain>/handler.go`'s `Routes(r
chi.Router)` method (org, wallet, apikey), composed in `main.go`'s
`/internal/v1` sub-router. Django side: `core/go_client.py`, the single
module through which all Django→Go calls are made (D4).

**What already exists:**
- `ARCHITECTURE.md` documents the intended internal route list: `POST
  /internal/v1/organisation`, `DELETE /internal/v1/organisation/{id}`,
  `POST /internal/v1/wallet`, `GET /internal/v1/wallet/{id}?org_id=<org_id>`,
  `GET /internal/v1/wallets/{orgID}`, `POST /internal/v1/apikey`, `DELETE
  /internal/v1/apikey/{id}`, `GET /internal/v1/apikeys/{orgID}`.
- Per `CONVENTIONS.md`, each handler owns its own `Routes()` method; `main.go`
  only composes sub-routers and never lists individual paths.
- No auth middleware currently on `/internal/v1/` - assumed network-isolated.

**Gotchas:**
- This is an audit-and-fix task, not a redesign - the documented shape in
  `ARCHITECTURE.md` is the reference unless a concrete reason surfaces that
  the doc itself is stale (in which case fix the doc and note why in
  `DECISIONS.md`, don't silently change it).
- Check `core/go_client.py` in the same pass - it's the one place all these
  routes get called from on the Django side, so any fix here must be
  reflected there too (D4 - single deep module for Django→Go traffic).
- Don't touch `/api/v1/` routes - this issue is scoped to `/internal/v1/`
  only.

## What to build

Confirm the actual registered chi routes in each `internal/<domain>/
handler.go`'s `Routes()` method match `ARCHITECTURE.md`'s documented
`/internal/v1/` surface exactly, and fix whichever side (code or doc) has
drifted.

## Acceptance criteria

- [x] Every route in `ARCHITECTURE.md`'s internal API list has a matching,
  working chi route registration
- [x] No registered `/internal/v1/` route exists that ISN'T documented in
  `ARCHITECTURE.md` (or the doc is updated to include it, with rationale)
- [x] `core/go_client.py` calls the corrected/confirmed paths
- [x] Route naming matches `DOMAIN-MODEL.md` vocabulary (e.g.
  "organisation" not "org" in URL paths)
- [x] Each route has at least a minimal handler test asserting it resolves
  to the expected handler
- [x] `go test ./internal/... -v` passes
