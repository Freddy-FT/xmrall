-- name: CreatePayment :one
INSERT INTO payments (invoice_id, tx_id, amount_atom)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListPaymentsForInvoice :many
SELECT * FROM payments WHERE invoice_id = $1 ORDER BY detected_at ASC;
