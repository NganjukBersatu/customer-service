-- +goose Up
-- Produk contoh dari migrasi 00003 tidak boleh aktif di pemasangan baru.
-- Yang sudah dipakai (punya aduan atau sudah disambungkan) dibiarkan.
UPDATE products p
SET is_active = false, updated_at = now()
WHERE p.code IN ('attendance', 'pos', 'web')
  AND p.is_active
  AND p.client_secret IS NULL
  AND NOT EXISTS (SELECT 1 FROM tickets t WHERE t.product_id = p.id);

-- +goose Down
UPDATE products p
SET is_active = true, updated_at = now()
WHERE p.code IN ('attendance', 'pos', 'web')
  AND p.client_secret IS NULL
  AND NOT EXISTS (SELECT 1 FROM tickets t WHERE t.product_id = p.id);
