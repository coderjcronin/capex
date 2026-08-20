-- name: createStatus :one
INSERT INTO statuses (id, displayName, shortName, description)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: getStatusByID :one
SELECT * FROM statuses WHERE id = $1;

-- name: updateStatus :one
UPDATE statuses SET
    displayName = $2,
    shortName = $3,
    description = $4
WHERE id = $1
RETURNING *;

-- name: deleteStatus :exec
DELETE FROM statuses WHERE id = $1;