-- name: CreateEvent :one
INSERT INTO events (id, eventName, eventDescription, eventDate, eventLocation)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: UpdateEvent :one
UPDATE events SET
    eventName = $2,
    eventDescription = $3,
    eventDate = $4,
    eventLocation = $5
WHERE id = $1
RETURNING *;

-- name: DeleteEvent :exec
DELETE FROM events WHERE id = $1;

-- name: ListEvents :many
SELECT * FROM events ORDER BY eventDate DESC;

-- name: AddContributorToEventDemo :exec
UPDATE events SET attendanceDemo = array_append(attendanceDemo, $2) WHERE id = $1;

-- name: RemoveContributorFromEventDemo :exec
UPDATE events SET attendanceDemo = array_remove(attendanceDemo, $2) WHERE id = $1;

-- name: AddContributorToEventParty :exec
UPDATE events SET attendancePlay = array_append(attendancePlay, $2) WHERE id = $1;

-- name: RemoveContributorFromEventParty :exec
UPDATE events SET attendancePlay = array_remove(attendancePlay, $2) WHERE id = $1;

-- name: AddContributorToEventFull :exec
UPDATE events SET attendanceFull = array_append(attendanceFull, $2) WHERE id = $1;

-- name: RemoveContributorFromEventFull :exec
UPDATE events SET attendanceFull = array_remove(attendanceFull, $2) WHERE id = $1;

-- name: AddContributorToEventVolunteer :exec
UPDATE events SET volunteer = array_append(volunteer, $2) WHERE id = $1;

-- name: RemoveContributorFromEventVolunteer :exec
UPDATE events SET volunteer = array_remove(volunteer, $2) WHERE id = $1;

-- name: AddEducatorToEvent :exec
UPDATE events SET educators = array_append(educators, $2) WHERE id = $1;

-- name: RemoveEducatorFromEvent :exec
UPDATE events SET educators = array_remove(educators, $2) WHERE id = $1;

-- name: AddVendorToEvent :exec
UPDATE events SET vendors = array_append(vendors, $2) WHERE id = $1;

-- name: RemoveVendorFromEvent :exec
UPDATE events SET vendors = array_remove(vendors, $2) WHERE id = $1;

-- name: WipeEventTable :exec
DELETE FROM events;