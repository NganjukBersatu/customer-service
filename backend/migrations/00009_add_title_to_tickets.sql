-- +goose Up
ALTER TABLE tickets ADD COLUMN IF NOT EXISTS title text NOT NULL;
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS check_tickets_title_length;
ALTER TABLE tickets ADD CONSTRAINT check_tickets_title_length CHECK (char_length(title) BETWEEN 1 AND 150);

-- +goose Down
ALTER TABLE tickets DROP COLUMN IF EXISTS title;