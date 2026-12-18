-- name: GetUserByUsername :one
SELECT id::text AS id, username, password_hash,
       COALESCE(GREATEST(EXTRACT(EPOCH FROM (locked_until - now())), 0), 0)::float8 AS lock_seconds_left
FROM users
WHERE username = sqlc.arg(username)::text AND deleted_at IS NULL;

-- name: CountUsers :one
SELECT count(*)::bigint AS total FROM users WHERE deleted_at IS NULL;

-- name: CreateUser :exec
INSERT INTO users (username, password_hash)
VALUES (sqlc.arg(username)::text, sqlc.arg(password_hash)::text);

-- name: ResetPassword :exec
UPDATE users SET
  password_hash = sqlc.arg(password_hash)::text,
  failed_login_count = 0,
  locked_until = NULL,
  updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND deleted_at IS NULL;

-- name: RecordFailedLogin :exec
UPDATE users SET
  failed_login_count = LEAST(failed_login_count + 1, 1000),
  locked_until = CASE
    WHEN failed_login_count + 1 >= sqlc.arg(lock_from)::int
    THEN now() + LEAST(
           sqlc.arg(base_seconds)::float8
             * power(2::float8, LEAST(failed_login_count + 1 - sqlc.arg(lock_from)::int, 20)::float8),
           sqlc.arg(max_seconds)::float8) * interval '1 second'
    ELSE locked_until
  END,
  updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND deleted_at IS NULL;

-- name: ResetLoginState :exec
UPDATE users SET
  failed_login_count = 0,
  locked_until = NULL,
  last_login_at = now(),
  updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid;

-- name: CreateSession :exec
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES (
  sqlc.arg(user_id)::text::uuid,
  sqlc.arg(token_hash)::text,
  now() + sqlc.arg(max_seconds)::float8 * interval '1 second'
);

-- name: GetActiveSession :one
SELECT s.id::text AS id, u.id::text AS user_id, u.username
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = sqlc.arg(token_hash)::text
  AND s.revoked_at IS NULL
  AND s.expires_at > now()
  AND s.last_seen_at > now() - sqlc.arg(idle_seconds)::float8 * interval '1 second'
  AND u.deleted_at IS NULL;

-- name: TouchSession :exec
UPDATE sessions SET last_seen_at = now()
WHERE id = sqlc.arg(id)::text::uuid
  AND revoked_at IS NULL
  AND last_seen_at < now() - interval '1 minute';

-- name: RevokeSession :exec
UPDATE sessions SET revoked_at = now()
WHERE token_hash = sqlc.arg(token_hash)::text AND revoked_at IS NULL;

-- name: RevokeUserSessions :exec
UPDATE sessions SET revoked_at = now()
WHERE user_id = sqlc.arg(user_id)::text::uuid AND revoked_at IS NULL;