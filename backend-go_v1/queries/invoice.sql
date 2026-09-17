-- name: CreateInvoice :one
INSERT INTO invoices (id, org_id, wallet_id, amount_pico, memo, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetInvoice :one
SELECT * FROM invoices WHERE id = $1;

-- name: CreateIdempotencyKey :one
INSERT INTO idempotency_keys (id, org_id, idempotency_key, request_hash, invoice_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys WHERE org_id = $1 AND idempotency_key = $2;

-- name: SumPaymentsForInvoice :one
SELECT COALESCE(SUM(amount_atom), 0)::BIGINT AS total
FROM payments
WHERE invoice_id = $1;

-- name: ListInvoicesByOrg :many
SELECT * FROM invoices
WHERE org_id = $1
  AND created_at < $2
ORDER BY created_at DESC
LIMIT $3;

-- name: ListInvoicesByWallet :many
SELECT * FROM invoices WHERE wallet_id = $1 ORDER BY created_at DESC;
