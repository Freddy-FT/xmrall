# xmrall Decisions Log

One entry per decision, written once. `ARCHITECTURE.md` and
`DOMAIN-MODEL.md` state *what* the decision is where relevant to their
own content; this file is the only place that states *why*. If you find
yourself explaining a rationale in either of those two files, move it
here instead and leave a pointer.

Status values: **Locked** (don't relitigate — flag a conflict instead of
re-deciding inline) or **Open** (still a real blocker/question).

---

## D1 — Prefixed string IDs for cross-boundary models
**Status:** Locked

`Org` (`org_<uuid>`), `Wallet` (`wallet_<uuid>`), and `Invoice`
(`invoice_<uuid>`) use Stripe-style TEXT PKs. `Membership` and `User` are
Django-internal only → plain `UUIDField`, no prefix.

**Why:** the prefix makes it visually obvious at every call site which
models cross the Django/Go database boundary. Since the two services have
separate Postgres databases with no cross-DB foreign keys, an accidental
FK-style coupling across that boundary is a real risk — the prefix makes
it easy to spot in review, not just at query time.

---

## D2 — LWS draft subaddress endpoints are off-limits
**Status:** Locked

Never build against `provision_subaddrs`, `upsert_subaddrs`, or
`get_subaddrs`. Use only LWS's default runtime lookahead model for
subaddress allocation.

**Why:** those three endpoints are an unmerged upstream draft with an open
security objection. Building against an unmerged, contested API means
rework (or worse, shipping the security gap) if it lands differently or
never lands at all.

---

## D3 — Webhook retries via River, not an in-process ticker
**Status:** Locked

Webhook delivery/retry goes through River (Postgres-native job queue,
transactional enqueue, per-job locking).

**Why:** an in-process ticker/goroutine loop double-fires retries once
you run more than one instance of the Go service — this is a correctness
bug under horizontal scaling, not a style preference. River gives
transactional enqueueing and per-job locking that work correctly across
instances.

---

## D4 — Single Django→Go HTTP boundary: `core/go_client.py`
**Status:** Locked

All Django→Go traffic goes through this one module. No other Django code
calls Go directly.

**Why:** this is the deep-module (Ousterhout) application for the
service boundary itself. Retry policy, auth headers, timeouts, and error
translation are each a single design decision; if they lived at every
call site instead of one module, changing any one of them would mean
touching every caller (change amplification) instead of one file. Callers
only ever see success or a typed `GoServiceError` — the HTTP
mechanics are fully hidden.

---

## D5 — Build order: data layer before HTTP layer
**Status:** Locked

Go: DB layer before HTTP layer. Django: service layer before views.

**Why:** scaffolding a handler or view against a service that doesn't
exist yet invites designing the interface backwards — shaping the domain
logic to fit whatever the HTTP layer happens to need first, rather than
the reverse. Data/service layer first keeps the domain model the thing
that's designed, with HTTP as a thin adapter on top of it.

---

## D6 — KMS provider: unresolved, blocking
**Status:** Open

No cloud KMS provider has been chosen for envelope-encrypting view keys.
`KMSClient` is defined as an interface so the provider can be swapped in
later, but this is a real upstream blocker, not a settled detail —
wallet creation and view-key handling can't be finished until it's
picked.

---

## D7 — LWS admin key handling: recommendation, not yet built
**Status:** Open

Recommended approach: KMS-stored, network-isolated, audit-logged. Not
yet implemented.

---

## D8 — Go public API v1: 404 for wrong-org access, not 403
**Status:** Locked

`GET/POST /api/v1/invoices*` returns 404 (not 403) when a valid key
requests an invoice belonging to a different Org. Idempotency-Key is
required on invoice creation, scoped uniquely per `(org_id,
idempotency_key)`, retained 24h; a reused key with a different body
returns 409.

**Why:** 403 confirms the resource exists but is forbidden — that leaks
existence of other orgs' invoice IDs to anyone probing with a valid key.
404 gives no signal either way. This is deliberate, not an oversight —
don't "fix" it to 403 later without revisiting this entry.

(Full endpoint list, auth format, and error envelope shape:
`docs/ARCHITECTURE.md`, Go public API section.)

---

## D9 — LWS per-account subaddress limit
**Status:** Open

Depletion-monitoring logic needs to know the runtime-configured
per-account subaddress limit in LWS. Exact value not yet determined.

