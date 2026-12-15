-- +goose Up
CREATE TABLE IF NOT EXISTS replies (
    id          uuid        NOT NULL DEFAULT uuidv7(),
    ticket_id   uuid        NOT NULL,
    user_id     uuid        NOT NULL,
    body        text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz,
    CONSTRAINT pk_replies PRIMARY KEY (id),
    CONSTRAINT fk_replies_ticket_id FOREIGN KEY (ticket_id)
        REFERENCES tickets (id) ON DELETE RESTRICT,
    CONSTRAINT fk_replies_user_id FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT check_replies_body_length CHECK (char_length(body) BETWEEN 1 AND 5000)
);

-- Balasan satu tiket, urut dari yang paling lama; id sebagai pemecah seri.
CREATE INDEX IF NOT EXISTS index_replies_on_ticket_id_created_at_id
    ON replies (ticket_id, created_at, id)
    WHERE deleted_at IS NULL;

-- Indeks wajib untuk foreign key.
CREATE INDEX IF NOT EXISTS index_replies_on_user_id
    ON replies (user_id);

-- +goose Down
DROP TABLE IF EXISTS replies;