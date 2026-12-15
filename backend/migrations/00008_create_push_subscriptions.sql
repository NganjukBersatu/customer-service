-- +goose Up
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id           uuid        NOT NULL DEFAULT uuidv7(),
    user_id      uuid        NOT NULL,
    endpoint     text        NOT NULL,
    p256dh_key   text        NOT NULL,
    auth_key     text        NOT NULL,
    device_name  text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pk_push_subscriptions PRIMARY KEY (id),
    CONSTRAINT unique_push_subscriptions_endpoint UNIQUE (endpoint),
    CONSTRAINT fk_push_subscriptions_user_id FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT check_push_subscriptions_endpoint_length CHECK (char_length(endpoint) BETWEEN 1 AND 2048),
    CONSTRAINT check_push_subscriptions_p256dh_key_length CHECK (char_length(p256dh_key) BETWEEN 1 AND 255),
    CONSTRAINT check_push_subscriptions_auth_key_length CHECK (char_length(auth_key) BETWEEN 1 AND 255),
    CONSTRAINT check_push_subscriptions_device_name_length
        CHECK (device_name IS NULL OR char_length(device_name) BETWEEN 1 AND 100)
);

-- Indeks wajib untuk foreign key.
CREATE INDEX IF NOT EXISTS index_push_subscriptions_on_user_id
    ON push_subscriptions (user_id);

-- +goose Down
DROP TABLE IF EXISTS push_subscriptions;