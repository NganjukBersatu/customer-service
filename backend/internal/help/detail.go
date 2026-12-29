package help

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type HelpReply struct {
	ID         string    `json:"id"`
	Author     string    `json:"author"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	IsFollowUp bool      `json:"is_follow_up"`
}

type HelpTicketDetail struct {
	HelpTicket
	Description string      `json:"description"`
	Replies     []HelpReply `json:"replies"`
	Attachments []HelpImage `json:"attachments"`
}

type detailOutput struct{ Body HelpTicketDetail }

// Detail mengambil satu aduan beserta balasan dan gambarnya, hanya untuk produk yang sesuai.
func (s *Store) Detail(ctx context.Context, code, id string) (HelpTicketDetail, error) {
	d := HelpTicketDetail{Replies: []HelpReply{}, Attachments: []HelpImage{}}

	t, err := scanTicket(s.db.QueryRow(ctx,
		`SELECT `+ticketColumns+`
		 FROM tickets t JOIN products p ON p.id = t.product_id
		 WHERE t.id = $1::uuid AND p.code = $2 AND t.deleted_at IS NULL AND t.reporter_id = $3`,
		id, code, reporterFrom(ctx).ID))
	if errors.Is(err, pgx.ErrNoRows) {
		return d, errTicketNotFound
	}
	if err != nil {
		return d, err
	}
	d.HelpTicket = t

	if err := s.db.QueryRow(ctx,
		`SELECT description FROM tickets WHERE id = $1::uuid`, id,
	).Scan(&d.Description); err != nil {
		return d, err
	}

	if d.Attachments, err = s.images(ctx, id); err != nil {
		return d, err
	}

	rows, err := s.db.Query(ctx,
		`SELECT id::text, author, body, created_at, is_follow_up FROM replies
		 WHERE ticket_id = $1::uuid AND deleted_at IS NULL
		 ORDER BY created_at, id`, id)
	if err != nil {
		return d, err
	}
	defer rows.Close()

	for rows.Next() {
		var r HelpReply
		if err := rows.Scan(&r.ID, &r.Author, &r.Body, &r.CreatedAt, &r.IsFollowUp); err != nil {
			return d, err
		}
		d.Replies = append(d.Replies, r)
	}
	return d, rows.Err()
}

func (h *handler) getTicket(ctx context.Context, in *closeInput) (*detailOutput, error) {
	if !idPattern.MatchString(in.ID) {
		return nil, h.fail(ctx, errTicketNotFound)
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	d, err := h.store.Detail(ctx, in.Code, in.ID)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &detailOutput{Body: d}, nil
}
