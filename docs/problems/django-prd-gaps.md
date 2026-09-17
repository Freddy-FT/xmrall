# Django PRD Gaps

Identified by auditing `docs/prd/frontend-django-v1/` against `ARCHITECTURE.md`,
the Go internal route registrations, and the actual Django codebase.

---

## P1 — All Django PRDs are unstarted (D2–D6)

`core/go_client.py` does not exist. `apps/billing/` does not exist. Nothing
downstream of D1 can be implemented until D2 lands.

**Affected PRDs:** D2, D3, D4, D5, D6
**Blocker for:** all Django→Go integration

---

## P2 — D2 PRD internal route list is incomplete

The internal API table in `docs/prd/frontend-django-v1/issues/02-go-client.md`
omits two routes that are already live in Go:

- `DELETE /internal/v1/organisation/{id}` — org mirror cleanup on Django delete
- `PUT /internal/v1/organisation/{id}/rate-limit` — per-org RPM override (body `{"rpm": <int|null>}`)

When `go_client.py` is implemented it must expose:
- `delete_organisation(org_id: str) -> None`
- `set_rate_limit_rpm(org_id: str, rpm: int | None) -> None`

Neither function is listed in the D2 acceptance criteria today.

**File to update:** `docs/prd/frontend-django-v1/issues/02-go-client.md`

---

## P3 — D6 `push_webhook_config` has no Go counterpart

`docs/prd/frontend-django-v1/issues/06-webhook-config.md` requires Django to
call `go_client.push_webhook_config(org_id, url, secret)` so the Go webhook
worker has the merchant's endpoint URL and signing secret at delivery time.

No matching route exists in Go:
- Not registered in any `internal/<domain>/handler.go`
- Not documented in `ARCHITECTURE.md`'s internal API section

Before D6 can be implemented, either:
1. A new Go PRD slice must be written to add the route (e.g.
   `PUT /internal/v1/organisation/{id}/webhook`), or
2. The D6 PRD must be revised to use a pull-at-delivery model instead of
   push-on-save, with a corresponding decision logged in `DECISIONS.md`.

**Files to update:** `ARCHITECTURE.md` (internal API section),
`docs/prd/frontend-django-v1/issues/06-webhook-config.md`, and likely a new
Go issues file under `docs/prd/backend-go-v1/issues/`.

---

## P4 — D1 `sync_org_to_go` stub not wired to go_client

`apps/accounts/services.py` still calls `print(f"synced {org}")` instead of
`go_client.sync_organisation(org_id, name)`. This is expected while D2 is
unstarted, but must be resolved as the first step of D2 landing (the D2
acceptance criteria already require it).

**No separate fix needed** — tracked here as a reminder that D2 completion
includes updating `sync_org_to_go`.
