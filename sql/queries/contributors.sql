-- name: CreateContributor :one
INSERT INTO contributors (
    cStatus, created_at, updated_at, name, email, fetname, fetlife_url, 
    scenename, streetAddress, phone, joinDate, idVerified, 
    dues_paid_year, nda_signed_year, adminNote
)
VALUES (
    $1, NOW(), NOW(), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING *;

-- name: GetContributorByID :one
SELECT * FROM contributors WHERE id = $1;

-- name: GetContributorByEmail :one
SELECT * FROM contributors WHERE LOWER(email) = LOWER($1);

-- name: UpdateContributor :one
UPDATE contributors SET 
    cStatus = $2,
    updated_at = NOW(),
    name = $3,
    email = $4,
    fetname = $5,
    fetlife_url = $6,
    scenename = $7,
    streetAddress = $8,
    phone = $9,
    joinDate = $10,
    idVerified = $11,
    dues_paid_year = $12,
    nda_signed_year = $13,
    adminNote = $14
WHERE id = $1
RETURNING *;

-- name: ListActiveContributors :many
SELECT c.*
FROM contributors c
LEFT JOIN banlist b ON (
    b.contributor_id = c.id
    OR (b.email IS NOT NULL AND LOWER(b.email) = LOWER(c.email))
    OR (b.fetname IS NOT NULL AND LOWER(b.fetname) = LOWER(c.fetname))
) AND (b.expires_at IS NULL OR b.expires_at > NOW())
WHERE c.dues_paid_year >= EXTRACT(YEAR FROM CURRENT_DATE)::INT
  AND c.nda_signed_year >= EXTRACT(YEAR FROM CURRENT_DATE)::INT
  AND b.id IS NULL
ORDER BY c.id ASC;

-- name: UpdateContributorDuesYear :one
UPDATE contributors
SET dues_paid_year = GREATEST(dues_paid_year, sqlc.arg(dues_paid_year)::INT),
    updated_at = NOW()
WHERE id = sqlc.arg(id)::INT
RETURNING *;

-- name: CreatePendingContributorFromSquare :one
INSERT INTO contributors (
    cStatus, created_at, updated_at, name, email, 
    dues_paid_year, nda_signed_year, adminNote
)
VALUES (
    1, NOW(), NOW(), sqlc.arg(name)::TEXT, sqlc.arg(email)::TEXT,
    sqlc.arg(dues_paid_year)::INT, 0, 'Auto-created from Square dues payment'
)
RETURNING *;

-- name: ListAllContributors :many
SELECT * FROM contributors ORDER BY id ASC;

-- name: DeleteContributor :exec
DELETE FROM contributors WHERE id = $1;

-- name: WipeContributorTable :exec
DELETE FROM contributors;