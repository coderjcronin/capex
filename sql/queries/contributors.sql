-- name: CreateContributor :one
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

-- name: GetContributorByID :one
SELECT * FROM contributors WHERE id = $1;

-- name: GetContributorByName :one
SELECT * FROM contributors WHERE name = $1;

-- name: GetContributorByEmail :one
SELECT * FROM contributors WHERE email = $1;

-- name: UpdateContributor :one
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

-- name: WipeContributorTable :exec
DELETE FROM contributors;

-- name: ListContributorTable :many
SELECT id, name, fetname, scenename,email FROM contributors;