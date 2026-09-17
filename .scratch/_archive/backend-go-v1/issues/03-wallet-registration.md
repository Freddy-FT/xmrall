Status: resolved
Blocked by: 01

## Codebase context

**Where the code lives:**
- `backend-go_v1/internal/wallet/` — `kms.go` exists (defines `KMSClient`
  interface); `service.go` and `handler.go` do not yet exist.
- `backend-go_v1/internal/lws/` — empty; create the LWS admin client here.
- `db.Wallet` struct and `CreateWallet`/`GetWallet`/`ListWalletsByOrg` queries
  already generated (`backend-go_v1/db/wallet.sql.go`, `db/models.go`).

**What already exists:**
- `wallet.KMSClient` interface (`internal/wallet/kms.go`) — `Encrypt` and
  `Decrypt`; pass a stub in tests, never a concrete provider (D6 is open).
- `db.Wallet` — `ID string`, `OrgID string`, `Address string`,
  `EncryptedViewKey string`, `CreatedAt pgtype.Timestamptz`.
- `db.Querier` already has wallet methods; `sqlc.yaml` is at repo root of the
  Go service if you need to re-run codegen.

**Gotchas:**
- **D6 (Open):** KMS provider is not chosen — `wallet.Service` must accept
  `KMSClient` as an interface parameter; tests pass a stub, never a real SDK.
- **D2 (Locked):** The LWS client must only call `/add_account` and
  `/remove_account`. Never call `provision_subaddrs`, `upsert_subaddrs`, or
  `get_subaddrs`.
- **D8 (Locked):** `wallet.Service.Get` returns `ErrNotFound` for both missing
  wallets and wrong-org access — no 403, always 404.
- LWS client tests use `httptest.NewServer` — no real LWS binary needed.
- The `lws` package is a brand new package; there's no existing pattern to
  follow inside it — use `httptest.Server` + `net/http` (no third-party HTTP
  client library is in `go.mod`).

## What to build

A merchant can register a Monero address + view key as a Wallet in xmrall, which stores the encrypted view key and registers the address with monero-lws for chain scanning. This slice covers: `wallets` schema (already migrated) with wallet service (KMS-stub encrypt via the existing `KMSClient` interface), internal handler at `/internal/v1/wallet`, and the LWS admin client (`RegisterAccount`, `RescanAccount`, `RemoveAccount`). The KMS provider is not yet chosen (D6) — the service accepts a `KMSClient` interface and callers pass a stub; no concrete KMS SDK is used. The LWS client never calls the draft subaddress endpoints (`provision_subaddrs`, `upsert_subaddrs`, `get_subaddrs`) per D2.

## Acceptance criteria

- [x] `wallet.Service.Create` encrypts the view key through `KMSClient.Encrypt` before persisting; plaintext is never stored
- [x] `wallet.Service.Get` returns `ErrNotFound` for both missing wallets and wrong-org access (D8: 404 not 403)
- [x] LWS client `RegisterAccount` POSTs to `/add_account`; `RemoveAccount` POSTs to `/remove_account`; neither hits any draft subaddress endpoint
- [x] LWS client tests use `httptest.Server` — no real LWS required
- [x] Internal handler routes registered: `POST /internal/v1/wallet`, `GET /internal/v1/wallet/{id}`, `GET /internal/v1/wallets/{orgID}`
- [x] `go test ./internal/wallet/... ./internal/lws/... -v` passes
