# Architecture

> Domain terminology and per-entity ID schemes live in `docs/DOMAIN-MODEL.md`.
> Rationale for non-obvious decisions lives in `docs/DECISIONS.md`. This file
> is structure only — if you're restating a "why," it belongs in one of
> those two files instead, not here.

xmrall is a non-custodial Monero payment notification SaaS. Merchants
supply an address + view key; xmrall never holds a spend key. It watches
the chain for payments and fires signed webhooks on invoice lifecycle
events.

## Two services, two databases

Monorepo, two independently deployable services, no shared DB, no
cross-DB foreign keys.

```
frontend-django_v1/   # human/UI-facing
backend-go_v1/        # payment engine, webhook delivery, LWS integration
docs/DOMAIN-MODEL.md
docs/DECISIONS.md
.github/copilot-instructions.md
```

`frontend-django_v1` / `backend-go_v1` name the folders by *who talks to
them* (frontend = human-facing, backend = internal-only). "Control
plane" / "application plane" below describes a different axis — *who
owns the data and business logic*. Same two services, two labels for two
separate distinctions; not a naming inconsistency.

### Django (control plane)
- Users, organizations, membership
- Signup/login, billing
- Server-rendered UI (templates + HTMX, progressive enhancement only)
- Own Postgres DB
- Never touches Monero directly — delegates to Go

### Go (application/data plane)
- Wallet, invoice, payment state
- monero-lws integration (multi-account, dynamic runtime registration
  via LWS admin REST API)
- Subaddress allocation: see `docs/DECISIONS.md` (LWS default lookahead
  model only)
- Webhook delivery & retries: see `docs/DECISIONS.md` (River)
- Own Postgres DB
- Local read-mirror of Django orgs, synced via webhook/event on org
  create/delete — not the source of truth, just avoids a cross-DB join

### The boundary: `core/go_client.py`
All Django→Go traffic goes through this one module — a deep module
(Ousterhout sense) hiding HTTP, retries, auth, and error translation
behind one interface. No other Django code calls Go directly.

## Database split

**Django DB**: Users, Organizations, Members, Plans, Subscriptions

**Go DB**: Wallets, Invoices, Payments, Webhooks, LWS metadata, view
keys (envelope-encrypted via KMS)

## ID schemes

See `docs/DOMAIN-MODEL.md` — each entity entry states its ID scheme.
Rationale for the prefixed-string-vs-plain-UUID split is in
`docs/DECISIONS.md`.

## Stack

**Django**: Python 3.13, Django 6.0 (non-LTS — deliberate choice, not an
oversight), uv, PostgreSQL, server-rendered templates + HTMX
(progressive enhancement only), hand-written CSS (`static/main.css`, no build step), django-environ +
`settings/{base,development,docker,test,production}.py`, pytest-django, Docker, django-axes,
stdlib JSON logging to stdout

**Go**: chi router, pgx (native) + sqlc (compile-time query codegen),
golang-migrate, River (webhook job queue — rationale: `docs/DECISIONS.md`
D3), go-redis (rate-limit counter — see D10), caarlos0/env + joho/godotenv, stdlib `log/slog`, stdlib `net/http`
(hand-rolled LWS wrapper), stdlib `testing` + testify, go-playground/validator,
manual DI in `main.go`, `fmt.Errorf` `%w` wrapping, `KMSClient` interface
(provider open — `docs/DECISIONS.md` D6)

**Infrastructure**: monero-lws, pruned monerod node, ZeroMQ push from
monerod to LWS, KMS-backed envelope encryption for view keys (provider
open), separate PostgreSQL DBs per service

## Go internal API

Django↔Go traffic only, path prefix `/internal/v1/`. No auth middleware
currently — assumed network-isolated (trusted caller).

- `POST /internal/v1/organisation` — org sync from Django on create
- `DELETE /internal/v1/organisation/{id}` — org mirror cleanup on Django delete (idempotent)
- `POST /internal/v1/wallet` — register address + view key, triggers LWS
  `/add_account`
- `GET  /internal/v1/wallet/{id}?org_id=<org_id>` — fetch wallet (404 for
  wrong-org per D8)
- `GET  /internal/v1/wallets/{orgID}` — list wallets for an org
- `PUT  /internal/v1/organisation/{id}/rate-limit` — update per-org rate-limit
  override; body `{"rpm": <int|null>}`, null clears override and restores
  global `RATE_LIMIT_RPM` default; called by Django when a plan's RPM changes
