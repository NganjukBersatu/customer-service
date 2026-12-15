-- +goose Up
INSERT INTO products (code, name) VALUES
    ('attendance', 'Absensi Kantor'),
    ('pos', 'POS Kasir'),
    ('web', 'Web')
ON CONFLICT (code) DO NOTHING;

-- +goose Down
DELETE FROM products WHERE code IN ('attendance', 'pos', 'web');
