-- name: CreateBanlistEntry :one
INSERT INTO banlist (id, created_at, updated_at, name, reason, contributor_id, effective_at, expires_at, admin_note)
VALUES (
    $1,
    NOW(),
    NOW(),
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *;

-- name: GetBanlistEntryByID :one
SELECT * FROM banlist WHERE id = $1;

-- name: updateBanlistEntry :one
UPDATE banlist SET 
    updated_at = NOW(),
    name = $2,
    reason = $3,
    contributor_id = $4,
    effective_at = $5,
    expires_at = $6,
    admin_note = $7
WHERE id = $1
RETURNING *;

-- name: DeleteBanlistEntry :exec
DELETE FROM banlist WHERE id = $1;

-- name: ListBanlistEntries :many
SELECT * FROM banlist ORDER BY effective_at DESC;

-- name: ListActiveBanlistEntries :many
SELECT * FROM banlist WHERE expires_at IS NULL OR expires_at > NOW() ORDER BY effective_at DESC;

-- name: ListExpiredBanlistEntries :many
SELECT * FROM banlist WHERE expires_at IS NOT NULL AND expires_at <= NOW() ORDER BY effective_at DESC;

-- name: ListBanlistEntriesByContributorID :many
SELECT * FROM banlist WHERE contributor_id = $1 ORDER BY effective_at DESC;

-- name: ListActiveBanlistEntriesByContributorID :many
SELECT * FROM banlist WHERE contributor_id = $1 AND (expires_at IS NULL OR expires_at > NOW()) ORDER BY effective_at DESC;

-- name: ListExpiredBanlistEntriesByContributorID :many
SELECT * FROM banlist WHERE contributor_id = $1 AND expires_at IS NOT NULL AND expires_at <= NOW() ORDER BY effective_at DESC;

-- name: ListBanlistEntriesByName :many
SELECT * FROM banlist WHERE name ILIKE $1 ORDER BY effective_at DESC;

-- name: ListActiveBanlistEntriesByName :many
SELECT * FROM banlist WHERE name ILIKE $1 AND (expires_at IS NULL OR expires_at > NOW()) ORDER BY effective_at DESC;

-- name: ListExpiredBanlistEntriesByName :many
SELECT * FROM banlist WHERE name ILIKE $1 AND expires_at IS NOT NULL AND expires_at <= NOW() ORDER BY effective_at DESC;

-- name: WipeBanlistTable :exec
DELETE FROM banlist;