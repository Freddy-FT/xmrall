-- name: CreateWebhook :one
INSERT INTO webhooks (org_id, invoice_id, event, payload)
VALUES ($1, $2, $3, $4)
RETURNING id, org_id, invoice_id, event, status, attempt_count, next_retry_at, payload, created_at;

-- name: UpdateWebhookAttempt :one
UPDATE webhooks
SET attempt_count = $2,
    status        = $3,
    next_retry_at = $4
WHERE id = $1
RETURNING id, org_id, invoice_id, event, status, attempt_count, next_retry_at, payload, created_at;

-- name: GetWebhook :one
SELECT id, org_id, invoice_id, event, status, attempt_count, next_retry_at, payload, created_at
FROM webhooks
WHERE id = $1;
