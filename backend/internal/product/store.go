package product

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("product not found")
	ErrNameTaken = errors.New("product name taken")
)

type Product struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	TicketTotal int       `json:"ticket_total"`
	TicketOpen  int       `json:"ticket_open"`
	CreatedAt   time.Time `json:"created_at"`
}

// Connection dipakai halaman Bantuan di produk klien untuk memastikan sambungan.
type Connection struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type Store struct{ db *pgxpool.Pool }

func NewStore(db *pgxpool.Pool) *Store { return &Store{db: db} }

const selectProducts = `
SELECT p.id::text, p.code, p.name, p.is_active, p.created_at,
       count(t.id),
       count(t.id) FILTER (WHERE t.status IN ('waiting', 'in_progress'))
FROM products p
LEFT JOIN tickets t ON t.product_id = p.id AND t.deleted_at IS NULL
WHERE p.deleted_at IS NULL`

func scan(r pgx.Row) (Product, error) {
	var p Product
	err := r.Scan(&p.ID, &p.Code, &p.Name, &p.Active, &p.CreatedAt, &p.TicketTotal, &p.TicketOpen)
	return p, err
}

func (s *Store) List(ctx context.Context) ([]Product, error) {
	rows, err := s.db.Query(ctx, selectProducts+` GROUP BY p.id ORDER BY lower(p.name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Product, 0)
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (Product, error) {
	p, err := scan(s.db.QueryRow(ctx, selectProducts+` AND p.id = $1::uuid GROUP BY p.id`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (s *Store) Create(ctx context.Context, name string) (Product, error) {
	for range 5 { // ulangi bila kode acaknya kebetulan sudah dipakai
		code, err := makeCode(name)
		if err != nil {
			return Product{}, err
		}
		var id string
		err = s.db.QueryRow(ctx,
			`INSERT INTO products (code, name) VALUES ($1, $2) RETURNING id::text`,
			code, name).Scan(&id)
		if err == nil {
			return s.Get(ctx, id)
		}
		switch constraint(err) {
		case "unique_products_code":
			continue
		case "unique_products_name_lower":
			return Product{}, ErrNameTaken
		}
		return Product{}, err
	}
	return Product{}, errors.New("gagal membuat kode produk yang unik")
}

// Update mengubah nama dan/atau status sambungan. Nilai nil berarti tidak diubah.
func (s *Store) Update(ctx context.Context, id string, name *string, active *bool) (Product, error) {
	tag, err := s.db.Exec(ctx, `
UPDATE products
SET name = COALESCE($2::text, name),
    is_active = COALESCE($3::boolean, is_active),
    updated_at = now()
WHERE id = $1::uuid AND deleted_at IS NULL`, id, name, active)
	if err != nil {
		if constraint(err) == "unique_products_name_lower" {
			return Product{}, ErrNameTaken
		}
		return Product{}, err
	}
	if tag.RowsAffected() == 0 {
		return Product{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

func (s *Store) Connection(ctx context.Context, code string) (Connection, error) {
	var c Connection
	err := s.db.QueryRow(ctx,
		`SELECT code, name, is_active FROM products WHERE code = $1 AND deleted_at IS NULL`,
		strings.ToUpper(strings.TrimSpace(code))).Scan(&c.Code, &c.Name, &c.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return Connection{}, ErrNotFound
	}
	return c, err
}

// constraint mengembalikan nama aturan unik yang dilanggar (kalau ada).
func constraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName
	}
	return ""
}

// Kode produk: sampai 5 huruf/angka pertama dari nama + 3 karakter acak, mis. FOMO-3QX.
const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func makeCode(name string) (string, error) {
	prefix := make([]byte, 0, 5)
	for _, r := range strings.ToUpper(name) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			prefix = append(prefix, byte(r))
			if len(prefix) == 5 {
				break
			}
		}
	}
	if len(prefix) == 0 {
		prefix = append(prefix, "PROD"...)
	}

	buf := make([]byte, 3)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	suffix := make([]byte, 3)
	for i, b := range buf {
		suffix[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(prefix) + "-" + string(suffix), nil
}