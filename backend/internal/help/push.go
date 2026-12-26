package help

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

// Hanya layanan push resmi browser yang boleh dihubungi server.
func allowedPushEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	h := u.Hostname()
	return h == "fcm.googleapis.com" || h == "web.push.apple.com" ||
		strings.HasSuffix(h, ".push.services.mozilla.com") ||
		strings.HasSuffix(h, ".notify.windows.com")
}

type PushKeys struct{ Public, Private, Subject string }

type pushRow struct {
	ProductID, Code, Name, TicketID, TicketNumber, Kind, ReporterID string
}

type pushSub struct{ Endpoint, P256dh, Auth string }

const savePush = `
INSERT INTO client_push_subscriptions (product_id, endpoint, p256dh_key, auth_key, reporter_id)
SELECT p.id, $2::text, $3::text, $4::text, $5::text
FROM products p
WHERE p.code = $1 AND p.is_active AND p.deleted_at IS NULL
ON CONFLICT (product_id, endpoint) DO UPDATE
SET reporter_id = excluded.reporter_id, p256dh_key = excluded.p256dh_key, auth_key = excluded.auth_key, updated_at = now()
RETURNING id::text`

// SavePushSubscription menyimpan perangkat klien untuk satu pelapor.
func (s *Store) SavePushSubscription(ctx context.Context, code, endpoint, p256dh, auth string) error {
	var id string
	err := s.db.QueryRow(ctx, savePush, code, endpoint, p256dh, auth, reporterFrom(ctx).ID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return errProductNotFound
	}
	return err
}

// claimPush mengambil notifikasi yang belum dikirim dan langsung menandainya,
// supaya tidak terkirim dua kali.
func (s *Store) claimPush(ctx context.Context) ([]pushRow, error) {
	rows, err := s.db.Query(ctx,
		`UPDATE client_notifications n SET pushed_at = now()
		 FROM products p
		 WHERE p.id = n.product_id AND n.pushed_at IS NULL
		 RETURNING n.product_id::text, p.code, p.name, n.ticket_id::text, n.ticket_number, n.kind, COALESCE(n.reporter_id, '')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []pushRow
	for rows.Next() {
		var r pushRow
		if err := rows.Scan(&r.ProductID, &r.Code, &r.Name, &r.TicketID, &r.TicketNumber, &r.Kind, &r.ReporterID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) pushSubs(ctx context.Context, productID, reporterID string) ([]pushSub, error) {
	rows, err := s.db.Query(ctx,
		`SELECT endpoint, p256dh_key, auth_key FROM client_push_subscriptions
		 WHERE product_id = $1::uuid AND reporter_id = $2`, productID, reporterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []pushSub
	for rows.Next() {
		var p pushSub
		if err := rows.Scan(&p.Endpoint, &p.P256dh, &p.Auth); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) deletePushSub(ctx context.Context, productID, endpoint string) error {
	var n int
	return s.db.QueryRow(ctx,
		`WITH d AS (
		   DELETE FROM client_push_subscriptions
		   WHERE product_id = $1::uuid AND endpoint = $2 RETURNING 1
		 ) SELECT count(*) FROM d`, productID, endpoint,
	).Scan(&n)
}

type pushSubInput struct {
	Code string `path:"code"`
	Body struct {
		Endpoint string `json:"endpoint" maxLength:"2048" pattern:"^https://"`
		P256dh   string `json:"p256dh" minLength:"1" maxLength:"255"`
		Auth     string `json:"auth" minLength:"1" maxLength:"255"`
	}
}

func (h *handler) registerPush(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "help-save-push", Method: http.MethodPost, Path: "/v1/help/{code}/push/subscriptions",
		Summary: "Klien mengaktifkan popup notifikasi", Tags: tags,
	}, h.savePushSubscription)
}

func (h *handler) savePushSubscription(ctx context.Context, in *pushSubInput) (*struct{}, error) {
	if !allowedPushEndpoint(in.Body.Endpoint) {
		return nil, huma.Error422UnprocessableEntity("Alamat notifikasi tidak didukung.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	if err := h.store.SavePushSubscription(ctx, in.Code, in.Body.Endpoint, in.Body.P256dh, in.Body.Auth); err != nil {
		return nil, h.fail(ctx, err)
	}
	return nil, nil
}

var pushTitles = map[string]string{
	"reply":    "CS membalas aduan Anda",
	"resolved": "Aduan ditandai selesai, mohon konfirmasi",
	"rejected": "Aduan ditolak",
	"closed":   "Aduan ditutup otomatis",
}

// RunClientPush mengirim notifikasi klien yang baru, tiap 5 detik.
func (s *Store) RunClientPush(ctx context.Context, keys PushKeys, logger *slog.Logger) {
	if keys.Public == "" {
		logger.Info("client web push disabled")
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.pushClients(ctx, keys, logger); err != nil {
				logger.Error("client push failed", "error", err)
			}
		}
	}
}

func (s *Store) pushClients(ctx context.Context, keys PushKeys, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	rows, err := s.claimPush(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		// Jangan ikuti pengalihan ke alamat lain.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	subsByOwner := map[string][]pushSub{}

	for _, n := range rows {
		owner := n.ProductID + "/" + n.ReporterID
		subs, ok := subsByOwner[owner]
		if !ok {
			if subs, err = s.pushSubs(ctx, n.ProductID, n.ReporterID); err != nil {
				return err
			}
			subsByOwner[owner] = subs
		}

		message, err := json.Marshal(map[string]string{
			"title": pushTitles[n.Kind],
			"body":  n.TicketNumber + ", " + n.Name,
			"url":   "/bantuan/" + url.PathEscape(n.Code) + "/daftar/" + n.TicketID,
		})
		if err != nil {
			return err
		}

		for _, sub := range subs {
			if !allowedPushEndpoint(sub.Endpoint) {
				continue
			}
			res, err := webpush.SendNotificationWithContext(ctx, message,
				&webpush.Subscription{
					Endpoint: sub.Endpoint,
					Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
				},
				&webpush.Options{
					HTTPClient:      client,
					Subscriber:      keys.Subject,
					VAPIDPublicKey:  keys.Public,
					VAPIDPrivateKey: keys.Private,
					TTL:             3600,
				})
			if err != nil {
				logger.Error("send client push failed", "error", err)
				continue
			}
			res.Body.Close()

			switch {
			case res.StatusCode == http.StatusGone || res.StatusCode == http.StatusNotFound:
				if err := s.deletePushSub(ctx, n.ProductID, sub.Endpoint); err != nil {
					logger.Error("delete client subscription failed", "error", err)
				}
			case res.StatusCode >= 300:
				logger.Error("client push rejected", "status", res.StatusCode)
			}
		}
	}
	return nil
}