---

## D10 — Public API rate limit: 60 requests/minute per org (Redis-backed)
**Status:** Locked

Default rate limit is 60 requests/minute per org, configurable via the
`RATE_LIMIT_RPM` environment variable. The counter is a fixed-window
(one-minute window) keyed by `OrgID+minute`, stored in Redis using an
atomic Lua script (INCR + EXPIRE on first touch) so the count is shared
across all running instances.

**Why 60 rpm:** gives typical merchants comfortable headroom for polling
without opening the service to trivial DoS from a single org. The env var
allows tuning without a redeploy once real traffic patterns are known.

**Why Redis-backed:** the original in-process (sync.Map) counter diverged
across instances and reset on restart — making the limit per-instance
rather than per-org under horizontal scaling. A shared Redis counter fixes
both problems with one atomic primitive. On Redis failure the middleware
fails open (allows the request) to avoid Redis becoming a hard availability
dependency for the API. Connection is configured via `REDIS_URL`.

---

## D12 — Webhook config: push-on-save, Go owns the record
**Status:** Locked

Django pushes `webhook_url` and `webhook_secret` to Go via
`PUT /internal/v1/organisation/{id}/webhook` immediately after the merchant
saves the settings form. Go's `organisations` row is the single source of
truth for webhook config at delivery time; Django stores nothing locally
(no model fields, no migration). The dashboard reads config back via
`GET /internal/v1/organisation/{id}/webhook` (live-proxy, same as API keys
and Invoices).

**Why push, not pull:** Go's webhook worker needs the secret at delivery time.
Pull-at-delivery would require the worker to make a synchronous HTTP call to
Django on every delivery attempt, coupling Go's runtime availability to
Django's. Push-on-save keeps Go independent at runtime — the delivery worker
reads only its own DB. Matches D11's established pattern of writing
org-scoped config to Go's mirror row via an internal route, rather than
inventing a second sync mechanism.

**Why Django generates the secret:** Django already has `secrets.token_hex`
and owns the one-time-display UX. Go storing whatever it receives keeps the
route shape simple (no response body on PUT) and is consistent with how API
key tokens are handled (caller generates, Go stores the hash).

**Known Gap:** the secret is currently stored plaintext in Go's
`organisations` row. It will be envelope-encrypted via KMS when D6 resolves,
in the same pass as view keys.

---

## D11 — Per-org rpm ceiling stored on the Organisation mirror row
**Status:** Locked

The rate-limit ceiling for each org lives as `rate_limit_rpm INT NULL` on
the `organisations` table in Go's Postgres database. NULL means "use the
global `RATE_LIMIT_RPM` default." Django syncs the value to Go via
`PUT /internal/v1/organisation/{id}/rate-limit` when a plan's rpm changes.

**Why this column, not a separate table:** the rpm ceiling is a single
scalar that belongs to the org — adding a join table for it would be
over-engineering. Keeping it on the row also means the `Validate` JOIN
(api_keys → organisations) already pays the cost of loading the org; the
rpm value comes for free with no extra query per request.

**Why NOT a separate rpm-sync endpoint:** the `organisations` row is
already the Go-side mirror of Django's `Organisation`. Adding rpm to that
mirror is the natural extension of the existing sync pattern (issue 01's
`POST /internal/v1/organisation`) rather than inventing a second sync
mechanism.

**Fallback:** `RATE_LIMIT_RPM` env var remains the default for orgs with
`rate_limit_rpm IS NULL`; it is not removed.

---

## D13 — Invoice proxy auth: go_client picks a live API key internally
**Status:** Locked

`go_client.list_invoices(org_id, cursor, limit)` and
`go_client.get_invoice(invoice_id, org_id)` call Go's public
`/api/v1/invoices` endpoint, which requires a `Bearer` API key. Because
Go infers the org from the key (not a query param), `go_client` must
internally call `list_api_keys(org_id)` to select a non-revoked key and
attach it as the `Authorization` header. This two-call cost is hidden
inside `go_client`; callers pass only `org_id` and get back invoice data
or a `GoServiceError`.

**Why hide it in go_client, not expose to callers:** callers (views) have
no business knowing that invoice access requires an API key. Exposing the
detail would mean every invoice view must coordinate two service calls —
change amplification if the auth scheme ever changes. Hiding it in
`go_client` keeps the invariant (D4) that the deep module owns all HTTP
mechanics.