-- name: List :many
SELECT id::text AS id, ticket_id::text AS ticket_id, ticket_number, product_name, priority,
       (read_at IS NOT NULL)::bool AS is_read, created_at
FROM notifications
WHERE sqlc.arg(after)::text = '' OR id < NULLIF(sqlc.arg(after)::text, '')::uuid
ORDER BY id DESC
LIMIT 51;

-- name: CountUnread :one
SELECT count(*) FROM notifications WHERE read_at IS NULL;

-- name: MarkRead :exec
UPDATE notifications SET read_at = now() WHERE id = sqlc.arg(id)::text::uuid AND read_at IS NULL;

-- name: MarkAllRead :exec
UPDATE notifications SET read_at = now() WHERE read_at IS NULL;