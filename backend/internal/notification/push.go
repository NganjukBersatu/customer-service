package notification

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
	"github.com/NganjukBersatu/customer-service/backend/internal/notification/notificationdb"
	"github.com/NganjukBersatu/customer-service/backend/internal/pushurl"
	"github.com/NganjukBersatu/customer-service/backend/internal/shared"
)

type PushKeys = shared.PushKeys

type vapidKeyOutput struct {
	Body struct {
		PublicKey string `json:"public_key"`
	}
}

type subscribeInput struct {
	Body struct {
		Endpoint string `json:"endpoint" maxLength:"2048" pattern:"^https://"`
		P256dh   string `json:"p256dh" minLength:"1" maxLength:"255"`
		Auth     string `json:"auth" minLength:"1" maxLength:"255"`
	}
}

// pushTitles memetakan jenis notifikasi ke judul popup. Isi popup tidak memuat alasan klien.
var pushTitles = map[string]string{
	"new_ticket":   "Aduan baru diterima",
	"reopened":     "Klien: masalah belum selesai",
	"client_reply": "Klien mengirim balasan",
}

// RegisterPush mendaftarkan rute Web Push; login belum dipasang.
func RegisterPush(api huma.API, s *Service, keys PushKeys, logger *slog.Logger) {
	huma.Get(api, "/v1/push/key", func(ctx context.Context, _ *struct{}) (*vapidKeyOutput, error) {
		out := &vapidKeyOutput{}
		out.Body.PublicKey = keys.Public
		return out, nil
	})

	huma.Post(api, "/v1/push/subscriptions", func(ctx context.Context, in *subscribeInput) (*struct{}, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}

		ctx, cancel := context.WithTimeout(ctx, queryTimeout)
		defer cancel()

		if !pushurl.Allowed(in.Body.Endpoint) {
			return nil, huma.Error422UnprocessableEntity("Alamat notifikasi tidak didukung.")
		}

		saved, err := s.q.SaveSubscription(ctx, notificationdb.SaveSubscriptionParams{
			UserID:   user.ID,
			Endpoint: in.Body.Endpoint, P256dhKey: in.Body.P256dh, AuthKey: in.Body.Auth,
		})
		if err != nil || saved == 0 {
			logger.Error("save subscription failed", "error", err, "saved", saved)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}
		return nil, nil
	})
}

// RunPush mengirim notifikasi baru ke semua perangkat terdaftar.
func (s *Service) RunPush(ctx context.Context, keys PushKeys, logger *slog.Logger) {
	if keys.Public == "" {
		logger.Info("web push disabled")
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.pushNew(ctx, keys, logger); err != nil {
				logger.Error("push failed", "error", err)
			}
		}
	}
}

func (s *Service) pushNew(ctx context.Context, keys PushKeys, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	rows, err := s.q.ClaimUnpushed(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}
	subs, err := s.q.ListSubscriptions(ctx)
	if err != nil {
		return err
	}

	labels := map[string]string{"urgent": "Tinggi", "medium": "Sedang", "low": "Rendah"}

	for _, n := range rows {
		title, ok := pushTitles[n.Kind]
		if !ok {
			title = pushTitles["new_ticket"]
		}
		message, err := json.Marshal(map[string]string{
			"title": title,
			"body":  n.Title + "\nPrioritas " + labels[n.Priority] + ", " + n.ProductName + ", " + n.TicketNumber,
			"url":   "/cs/aduan/" + n.TicketID,
		})
		if err != nil {
			return err
		}
		for _, sub := range subs {
			// Langganan lama yang tersimpan sebelum ada pemeriksaan ikut disaring.
			if !pushurl.Allowed(sub.Endpoint) {
				continue
			}
			status, err := shared.SendPush(ctx, keys, sub.Endpoint, sub.P256dhKey, sub.AuthKey, message)
			if err != nil {
				logger.Error("send push failed", "error", err)
				continue
			}

			switch {
			case status == http.StatusGone || status == http.StatusNotFound:
				if err := s.q.DeleteSubscription(ctx, sub.Endpoint); err != nil {
					logger.Error("delete subscription failed", "error", err)
				}
			case status >= 300:
				logger.Error("push rejected", "status", status)
			}
		}
	}
	return nil
}
