-- name: List :many
SELECT id::text AS id, ticket_id::text AS ticket_id, ticket_number,
       COALESCE((SELECT t.title FROM tickets t WHERE t.id = notifications.ticket_id), '')::text AS title,
       product_name, priority, kind,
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

-- name: MarkTicketRead :exec
UPDATE notifications SET read_at = now() WHERE ticket_id = sqlc.arg(ticket_id)::text::uuid AND read_at IS NULL;

-- name: SaveSubscription :execrows
INSERT INTO push_subscriptions (user_id, endpoint, p256dh_key, auth_key)
SELECT u.id, sqlc.arg(endpoint)::text, sqlc.arg(p256dh_key)::text, sqlc.arg(auth_key)::text
FROM users u
WHERE u.deleted_at IS NULL
ORDER BY u.created_at, u.id
LIMIT 1
ON CONFLICT (endpoint) DO UPDATE
SET p256dh_key = excluded.p256dh_key, auth_key = excluded.auth_key, updated_at = now();

-- name: ListSubscriptions :many
SELECT endpoint, p256dh_key, auth_key FROM push_subscriptions;

-- name: DeleteSubscription :exec
DELETE FROM push_subscriptions WHERE endpoint = sqlc.arg(endpoint)::text;

-- name: ClaimUnpushed :many
UPDATE notifications SET pushed_at = now()
WHERE pushed_at IS NULL
RETURNING ticket_id::text AS ticket_id, ticket_number,
  COALESCE((SELECT t.title FROM tickets t WHERE t.id = notifications.ticket_id), '')::text AS title,
  product_name, priority, kind;