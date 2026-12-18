-- +goose Up
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'new_ticket';
ALTER TABLE notifications DROP CONSTRAINT IF EXISTS check_notifications_kind;
ALTER TABLE notifications ADD CONSTRAINT check_notifications_kind
  CHECK (kind IN ('new_ticket', 'reopened'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_reopened_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO notifications (ticket_id, ticket_number, product_name, priority, kind)
  SELECT t.id, t.ticket_number, p.name, t.priority, 'reopened'
  FROM tickets t JOIN products p ON p.id = t.product_id
  WHERE t.id = NEW.ticket_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_replies_reopened_notification ON replies;
CREATE TRIGGER trigger_replies_reopened_notification AFTER INSERT ON replies
  FOR EACH ROW WHEN (NEW.author = 'client')
  EXECUTE FUNCTION add_reopened_notification();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_replies_reopened_notification ON replies;
DROP FUNCTION IF EXISTS add_reopened_notification;
DELETE FROM notifications WHERE kind = 'reopened';
ALTER TABLE notifications DROP CONSTRAINT IF EXISTS check_notifications_kind;
ALTER TABLE notifications DROP COLUMN IF EXISTS kind;