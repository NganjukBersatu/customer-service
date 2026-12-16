package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const requestIDHeader = "X-Request-Id"

// RequestID memberi setiap permintaan satu nomor, dipakai di respons dan di body error.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := newRequestID()
		r.Header.Set(requestIDHeader, id)
		w.Header().Set(requestIDHeader, id)
		next.ServeHTTP(w, r)
	})
}

func newRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}

// withRequestID mengisi request_id pada body error sebelum dikirim.
func withRequestID(ctx huma.Context, _ string, v any) (any, error) {
	if e, ok := v.(*Error); ok {
		e.Detail.RequestID = ctx.Header(requestIDHeader)
	}
	return v, nil
}
