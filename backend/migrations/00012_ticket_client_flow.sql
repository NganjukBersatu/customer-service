-- +goose Up

-- Status mengikuti 00011: waiting, in_progress, resolved, rejected, closed.
ALTER TABLE tickets
    DROP COLUMN IF EXISTS reporter_name,
    DROP COLUMN IF EXISTS reporter_contact,
    DROP COLUMN IF EXISTS reporter_unit,
    DROP COLUMN IF EXISTS check_code_hash,
    DROP COLUMN IF EXISTS impact,
    DROP COLUMN IF EXISTS priority_corrected_at;

ALTER TABLE tickets
    ALTER COLUMN respond_by DROP NOT NULL,
    ALTER COLUMN resolve_by DROP NOT NULL;

-- Balasan boleh dari klien. Default 'cs' dipakai balasan mentor.
ALTER TABLE replies
    ADD COLUMN IF NOT EXISTS author text NOT NULL DEFAULT 'cs',
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE replies
    ADD CONSTRAINT check_replies_author
        CHECK (author IN ('cs', 'client')),
    ADD CONSTRAINT check_replies_author_user
        CHECK ((author = 'cs' AND user_id IS NOT NULL)
            OR (author = 'client' AND user_id IS NULL));

-- +goose Down
DELETE FROM replies WHERE author = 'client';
ALTER TABLE replies
    DROP CONSTRAINT IF EXISTS check_replies_author_user,
    DROP CONSTRAINT IF EXISTS check_replies_author;
ALTER TABLE replies
    DROP COLUMN IF EXISTS author,
    ALTER COLUMN user_id SET NOT NULL;

UPDATE tickets
SET respond_by = COALESCE(respond_by, created_at),
    resolve_by = COALESCE(resolve_by, created_at);

ALTER TABLE tickets
    ADD COLUMN reporter_name         text NOT NULL DEFAULT '-',
    ADD COLUMN reporter_contact      text NOT NULL DEFAULT '-',
    ADD COLUMN reporter_unit         text NOT NULL DEFAULT '-',
    ADD COLUMN check_code_hash       text NOT NULL DEFAULT repeat('0', 64),
    ADD COLUMN impact                text NOT NULL DEFAULT 'partial_issue',
    ADD COLUMN priority_corrected_at timestamptz,
    ALTER COLUMN respond_by SET NOT NULL,
    ALTER COLUMN resolve_by SET NOT NULL;