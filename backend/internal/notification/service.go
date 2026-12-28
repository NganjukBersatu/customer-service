package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/NganjukBersatu/customer-service/backend/internal/notification/notificationdb"
)

const (
	pageSize     = 50
	queryTimeout = 5 * time.Second
)

type Service struct{ q *notificationdb.Queries }

func NewService(pool *pgxpool.Pool) *Service { return &Service{q: notificationdb.New(pool)} }

func (s *Service) list(ctx context.Context, after string) ([]notificationdb.ListRow, string, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := s.q.List(ctx, after)
	if err != nil {
		return nil, "", 0, fmt.Errorf("list notifications: %w", err)
	}
	unread, err := s.q.CountUnread(ctx)
	if err != nil {
		return nil, "", 0, fmt.Errorf("count unread: %w", err)
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		next = rows[pageSize-1].ID
	}
	return rows, next, unread, nil
}

func (s *Service) markRead(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.q.MarkRead(ctx, id)
}

func (s *Service) markAllRead(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.q.MarkAllRead(ctx)
}

func (s *Service) markTicketRead(ctx context.Context, ticketID string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.q.MarkTicketRead(ctx, ticketID)
}
