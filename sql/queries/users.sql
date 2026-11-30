-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name, email, password) 
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2,
    $3
) 
RETURNING *;

-- name: GetUserByUUID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByName :one
SELECT * FROM users WHERE name = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE LOWER(email) = LOWER($1);


-- name: WipeUserTable :exec
DELETE FROM users;

-- name: ListUserTable :many
SELECT name, email FROM users;