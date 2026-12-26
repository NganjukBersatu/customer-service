-- +goose Up

-- true = dikirim lewat kotak Balas, false = balasan CS atau "Belum selesai".
ALTER TABLE replies ADD COLUMN IF NOT EXISTS is_follow_up boolean NOT NULL DEFAULT false;

ALTER TABLE notifications DROP CONSTRAINT IF EXISTS check_notifications_kind;
ALTER TABLE notifications ADD CONSTRAINT check_notifications_kind
  CHECK (kind IN ('new_ticket', 'reopened', 'client_reply'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_follow_up_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO notifications (ticket_id, ticket_number, product_name, priority, kind)
  SELECT t.id, t.ticket_number, p.name, t.priority, 'client_reply'
  FROM tickets t JOIN products p ON p.id = t.product_id
  WHERE t.id = NEW.ticket_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_replies_reopened_notification ON replies;
CREATE TRIGGER trigger_replies_reopened_notification AFTER INSERT ON replies
  FOR EACH ROW WHEN (NEW.author = 'client' AND NOT NEW.is_follow_up)
  EXECUTE FUNCTION add_reopened_notification();

DROP TRIGGER IF EXISTS trigger_replies_follow_up_notification ON replies;
CREATE TRIGGER trigger_replies_follow_up_notification AFTER INSERT ON replies
  FOR EACH ROW WHEN (NEW.author = 'client' AND NEW.is_follow_up)
  EXECUTE FUNCTION add_client_follow_up_notification();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_replies_follow_up_notification ON replies;
DROP FUNCTION IF EXISTS add_client_follow_up_notification;

DROP TRIGGER IF EXISTS trigger_replies_reopened_notification ON replies;
CREATE TRIGGER trigger_replies_reopened_notification AFTER INSERT ON replies
  FOR EACH ROW WHEN (NEW.author = 'client')
  EXECUTE FUNCTION add_reopened_notification();

DELETE FROM notifications WHERE kind = 'client_reply';
ALTER TABLE notifications DROP CONSTRAINT IF EXISTS check_notifications_kind;
ALTER TABLE notifications ADD CONSTRAINT check_notifications_kind
  CHECK (kind IN ('new_ticket', 'reopened'));
ALTER TABLE replies DROP COLUMN IF EXISTS is_follow_up;