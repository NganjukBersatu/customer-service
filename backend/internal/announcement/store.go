package announcement

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errNotFound        = errors.New("announcement not found")
	errProductNotFound = errors.New("product not found")
)

type Announcement struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Level      *string    `json:"level"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	TypeLabel  string     `json:"type_label"`
	LevelLabel string     `json:"level_label"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
}

type AdminAnnouncement struct {
	Announcement
	ProductName string `json:"product_name"` // kosong = semua produk
	FromTicket  bool   `json:"from_ticket"`
	Published   bool   `json:"published"`
}

type PublicProduct struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

const columns = `a.id::text, a.type, a.level, a.title, a.body, a.started_at, a.resolved_at, a.type_label, a.level_label`

// Public mencari produk lewat kode (seperti di /bantuan) atau namanya: "Iwak Geprek" = iwak-geprek.
func (s *Store) Public(ctx context.Context, key string) (PublicProduct, []Announcement, error) {
	p := PublicProduct{Slug: key}
	var id string
	err := s.db.QueryRow(ctx, `
SELECT id::text, name FROM products
WHERE is_active AND deleted_at IS NULL
  AND (lower(code) = lower($1)
       OR trim(both '-' from regexp_replace(lower(name), '[^a-z0-9]+', '-', 'g')) = lower($1))
ORDER BY (lower(code) = lower($1)) DESC
LIMIT 1`, key).Scan(&id, &p.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil, errProductNotFound
	}
	if err != nil {
		return p, nil, err
	}

	// Gangguan yang belum selesai selalu tampil, sisanya 31 hari terakhir.
	rows, err := s.db.Query(ctx, `
SELECT `+columns+` FROM announcements a
WHERE a.published_at IS NOT NULL
  AND (a.product_id = $1::uuid OR a.product_id IS NULL)
  AND ((a.type = 'gangguan' AND a.resolved_at IS NULL)
       OR COALESCE(a.resolved_at, a.started_at) > now() - interval '31 days')
ORDER BY a.started_at DESC, a.id DESC`, id)
	if err != nil {
		return p, nil, err
	}
	defer rows.Close()

	items := []Announcement{}
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Type, &a.Level, &a.Title, &a.Body, &a.StartedAt, &a.ResolvedAt, &a.TypeLabel, &a.LevelLabel); err != nil {
			return p, nil, err
		}
		items = append(items, a)
	}
	return p, items, rows.Err()
}

func (s *Store) List(ctx context.Context) ([]AdminAnnouncement, error) {
	rows, err := s.db.Query(ctx, `
SELECT `+columns+`, COALESCE(p.name, ''), a.ticket_id IS NOT NULL, a.published_at IS NOT NULL
FROM announcements a LEFT JOIN products p ON p.id = a.product_id
ORDER BY a.created_at DESC, a.id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []AdminAnnouncement{}
	for rows.Next() {
		var a AdminAnnouncement
		if err := rows.Scan(&a.ID, &a.Type, &a.Level, &a.Title, &a.Body, &a.StartedAt, &a.ResolvedAt, &a.TypeLabel, &a.LevelLabel,
			&a.ProductName, &a.FromTicket, &a.Published); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// Create langsung menerbitkan. productID kosong berarti semua produk.
func (s *Store) Create(ctx context.Context, productID, kind string, level *string, title, body, typeLabel, levelLabel string) error {
	tag, err := s.db.Exec(ctx, `
INSERT INTO announcements (product_id, type, level, title, body, published_at, type_label, level_label)
SELECT NULLIF($1, '')::uuid, $2, $3, $4, $5, now(), $6, $7
WHERE $1 = '' OR EXISTS (SELECT 1 FROM products WHERE id = NULLIF($1, '')::uuid AND deleted_at IS NULL)`,
		productID, kind, level, title, body, typeLabel, levelLabel)
	if err == nil && tag.RowsAffected() == 0 {
		return errProductNotFound
	}
	return err
}

// Update mengubah isi; tingkat hanya berlaku untuk gangguan.
func (s *Store) Update(ctx context.Context, id string, level *string, title, body, levelLabel string) error {
	return s.exec(ctx, `
UPDATE announcements
SET title = $2, body = $3,
    level_label = CASE WHEN type = 'gangguan' THEN $5 ELSE '' END,
    level = CASE WHEN type = 'gangguan' THEN COALESCE($4, level) END
WHERE id = $1::uuid`, id, title, body, level, levelLabel)
}

func (s *Store) Resolve(ctx context.Context, id string) error {
	return s.exec(ctx, `
UPDATE announcements SET resolved_at = now()
WHERE id = $1::uuid AND type = 'gangguan' AND resolved_at IS NULL`, id)
}

func (s *Store) Delete(ctx context.Context, id string) error {
	return s.exec(ctx, `DELETE FROM announcements WHERE id = $1::uuid`, id)
}

func (s *Store) exec(ctx context.Context, sql string, args ...any) error {
	tag, err := s.db.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return errNotFound
	}
	return err
}
