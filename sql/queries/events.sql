-- name: CreateEvent :one
INSERT INTO events (id, created_at, updated_at, eventName, eventDescription, eventDate, eventLocation, adminNote)
VALUES ($1, NOW(), NOW(), $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: UpdateEvent :one
UPDATE events SET
    updated_at = NOW(),
    eventName = $2,
    eventDescription = $3,
    eventDate = $4,
    eventLocation = $5,
    adminNote = $6
WHERE id = $1
RETURNING *;

-- name: GetUpcomingEventByDate :one
SELECT * FROM events
WHERE eventDate >= DATE_TRUNC('day', $1::TIMESTAMP)
ORDER BY eventDate ASC
LIMIT 1;


-- name: DeleteEvent :exec
DELETE FROM events WHERE id = $1;

-- name: ListEvents :many
SELECT * FROM events ORDER BY eventDate DESC;

-- name: AddEducatorToEvent :exec
UPDATE events SET educators = array_append(educators, $2), updated_at = NOW() WHERE id = $1;

-- name: RemoveEducatorFromEvent :exec
UPDATE events SET educators = array_remove(educators, $2), updated_at = NOW() WHERE id = $1;

-- name: AddVendorToEvent :exec
UPDATE events SET vendors = array_append(vendors, $2), updated_at = NOW() WHERE id = $1;

-- name: RemoveVendorFromEvent :exec
UPDATE events SET vendors = array_remove(vendors, $2), updated_at = NOW() WHERE id = $1;

-- name: WipeEventTable :exec
DELETE FROM events;