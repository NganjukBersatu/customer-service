package help

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type visitor struct {
	limiter *rate.Limiter
	seen    time.Time
}

type limiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	swept    time.Time
}

func (l *limiter) get(key string, every time.Duration, burst int) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.swept) > time.Minute {
		for k, v := range l.visitors {
			if now.Sub(v.seen) > 10*time.Minute {
				delete(l.visitors, k)
			}
		}
		l.swept = now
	}
	v, ok := l.visitors[key]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(rate.Every(every), burst)}
		l.visitors[key] = v
	}
	v.seen = now
	return v.limiter
}

// RateLimit membatasi rute Bantuan per alamat IP.
func RateLimit(next http.Handler, trusted []netip.Prefix) http.Handler {
	l := &limiter{visitors: map[string]*visitor{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/help/") {
			next.ServeHTTP(w, r)
			return
		}
		ip := clientIP(r.RemoteAddr, r.Header.Values("X-Forwarded-For"), trusted)
		lim, wait := l.get("all "+ip, time.Second, 60), "1"
		// Kirim aduan, balasan, unggah, dan masuk sesi dibatasi lebih ketat.
		p := r.URL.Path
		if r.Method == http.MethodPost && (strings.HasSuffix(p, "/tickets") ||
			strings.HasSuffix(p, "/attachments") || strings.HasSuffix(p, "/session") ||
			strings.HasSuffix(p, "/replies")) {
			lim, wait = l.get("write "+ip, 10*time.Second, 12), "10"
		}
		if !lim.Allow() {
			w.Header().Set("Retry-After", wait)
			http.Error(w, "Terlalu banyak permintaan. Coba lagi sebentar.", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
