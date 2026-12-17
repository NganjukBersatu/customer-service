-- +goose Up

-- 1. Lepas aturan status lama sebelum status dipetakan ulang.
ALTER TABLE tickets
    DROP CONSTRAINT IF EXISTS check_tickets_status,
    DROP CONSTRAINT IF EXISTS check_tickets_rejected_needs_reason;

-- 2. Kolom baru untuk alur klien.
ALTER TABLE tickets
    ADD COLUMN IF NOT EXISTS fixed_at     timestamptz,
    ADD COLUMN IF NOT EXISTS close_reason text;

-- 3. rejected dan resolved sama-sama menjadi closed, alasannya dicatat.
UPDATE tickets
SET status = 'closed', close_reason = 'rejected', closed_at = COALESCE(closed_at, now())
WHERE status = 'rejected';

UPDATE tickets
SET status = 'closed', close_reason = 'by_client', closed_at = COALESCE(closed_at, now())
WHERE status = 'resolved';

-- 4. Kolom yang tidak dipakai lagi. Aturan CHECK milik kolom ini ikut terhapus.
ALTER TABLE tickets
    DROP COLUMN IF EXISTS reporter_name,
    DROP COLUMN IF EXISTS reporter_contact,
    DROP COLUMN IF EXISTS reporter_unit,
    DROP COLUMN IF EXISTS check_code_hash,
    DROP COLUMN IF EXISTS impact,
    DROP COLUMN IF EXISTS priority_corrected_at;

-- 5. Batas waktu belum diputuskan mentor, sementara boleh kosong.
ALTER TABLE tickets
    ALTER COLUMN respond_by DROP NOT NULL,
    ALTER COLUMN resolve_by DROP NOT NULL;

-- 6. Aturan baru.
ALTER TABLE tickets
    ADD CONSTRAINT check_tickets_status
        CHECK (status IN ('waiting', 'in_progress', 'fixed', 'closed')),
    ADD CONSTRAINT check_tickets_close_reason
        CHECK (close_reason IS NULL OR close_reason IN ('by_client', 'auto', 'rejected')),
    ADD CONSTRAINT check_tickets_fixed_needs_fixed_at
        CHECK (status <> 'fixed' OR fixed_at IS NOT NULL),
    ADD CONSTRAINT check_tickets_closed_needs_reason
        CHECK (status <> 'closed' OR (closed_at IS NOT NULL AND close_reason IS NOT NULL)),
    ADD CONSTRAINT check_tickets_rejected_needs_reason
        CHECK (close_reason IS DISTINCT FROM 'rejected' OR rejected_reason IS NOT NULL);

-- Dipakai pekerjaan tutup otomatis (tiket fixed lebih dari 3 hari).
CREATE INDEX IF NOT EXISTS index_tickets_on_fixed_at
    ON tickets (fixed_at)
    WHERE status = 'fixed' AND deleted_at IS NULL;

-- 7. Balasan boleh dari klien (tanpa login, user_id kosong).
ALTER TABLE replies
    ADD COLUMN IF NOT EXISTS author text NOT NULL DEFAULT 'cs',
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE replies
    ALTER COLUMN author DROP DEFAULT,
    ADD CONSTRAINT check_replies_author
        CHECK (author IN ('cs', 'client')),
    ADD CONSTRAINT check_replies_author_user
        CHECK ((author = 'cs' AND user_id IS NOT NULL)
            OR (author = 'client' AND user_id IS NULL));

-- 8. Riwayat notifikasi (klien dan mentor), per produk.
CREATE TABLE IF NOT EXISTS notifications (
    id          uuid        NOT NULL DEFAULT uuidv7(),
    product_id  uuid        NOT NULL,
    ticket_id   uuid        NOT NULL,
    audience    text        NOT NULL,
    kind        text        NOT NULL,
    read_at     timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz,
    CONSTRAINT pk_notifications PRIMARY KEY (id),
    CONSTRAINT fk_notifications_product_id FOREIGN KEY (product_id)
        REFERENCES products (id) ON DELETE RESTRICT,
    CONSTRAINT fk_notifications_ticket_id FOREIGN KEY (ticket_id)
        REFERENCES tickets (id) ON DELETE RESTRICT,
    CONSTRAINT check_notifications_audience
        CHECK (audience IN ('client', 'cs')),
    CONSTRAINT check_notifications_kind
        CHECK (kind IN ('ticket_created', 'ticket_started', 'ticket_replied',
                        'ticket_fixed', 'ticket_reopened', 'ticket_closed_by_client',
                        'ticket_closed_auto', 'ticket_rejected'))
);

