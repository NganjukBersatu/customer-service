package help

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

const notifPageSize = 50

type HelpNotification struct {
	ID           string    `json:"id"`
	TicketID     string    `json:"ticket_id"`
	TicketNumber string    `json:"ticket_number"`
	TicketTitle  string    `json:"ticket_title"`
	Kind         string    `json:"kind"`
	IsRead       bool      `json:"is_read"`
	CreatedAt    time.Time `json:"created_at"`
}

type HelpNotificationPage struct {
	Items      []HelpNotification `json:"items"`
	NextCursor string             `json:"next_cursor"`
	Unread     int                `json:"unread"`
}

type HelpUnread struct {
	Unread int `json:"unread"`
}

// Unread menghitung notifikasi yang belum dibaca milik satu pelapor.
func (s *Store) Unread(ctx context.Context, code string) (int, error) {
	var n int
	err := s.db.QueryRow(ctx,
		`SELECT count(*) FROM client_notifications n
		 JOIN products p ON p.id = n.product_id
		 WHERE p.code = $1 AND n.reporter_id = $2 AND n.read_at IS NULL`,
		code, reporterFrom(ctx).ID,
	).Scan(&n)
	return n, err
}

// Notifications mengambil satu halaman notifikasi, terbaru dulu.
func (s *Store) Notifications(ctx context.Context, code, after string) (HelpNotificationPage, error) {
	page := HelpNotificationPage{Items: []HelpNotification{}}

	rows, err := s.db.Query(ctx,
		`SELECT n.id::text, n.ticket_id::text, n.ticket_number, n.kind,
		        (n.read_at IS NOT NULL), n.created_at, t.title
		 FROM client_notifications n JOIN products p ON p.id = n.product_id
		 JOIN tickets t ON t.id = n.ticket_id
		 WHERE p.code = $1 AND n.reporter_id = $4 AND ($2::text = '' OR n.id < $2::text::uuid)
		 ORDER BY n.id DESC
		 LIMIT $3`, code, after, notifPageSize+1, reporterFrom(ctx).ID)
	if err != nil {
		return page, err
	}
	defer rows.Close()

	for rows.Next() {
		var n HelpNotification
				if err := rows.Scan(&n.ID, &n.TicketID, &n.TicketNumber, &n.Kind, &n.IsRead, &n.CreatedAt, &n.TicketTitle); err != nil {
			return page, err
		}
		page.Items = append(page.Items, n)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > notifPageSize {
		page.Items = page.Items[:notifPageSize]
		page.NextCursor = page.Items[notifPageSize-1].ID
	}

	page.Unread, err = s.Unread(ctx, code)
	return page, err
}

// MarkNotificationRead menandai satu notifikasi sudah dibaca. Aman dipanggil dua kali.
func (s *Store) MarkNotificationRead(ctx context.Context, code, id string) (int, error) {
	var got string
	err := s.db.QueryRow(ctx,
		`UPDATE client_notifications n SET read_at = now()
		 FROM products p
		 WHERE p.id = n.product_id AND p.code = $1 AND n.id = $2::uuid AND n.read_at IS NULL
		   AND n.reporter_id = $3
		 RETURNING n.id::text`, code, id, reporterFrom(ctx).ID,
	).Scan(&got)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	return s.Unread(ctx, code)
}

// MarkAllNotificationsRead menandai semua notifikasi milik satu pelapor sudah dibaca.
func (s *Store) MarkAllNotificationsRead(ctx context.Context, code string) error {
	var n int
	return s.db.QueryRow(ctx,
		`WITH u AS (
		   UPDATE client_notifications n SET read_at = now()
		   FROM products p
		   WHERE p.id = n.product_id AND p.code = $1 AND n.read_at IS NULL
		     AND n.reporter_id = $2
		   RETURNING 1
		 ) SELECT count(*) FROM u`, code, reporterFrom(ctx).ID,
	).Scan(&n)
}

type notifListInput struct {
	Code  string `path:"code"`
	After string `query:"after"`
}
type notifListOutput struct{ Body HelpNotificationPage }

type notifReadInput struct {
	Code string `path:"code"`
	ID   string `path:"id"`
}
type notifAllInput struct {
	Code string `path:"code"`
}
type notifUnreadOutput struct{ Body HelpUnread }

func (h *handler) registerNotifications(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "help-list-notifications", Method: http.MethodGet, Path: "/v1/help/{code}/notifications",
		Summary: "Daftar notifikasi klien", Tags: tags,
	}, h.listNotifications)

	huma.Register(api, huma.Operation{
		OperationID: "help-read-notification", Method: http.MethodPost, Path: "/v1/help/{code}/notifications/{id}/read",
		Summary: "Tandai satu notifikasi dibaca", Tags: tags,
	}, h.readNotification)

	huma.Register(api, huma.Operation{
		OperationID: "help-read-all-notifications", Method: http.MethodPost, Path: "/v1/help/{code}/notifications/read-all",
		Summary: "Tandai semua notifikasi dibaca", Tags: tags,
	}, h.readAllNotifications)
}

func (h *handler) listNotifications(ctx context.Context, in *notifListInput) (*notifListOutput, error) {
	if in.After != "" && !idPattern.MatchString(in.After) {
		return nil, huma.Error422UnprocessableEntity("Penanda halaman tidak valid.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	page, err := h.store.Notifications(ctx, in.Code, in.After)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &notifListOutput{Body: page}, nil
}

func (h *handler) readNotification(ctx context.Context, in *notifReadInput) (*notifUnreadOutput, error) {
	if !idPattern.MatchString(in.ID) {
		return nil, huma.Error404NotFound("Notifikasi tidak ditemukan.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	unread, err := h.store.MarkNotificationRead(ctx, in.Code, in.ID)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &notifUnreadOutput{Body: HelpUnread{Unread: unread}}, nil
}

func (h *handler) readAllNotifications(ctx context.Context, in *notifAllInput) (*notifUnreadOutput, error) {
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	if err := h.store.MarkAllNotificationsRead(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	return &notifUnreadOutput{Body: HelpUnread{Unread: 0}}, nil
}