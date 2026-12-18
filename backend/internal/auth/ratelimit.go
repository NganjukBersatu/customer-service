package auth

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type visitor struct {
	limiter *rate.Limiter
	seen    time.Time
}

// ipLimiter membatasi percobaan login per alamat IP (panduan 1.5: batas laju untuk login).
type ipLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	every    time.Duration
	burst    int
}

func newIPLimiter(every time.Duration, burst int) *ipLimiter {
	return &ipLimiter{visitors: map[string]*visitor{}, every: every, burst: burst}
}

// allow mengembalikan false beserta lama menunggu bila IP sudah melewati batas.
func (l *ipLimiter) allow(ip string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.sweep(now)

	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.visitors[ip] = v
	}
	v.seen = now

	r := v.limiter.ReserveN(now, 1)
	if !r.OK() {
		return false, l.every
	}
	if wait := r.DelayFrom(now); wait > 0 {
		r.CancelAt(now)
		return false, wait
	}
	return true, 0
}

// sweep membuang IP lama supaya peta tidak membesar tanpa batas.
func (l *ipLimiter) sweep(now time.Time) {
	if len(l.visitors) < 1000 {
		return
	}
	for ip, v := range l.visitors {
		if now.Sub(v.seen) > 10*time.Minute {
			delete(l.visitors, ip)
		}
	}
}
