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

func (s *Service) followUp(ctx context.Context, p ticketdb.UpdateTicketParams) error {
	p.Reply = strings.TrimSpace(p.Reply)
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
		return errNotFound
	}
	if p.Reply != "" {
		n, err = q.CreateReply(ctx, ticketdb.CreateReplyParams{TicketID: p.ID, Body: p.Reply})
		if err != nil {
			return fmt.Errorf("create reply: %w", err)
		}
		if n == 0 {
			return errors.New("create reply: no user in database")
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
