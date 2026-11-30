-- name: CreateBanlistEntry :one
INSERT INTO banlist (created_at, updated_at, name, email, fetname, reason, contributor_id, effective_at, expires_at, admin_note)
VALUES (NOW(), NOW(), $1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateBanlistEntry :one
UPDATE banlist SET 
    updated_at = NOW(),
    name = $2,
    email = $3,
    fetname = $4,
    reason = $5,
    contributor_id = $6,
    effective_at = $7,
    expires_at = $8,
    admin_note = $9
WHERE id = $1
RETURNING *;

-- name: CheckIfBanned :one
SELECT EXISTS (
    SELECT 1 FROM banlist
    WHERE (expires_at IS NULL OR expires_at > NOW())
      AND (
          (email IS NOT NULL AND LOWER(email) = LOWER(sqlc.arg(email)::TEXT))
          OR LOWER(name) = LOWER(sqlc.arg(name)::TEXT)
      )
) AS is_banned;

-- name: GetBanlistEntryByID :one
SELECT * FROM banlist WHERE id = $1;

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