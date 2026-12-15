-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id                  uuid        NOT NULL DEFAULT uuidv7(),
    username            text        NOT NULL,
    password_hash       text        NOT NULL,
    failed_login_count  smallint    NOT NULL DEFAULT 0,
    locked_until        timestamptz,
    last_login_at       timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    deleted_at          timestamptz,
    CONSTRAINT pk_users PRIMARY KEY (id),
    CONSTRAINT unique_users_username UNIQUE (username),
    CONSTRAINT check_users_username_length CHECK (char_length(username) BETWEEN 1 AND 50),
    CONSTRAINT check_users_password_hash_length CHECK (char_length(password_hash) BETWEEN 1 AND 255),
    CONSTRAINT check_users_failed_login_count CHECK (failed_login_count >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS users;
