-- name: createContributor :one
INSERT INTO contributors (id, cStatus, created_at, updated_at, name, email, fetname, scenename, streetAddress, phone, joinDate, idVerified, ndaSigned, adminNote)
VALUES (
    $1,
    $2,
    NOW(),
    NOW(),
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12
)
RETURNING *;

-- name: getContributorByID :one
SELECT * FROM contributors WHERE id = $1;

-- name: getContributorByName :one
SELECT * FROM contributors WHERE name = $1;

-- name: getContributorByEmail :one
SELECT * FROM contributors WHERE email = $1;

-- name: updateContributor :one
UPDATE contributors SET 
    cStatus = $2,
    updated_at = NOW(),
    name = $3,
    email = $4,
    fetname = $5,
    scenename = $6,
    streetAddress = $7,
    phone = $8,
    joinDate = $9,
    idVerified = $10,
    ndaSigned = $11,
    adminNote = $12
WHERE id = $1
RETURNING *;

-- name: wipeContributorTable :exec
DELETE FROM contributors;

-- name: listContributorTable :many
SELECT id, name, fetname, scenename,email FROM contributors;