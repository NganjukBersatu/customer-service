-- +goose Up
CREATE TABLE IF NOT EXISTS attachments (
    id            uuid        NOT NULL DEFAULT uuidv7(),
    ticket_id     uuid        NOT NULL,
    storage_key   text        NOT NULL,
    content_type  text        NOT NULL,
    size_bytes    integer     NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz,
    CONSTRAINT pk_attachments PRIMARY KEY (id),
    CONSTRAINT unique_attachments_storage_key UNIQUE (storage_key),
    CONSTRAINT fk_attachments_ticket_id FOREIGN KEY (ticket_id)
        REFERENCES tickets (id) ON DELETE RESTRICT,
    CONSTRAINT check_attachments_storage_key_length CHECK (char_length(storage_key) BETWEEN 1 AND 200),
    CONSTRAINT check_attachments_content_type CHECK (content_type IN ('image/jpeg', 'image/png')),
    CONSTRAINT check_attachments_size_bytes CHECK (size_bytes BETWEEN 1 AND 10485760)
);

-- Indeks wajib untuk foreign key; id sebagai pemecah seri.
CREATE INDEX IF NOT EXISTS index_attachments_on_ticket_id_created_at_id
    ON attachments (ticket_id, created_at, id)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS attachments;