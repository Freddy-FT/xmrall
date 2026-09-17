-- name: CreateOrganisation :one
INSERT INTO organisations (id, name)
VALUES ($1, $2)
RETURNING *;

-- name: DeleteOrganisation :exec
DELETE FROM organisations WHERE id = $1;

-- name: GetOrganisation :one
SELECT * FROM organisations
WHERE id = $1;

-- name: SetWebhookConfig :one
UPDATE organisations
SET webhook_url    = $2,
    webhook_secret = $3
WHERE id = $1
RETURNING *;

-- name: SetRateLimitRPM :one
UPDATE organisations
SET rate_limit_rpm = $2
WHERE id = $1
RETURNING *;

-- name: GetAPIKeyWithOrgRPM :one
SELECT k.id, k.org_id, k.token_hash, k.display_prefix, k.revoked_at, k.created_at,
       o.rate_limit_rpm
FROM api_keys k
JOIN organisations o ON o.id = k.org_id
WHERE k.token_hash = $1;
