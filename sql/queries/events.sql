-- name: createEvent :one
INSERT INTO events (id, eventName, eventDescription, eventDate, eventLocation)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: getEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: updateEvent :one
UPDATE events SET
    eventName = $2,
    eventDescription = $3,
    eventDate = $4,
    eventLocation = $5
WHERE id = $1
RETURNING *;

-- name: deleteEvent :exec
DELETE FROM events WHERE id = $1;

-- name: listEvents :many
SELECT * FROM events ORDER BY eventDate DESC;

-- name: addContributorToEventDemo :exec
UPDATE events SET attendanceDemo = array_append(attendanceDemo, $2) WHERE id = $1;

-- name: removeContributorFromEventDemo :exec
UPDATE events SET attendanceDemo = array_remove(attendanceDemo, $2) WHERE id = $1;

-- name: addContributorToEventParty :exec
UPDATE events SET attendancePlay = array_append(attendancePlay, $2) WHERE id = $1;

-- name: removeContributorFromEventParty :exec
UPDATE events SET attendancePlay = array_remove(attendancePlay, $2) WHERE id = $1;

-- name: addContributorToEventFull :exec
UPDATE events SET attendanceFull = array_append(attendanceFull, $2) WHERE id = $1;

-- name: removeContributorFromEventFull :exec
UPDATE events SET attendanceFull = array_remove(attendanceFull, $2) WHERE id = $1;

-- name: addContributorToEventVolunteer :exec
UPDATE events SET volunteer = array_append(volunteer, $2) WHERE id = $1;

-- name: removeContributorFromEventVolunteer :exec
UPDATE events SET volunteer = array_remove(volunteer, $2) WHERE id = $1;

-- name: addEducatorToEvent :exec
UPDATE events SET educators = array_append(educators, $2) WHERE id = $1;

-- name: removeEducatorFromEvent :exec
UPDATE events SET educators = array_remove(educators, $2) WHERE id = $1;

-- name: addVendorToEvent :exec
UPDATE events SET vendors = array_append(vendors, $2) WHERE id = $1;

-- name: removeVendorFromEvent :exec
UPDATE events SET vendors = array_remove(vendors, $2) WHERE id = $1;