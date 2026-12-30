package ticket

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

const queryTimeout = 5 * time.Second

var (
	errNotFound      = errors.New("ticket not found")
	errReplyRequired = errors.New("reply required")
	errTitleRequired = errors.New("announcement title required")
	errStale         = errors.New("ticket changed")
	errClosed        = errors.New("ticket closed")
)

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) list(ctx context.Context, p ticketdb.ListTicketsParams) ([]ticketdb.ListTicketsRow, string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	limit := int(p.PageLimit)
	p.PageLimit++
	rows, err := ticketdb.New(s.pool).ListTickets(ctx, p)
	if err != nil {
		return nil, "", fmt.Errorf("list tickets: %w", err)
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[limit-1].ID
	}
	for i := range rows {
		rows[i].CreatedAt = rows[i].CreatedAt.UTC()
	}
	return rows, next, nil
}

func (s *Service) products(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return ticketdb.New(s.pool).ListProductNames(ctx)
}

func (s *Service) get(ctx context.Context, id string) (ticketdb.GetTicketRow, []ticketdb.ListRepliesRow, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	q := ticketdb.New(s.pool)

	row, err := q.GetTicket(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, nil, errNotFound
	}
	if err != nil {
		return row, nil, fmt.Errorf("get ticket: %w", err)
	}
	// Waktu pertama dibuka CS dicatat sekali, untuk mengukur waktu tanggap.
	if err := q.MarkOpened(ctx, id); err != nil {
		return row, nil, fmt.Errorf("mark opened: %w", err)
	}
	replies, err := q.ListReplies(ctx, id)
	if err != nil {
		return row, nil, fmt.Errorf("list replies: %w", err)
	}
	row.CreatedAt = row.CreatedAt.UTC()
	for i := range replies {
		replies[i].CreatedAt = replies[i].CreatedAt.UTC()
	}
	return row, replies, nil
}

// Announce adalah draf pengumuman publik; terbit setelah tiket ditutup.
type Announce struct {
	Level string `json:"level" enum:"partial,down"`
	Title string `json:"title" minLength:"1" maxLength:"150"`
	Body  string `json:"body" maxLength:"2000"`
}

const saveAnnouncement = `
INSERT INTO announcements (product_id, ticket_id, type, level, title, body, started_at, resolved_at)
SELECT product_id, id, 'gangguan', $2, $3, $4, created_at, resolved_at
FROM tickets WHERE id = $1::uuid
ON CONFLICT (ticket_id) DO UPDATE
SET level = EXCLUDED.level, title = EXCLUDED.title, body = EXCLUDED.body, resolved_at = EXCLUDED.resolved_at
WHERE announcements.published_at IS NULL`

func (s *Service) followUp(ctx context.Context, userID string, p ticketdb.UpdateTicketParams, announce *Announce) error {
	p.Reply = strings.TrimSpace(p.Reply)
	// Aduan yang sudah dibalas tidak lagi "Menunggu".
	if p.Reply != "" && (p.Status == "waiting" || p.Status == "reopened") {
		p.Status = "in_progress"
	}
	if (p.Status == "resolved" || p.Status == "rejected") && p.Reply == "" {
		return errReplyRequired
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := ticketdb.New(tx)

	n, err := q.UpdateTicket(ctx, p)
	if err != nil {
		return fmt.Errorf("update ticket: %w", err)
	}
	if n == 0 {
		row, err := q.GetTicket(ctx, p.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotFound
		}
		if err == nil && row.Status == "closed" {
			return errClosed
		}
		return errStale
	}
	if p.Reply != "" {
		n, err = q.CreateReply(ctx, ticketdb.CreateReplyParams{TicketID: p.ID, UserID: userID, Body: p.Reply})
		if err != nil {
			return fmt.Errorf("create reply: %w", err)
		}
		if n == 0 {
			return errors.New("create reply: no user in database")
		}
	}
	if err := followGroup(ctx, tx, userID, p.ID, p.Status, p.Reply); err != nil {
		return err
	}
	if announce != nil && p.Status == "resolved" {
		title := strings.TrimSpace(announce.Title)
		if title == "" {
			return errTitleRequired
		}
		if _, err := tx.Exec(ctx, saveAnnouncement, p.ID, announce.Level, title, strings.TrimSpace(announce.Body)); err != nil {
			return fmt.Errorf("save announcement: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
