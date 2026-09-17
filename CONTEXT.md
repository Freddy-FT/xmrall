# xmrall — Ubiquitous Language

> This is the canonical glossary for xmrall. Full rationale for decisions: `docs/DECISIONS.md`. Architecture: `docs/ARCHITECTURE.md`. Extended entity descriptions: `docs/DOMAIN-MODEL.md`.

---

## Terms

**Organisation** — Tenant boundary. The merchant account that owns Wallets, Memberships, and webhook config. ID: `org_<uuid>`. Source of truth: Django; Go holds a read-mirror. *Avoid:* Org.

**Wallet** — xmrall's internal tracking record of a merchant's Monero address + view key. Not a cryptographic wallet — xmrall holds no spend key. ID: `wallet_<uuid>`. Cross-boundary: Django creates, Go scans.

**Invoice** — A bounded request for a specific payment against a Wallet. Status is derived from summed Payments, never stored independently. ID: `invoice_<uuid>`. Source of truth: Go; Django live-proxies only.

**Payment** — One detected on-chain transaction matched to an Invoice. Supports partial/multiple payments. ID: `BIGSERIAL` (Go-internal). *Avoid:* "transaction" for this concept.

**Webhook** — HMAC-signed HTTP notification to the merchant endpoint on invoice lifecycle events. One row per event, updated in place across retries. Go-only. *Distinguish from:* the invoice lifecycle event itself.

**API Key** — Bearer credential (`xmr_live_<random>`) authenticating merchant requests to the Go public API. Scoped to an Organisation. Stored as SHA-256 hash; plaintext shown once on creation only. Source of truth: Go; Django live-proxies for display.

**Membership** — Join record linking a User to an Organisation, carrying role/permission data. Django-only.

**Plan** — Rate-limit tier defining a requests/minute ceiling. Django-only source of truth; the rpm value is synced to Go's Organisation mirror row. *Distinguish from:* Subscription (the org's link into a Plan).

**Subscription** — Join record linking an Organisation to its Plan (at most one active plan per Organisation). Django-only. *Distinguish from:* Membership (which links a User into an Organisation).

**User** — Authenticated human account (email login). Django-only. *Distinguish from:* Membership (the scoped attachment).

**LWS (monero-lws)** — Light wallet server. Watches the chain for incoming transactions on registered addresses. Go drives it via admin REST API (`/add_account`, `/remove_account`).

**Subaddress** — A Monero address derived from the wallet's spend key via the LWS default lookahead model. xmrall uses LWS's lookahead — it never calls `provision_subaddrs`, `upsert_subaddrs`, or `get_subaddrs`.

**River** — Go job queue used exclusively for webhook delivery and retries, transactionally safe under horizontal scale.

**go_client** — The single deep module (`core/go_client.py`) through which all Django→Go traffic flows. No other Django code calls Go directly.

---

## ADR index

See `docs/DECISIONS.md` for all locked and open decisions.
