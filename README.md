# xmrall

> **AI-generated code.** Most of this was written by GitHub Copilot. I'm using this project to test how well AI handles building a real SaaS from scratch. Treat the code accordingly.

> **Unfinished.** Things break. Not for production use.

---

xmrall gives merchants Monero payment notifications without custody. You supply an address and view key; xmrall never sees your spend key. It watches the chain for payments, matches them to invoices, and calls your webhook endpoint when something arrives.

Two services, no shared database. Django handles accounts, orgs, and billing. Go handles everything on the payments side: it registers wallets with monero-lws, watches the chain, records transactions, and fires HMAC-signed webhooks with automatic retries. Invoices support partial and split payments; status is calculated from confirmed payments, never stored separately.

## Stack

- **Go** — wallet registration, chain scanning via monero-lws, invoice and payment state, webhook delivery via River
- **Django + HTMX** — merchant UI, user accounts, billing, org and membership management
- Postgres x2, one per service, no cross-DB foreign keys
- monero-lws for chain scanning (bring your own instance)
- KMS for encrypting view keys at rest

## Run locally

You need Docker and your own monero-lws instance.

```bash
docker-compose up
```

This starts Go, Django, and both databases. KMS and the monero-lws connection are not configured yet, so actual payment scanning won't work. Useful for browsing the UI and poking at the API shape.

## Docs

If you want to understand how the pieces fit together, start in [`docs/`](docs/):

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — service layout, database split, the Django/Go boundary
- [`docs/DOMAIN-MODEL.md`](docs/DOMAIN-MODEL.md) — entities, ID schemes, what owns what
- [`docs/DECISIONS.md`](docs/DECISIONS.md) — why things are built the way they are
