package help

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/shared"
)

const (
	maxInitialImages  = 5
	maxImagesPerReply = 2
	maxImagesTotal    = 10
)

var (
	errProductNotFound = errors.New("produk tidak ditemukan")
	errProductInactive = errors.New("produk tidak menerima aduan baru")
	errTicketNotFound  = errors.New("aduan tidak ditemukan")
	errTicketNotFixed  = errors.New("aduan belum ditandai diperbaiki")
	errTicketClosed    = errors.New("aduan sudah ditutup")
	errTooManyFiles    = errors.New("lampiran melebihi batas")
	errCannotReopen    = errors.New("aduan tidak bisa dibuka kembali")
	errKeyReused       = errors.New("kunci kirim dipakai untuk isi berbeda")
)

// DB adalah bagian dari *pgxpool.Pool yang dipakai paket ini.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Store struct{ db DB }

func NewStore(db DB) *Store { return &Store{db: db} }

type HelpProduct struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// false: CS menonaktifkan aduan baru untuk produk ini.
	Active bool `json:"active"`
}

type HelpTicket struct {
	ID          string     `json:"id"`
	Number      string     `json:"ticket_number"`
	Title       string     `json:"title"`
	Category    string     `json:"category"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	FixedAt     *time.Time `json:"fixed_at,omitempty"`
	AutoCloseAt *time.Time `json:"auto_close_at,omitempty"`
}

type HelpCreated struct {
	ID     string `json:"id"`
	Number string `json:"ticket_number"`
}

type newTicket struct {
	Code, Key, Category, Title, Description, Priority string
}

type listParams struct {
	Code, Status, Query string
	Page, PerPage       int
	History             bool
}

const ticketColumns = `t.id::text, t.ticket_number, t.title, t.category, t.priority,
		t.status, t.created_at, t.resolved_at`

func scanTicket(row pgx.Row) (HelpTicket, error) {
	var t HelpTicket
	err := row.Scan(&t.ID, &t.Number, &t.Title, &t.Category, &t.Priority,
		&t.Status, &t.CreatedAt, &t.FixedAt)
	if err != nil {
		return HelpTicket{}, err
	}
	if t.Status == "resolved" && t.FixedAt != nil {
		at := t.FixedAt.Add(shared.AutoCloseAfter)
		t.AutoCloseAt = &at
	}
	return t, nil
}

// Product mencari produk aktif berdasarkan kode di tautan Bantuan.
func (s *Store) Product(ctx context.Context, code string) (HelpProduct, error) {
	var p HelpProduct
	err := s.db.QueryRow(ctx,
		`SELECT code, name, is_active FROM products
		 WHERE code = $1 AND deleted_at IS NULL`, code,
	).Scan(&p.Code, &p.Name, &p.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return HelpProduct{}, errProductNotFound
	}
	return p, err
}

const insertTicket = `
INSERT INTO tickets (ticket_number, idempotency_key, product_id, category, title, description, priority, reporter_id, reporter_name)
SELECT 'ADU-' || to_char(now() AT TIME ZONE 'Asia/Jakarta', 'YYYY') || '-'
           || lpad(nextval('ticket_number_seq')::text, 6, '0'),
       $2::text, p.id, $3::text, $4::text, $5::text, $6::text, $7::text, NULLIF($8::text, '')
FROM products p
WHERE p.code = $1 AND p.is_active AND p.deleted_at IS NULL
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING id::text, ticket_number`

// Create membuat aduan baru. Kunci dan isi yang sama mengembalikan aduan yang sama.
// Kunci sama dengan isi berbeda, atau milik orang lain, ditolak.
func (s *Store) Create(ctx context.Context, n newTicket) (HelpCreated, error) {
	var c HelpCreated
	r := reporterFrom(ctx)
	err := s.db.QueryRow(ctx, insertTicket,
		n.Code, n.Key, n.Category, n.Title, n.Description, n.Priority, r.ID, r.Name,
	).Scan(&c.ID, &c.Number)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.db.QueryRow(ctx,
			`SELECT t.id::text, t.ticket_number
			 FROM tickets t JOIN products p ON p.id = t.product_id
			 WHERE t.idempotency_key = $1 AND p.code = $2 AND t.reporter_id = $3
			   AND t.category = $4 AND t.title = $5 AND t.description = $6 AND t.priority = $7`,
			n.Key, n.Code, r.ID, n.Category, n.Title, n.Description, n.Priority,
		).Scan(&c.ID, &c.Number)
		if errors.Is(err, pgx.ErrNoRows) {
			var active bool
			if err := s.db.QueryRow(ctx, `SELECT is_active FROM products WHERE code = $1`, n.Code).Scan(&active); err == nil && !active {
				return HelpCreated{}, errProductInactive
			}
			return HelpCreated{}, errKeyReused
		}
	}
	return c, err
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// List mengambil aduan satu produk, terbaru dulu.
// History true: hanya closed dan rejected. False: yang masih aktif.
func (s *Store) List(ctx context.Context, p listParams) ([]HelpTicket, int, error) {
	like := ""
	if p.Query != "" {
		like = "%" + likeEscaper.Replace(p.Query) + "%"
	}
	const from = `FROM tickets t JOIN products p ON p.id = t.product_id
		WHERE p.code = $1 AND t.deleted_at IS NULL AND t.reporter_id = $5::text
		AND ($2::text = '' OR t.status = $2::text)
		AND ($3::text = '' OR t.title ILIKE $3::text OR t.ticket_number ILIKE $3::text)
		AND (t.status IN ('closed', 'rejected')) = $4::boolean`

	var total int
	if err := s.db.QueryRow(ctx, `SELECT count(*) `+from, p.Code, p.Status, like, p.History, reporterFrom(ctx).ID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(ctx,
		`SELECT `+ticketColumns+` `+from+`
		ORDER BY (t.status = 'resolved') DESC,
		   GREATEST(t.updated_at, (SELECT max(r.created_at) FROM replies r WHERE r.ticket_id = t.id)) DESC,
		   t.id DESC LIMIT $6 OFFSET $7`,
		p.Code, p.Status, like, p.History, reporterFrom(ctx).ID, p.PerPage, (p.Page-1)*p.PerPage)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []HelpTicket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	return items, total, rows.Err()
}

// Close menutup aduan atas nama klien. Hanya aduan berstatus resolved yang bisa ditutup.
func (s *Store) Close(ctx context.Context, code, id string) (HelpTicket, error) {
	t, err := scanTicket(s.db.QueryRow(ctx,
		`UPDATE tickets t
		 SET status = 'closed', closed_at = now(), updated_at = now()
		 FROM products p
		 WHERE t.id = $1::uuid AND p.id = t.product_id AND p.code = $2
		   	 AND t.status = 'resolved' AND t.deleted_at IS NULL AND t.reporter_id = $3
		 RETURNING `+ticketColumns, id, code, reporterFrom(ctx).ID))
	if !errors.Is(err, pgx.ErrNoRows) {
		return t, err
	}

	// Tidak ada yang berubah: cari tahu sebabnya supaya pesannya tepat.
	var status string
	err = s.db.QueryRow(ctx,
		`SELECT t.status FROM tickets t JOIN products p ON p.id = t.product_id
		WHERE t.id = $1::uuid AND p.code = $2 AND t.deleted_at IS NULL AND t.reporter_id = $3`,
		id, code, reporterFrom(ctx).ID,
	).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return HelpTicket{}, errTicketNotFound
	case err != nil:
		return HelpTicket{}, err
	case status == "closed" || status == "rejected":
		return HelpTicket{}, errTicketClosed
	default:
		return HelpTicket{}, errTicketNotFixed
	}
}

const insertAttachment = `
INSERT INTO attachments (ticket_id, storage_key, content_type, size_bytes, reply_id)
SELECT t.id, $3::text, $4::text, $5::integer, NULLIF($6::text, '')::uuid
FROM tickets t JOIN products p ON p.id = t.product_id
WHERE t.id = $1::uuid AND p.code = $2 AND t.status NOT IN ('closed', 'rejected') AND t.deleted_at IS NULL AND t.reporter_id = $9::text
  AND ($6::text = '' OR EXISTS (
       SELECT 1 FROM replies r
       WHERE r.id = NULLIF($6::text, '')::uuid AND r.ticket_id = t.id
         AND r.author = 'client' AND r.deleted_at IS NULL))
  AND (SELECT count(*) FROM attachments a
       WHERE a.ticket_id = t.id AND a.deleted_at IS NULL) < $7::bigint
  AND (SELECT count(*) FROM attachments a
       WHERE a.ticket_id = t.id AND a.deleted_at IS NULL
         AND a.reply_id IS NOT DISTINCT FROM NULLIF($6::text, '')::uuid) < $8::bigint
RETURNING id::text`

// AddAttachment mencatat satu gambar, untuk aduan awal atau untuk satu alasan klien.
func (s *Store) AddAttachment(ctx context.Context, code, id, replyID, key, contentType string, size int) (string, error) {
	limit := maxInitialImages
	if replyID != "" {
		limit = maxImagesPerReply
	}

	var attachmentID string
	err := s.db.QueryRow(ctx, insertAttachment,
		id, code, key, contentType, size, replyID, maxImagesTotal, limit, reporterFrom(ctx).ID,
	).Scan(&attachmentID)
	if !errors.Is(err, pgx.ErrNoRows) {
		return attachmentID, err
	}

	var status string
	err = s.db.QueryRow(ctx,
		`SELECT t.status FROM tickets t JOIN products p ON p.id = t.product_id
		WHERE t.id = $1::uuid AND p.code = $2 AND t.deleted_at IS NULL AND t.reporter_id = $3`,
		id, code, reporterFrom(ctx).ID,
	).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", errTicketNotFound
	case err != nil:
		return "", err
	case status == "closed" || status == "rejected":
		return "", errTicketClosed
	default:
		return "", errTooManyFiles
	}
}

// Ubah status dan simpan alasan klien dalam satu perintah SQL:
// dua-duanya berhasil, atau dua-duanya batal.
const reopenTicket = `
WITH reopened AS (
	UPDATE tickets t
	SET status = 'reopened', resolved_at = NULL, updated_at = now()
	FROM products p
	WHERE t.id = $1::uuid AND p.id = t.product_id AND p.code = $2
	  AND t.status = 'resolved' AND t.deleted_at IS NULL AND t.reporter_id = $4::text
	RETURNING t.id
)
INSERT INTO replies (ticket_id, author, body)
SELECT id, 'client', $3::text FROM reopened
RETURNING ticket_id::text`

// Reopen mengubah aduan resolved menjadi reopened, menunggu diproses CS.
func (s *Store) Reopen(ctx context.Context, code, id, reason string) error {
	var ticketID string
	err := s.db.QueryRow(ctx, reopenTicket, id, code, reason, reporterFrom(ctx).ID).Scan(&ticketID)
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	// Tidak ada yang berubah: cari tahu sebabnya.
	var status string
	err = s.db.QueryRow(ctx,
		`SELECT t.status FROM tickets t JOIN products p ON p.id = t.product_id
		WHERE t.id = $1::uuid AND p.code = $2 AND t.deleted_at IS NULL AND t.reporter_id = $3`,
		id, code, reporterFrom(ctx).ID,
	).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return errTicketNotFound
	case err != nil:
		return err
	case status == "closed" || status == "rejected":
		return errTicketClosed
	default:
		return errCannotReopen
	}
}
