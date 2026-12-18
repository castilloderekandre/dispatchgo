-- name: CreateLocation :one
INSERT INTO locations (name, address)
VALUES ($1, $2)
RETURNING *;

-- name: GetLocation :one
SELECT * FROM locations
WHERE uuid = $1;
