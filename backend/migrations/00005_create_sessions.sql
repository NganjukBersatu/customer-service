-- +goose Up
CREATE TABLE IF NOT EXISTS sessions (
    id            uuid        NOT NULL DEFAULT uuidv7(),
    user_id       uuid        NOT NULL,
    token_hash    text        NOT NULL,
    last_seen_at  timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    revoked_at    timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pk_sessions PRIMARY KEY (id),
    CONSTRAINT unique_sessions_token_hash UNIQUE (token_hash),
    CONSTRAINT fk_sessions_user_id FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT check_sessions_token_hash_length CHECK (char_length(token_hash) = 64),
    CONSTRAINT check_sessions_expires_after_created CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS index_sessions_on_user_id
    ON sessions (user_id);

-- +goose Down
DROP TABLE IF EXISTS sessions;
