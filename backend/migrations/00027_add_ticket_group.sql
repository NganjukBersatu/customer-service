-- +goose Up
ALTER TABLE tickets ADD COLUMN group_id uuid;
CREATE INDEX idx_tickets_group_id ON tickets (group_id) WHERE group_id IS NOT NULL;

-- +goose Down
DROP INDEX idx_tickets_group_id;
ALTER TABLE tickets DROP COLUMN group_id;
