# xmrall Domain Model

Reference glossary, not a spec. Entries reflect confirmed decisions (from
memory and grilling sessions); remaining open questions are called out
under "Open" at the end rather than left implicit.

This file owns terminology and per-entity ID scheme. It does not repeat
*why* the ID scheme is shaped the way it is — that rationale lives once,
in `docs/DECISIONS.md`.

---

### Organisation
Tenant boundary — the merchant account that owns wallets, memberships, and
webhook config.
_Avoid_: Org
- **Owned/seen by:** Django (source of truth) + Go (read-mirror, synced via
  webhook/event on create/delete)
- **ID scheme:** `org_<uuid>` (cross-boundary prefixed string PK — see
  `docs/DECISIONS.md` for why)
- **Distinguish from:** *Membership* — Organisation is the tenant itself;
  Membership is a user's link *into* an Organisation.

### Wallet (xmrall Wallet / tracking record)
xmrall's internal record of a merchant's Monero address + view key, used to
scan for and attribute incoming payments. **Not** a Monero wallet in the
cryptographic sense — xmrall holds no keys capable of spending.
- **Owned/seen by:** Django (created/managed via dashboard) + Go (consumes
  it to drive LWS scanning)
- **ID scheme:** `wallet_<uuid>` (cross-boundary prefixed string PK)
- **Distinguish from:** *Merchant's actual Monero wallet* (below) — the
  xmrall Wallet is a monitoring pointer, not a wallet with spend authority.

### Merchant's Monero Wallet (external, not a system entity)
The real wallet — spend key and all — that the merchant generates and
controls entirely outside xmrall (e.g. via monero-wallet-cli, a hardware
wallet, etc.). xmrall never generates, receives, or stores its spend key.
- **Owned/seen by:** Merchant only. xmrall never touches it — this is a
  documentation concept, not a database row.
- **ID scheme:** n/a — has no representation in xmrall's data model beyond
  the address + view key submitted into a Wallet record.
- **Distinguish from:** *Wallet* (xmrall's tracking record) — this
  distinction is the reason the doc exists; conflating the two implies
  custody xmrall explicitly does not have.

### Membership
Join record linking a User to an Organisation, carrying role/permission
data (`has_permission(user, organisation, action)` per prior design).
- **Owned/seen by:** Django only — internal to the dashboard, no Go
  visibility
- **ID scheme:** plain `UUIDField`, no prefix (not cross-boundary)
- **Distinguish from:** *Organisation* — Membership is the relationship,
  not the tenant; a User can hold multiple Memberships across Organisations.

### User
The authenticated human account (custom `AbstractBaseUser`, email login)
that holds Memberships.
- **Owned/seen by:** Django only — Go never looks up a User directly
- **ID scheme:** plain `UUIDField`, no prefix (Django-internal, same
  rationale as Membership)
- **Distinguish from:** *Membership* — User is the account; Membership is
  its scoped attachment to one Organisation.

### Invoice
A trackable request for a specific payment against a Wallet — created,
watched via LWS until paid/mismatched/expired, then closed out with a
webhook. Status is derived from summed Payments, not stored independently.
- **Owned/seen by:** Go (source of truth, mints the ID) + Django (Invoices
  page in the billing app, pure live-proxy — zero local storage, same
  pattern as API keys)
- **ID scheme:** `invoice_<uuid>` (cross-boundary prefixed string PK,
  consistent with Organisation/Wallet)
- **Distinguish from:** *Wallet* — Wallet is the durable monitoring target;
  an Invoice is a bounded, single-payment request against it.

### Payment
A detected on-chain transaction matched to an Invoice. One row per
detected tx (not a status field on Invoice) — supports partial/multiple
payments per invoice and gives each detected tx its own webhook-eligible
fact independent of the invoice's aggregate state. Canonical term —
supersedes earlier "transaction" wording for the same concept.
- **Owned/seen by:** Go only — not exposed cross-boundary; Django sees
  only the Invoice's derived status via its live-proxy
- **ID scheme:** `BIGSERIAL` (auto-incrementing int64, Go-internal — no prefix
  required by the cross-boundary rule since Django never references Payment
  IDs directly)
- **Distinguish from:** *Invoice* — Invoice is the aggregate request;
  Payment is one matched on-chain fact against it (an invoice can have
  zero, one, or several).

### Webhook (delivery)
An HMAC-signed HTTP notification fired to the merchant's configured
endpoint on invoice lifecycle events (paid, mismatched, expired). One row
per lifecycle event, updated in place across retries (not an append-only
per-attempt log) — retried via River per the schedule in `docs/DECISIONS.md`.
- **Owned/seen by:** Go only — delivery/retry logic is entirely Go's;
  Django only edits the endpoint URL/secret config, via live-proxy
- **ID scheme:** `BIGSERIAL` (auto-incrementing int64, Go-internal — same
  rationale as Payment: Django never references Webhook IDs directly so
  no cross-boundary prefix is required)
- **Distinguish from:** *Invoice lifecycle event* — the lifecycle event
  (e.g. "paid") is the domain fact; the Webhook row is xmrall's record of
  delivering that fact to the merchant, including retry state.

### API Key
Bearer credential authenticating merchant requests to the Go public API
(v1). Scoped to an Organisation, not a User/Membership — any valid key
for an Org can act on that Org's invoices.
- **Owned/seen by:** Go (source of truth, validates on every request) +
  Django (billing app, live-proxy display only — same pattern as
  Invoices, zero local storage)
- **ID scheme:** stored as a SHA-256 hash (unique indexed column), plus a
  plaintext 8-char prefix kept for dashboard display (`xmr_live_...`
  never stored or shown in full after creation)
- **Distinguish from:** *Organisation* — the key authenticates as an Org,
  it isn't an entity with its own lifecycle beyond issue/revoke.

### Plan
Rate-limit tier — the named definition of a requests/minute ceiling.
Editing a Plan's rpm in Django admin pushes the new ceiling to Go for
every subscribed org without a Go redeploy.
- **Owned/seen by:** Django only (billing app, source of truth) — Go
  never sees the Plan itself, only the synced rpm scalar on its
  `organisations` mirror row
- **ID scheme:** `BigAutoField` (auto-incrementing int64, Django-internal —
  same rationale as Membership: Go never references Plan IDs directly so
  no cross-boundary prefix is required)
- **Distinguish from:** *Subscription* — Plan is the tier definition;
  Subscription is an Organisation's link *into* a Plan. *Distinguish
  from* the `rate_limit_rpm` mirror column — that column is the synced
  scalar on Go's side, not the tier itself.

### Subscription
Join record linking an Organisation to its Plan. At most one active
plan per Organisation.
- **Owned/seen by:** Django only (billing app) — internal to plan
  assignment, no Go visibility
- **ID scheme:** `BigAutoField` (auto-incrementing int64, Django-internal,
  same rationale as Plan)
- **Distinguish from:** *Membership* — both are join records, but
  Membership links a User *into* an Organisation while Subscription links
  an Organisation *into* a Plan.

---

## Open (not yet decided)
