# xmrall

> **AI notice:** Most of this code was written by GitHub Copilot. I built this project to find out how capable AI is at producing a real SaaS end to end. What you see here is the result of that experiment.

> **Work in progress.** Setup instructions are partial and things will break. Not production-ready.

---

Monero payment notifications for merchants. You register a wallet (address and view key; xmrall never touches your spend key), create invoices, and get signed webhook callbacks when payments confirm on-chain.

The project is a monorepo with two independently deployable services sharing no database. Django handles the merchant-facing UI, billing, and org management. Go handles everything payments: watching the chain via monero-lws, matching transactions to invoices, and delivering webhooks with automatic retries.

## Stack

- **Go** — payment engine, invoice and payment state, monero-lws integration, webhook delivery via River job queue
- **Django + HTMX** — merchant UI, user accounts, billing, org and membership management
- Two independent Postgres databases (no shared DB, no cross-DB foreign keys)
- monero-lws for chain scanning (you run your own instance)
- KMS for envelope-encrypting view keys at rest

## How it works

1. Merchant registers a Monero wallet by supplying an address and view key.
2. xmrall registers that address with monero-lws, which watches the chain for incoming transactions.
3. Merchant creates an invoice against that wallet for a specific amount.
4. When a matching payment lands on-chain, Go records it and fires a signed webhook to the merchant's endpoint.
5. Invoices support partial and multiple payments; status is derived from the sum of confirmed payments.

## Run locally

Requires Docker. monero-lws is not included; you need to run your own instance and point the config at it.

```bash
docker-compose up
```

This starts the Django service, the Go service, and two Postgres databases. Full configuration (KMS, monero-lws endpoint, API keys) is not wired up yet, so most payment functionality will not work out of the box.

## Technical details

See [`docs/`](docs/) for architecture, domain model, decisions, and conventions:

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — service topology, database split, boundary between Django and Go
- [`docs/DOMAIN-MODEL.md`](docs/DOMAIN-MODEL.md) — entities, ID schemes, ownership
- [`docs/DECISIONS.md`](docs/DECISIONS.md) — locked architectural decisions and their rationale
