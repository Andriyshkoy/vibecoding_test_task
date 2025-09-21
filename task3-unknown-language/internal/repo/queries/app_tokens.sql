-- name: CreateAppToken :exec
INSERT INTO app_tokens (
    id,
    name,
    scopes,
    hash
) VALUES (?, ?, ?, ?);

-- name: GetAppTokenByID :one
SELECT id,
       name,
       scopes,
       hash,
       created_at,
       revoked_at
FROM app_tokens
WHERE id = ?;

-- name: GetAppTokenByName :one
SELECT id,
       name,
       scopes,
       hash,
       created_at,
       revoked_at
FROM app_tokens
WHERE lower(name) = lower(?);

-- name: ListAppTokens :many
SELECT id,
       name,
       scopes,
       hash,
       created_at,
       revoked_at
FROM app_tokens
WHERE (sqlc.narg('include_revoked') = 1 OR revoked_at IS NULL)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: RevokeAppToken :exec
UPDATE app_tokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE id = ? AND revoked_at IS NULL;
