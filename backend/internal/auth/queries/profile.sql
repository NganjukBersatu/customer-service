-- name: GetProfileByID :one
SELECT id::text AS id, username, password_hash
FROM users
WHERE id = sqlc.arg(id)::text::uuid AND deleted_at IS NULL;

-- name: UpdateProfileUsername :exec
UPDATE users SET username = sqlc.arg(username)::text, updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND deleted_at IS NULL;

-- name: RevokeSessionsExcept :exec
UPDATE sessions SET revoked_at = now()
WHERE user_id = sqlc.arg(user_id)::text::uuid
  AND token_hash <> sqlc.arg(token_hash)::text
  AND revoked_at IS NULL;