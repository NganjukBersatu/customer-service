package ticket

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

var (
	errGroupProduct = errors.New("different product")
	errGroupInvalid = errors.New("ticket not groupable")
)

type groupInput struct {
	Body struct {
		IDs []string `json:"ids" minItems:"2" maxItems:"100"`
	}
}

type groupMember struct {
	ID           string `json:"id"`
	TicketNumber string `json:"ticket_number"`
	Title        string `json:"title"`
	ReporterName string `json:"reporter_name"`
}

type membersOutput struct {
	Body struct {
		Items []groupMember `json:"items"`
	}
}

type groupMark struct {
	TicketID string `json:"ticket_id"`
	Size     int    `json:"size"`
}

type marksOutput struct {
	Body struct {
		Items []groupMark `json:"items"`
	}
}

func registerGroup(api huma.API, s *Service, logger *slog.Logger) {
	fail := func(err error) error {
		switch {
		case errors.Is(err, errGroupProduct):
			return huma.NewError(http.StatusBadRequest, "Hanya aduan dari produk yang sama yang bisa dikelompokkan.")
		case errors.Is(err, errGroupInvalid):
			return huma.NewError(http.StatusBadRequest, "Aduan yang sudah ditutup atau ditolak tidak bisa dikelompokkan.")
		}
		logger.Error("ticket group failed", "error", err)
		return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
	}

	huma.Post(api, "/v1/tickets:group", func(ctx context.Context, in *groupInput) (*struct{}, error) {
		if err := s.group(ctx, in.Body.IDs); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Post(api, "/v1/tickets/{id}/ungroup", func(ctx context.Context, in *idInput) (*struct{}, error) {
		if err := s.ungroup(ctx, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	// Anggota lain dalam kelompok aduan ini.
	huma.Get(api, "/v1/tickets/{id}/group", func(ctx context.Context, in *idInput) (*membersOutput, error) {
		ctx, cancel := context.WithTimeout(ctx, queryTimeout)
		defer cancel()
		rows, err := s.pool.Query(ctx, `
SELECT id::text, ticket_number, title, COALESCE(reporter_name, '')::text
FROM tickets
WHERE group_id = (SELECT group_id FROM tickets WHERE id = $1::text::uuid)
  AND id <> $1::text::uuid AND deleted_at IS NULL
ORDER BY ticket_number`, in.ID)
		if err != nil {
			return nil, fail(err)
		}
		defer rows.Close()
		out := &membersOutput{}
		out.Body.Items = []groupMember{}
		for rows.Next() {
			var m groupMember
			if err := rows.Scan(&m.ID, &m.TicketNumber, &m.Title, &m.ReporterName); err != nil {
				return nil, fail(err)
			}
			out.Body.Items = append(out.Body.Items, m)
		}
		if err := rows.Err(); err != nil {
			return nil, fail(err)
		}
		return out, nil
	})

	// Penanda "Kelompok" untuk daftar aduan.
	huma.Get(api, "/v1/ticket-groups", func(ctx context.Context, _ *struct{}) (*marksOutput, error) {
		ctx, cancel := context.WithTimeout(ctx, queryTimeout)
		defer cancel()
		rows, err := s.pool.Query(ctx, `
SELECT id::text, (count(*) OVER (PARTITION BY group_id))::int
FROM tickets
WHERE group_id IS NOT NULL AND deleted_at IS NULL`)
		if err != nil {
			return nil, fail(err)
		}
		defer rows.Close()
		out := &marksOutput{}
		out.Body.Items = []groupMark{}
		for rows.Next() {
			var m groupMark
			if err := rows.Scan(&m.TicketID, &m.Size); err != nil {
				return nil, fail(err)
			}
			out.Body.Items = append(out.Body.Items, m)
		}
		if err := rows.Err(); err != nil {
			return nil, fail(err)
		}
		return out, nil
	})
}

func (s *Service) group(ctx context.Context, ids []string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var found, products, done int
	err = tx.QueryRow(ctx, `
SELECT count(*)::int, count(DISTINCT product_id)::int,
       (count(*) FILTER (WHERE status IN ('closed', 'rejected')))::int
FROM tickets WHERE id::text = ANY($1::text[]) AND deleted_at IS NULL`, ids).Scan(&found, &products, &done)
	if err != nil {
		return fmt.Errorf("check group: %w", err)
	}
	if found < 2 || done > 0 {
		return errGroupInvalid
	}
	if products != 1 {
		return errGroupProduct
	}

	// Pakai kelompok yang sudah ada bila ada; kelompok lain ikut digabung.
	var groupID string
	err = tx.QueryRow(ctx, `
SELECT group_id::text FROM tickets
WHERE id::text = ANY($1::text[]) AND group_id IS NOT NULL LIMIT 1`, ids).Scan(&groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&groupID)
	}
	if err != nil {
		return fmt.Errorf("group id: %w", err)
	}
	_, err = tx.Exec(ctx, `
UPDATE tickets SET group_id = $2::text::uuid
WHERE deleted_at IS NULL AND (id::text = ANY($1::text[]) OR group_id IN (
  SELECT group_id FROM tickets WHERE id::text = ANY($1::text[]) AND group_id IS NOT NULL))`, ids, groupID)
	if err != nil {
		return fmt.Errorf("set group: %w", err)
	}
	return tx.Commit(ctx)
}

func (s *Service) ungroup(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var groupID string
	err = tx.QueryRow(ctx, `SELECT COALESCE(group_id::text, '') FROM tickets WHERE id = $1::text::uuid`, id).Scan(&groupID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && groupID == "") {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get group: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE tickets SET group_id = NULL WHERE id = $1::text::uuid`, id); err != nil {
		return fmt.Errorf("ungroup: %w", err)
	}
	// Kelompok yang tinggal satu aduan dibubarkan.
	_, err = tx.Exec(ctx, `
UPDATE tickets SET group_id = NULL
WHERE group_id = $1::text::uuid
  AND (SELECT count(*) FROM tickets WHERE group_id = $1::text::uuid AND deleted_at IS NULL) < 2`, groupID)
	if err != nil {
		return fmt.Errorf("clear group: %w", err)
	}
	return tx.Commit(ctx)
}

// Meneruskan tanggapan dan status ke anggota kelompok yang belum ditutup atau ditolak.
func followGroup(ctx context.Context, tx pgx.Tx, userID, ticketID, status, reply string) error {
	rows, err := tx.Query(ctx, `
SELECT id::text FROM tickets
WHERE group_id = (SELECT group_id FROM tickets WHERE id = $1::text::uuid)
  AND id <> $1::text::uuid AND status NOT IN ('closed', 'rejected') AND deleted_at IS NULL
FOR UPDATE`, ticketID)
	if err != nil {
		return fmt.Errorf("group members: %w", err)
	}
	members, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("group members: %w", err)
	}
	if len(members) == 0 {
		return nil
	}
	// "Ditolak", "Menunggu", dan "Dibuka kembali" hanya berlaku untuk aduan yang dibuka.
	if status == "in_progress" || status == "resolved" {
		if _, err := tx.Exec(ctx, bulkUpdate, members, status); err != nil {
			return fmt.Errorf("group status: %w", err)
		}
	}
	if reply == "" || status == "rejected" {
		return nil
	}
	q := ticketdb.New(tx)
	for _, id := range members {
		if _, err := q.CreateReply(ctx, ticketdb.CreateReplyParams{TicketID: id, UserID: userID, Body: reply}); err != nil {
			return fmt.Errorf("group reply: %w", err)
		}
	}
	return nil
}
