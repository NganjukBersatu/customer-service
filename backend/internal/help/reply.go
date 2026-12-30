package help

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

// Cek pemilik dan status, lalu simpan balasan, dalam satu perintah SQL.
const followUpTicket = `
WITH target AS (
	UPDATE tickets t
	SET updated_at = now()
	FROM products p
	WHERE t.id = $1::uuid AND p.id = t.product_id AND p.code = $2
	  AND t.status IN ('waiting', 'in_progress', 'reopened') AND t.deleted_at IS NULL
	  AND t.reporter_id = $4::text
	RETURNING t.id
)
INSERT INTO replies (ticket_id, author, body, is_follow_up)
SELECT id, 'client', $3::text, true FROM target
RETURNING id::text`

// FollowUp menyimpan balasan pelapor tanpa mengubah status aduan.
func (s *Store) FollowUp(ctx context.Context, code, id, body string) (string, error) {
	var replyID string
	err := s.db.QueryRow(ctx, followUpTicket, id, code, body, reporterFrom(ctx).ID).Scan(&replyID)
	if !errors.Is(err, pgx.ErrNoRows) {
		return replyID, err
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
		return "", huma.Error409Conflict("Aduan sudah ditandai selesai. Pakai tombol Belum selesai.")
	}
}

type replyInput struct {
	Code string `path:"code"`
	ID   string `path:"id"`
	Body struct {
		Body string `json:"body"`
	}
}

type HelpReplyCreated struct {
	ID string `json:"id"`
}

type replyOutput struct{ Body HelpReplyCreated }

func (h *handler) registerReply(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "help-reply-ticket", Method: http.MethodPost, Path: "/v1/help/{code}/tickets/{id}/replies",
		Summary: "Klien membalas aduan", Tags: tags, DefaultStatus: http.StatusCreated,
	}, h.replyTicket)
}

func (h *handler) replyTicket(ctx context.Context, in *replyInput) (*replyOutput, error) {
	if !idPattern.MatchString(in.ID) {
		return nil, h.fail(ctx, errTicketNotFound)
	}
	body := strings.TrimSpace(in.Body.Body)
	if body == "" || utf8.RuneCountInString(body) > descriptionMax {
		return nil, huma.Error422UnprocessableEntity("Tulis balasan, maksimal 1.000 karakter.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	id, err := h.store.FollowUp(ctx, in.Code, in.ID, body)
	var status huma.StatusError
	if errors.As(err, &status) {
		return nil, status
	}
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &replyOutput{Body: HelpReplyCreated{ID: id}}, nil
}
