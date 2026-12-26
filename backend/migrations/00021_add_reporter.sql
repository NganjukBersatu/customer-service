-- +goose Up

-- Pemilik aduan. Boleh kosong: aduan lama tidak punya pelapor,
-- sehingga hanya terlihat oleh CS.
ALTER TABLE tickets
    ADD COLUMN IF NOT EXISTS reporter_id   text,
    ADD COLUMN IF NOT EXISTS reporter_name text;
ALTER TABLE client_notifications
    ADD COLUMN IF NOT EXISTS reporter_id text;
ALTER TABLE client_push_subscriptions
    ADD COLUMN IF NOT EXISTS reporter_id text;

CREATE INDEX IF NOT EXISTS index_tickets_on_product_id_reporter_id
    ON tickets (product_id, reporter_id);
CREATE INDEX IF NOT EXISTS index_client_notifications_on_reporter
    ON client_notifications (product_id, reporter_id, id DESC);
CREATE INDEX IF NOT EXISTS index_client_push_subscriptions_on_reporter
    ON client_push_subscriptions (product_id, reporter_id);

-- Rahasia tiap produk untuk memeriksa tanda tangan (disimpan terenkripsi).
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS client_secret bytea;

-- Sesi pelapor. Token asli tidak disimpan, hanya hash-nya.
CREATE TABLE IF NOT EXISTS client_sessions (
    token_hash    text        NOT NULL,
    product_id    uuid        NOT NULL,
    reporter_id   text        NOT NULL,
    reporter_name text,
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pk_client_sessions PRIMARY KEY (token_hash),
    CONSTRAINT fk_client_sessions_product_id FOREIGN KEY (product_id)
        REFERENCES products (id) ON DELETE RESTRICT,
    CONSTRAINT check_client_sessions_token_hash_length CHECK (char_length(token_hash) = 64),
    CONSTRAINT check_client_sessions_reporter_id_length CHECK (char_length(reporter_id) BETWEEN 1 AND 100)
);
CREATE INDEX IF NOT EXISTS index_client_sessions_on_product_id
    ON client_sessions (product_id);

-- Notifikasi mewarisi pemilik aduannya.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_status_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind, reporter_id)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, NEW.status::text, NEW.reporter_id);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_reply_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind, reporter_id)
  SELECT t.product_id, t.id, t.ticket_number, 'reply', t.reporter_id
  FROM tickets t WHERE t.id = NEW.ticket_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_closed_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind, reporter_id)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, 'closed', NEW.reporter_id);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_status_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, NEW.status::text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_reply_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  SELECT t.product_id, t.id, t.ticket_number, 'reply' FROM tickets t WHERE t.id = NEW.ticket_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_closed_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, 'closed');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TABLE IF EXISTS client_sessions;
ALTER TABLE products DROP COLUMN IF EXISTS client_secret;
DROP INDEX IF EXISTS index_client_push_subscriptions_on_reporter;
DROP INDEX IF EXISTS index_client_notifications_on_reporter;
DROP INDEX IF EXISTS index_tickets_on_product_id_reporter_id;
ALTER TABLE client_push_subscriptions DROP COLUMN IF EXISTS reporter_id;
ALTER TABLE client_notifications DROP COLUMN IF EXISTS reporter_id;
ALTER TABLE tickets
    DROP COLUMN IF EXISTS reporter_name,
    DROP COLUMN IF EXISTS reporter_id;