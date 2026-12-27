# xmrall

Monero payment notifications for merchants. Register a wallet (address + view key — xmrall never touches your spend key), create invoices, and receive signed webhook callbacks when payments confirm on-chain.

> **Not finished.** Setup instructions are partial and things will break.

## Stack

- **Go** — payment engine, monero-lws integration, webhook delivery via River
- **Django + HTMX** — merchant UI, billing, org management
- Two independent Postgres databases (no shared DB, no cross-DB foreign keys)

## Run locally

Requires Docker and a running monero-lws instance (not included).

```bash
docker-compose up
```

The services start, but full configuration (KMS, monero-lws) is not wired up yet.

## AI disclosure

Most of this code was written by GitHub Copilot. I built this project to find out how capable AI is at producing a real SaaS end to end. What you see here is the result of that experiment.