-- Daftar notifikasi satu produk, terbaru dulu; id sebagai pemecah seri.
CREATE INDEX IF NOT EXISTS index_notifications_on_product_id_audience_created_at_id
    ON notifications (product_id, audience, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

-- Hitungan badge belum dibaca.
CREATE INDEX IF NOT EXISTS index_notifications_on_product_id_audience_unread
    ON notifications (product_id, audience)
    WHERE read_at IS NULL AND deleted_at IS NULL;

-- Indeks wajib untuk foreign key.
CREATE INDEX IF NOT EXISTS index_notifications_on_ticket_id
    ON notifications (ticket_id);

-- +goose Down
DROP TABLE IF EXISTS notifications;

-- Balasan klien tidak punya user_id, jadi dihapus agar user_id bisa wajib lagi.
DELETE FROM replies WHERE author = 'client';
ALTER TABLE replies
    DROP CONSTRAINT IF EXISTS check_replies_author_user,
    DROP CONSTRAINT IF EXISTS check_replies_author;
ALTER TABLE replies
    DROP COLUMN IF EXISTS author,
    ALTER COLUMN user_id SET NOT NULL;

DROP INDEX IF EXISTS index_tickets_on_fixed_at;

ALTER TABLE tickets
    DROP CONSTRAINT IF EXISTS check_tickets_status,
    DROP CONSTRAINT IF EXISTS check_tickets_close_reason,
    DROP CONSTRAINT IF EXISTS check_tickets_fixed_needs_fixed_at,
    DROP CONSTRAINT IF EXISTS check_tickets_closed_needs_reason,
    DROP CONSTRAINT IF EXISTS check_tickets_rejected_needs_reason;

UPDATE tickets SET status = 'rejected' WHERE close_reason = 'rejected';
UPDATE tickets SET status = 'resolved' WHERE status IN ('fixed', 'closed');
UPDATE tickets
SET respond_by = COALESCE(respond_by, created_at),
    resolve_by = COALESCE(resolve_by, created_at);

ALTER TABLE tickets
    ADD COLUMN IF NOT EXISTS reporter_name         text NOT NULL DEFAULT '-',
    ADD COLUMN IF NOT EXISTS reporter_contact      text NOT NULL DEFAULT '-',
    ADD COLUMN IF NOT EXISTS reporter_unit         text NOT NULL DEFAULT '-',
    ADD COLUMN IF NOT EXISTS check_code_hash       text NOT NULL DEFAULT repeat('0', 64),
    ADD COLUMN IF NOT EXISTS impact                text NOT NULL DEFAULT 'partial_issue',
    ADD COLUMN IF NOT EXISTS priority_corrected_at timestamptz,
    ALTER COLUMN respond_by SET NOT NULL,
    ALTER COLUMN resolve_by SET NOT NULL,
    DROP COLUMN IF EXISTS fixed_at,
    DROP COLUMN IF EXISTS close_reason;

ALTER TABLE tickets
    ALTER COLUMN reporter_name    DROP DEFAULT,
    ALTER COLUMN reporter_contact DROP DEFAULT,
    ALTER COLUMN reporter_unit    DROP DEFAULT,
    ALTER COLUMN check_code_hash  DROP DEFAULT,
    ALTER COLUMN impact           DROP DEFAULT;

ALTER TABLE tickets
    ADD CONSTRAINT check_tickets_reporter_name_length
        CHECK (char_length(reporter_name) BETWEEN 1 AND 100),
    ADD CONSTRAINT check_tickets_reporter_contact_length
        CHECK (char_length(reporter_contact) BETWEEN 1 AND 100),
    ADD CONSTRAINT check_tickets_reporter_unit_length
        CHECK (char_length(reporter_unit) BETWEEN 1 AND 100),
    ADD CONSTRAINT check_tickets_check_code_hash_length
        CHECK (char_length(check_code_hash) = 64),
    ADD CONSTRAINT check_tickets_impact
        CHECK (impact IN ('app_unusable', 'partial_issue', 'question_or_suggestion')),
    ADD CONSTRAINT check_tickets_status
        CHECK (status IN ('waiting', 'in_progress', 'resolved', 'rejected')),
    ADD CONSTRAINT check_tickets_rejected_needs_reason
        CHECK (status <> 'rejected' OR rejected_reason IS NOT NULL);