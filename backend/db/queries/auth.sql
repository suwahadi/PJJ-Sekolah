-- name: FindUserByLogin :one
SELECT * FROM users
WHERE deleted_at IS NULL
  AND (
    (role = 'student' AND nisn = sqlc.arg(identifier)::text)
    OR (role = 'teacher' AND nip = sqlc.arg(identifier)::text)
    OR (role = 'admin' AND lower(username) = lower(sqlc.arg(identifier)::text))
  )
LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, must_change_password = $3, initial_password = $4, updated_at = $5
WHERE id = $1;

-- name: RehashUserPassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: TouchUserLogin :exec
UPDATE users SET last_login_at = $2 WHERE id = $1;

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, csrf_token, device_label, ip, user_agent, last_seen_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetSessionByTokenHash :one
SELECT * FROM sessions WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: TouchSession :execrows
UPDATE sessions SET last_seen_at = $2 WHERE id = $1 AND revoked_at IS NULL;

-- name: ListActiveSessions :many
SELECT * FROM sessions
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz
ORDER BY created_at;

-- name: RevokeSession :one
UPDATE sessions SET revoked_at = $2
WHERE id = $1 AND revoked_at IS NULL
RETURNING token_hash;

-- name: RevokeUserSessions :many
UPDATE sessions SET revoked_at = sqlc.arg(revoked_at)
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL
  AND id <> coalesce(sqlc.narg(keep_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
RETURNING token_hash;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at < $1 OR (revoked_at IS NOT NULL AND revoked_at < $1);

-- name: GetSessionByID :one
SELECT * FROM sessions WHERE id = $1;
