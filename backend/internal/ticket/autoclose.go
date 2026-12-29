package ticket

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/shared"
	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

// RunAutoClose menutup aduan yang sudah Selesai selama 3 hari.
func (s *Service) RunAutoClose(ctx context.Context, logger *slog.Logger) {
	for {
		wait, err := s.closeDue(ctx)
		if err != nil {
			logger.Error("auto close failed", "error", err)
			wait = time.Minute
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s *Service) closeDue(ctx context.Context) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	q := ticketdb.New(s.pool)

	if _, err := q.CloseDueTickets(ctx); err != nil {
		return 0, err
	}
	seconds, err := q.SecondsToNextClose(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return shared.AutoCloseAfter, nil
	}
	if err != nil {
		return 0, err
	}
	return time.Duration(seconds * float64(time.Second)), nil
}
