-- +goose Up
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS check_tickets_status;
ALTER TABLE tickets ADD CONSTRAINT check_tickets_status
  CHECK (status IN ('waiting', 'in_progress', 'reopened', 'resolved', 'rejected', 'closed'));

-- +goose Down
UPDATE tickets SET status = 'in_progress' WHERE status = 'reopened';
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS check_tickets_status;
ALTER TABLE tickets ADD CONSTRAINT check_tickets_status
  CHECK (status IN ('waiting', 'in_progress', 'resolved', 'rejected', 'closed'));
