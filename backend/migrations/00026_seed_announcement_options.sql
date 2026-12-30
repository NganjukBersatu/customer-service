-- +goose Up
INSERT INTO announcement_options (field, base, label) VALUES
  ('type', 'gangguan', 'Gangguan'),
  ('type', 'update', 'Update'),
  ('level', 'partial', 'Terganggu sebagian'),
  ('level', 'down', 'Mati total')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM announcement_options
WHERE label IN ('Gangguan', 'Update', 'Terganggu sebagian', 'Mati total');
