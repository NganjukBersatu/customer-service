-- name: ListTickets :many
SELECT t.id::text AS id, t.ticket_number, t.title, p.name AS product_name,
       t.priority, t.status, t.created_at,
       (CASE
          WHEN t.status IN ('closed', 'rejected') THEN ''
          WHEN last.author = 'client' THEN 'client'
          WHEN last.author IS NULL AND t.status = 'waiting' THEN 'new'
          ELSE ''
        END)::text AS flag
FROM tickets t
JOIN products p ON p.id = t.product_id
LEFT JOIN LATERAL (
  SELECT r.author FROM replies r
  WHERE r.ticket_id = t.id AND r.deleted_at IS NULL
  ORDER BY r.created_at DESC, r.id DESC
  LIMIT 1
) last ON true
WHERE t.deleted_at IS NULL
  AND (t.status IN ('closed', 'rejected')) = sqlc.arg(history)::bool
  AND (NOT sqlc.arg(attention)::bool
       OR last.author = 'client'
       OR (last.author IS NULL AND t.status = 'waiting'))
  AND (sqlc.arg(status)::text = '' OR t.status = sqlc.arg(status)::text)
  AND (sqlc.arg(product)::text = '' OR p.name = sqlc.arg(product)::text)
  AND (sqlc.arg(search)::text = ''
       OR strpos(lower(t.ticket_number || ' ' || t.title), lower(sqlc.arg(search)::text)) > 0)
  AND (sqlc.arg(after)::text = '' OR EXISTS (
       SELECT 1 FROM tickets c
       WHERE c.id = NULLIF(sqlc.arg(after)::text, '')::uuid
         AND (t.priority_rank, t.created_at, t.id) > (c.priority_rank, c.created_at, c.id)))
ORDER BY t.priority_rank, t.created_at, t.id
LIMIT sqlc.arg(page_limit)::int;

-- name: GetTicket :one
SELECT t.id::text AS id, t.ticket_number, t.title, p.name AS product_name,
       t.priority, t.status, t.created_at, t.category, t.description,
       t.updated_at::text AS version
FROM tickets t
JOIN products p ON p.id = t.product_id
WHERE t.id = sqlc.arg(id)::text::uuid AND t.deleted_at IS NULL;

-- name: ListProductNames :many
SELECT name FROM products WHERE deleted_at IS NULL ORDER BY name;

-- name: ListReplies :many
SELECT id::text AS id, author, body, created_at, is_follow_up
FROM replies
WHERE ticket_id = sqlc.arg(ticket_id)::text::uuid AND deleted_at IS NULL
ORDER BY created_at, id;

-- name: ListAttachments :many
SELECT id::text AS id, content_type, size_bytes, COALESCE(reply_id::text, '')::text AS reply_id
FROM attachments
WHERE ticket_id = sqlc.arg(ticket_id)::text::uuid AND deleted_at IS NULL
ORDER BY created_at, id;

-- name: GetAttachment :one
SELECT storage_key, content_type
FROM attachments
WHERE id = sqlc.arg(id)::text::uuid
  AND ticket_id = sqlc.arg(ticket_id)::text::uuid
  AND deleted_at IS NULL;

-- name: UpdateTicket :execrows
UPDATE tickets SET
  status = sqlc.arg(status)::text,
  rejected_reason = CASE WHEN sqlc.arg(status)::text = 'rejected' THEN left(sqlc.arg(reply)::text, 1000) END,
  started_at = CASE WHEN sqlc.arg(status)::text = 'in_progress' THEN COALESCE(started_at, now()) ELSE started_at END,
  resolved_at = CASE WHEN sqlc.arg(status)::text = 'resolved' THEN COALESCE(resolved_at, now()) END,
  closed_at = CASE WHEN sqlc.arg(status)::text = 'rejected' THEN now() END,
  updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND status <> 'closed' AND deleted_at IS NULL
  AND updated_at::text = sqlc.arg(version)::text;

-- name: CreateReply :execrows
INSERT INTO replies (ticket_id, user_id, body)
SELECT sqlc.arg(ticket_id)::text::uuid, u.id, sqlc.arg(body)::text
FROM users u
WHERE u.deleted_at IS NULL
ORDER BY u.created_at, u.id
LIMIT 1;

-- name: CloseDueTickets :execrows
UPDATE tickets SET status = 'closed', closed_at = now(), updated_at = now()
WHERE status = 'resolved' AND deleted_at IS NULL AND resolved_at <= now() - interval '72 hours';

-- name: SecondsToNextClose :one
SELECT GREATEST(EXTRACT(EPOCH FROM (resolved_at + interval '72 hours' - now())), 1)::float8 AS seconds
FROM tickets
WHERE status = 'resolved' AND deleted_at IS NULL AND resolved_at IS NOT NULL
ORDER BY resolved_at
LIMIT 1;