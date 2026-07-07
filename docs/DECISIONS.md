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
only ever see success or a typed `WalletServiceError` — the HTTP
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