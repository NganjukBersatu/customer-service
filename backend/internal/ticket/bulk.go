package ticket

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

type bulkStatusInput struct {
	Body struct {
		IDs    []string `json:"ids" minItems:"1" maxItems:"100"`
		Status string   `json:"status" enum:"in_progress,resolved"`
		Reply  string   `json:"reply,omitempty" maxLength:"5000"`
	}
}

type bulkStatusOutput struct {
	Body struct {
		Updated int `json:"updated"`
	}
}

// Aduan yang ditutup, ditolak, atau sudah berstatus sama dilewati.
const bulkUpdate = `
UPDATE tickets SET
  status = $2::text,
  started_at = CASE WHEN $2::text = 'in_progress' THEN COALESCE(started_at, now()) ELSE started_at END,
  resolved_at = CASE WHEN $2::text = 'resolved' THEN COALESCE(resolved_at, now()) END,
  updated_at = now()
WHERE id::text = ANY($1::text[])
  AND status NOT IN ('closed', 'rejected') AND status <> $2::text AND deleted_at IS NULL
RETURNING id::text`

func registerBulk(api huma.API, s *Service, logger *slog.Logger) {
	registerGroup(api, s, logger)

	huma.Post(api, "/v1/tickets:bulkStatus", func(ctx context.Context, in *bulkStatusInput) (*bulkStatusOutput, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		reply := strings.TrimSpace(in.Body.Reply)
		if in.Body.Status == "resolved" && reply == "" {
			return nil, huma.NewError(http.StatusBadRequest, "Tulis tanggapan dulu.")
		}
		n, err := s.bulkStatus(ctx, user.ID, in.Body.IDs, in.Body.Status, reply)
		if err != nil {
			logger.Error("bulk status failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}
		out := &bulkStatusOutput{}
		out.Body.Updated = n
		return out, nil
	})
}

// Semua berhasil atau tidak sama sekali.
func (s *Service) bulkStatus(ctx context.Context, userID string, ids []string, status, reply string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Anggota kelompok dari aduan terpilih ikut diubah.
	extra, err := tx.Query(ctx, `
SELECT id::text FROM tickets
WHERE id::text = ANY($1::text[]) OR group_id IN (
  SELECT group_id FROM tickets WHERE id::text = ANY($1::text[]) AND group_id IS NOT NULL)`, ids)
	if err != nil {
		return 0, fmt.Errorf("expand group: %w", err)
	}
	ids, err = pgx.CollectRows(extra, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("expand group: %w", err)
	}

	rows, err := tx.Query(ctx, bulkUpdate, ids, status)
	if err != nil {
		return 0, fmt.Errorf("bulk update: %w", err)
	}
	var updated []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan: %w", err)
		}
		updated = append(updated, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("bulk update: %w", err)
	}

	if reply != "" {
		q := ticketdb.New(tx)
		for _, id := range updated {
			n, err := q.CreateReply(ctx, ticketdb.CreateReplyParams{TicketID: id, UserID: userID, Body: reply})
			if err != nil {
				return 0, fmt.Errorf("create reply: %w", err)
			}
			if n == 0 {
				return 0, fmt.Errorf("create reply: user not found")
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(updated), nil
}
