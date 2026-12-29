// Package shared berisi kode yang dipakai lebih dari satu paket.
package shared

import (
	"context"
	"net/http"
	"os"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// AutoCloseAfter adalah batas aduan Selesai ditutup otomatis (3 hari).
// Kalau diubah, ubah juga '72 hours' di ticket/queries/tickets.sql.
const AutoCloseAfter = 72 * time.Hour

// UploadDir adalah folder penyimpanan gambar. Bisa diatur lewat UPLOAD_DIR di .env.
func UploadDir() string {
	if dir := os.Getenv("UPLOAD_DIR"); dir != "" {
		return dir
	}
	return "uploads"
}

// PushKeys adalah kunci VAPID untuk Web Push.
type PushKeys struct{ Public, Private, Subject string }

var pushClient = &http.Client{
	Timeout: 10 * time.Second,
	// Jangan ikuti pengalihan ke alamat lain.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// SendPush mengirim satu pesan ke satu perangkat dan mengembalikan kode status.
func SendPush(ctx context.Context, keys PushKeys, endpoint, p256dh, auth string, message []byte) (int, error) {
	res, err := webpush.SendNotificationWithContext(ctx, message,
		&webpush.Subscription{
			Endpoint: endpoint,
			Keys:     webpush.Keys{P256dh: p256dh, Auth: auth},
		},
		&webpush.Options{
			HTTPClient:      pushClient,
			Subscriber:      keys.Subject,
			VAPIDPublicKey:  keys.Public,
			VAPIDPrivateKey: keys.Private,
			TTL:             3600,
		})
	if err != nil {
		return 0, err
	}
	res.Body.Close()
	return res.StatusCode, nil
}
