-- +goose Up
CREATE TABLE IF NOT EXISTS announcements (
  id           uuid        NOT NULL DEFAULT uuidv7(),
  product_id   uuid,       -- kosong = semua produk
  ticket_id    uuid,       -- kosong = bukan dari aduan
  type         text        NOT NULL,
  level        text,
  title        text        NOT NULL,
  body         text        NOT NULL DEFAULT '',
  started_at   timestamptz NOT NULL DEFAULT now(),
  resolved_at  timestamptz,
  published_at timestamptz, -- kosong = menunggu persetujuan klien
  created_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT pk_announcements PRIMARY KEY (id),
  CONSTRAINT unique_announcements_ticket_id UNIQUE (ticket_id),
  CONSTRAINT fk_announcements_product_id FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE RESTRICT,
  CONSTRAINT fk_announcements_ticket_id FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE RESTRICT,
  CONSTRAINT check_announcements_type CHECK (type IN ('gangguan', 'update')),
  CONSTRAINT check_announcements_level CHECK (
    (type = 'gangguan' AND level IS NOT NULL AND level IN ('partial', 'down'))
    OR (type = 'update' AND level IS NULL)),
  CONSTRAINT check_announcements_title_length CHECK (char_length(title) BETWEEN 1 AND 150),
  CONSTRAINT check_announcements_body_length CHECK (char_length(body) <= 2000)
);
CREATE INDEX IF NOT EXISTS index_announcements_on_product_id ON announcements (product_id);

-- Terbit saat tiket ditutup (oleh klien atau otomatis). Draf dibuang kalau
-- aduan dibuka lagi atau ditolak.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sync_ticket_announcement() RETURNS trigger AS $$
BEGIN
  IF NEW.status = 'closed' THEN
    UPDATE announcements SET published_at = now()
    WHERE ticket_id = NEW.id AND published_at IS NULL;
  ELSIF NEW.status <> 'resolved' THEN
    DELETE FROM announcements WHERE ticket_id = NEW.id AND published_at IS NULL;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trigger_tickets_announcement ON tickets;
CREATE TRIGGER trigger_tickets_announcement AFTER UPDATE OF status ON tickets
  FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status)
  EXECUTE FUNCTION sync_ticket_announcement();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_tickets_announcement ON tickets;
DROP FUNCTION IF EXISTS sync_ticket_announcement;
DROP TABLE IF EXISTS announcements;