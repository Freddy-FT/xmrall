-- name: CreateWallet :one
INSERT INTO wallets (id, org_id, address, encrypted_view_key)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetWallet :one
SELECT * FROM wallets WHERE id = $1;

-- name: ListWalletsByOrg :many
SELECT * FROM wallets WHERE org_id = $1 ORDER BY created_at DESC;

-- name: ListAllWallets :many
SELECT * FROM wallets ORDER BY created_at DESC;