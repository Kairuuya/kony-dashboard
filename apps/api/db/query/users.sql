-- name: GetUserByEmail :one
SELECT id, email, username, display_name, password_hash, role, is_active, created_at, updated_at
FROM users
WHERE LOWER(TRIM(email)) = LOWER(TRIM(sqlc.arg(email)))
LIMIT 1;

-- name: GetUserByIdentifier :one
SELECT id, email, username, display_name, password_hash, role, is_active, created_at, updated_at
FROM users
WHERE LOWER(TRIM(email)) = LOWER(TRIM(sqlc.arg(identifier)))
   OR (username IS NOT NULL AND LOWER(TRIM(username)) = LOWER(TRIM(sqlc.arg(identifier))))
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, username, display_name, password_hash, role, is_active, created_at, updated_at
FROM users
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (id, email, username, display_name, password_hash, role, is_active)
VALUES (
    sqlc.arg(id),
    LOWER(TRIM(sqlc.arg(email))),
    NULLIF(TRIM(COALESCE(sqlc.narg(username), '')), ''),
    TRIM(sqlc.arg(display_name)),
    sqlc.narg(password_hash),
    sqlc.arg(role),
    sqlc.arg(is_active)
)
RETURNING id, email, username, display_name, password_hash, role, is_active, created_at, updated_at;
