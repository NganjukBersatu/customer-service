-- +goose Up
CREATE TABLE IF NOT EXISTS notifications (
  id uuid NOT NULL DEFAULT uuidv7(),
  ticket_id uuid NOT NULL,
  ticket_number text NOT NULL,
  product_name text NOT NULL,
  priority text NOT NULL,
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT pk_notifications PRIMARY KEY (id),
  CONSTRAINT fk_notifications_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS index_notifications_on_ticket_id ON notifications (ticket_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_ticket_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO notifications (ticket_id, ticket_number, product_name, priority)
  SELECT NEW.id, NEW.ticket_number, p.name, NEW.priority FROM products p WHERE p.id = NEW.product_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_tickets_notification ON tickets;
CREATE TRIGGER trigger_tickets_notification AFTER INSERT ON tickets
  FOR EACH ROW EXECUTE FUNCTION add_ticket_notification();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_tickets_notification ON tickets;
DROP FUNCTION IF EXISTS add_ticket_notification;
DROP TABLE IF EXISTS notifications;