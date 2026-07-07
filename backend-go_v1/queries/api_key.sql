-- name: CreateAPIKey :one
INSERT INTO api_keys (id, org_id, token_hash, display_prefix)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAPIKeyByHash :one
SELECT * FROM api_keys WHERE token_hash = $1;

-- name: RevokeAPIKey :one
UPDATE api_keys
SET revoked_at = now()
WHERE id = $1
RETURNING *;

-- name: ListAPIKeysByOrg :many
SELECT * FROM api_keys WHERE org_id = $1 ORDER BY created_at DESC;
