-- name: CreateCredential :exec
INSERT INTO credentials (
    id,
    provider_id,
    env,
    key_name,
    value_encrypted,
    mask_hint,
    expires_at,
    tags,
    rotation_hint,
    version
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InsertCredentialVersion :exec
INSERT INTO credential_versions (
    id,
    credential_id,
    value_encrypted,
    version
) VALUES (?, ?, ?, ?);

-- name: UpdateCredentialMetadata :exec
UPDATE credentials
SET mask_hint = ?,
    expires_at = ?,
    tags = ?,
    rotation_hint = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateCredentialSecret :exec
UPDATE credentials
SET value_encrypted = ?,
    mask_hint = ?,
    rotation_hint = ?,
    rotated_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP,
    version = version + 1,
    is_revoked = 0
WHERE id = ?;

-- name: MarkCredentialRevoked :exec
UPDATE credentials
SET is_revoked = 1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: GetCredentialByID :one
SELECT id,
       provider_id,
       env,
       key_name,
       mask_hint,
       expires_at,
       tags,
       created_at,
       updated_at,
       rotated_at,
       is_revoked,
       rotation_hint,
       version
FROM credentials
WHERE id = ?;

-- name: GetCredentialSecret :one
SELECT value_encrypted, version
FROM credentials
WHERE id = ?;

-- name: GetLatestCredentialVersion :one
SELECT value_encrypted, version
FROM credential_versions
WHERE credential_id = ?
ORDER BY version DESC
LIMIT 1;

-- name: ListCredentials :many
SELECT c.id,
       c.provider_id,
       c.env,
       c.key_name,
       c.mask_hint,
       c.expires_at,
       c.tags,
       c.created_at,
       c.updated_at,
       c.rotated_at,
       c.is_revoked,
       c.rotation_hint,
       c.version,
       CASE
           WHEN c.expires_at IS NOT NULL AND c.expires_at <= datetime('now', '+14 days') THEN 1
           ELSE 0
       END AS expiring_soon
FROM credentials c
WHERE (sqlc.narg('provider_id') IS NULL OR c.provider_id = sqlc.narg('provider_id'))
  AND (sqlc.narg('env') IS NULL OR c.env = sqlc.narg('env'))
  AND (sqlc.narg('tag') IS NULL OR EXISTS (
        SELECT 1
        FROM json_each(c.tags) AS jt
        WHERE jt.value = sqlc.narg('tag')
      ))
  AND (
        sqlc.narg('expiring_in_days') IS NULL OR
        (c.expires_at IS NOT NULL AND c.expires_at <= datetime('now', '+' || sqlc.narg('expiring_in_days') || ' days'))
      )
  AND (sqlc.narg('include_revoked') = 1 OR c.is_revoked = 0)
ORDER BY c.created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CreateRevealAudit :exec
INSERT INTO reveal_audit (
    id,
    credential_id,
    actor,
    reason
) VALUES (?, ?, ?, ?);
