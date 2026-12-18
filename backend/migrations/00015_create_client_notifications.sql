-- +goose Up
CREATE TABLE IF NOT EXISTS client_notifications (
  id uuid NOT NULL DEFAULT uuidv7(),
  product_id uuid NOT NULL,
  ticket_id uuid NOT NULL,
  ticket_number text NOT NULL,
  kind text NOT NULL,
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT pk_client_notifications PRIMARY KEY (id),
  CONSTRAINT fk_client_notifications_product_id FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE RESTRICT,
  CONSTRAINT fk_client_notifications_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE RESTRICT,
  CONSTRAINT check_client_notifications_kind CHECK (kind IN ('reply', 'resolved', 'rejected'))
);
CREATE INDEX IF NOT EXISTS index_client_notifications_on_product_id ON client_notifications (product_id, id DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_status_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  VALUES (NEW.product_id, NEW.id, NEW.ticket_number, NEW.status::text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_tickets_client_status ON tickets;
CREATE TRIGGER trigger_tickets_client_status AFTER UPDATE OF status ON tickets
  FOR EACH ROW
  WHEN (OLD.status IS DISTINCT FROM NEW.status AND NEW.status IN ('resolved', 'rejected'))
  EXECUTE FUNCTION add_client_status_notification();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION add_client_reply_notification() RETURNS trigger AS $$
BEGIN
  INSERT INTO client_notifications (product_id, ticket_id, ticket_number, kind)
  SELECT t.product_id, t.id, t.ticket_number, 'reply' FROM tickets t WHERE t.id = NEW.ticket_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_replies_client_notification ON replies;
CREATE TRIGGER trigger_replies_client_notification AFTER INSERT ON replies
  FOR EACH ROW WHEN (NEW.author = 'cs')
  EXECUTE FUNCTION add_client_reply_notification();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_replies_client_notification ON replies;
DROP FUNCTION IF EXISTS add_client_reply_notification;
DROP TRIGGER IF EXISTS trigger_tickets_client_status ON tickets;
DROP FUNCTION IF EXISTS add_client_status_notification;
DROP TABLE IF EXISTS client_notifications;