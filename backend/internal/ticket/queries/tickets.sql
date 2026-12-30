-- name: MarkOpened :exec
UPDATE tickets SET first_opened_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND first_opened_at IS NULL AND deleted_at IS NULL;

-- name: ListTickets :many
WITH base AS (
  SELECT t.id, t.ticket_number, t.title, p.name AS product_name, t.priority,
         t.priority_rank, t.status, t.created_at, t.closed_at,
         COALESCE(last.author, '') AS last_author,
         COALESCE(CASE WHEN t.status IN ('closed', 'rejected') THEN t.closed_at END,
                  last.created_at, t.created_at) AS activity_at
  FROM tickets t
  JOIN products p ON p.id = t.product_id
  LEFT JOIN LATERAL (
    SELECT r.author, r.created_at FROM replies r
    WHERE r.ticket_id = t.id AND r.deleted_at IS NULL
    ORDER BY r.created_at DESC, r.id DESC
    LIMIT 1
  ) last ON true
  WHERE t.deleted_at IS NULL
),
ranked AS (
  SELECT base.*,
         (status NOT IN ('closed', 'rejected')
          AND (last_author = 'client' OR (last_author = '' AND status = 'waiting'))) AS needs_reply
  FROM base
),
keyed AS (
  SELECT ranked.*,
         (CASE WHEN status IN ('closed', 'rejected') THEN 0
               WHEN status = 'reopened' THEN 0
               WHEN needs_reply THEN 1
               WHEN status = 'resolved' THEN 3
               ELSE 2 END)::int AS sort_group,
         (CASE WHEN status IN ('closed', 'rejected') THEN 0 ELSE priority_rank END)::int AS sort_priority,
         (CASE WHEN status IN ('closed', 'rejected')
               THEN -EXTRACT(EPOCH FROM COALESCE(closed_at, activity_at))
               ELSE EXTRACT(EPOCH FROM activity_at) END)::float8 AS sort_time
  FROM ranked
),
matched AS (
  SELECT keyed.*, count(*) OVER () AS total
  FROM keyed
  WHERE (status IN ('closed', 'rejected')) = sqlc.arg(history)::bool
    AND (NOT sqlc.arg(attention)::bool OR needs_reply)
    AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
    AND (sqlc.arg(product)::text = '' OR product_name = sqlc.arg(product)::text)
    AND (sqlc.arg(search)::text = ''
         OR strpos(lower(ticket_number || ' ' || title), lower(sqlc.arg(search)::text)) > 0)
)
SELECT m.id::text AS id, m.ticket_number, m.title, m.product_name,
       m.priority, m.status, m.created_at,
       (CASE WHEN NOT m.needs_reply THEN ''
             WHEN m.last_author = 'client' THEN 'client'
             ELSE 'new' END)::text AS flag,
       m.activity_at::timestamptz AS last_activity_at,
       m.total
FROM matched m
WHERE sqlc.arg(after)::text = '' OR EXISTS (
  SELECT 1 FROM keyed c
  WHERE c.id = NULLIF(sqlc.arg(after)::text, '')::uuid
    AND (m.sort_group, m.sort_priority, m.sort_time, m.id)
      > (c.sort_group, c.sort_priority, c.sort_time, c.id))
ORDER BY m.sort_group, m.sort_priority, m.sort_time, m.id
LIMIT sqlc.arg(page_limit)::int;

-- name: GetTicket :one
SELECT t.id::text AS id, t.ticket_number, t.title, p.name AS product_name,
       t.priority, t.status, t.created_at, t.category, t.description,
       t.updated_at::text AS version,
       COALESCE(t.reporter_name, '')::text AS reporter_name,
       COALESCE(t.reporter_id, '')::text AS reporter_id
FROM tickets t
JOIN products p ON p.id = t.product_id
WHERE t.id = sqlc.arg(id)::text::uuid AND t.deleted_at IS NULL;

-- name: ListProductNames :many
SELECT name FROM products WHERE deleted_at IS NULL ORDER BY name;

-- name: ListReplies :many
SELECT id::text AS id, author, body, created_at, is_follow_up,
       COALESCE((SELECT u.username FROM users u WHERE u.id = replies.user_id), '')::text AS cs_name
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
  priority = sqlc.arg(priority)::text,
  rejected_reason = CASE WHEN sqlc.arg(status)::text = 'rejected' THEN left(sqlc.arg(reply)::text, 1000) END,
  started_at = CASE WHEN sqlc.arg(status)::text = 'in_progress' THEN COALESCE(started_at, now()) ELSE started_at END,
  resolved_at = CASE WHEN sqlc.arg(status)::text = 'resolved' THEN COALESCE(resolved_at, now()) END,
  closed_at = CASE WHEN sqlc.arg(status)::text = 'rejected' THEN now() END,
  updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid AND status <> 'closed'
  AND (sqlc.arg(status)::text <> 'reopened' OR status = 'reopened') AND deleted_at IS NULL
  AND updated_at::text = sqlc.arg(version)::text;

-- name: CreateReply :execrows
INSERT INTO replies (ticket_id, user_id, body)
SELECT sqlc.arg(ticket_id)::text::uuid, u.id, sqlc.arg(body)::text
FROM users u
WHERE u.id = sqlc.arg(user_id)::text::uuid AND u.deleted_at IS NULL;

-- name: CloseDueTickets :execrows
UPDATE tickets SET status = 'closed', closed_at = now(), updated_at = now()
WHERE status = 'resolved' AND deleted_at IS NULL AND resolved_at <= now() - interval '72 hours';

-- name: SecondsToNextClose :one
SELECT GREATEST(EXTRACT(EPOCH FROM (resolved_at + interval '72 hours' - now())), 1)::float8 AS seconds
FROM tickets
WHERE status = 'resolved' AND deleted_at IS NULL AND resolved_at IS NOT NULL
ORDER BY resolved_at
LIMIT 1;