-- name: List :many
SELECT id::text AS id, ticket_id::text AS ticket_id, ticket_number,
       COALESCE((SELECT t.title FROM tickets t WHERE t.id = notifications.ticket_id), '')::text AS title,
       product_name, priority, kind,
        (EXISTS (SELECT 1 FROM notification_reads r WHERE r.notification_id = notifications.id
        AND r.user_id = sqlc.arg(user_id)::text::uuid))::bool AS is_read,
       created_at
FROM notifications
WHERE sqlc.arg(after)::text = '' OR id < NULLIF(sqlc.arg(after)::text, '')::uuid
ORDER BY id DESC
LIMIT 51;

-- name: CountUnread :one
SELECT count(*) FROM notifications n
WHERE NOT EXISTS (SELECT 1 FROM notification_reads r
                  WHERE r.notification_id = n.id AND r.user_id = sqlc.arg(user_id)::text::uuid);

-- name: MarkRead :exec
INSERT INTO notification_reads (notification_id, user_id)
SELECT n.id, sqlc.arg(user_id)::text::uuid FROM notifications n WHERE n.id = sqlc.arg(id)::text::uuid
ON CONFLICT DO NOTHING;

-- name: MarkAllRead :exec
INSERT INTO notification_reads (notification_id, user_id)
SELECT n.id, sqlc.arg(user_id)::text::uuid FROM notifications n
ON CONFLICT DO NOTHING;

-- name: MarkTicketRead :exec
INSERT INTO notification_reads (notification_id, user_id)
SELECT n.id, sqlc.arg(user_id)::text::uuid FROM notifications n
WHERE n.ticket_id = sqlc.arg(ticket_id)::text::uuid
ON CONFLICT DO NOTHING;

-- name: SaveSubscription :execrows
INSERT INTO push_subscriptions (user_id, endpoint, p256dh_key, auth_key)
SELECT u.id, sqlc.arg(endpoint)::text, sqlc.arg(p256dh_key)::text, sqlc.arg(auth_key)::text
FROM users u
WHERE u.id = sqlc.arg(user_id)::text::uuid AND u.deleted_at IS NULL
ON CONFLICT (endpoint) DO UPDATE
SET user_id = excluded.user_id, p256dh_key = excluded.p256dh_key, auth_key = excluded.auth_key, updated_at = now();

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