-- name: CreateHerd :one
INSERT INTO herds (
    id,
    name,
    description,
    account_id
) VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetHerdByID :one
SELECT *
FROM herds
WHERE id = $1
LIMIT 1;

-- name: ListHerds :many
SELECT *
FROM herds
WHERE account_id = $1
  AND name ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountHerds :one
SELECT COUNT(*) AS total_count
FROM herds
WHERE account_id = $1
  AND name ILIKE '%' || sqlc.arg(search)::text || '%';