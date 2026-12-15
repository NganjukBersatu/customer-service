-- +goose Up
CREATE TABLE IF NOT EXISTS products (
    id          uuid        NOT NULL DEFAULT uuidv7(),
    code        text        NOT NULL,
    name        text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz,
    CONSTRAINT pk_products PRIMARY KEY (id),
    CONSTRAINT unique_products_code UNIQUE (code),
    CONSTRAINT check_products_code_length CHECK (char_length(code) BETWEEN 1 AND 50),
    CONSTRAINT check_products_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);

-- +goose Down
DROP TABLE IF EXISTS products;
