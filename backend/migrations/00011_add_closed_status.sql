-- +goose Up
ALTER TABLE tickets ADD COLUMN IF NOT EXISTS resolved_at timestamptz;
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS check_tickets_status;
ALTER TABLE tickets ADD CONSTRAINT check_tickets_status
  CHECK (status IN ('waiting', 'in_progress', 'resolved', 'rejected', 'closed'));
UPDATE tickets SET resolved_at = now(), closed_at = NULL WHERE status = 'resolved';
CREATE INDEX IF NOT EXISTS index_tickets_on_resolved_at ON tickets (resolved_at) WHERE status = 'resolved';

-- +goose Down
UPDATE tickets SET status = 'resolved' WHERE status = 'closed';
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS check_tickets_status;
ALTER TABLE tickets ADD CONSTRAINT check_tickets_status
  CHECK (status IN ('waiting', 'in_progress', 'resolved', 'rejected'));
DROP INDEX IF EXISTS index_tickets_on_resolved_at;
ALTER TABLE tickets DROP COLUMN IF EXISTS resolved_at;