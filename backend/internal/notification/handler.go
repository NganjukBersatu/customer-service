package notification

import (
	"context"
	"log/slog"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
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
		return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
	}

	huma.Get(api, "/v1/notifications", func(ctx context.Context, in *listInput) (*notificationListOutput, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		rows, next, unread, err := s.list(ctx, user.ID, in.After)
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
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		if err := s.markRead(ctx, user.ID, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Patch(api, "/v1/notifications/tickets/{id}", func(ctx context.Context, in *idInput) (*struct{}, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		if err := s.markTicketRead(ctx, user.ID, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Post(api, "/v1/notifications:readAll", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		if err := s.markAllRead(ctx, user.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})
}