- `POST /internal/v1/apikey` — create API key for org; returns full token once
- `DELETE /internal/v1/apikey/{id}` — revoke API key
- `GET  /internal/v1/apikeys/{orgID}` — list API keys for org (no plaintext token)
- `PUT  /internal/v1/organisation/{id}/webhook` — write webhook URL and secret to org mirror row; body `{"url": "...", "secret": "..."}`, secret stored plaintext for now (Known Gap — see Known Gaps)
- `GET  /internal/v1/organisation/{id}/webhook` — read webhook config for org; returns `{"configured": true, "url": "...", "secret_prefix": "<8 chars>"}` or `{"configured": false}`

## Go public API (v1)

Merchant-facing surface, path prefix `/api/v1/` (`/api/` is always
external-facing; `/internal/` is Django↔Go only).

- Auth: `Authorization: Bearer xmr_live_<random>` — see `ApiKey` in
  `docs/DOMAIN-MODEL.md` for storage scheme
- `POST /api/v1/invoices` — create, XMR-only amount (no fiat conversion),
  requires `Idempotency-Key` header
- `GET /api/v1/invoices/{id}`
- `GET /api/v1/invoices` — cursor-based pagination
- Deferred out of v1: cancel/patch, direct wallet/subaddress endpoints
- Errors: consistent JSON envelope on all non-2xx —
  `{"error":{"code":"...","message":"..."}}`
  - 400 malformed · 401 bad/missing key · 404 not found (also used for
    wrong-org access, deliberately — see `docs/DECISIONS.md` D8) · 409
    idempotency key reused with different body · 429 rate limited
    (`Retry-After`, `X-RateLimit-*` headers) · 500 unexpected

## Payment / Invoice model

- `Payment`: one row per detected on-chain tx, FK to `Invoice`
- `Invoice.status` is derived from summed `Payment` rows, not stored
  independently
- Webhook delivery: one row per invoice lifecycle event, updated in
  place across retries — not append-only

(Full entity definitions and distinctions: `docs/DOMAIN-MODEL.md`.)

## Layering

- Business logic in `services.py` (Django); views are thin, HTTP in/out only
- Go: DB layer before HTTP layer
- Go layout is domain-driven (`internal/wallet/`, `internal/org/`,
  `internal/lws/`), not layered by technical concern
- Go DI is manual, in `main.go` — no framework
- Go test double base lives in `internal/testutil/` — embed `FakeQuerier`
  and override only the methods the package under test calls

(Why this order, not just what it is: `docs/DECISIONS.md`.)

Go code patterns (service shape, handler shape, DI wiring, stub
conventions): `docs/CONVENTIONS.md`.

## Local development

`docker compose up` from the repo root starts all services: `django-db`
(Postgres, host port 5434 → container 5432), `go-db` (Postgres, host port
5433 → container 5432), `redis` (no published host port), `django`
(port 8000), `go` (host port 3001 → container 3000).

- Django runs with `DJANGO_SETTINGS_MODULE=config.settings.docker`
  (`frontend-django_v1/config/settings/docker.py`); source is volume-mounted
  so Python/template edits hot-reload without a rebuild.
- Go is a compiled binary; run `docker compose up --build` after Go code changes.
- Migrations run automatically on container startup for both services.
- Copy `.env.example` to `.env` and adjust as needed before first boot.



- KMS provider not chosen — `stubKMSClient` (identity stub) wired in
  `main.go` until D6 resolves; wallet create/get routes work but view
  keys are stored unencrypted in this state
- LWS admin key handling (KMS-stored, network-isolated, audit-logged)
  is a recommendation, not yet implemented
- Org-configurable permission editing UI deferred, but
  `has_permission(user, org, action)` is already wired at call sites
- `CONTEXT.md` placement across the monorepo is still undecided
- LWS polling matches every detected tx against every open invoice for
  the wallet. If multiple open invoices exist for one wallet simultaneously,
  each tx is recorded against all of them — a known simplification for v1
  since the typical case is one open invoice per wallet at a time.
- Webhook secrets stored plaintext in Go's `organisations` row — will be
  envelope-encrypted via KMS once D6 resolves, same as view keys.