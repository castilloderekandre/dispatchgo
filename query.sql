-- name: CreateClient :one
INSERT INTO clients (name)
VALUES ($1)
RETURNING *;

-- name: GetClient :one
SELECT * FROM clients
WHERE id = $1;

-- name: UpdateClient :one
UPDATE clients
SET
	name = COALESCE(sqlc.narg('name'), name)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: SoftDeleteClient :one
UPDATE clients SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL RETURNING *;



-- name: CreateLocation :one
INSERT INTO locations (client_id, name, address)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLocation :one
SELECT * FROM locations
WHERE id = $1;

-- name: UpdateLocation :one
UPDATE locations
SET
	client_id = COALESCE(sqlc.narg('client_id'), client_id),
	name = COALESCE(sqlc.narg('name'), name),
	address = COALESCE(sqlc.narg('address'), address)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: SoftDeleteLocation :one
UPDATE locations SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL RETURNING *;
