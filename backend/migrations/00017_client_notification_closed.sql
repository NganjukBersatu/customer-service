-- +goose Up
ALTER TABLE client_notifications DROP CONSTRAINT IF EXISTS check_client_notifications_kind;
ALTER TABLE client_notifications ADD CONSTRAINT check_client_notifications_kind
  CHECK (kind IN ('reply', 'resolved', 'rejected', 'closed'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_closed_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, 'closed');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_tickets_client_closed ON tickets;
CREATE TRIGGER trigger_tickets_client_closed AFTER UPDATE OF status ON tickets
  FOR EACH ROW
  WHEN (OLD.status = 'resolved' AND NEW.status = 'closed'
        AND OLD.resolved_at IS NOT NULL
        AND OLD.resolved_at <= now() - interval '72 hours')
  EXECUTE FUNCTION add_client_closed_notification();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_tickets_client_closed ON tickets;
DROP FUNCTION IF EXISTS add_client_closed_notification;
DELETE FROM client_notifications WHERE kind = 'closed';
ALTER TABLE client_notifications DROP CONSTRAINT IF EXISTS check_client_notifications_kind;
ALTER TABLE client_notifications ADD CONSTRAINT check_client_notifications_kind
  CHECK (kind IN ('reply', 'resolved', 'rejected'));