-- +goose Up
CREATE TABLE IF NOT EXISTS client_push_subscriptions (
  id uuid NOT NULL DEFAULT uuidv7(),
  product_id uuid NOT NULL,
  endpoint text NOT NULL,
  p256dh_key text NOT NULL,
  auth_key text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT pk_client_push_subscriptions PRIMARY KEY (id),
  CONSTRAINT fk_client_push_subscriptions_product_id FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE RESTRICT,
  CONSTRAINT unique_client_push_subscriptions_product_endpoint UNIQUE (product_id, endpoint)
);

ALTER TABLE client_notifications ADD COLUMN IF NOT EXISTS pushed_at timestamptz;
-- Notifikasi lama dianggap sudah terkirim, supaya tidak muncul sekaligus.
UPDATE client_notifications SET pushed_at = now() WHERE pushed_at IS NULL;

-- +goose Down
ALTER TABLE client_notifications DROP COLUMN IF EXISTS pushed_at;
DROP TABLE IF EXISTS client_push_subscriptions;