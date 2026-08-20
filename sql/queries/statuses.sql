-- name: CreateStatus :one
INSERT INTO statuses (id, displayName, shortName, description)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetStatusByID :one
SELECT * FROM statuses WHERE id = $1;

-- name: UpdateStatus :one
UPDATE statuses SET
    displayName = $2,
    shortName = $3,
    description = $4
WHERE id = $1
RETURNING *;

-- name: DeleteStatus :exec
DELETE FROM statuses WHERE id = $1;

-- name: ListStatuses :many
SELECT * FROM statuses ORDER BY displayName ASC;

-- name: ListStatusesByShortName :many
SELECT * FROM statuses WHERE shortName = $1 ORDER BY displayName ASC;

-- name: ListStatusesByDisplayName :many
SELECT * FROM statuses WHERE displayName ILIKE $1 ORDER BY displayName ASC;

-- name: WipeStatusTable :exec
DELETE FROM statuses;