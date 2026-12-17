-- +goose Up
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS pushed_at timestamptz;
UPDATE notifications SET pushed_at = now() WHERE pushed_at IS NULL;

-- +goose Down
ALTER TABLE notifications DROP COLUMN IF EXISTS pushed_at;