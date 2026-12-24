-- +goose Up
ALTER TABLE attachments
    ADD COLUMN IF NOT EXISTS reply_id uuid
    CONSTRAINT fk_attachments_reply REFERENCES replies (id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS index_attachments_on_reply_id ON attachments (reply_id);

-- +goose Down
DROP INDEX IF EXISTS index_attachments_on_reply_id;
ALTER TABLE attachments DROP COLUMN IF EXISTS reply_id;