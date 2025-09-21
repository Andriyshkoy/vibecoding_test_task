-- name: CreateAuditLog :exec
INSERT INTO audit_logs (
    id,
    actor,
    action,
    target_type,
    target_id,
    metadata
) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListAuditLogs :many
SELECT id,
       actor,
       action,
       target_type,
       target_id,
       metadata,
       created_at
FROM audit_logs
WHERE (sqlc.narg('actor') IS NULL OR actor = sqlc.narg('actor'))
  AND (sqlc.narg('action') IS NULL OR action = sqlc.narg('action'))
  AND (sqlc.narg('target_type') IS NULL OR target_type = sqlc.narg('target_type'))
  AND (sqlc.narg('target_id') IS NULL OR target_id = sqlc.narg('target_id'))
  AND (sqlc.narg('from') IS NULL OR created_at >= sqlc.narg('from'))
  AND (sqlc.narg('to') IS NULL OR created_at <= sqlc.narg('to'))
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
