-- +goose Up

-- Penghitung untuk nomor tiket (ADU-2026-000123); bukan kunci utama.
CREATE SEQUENCE IF NOT EXISTS ticket_number_seq;

CREATE TABLE IF NOT EXISTS tickets (
    id                    uuid        NOT NULL DEFAULT uuidv7(),
    ticket_number         text        NOT NULL,
    check_code_hash       text        NOT NULL,
    idempotency_key       text        NOT NULL,

    product_id            uuid        NOT NULL,
    related_ticket_id     uuid,

    reporter_name         text        NOT NULL,
    reporter_contact      text        NOT NULL,
    reporter_unit         text        NOT NULL,
    category              text        NOT NULL,
    impact                text        NOT NULL,
    description           text        NOT NULL,

    status                text        NOT NULL DEFAULT 'waiting',
    priority              text        NOT NULL,
    priority_rank         smallint    GENERATED ALWAYS AS (
        CASE priority WHEN 'urgent' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END
    ) STORED,
    priority_corrected_at timestamptz,
    rejected_reason       text,

    respond_by            timestamptz NOT NULL,
    resolve_by            timestamptz NOT NULL,
    respond_reminded_at   timestamptz,
    resolve_reminded_at   timestamptz,
    first_opened_at       timestamptz,
    started_at            timestamptz,
    closed_at             timestamptz,

    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    deleted_at            timestamptz,

    CONSTRAINT pk_tickets PRIMARY KEY (id),
    CONSTRAINT unique_tickets_ticket_number UNIQUE (ticket_number),
    CONSTRAINT unique_tickets_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT fk_tickets_product_id FOREIGN KEY (product_id)
        REFERENCES products (id) ON DELETE RESTRICT,
    CONSTRAINT fk_tickets_related_ticket_id FOREIGN KEY (related_ticket_id)
        REFERENCES tickets (id) ON DELETE RESTRICT,

    CONSTRAINT check_tickets_ticket_number_format
        CHECK (ticket_number ~ '^ADU-[0-9]{4}-[0-9]{6}$'),
    CONSTRAINT check_tickets_check_code_hash_length
        CHECK (char_length(check_code_hash) = 64),
    CONSTRAINT check_tickets_idempotency_key_length
        CHECK (char_length(idempotency_key) BETWEEN 1 AND 100),
    CONSTRAINT check_tickets_reporter_name_length
        CHECK (char_length(reporter_name) BETWEEN 1 AND 100),
    CONSTRAINT check_tickets_reporter_contact_length
        CHECK (char_length(reporter_contact) BETWEEN 1 AND 100),
    CONSTRAINT check_tickets_reporter_unit_length
        CHECK (char_length(reporter_unit) BETWEEN 1 AND 100),
    CONSTRAINT check_tickets_category_length
        CHECK (char_length(category) BETWEEN 1 AND 50),
    CONSTRAINT check_tickets_description_length
        CHECK (char_length(description) BETWEEN 1 AND 5000),
    CONSTRAINT check_tickets_rejected_reason_length
        CHECK (rejected_reason IS NULL OR char_length(rejected_reason) BETWEEN 1 AND 1000),

    CONSTRAINT check_tickets_impact
        CHECK (impact IN ('app_unusable', 'partial_issue', 'question_or_suggestion')),
    CONSTRAINT check_tickets_status
        CHECK (status IN ('waiting', 'in_progress', 'resolved', 'rejected')),
    CONSTRAINT check_tickets_priority
        CHECK (priority IN ('urgent', 'medium', 'low')),
    CONSTRAINT check_tickets_rejected_needs_reason
        CHECK (status <> 'rejected' OR rejected_reason IS NOT NULL)
);

-- Daftar penangan: prioritas tertinggi, lalu paling lama, id sebagai pemecah seri.
CREATE INDEX IF NOT EXISTS index_tickets_on_status_priority_rank_created_at_id
    ON tickets (status, priority_rank, created_at, id)
    WHERE deleted_at IS NULL;

-- Indeks wajib untuk foreign key.
CREATE INDEX IF NOT EXISTS index_tickets_on_product_id
    ON tickets (product_id);
CREATE INDEX IF NOT EXISTS index_tickets_on_related_ticket_id
    ON tickets (related_ticket_id)
    WHERE related_ticket_id IS NOT NULL;

-- Penjadwalan ulang pengingat saat server mulai.
CREATE INDEX IF NOT EXISTS index_tickets_on_respond_by
    ON tickets (respond_by)
    WHERE status = 'waiting' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS index_tickets_on_resolve_by
    ON tickets (resolve_by)
    WHERE status IN ('waiting', 'in_progress') AND deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS tickets;
DROP SEQUENCE IF EXISTS ticket_number_seq;
