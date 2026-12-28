package notification

import (
	"context"
	"log/slog"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// NotificationItem harus punya urutan field yang sama dengan notificationdb.ListRow
// karena dikonversi langsung di handler.
type NotificationItem struct {
	ID           string    `json:"id"`
	TicketID     string    `json:"ticket_id"`
	TicketNumber string    `json:"ticket_number"`
	Title        string    `json:"title"`
	ProductName  string    `json:"product_name"`
	Priority     string    `json:"priority"`
	Kind         string    `json:"kind" enum:"new_ticket,reopened,client_reply"`
	IsRead       bool      `json:"is_read"`
	CreatedAt    time.Time `json:"created_at"`
}

type listInput struct {
	After string `query:"after" format:"uuid"`
}

type notificationListOutput struct {
	Body struct {
		Items      []NotificationItem `json:"items"`
		NextCursor string             `json:"next_cursor"`
		Unread     int64              `json:"unread"`
	}
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

// Register mendaftarkan rute notifikasi; login belum dipasang.
func Register(api huma.API, s *Service, logger *slog.Logger) {
	fail := func(err error) error {
		logger.Error("notification request failed", "error", err)
		return huma.Error500InternalServerError("internal error")
	}

	huma.Get(api, "/v1/notifications", func(ctx context.Context, in *listInput) (*notificationListOutput, error) {
		rows, next, unread, err := s.list(ctx, in.After)
		if err != nil {
			return nil, fail(err)
		}
		out := &notificationListOutput{}
		out.Body.NextCursor, out.Body.Unread = next, unread
		out.Body.Items = make([]NotificationItem, 0, len(rows))
		for _, r := range rows {
			out.Body.Items = append(out.Body.Items, NotificationItem(r))
		}
		return out, nil
	})

	huma.Patch(api, "/v1/notifications/{id}", func(ctx context.Context, in *idInput) (*struct{}, error) {
		if err := s.markRead(ctx, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Patch(api, "/v1/notifications/tickets/{id}", func(ctx context.Context, in *idInput) (*struct{}, error) {
		if err := s.markTicketRead(ctx, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Post(api, "/v1/notifications:readAll", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		if err := s.markAllRead(ctx); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})
}
