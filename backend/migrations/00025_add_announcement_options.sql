-- +goose Up
CREATE TABLE announcement_options (
  id    uuid NOT NULL DEFAULT uuidv7() PRIMARY KEY,
  field text NOT NULL,
  base  text NOT NULL,
  label text NOT NULL,
  CONSTRAINT check_announcement_options CHECK (
    (field = 'type' AND base IN ('gangguan', 'update'))
    OR (field = 'level' AND base IN ('partial', 'down'))),
  CONSTRAINT check_announcement_options_label CHECK (char_length(label) BETWEEN 1 AND 40)
);
CREATE UNIQUE INDEX unique_announcement_options_label ON announcement_options (field, lower(label));

ALTER TABLE announcements
  ADD COLUMN type_label  text NOT NULL DEFAULT '',
  ADD COLUMN level_label text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE announcements DROP COLUMN type_label, DROP COLUMN level_label;
DROP TABLE announcement_options;
