-- +goose Up
CREATE TABLE notification_reads (
  notification_id uuid NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  read_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (notification_id, user_id)
);
-- yang sudah terbaca tetap terbaca untuk akun yang ada
INSERT INTO notification_reads (notification_id, user_id, read_at)
SELECT n.id, u.id, n.read_at FROM notifications n CROSS JOIN users u WHERE n.read_at IS NOT NULL;

-- +goose Down
DROP TABLE notification_reads;