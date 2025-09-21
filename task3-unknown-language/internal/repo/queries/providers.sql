-- name: CreateProvider :exec
INSERT INTO providers (id, name, description)
VALUES (?, ?, ?);

-- name: GetProviderByID :one
SELECT id, name, description, created_at
FROM providers
WHERE id = ?;

-- name: GetProviderByName :one
SELECT id, name, description, created_at
FROM providers
WHERE lower(name) = lower(?);

-- name: ListProviders :many
SELECT id, name, description, created_at
FROM providers
WHERE (sqlc.narg('search') IS NULL OR lower(name) LIKE '%' || lower(sqlc.narg('search')) || '%')
ORDER BY name ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
