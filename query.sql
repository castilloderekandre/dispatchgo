-- name: CreateLocation :one
INSERT INTO locations (name, address)
VALUES ($1, $2)
RETURNING *;

-- name: GetLocation :one
SELECT * FROM locations
WHERE uuid = $1;

-- name: UpdateLocation :one
UPDATE locations
SET
	name = COALESCE(sqlc.narg('name'), name),
	address = COALESCE(sqlc.narg('address'), address)
WHERE uuid = sqlc.arg('uuid')
RETURNING *;

-- name: DeleteLocation :exec
DELETE FROM locations
WHERE uuid = $1;
