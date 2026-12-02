-- name: CreateSession :one
INSERT INTO user_sessions (id, user_id, token_hash, expires_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at))
RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at;

-- name: ResolveSessionByTokenHash :one
SELECT
    s.id AS session_id,
    s.expires_at,
    u.id AS user_id,
    u.email,
    u.username,
    u.display_name,
    u.role,
    u.is_active
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = sqlc.arg(token_hash)
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW()
  AND u.is_active = TRUE
LIMIT 1;

-- name: RevokeSessionByTokenHash :exec
UPDATE user_sessions
SET revoked_at = NOW()
WHERE token_hash = sqlc.arg(token_hash)
  AND revoked_at IS NULL;

-- name: RevokeAllSessionsForUser :exec
UPDATE user_sessions
SET revoked_at = NOW()
WHERE user_id = sqlc.arg(user_id)
  AND revoked_at IS NULL;

-- name: GetUserByGoogleIdentity :one
SELECT u.id, u.email, u.username, u.display_name, u.password_hash, u.role, u.is_active, u.created_at, u.updated_at
FROM user_identities ui
JOIN users u ON u.id = ui.user_id
WHERE ui.provider = 'google'
  AND ui.provider_subject = sqlc.arg(provider_subject)
LIMIT 1;

-- name: UpsertGoogleIdentity :exec
INSERT INTO user_identities (id, user_id, provider, provider_subject, email)
VALUES (sqlc.arg(id), sqlc.arg(user_id), 'google', sqlc.arg(provider_subject), LOWER(TRIM(sqlc.arg(email))))
ON CONFLICT (provider, provider_subject) DO UPDATE
SET email = EXCLUDED.email,
    updated_at = NOW();

-- name: InsertAuditLog :exec
INSERT INTO audit_logs (id, actor_user_id, action, resource_type, resource_id, metadata)
VALUES (sqlc.arg(id), sqlc.narg(actor_user_id), sqlc.arg(action), sqlc.arg(resource_type), sqlc.narg(resource_id), sqlc.arg(metadata));
