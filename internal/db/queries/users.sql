-- name: GetUserById :one
SELECT *
FROM users
WHERE id = $1;

-- name: GetUserByIdForShare :one
SELECT *
FROM users
WHERE id = $1
    FOR SHARE;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1;

-- name: CreateUser :one
INSERT INTO users (id, username, display_name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteUser :one
DELETE
FROM users
WHERE id = $1
RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET username     = COALESCE(sqlc.narg('username'), username),
    display_name = COALESCE(sqlc.narg('displayName'), display_name),
    avatar_key   = COALESCE(sqlc.narg('avatarKey'), avatar_key),
    bio          = COALESCE(sqlc.narg('bio'), bio),
    updated_at   = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;