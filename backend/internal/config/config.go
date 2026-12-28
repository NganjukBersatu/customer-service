package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSessionIdleMinutes = 30
	defaultSessionMaxHours    = 12
)

type Config struct {
	AppAddr         string
	DatabaseURL     string
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string
	SessionIdle     time.Duration
	SessionMax      time.Duration
	CookieSecure    bool
	TrustedProxies  []netip.Prefix
	DocsEnabled     bool
}

// Load membaca konfigurasi sekali saat mulai dan menolak nilai yang salah.
func Load() (Config, error) {
	cfg := Config{
		AppAddr:         strings.TrimSpace(os.Getenv("APP_ADDR")),
		DatabaseURL:     strings.TrimSpace(os.Getenv("DATABASE_URL")),
		VAPIDPublicKey:  strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY")),
		VAPIDPrivateKey: strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY")),
		VAPIDSubject:    strings.TrimSpace(os.Getenv("VAPID_SUBJECT")),
	}

	var errs []error
	if cfg.AppAddr == "" {
		errs = append(errs, errors.New("APP_ADDR is required"))
	} else if _, _, err := net.SplitHostPort(cfg.AppAddr); err != nil {
		errs = append(errs, fmt.Errorf("APP_ADDR must look like :8080: %w", err))
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	// Push boleh kosong semua (dimatikan), tetapi tidak boleh setengah terisi.
	if (cfg.VAPIDPublicKey == "") != (cfg.VAPIDPrivateKey == "") {
		errs = append(errs, errors.New("VAPID_PUBLIC_KEY and VAPID_PRIVATE_KEY must be set together"))
	}

	// Proxy yang boleh memberi tahu IP asli lewat X-Forwarded-For. Kosong berarti tidak ada.
	for _, item := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if addr, err := netip.ParseAddr(item); err == nil {
			cfg.TrustedProxies = append(cfg.TrustedProxies, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			errs = append(errs, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR", item))
			continue
		}
		cfg.TrustedProxies = append(cfg.TrustedProxies, prefix)
	}

	idle, err := positiveInt("SESSION_IDLE_MINUTES", defaultSessionIdleMinutes)
	if err != nil {
		errs = append(errs, err)
	}
	maxHours, err := positiveInt("SESSION_MAX_HOURS", defaultSessionMaxHours)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.SessionIdle = time.Duration(idle) * time.Minute
	cfg.SessionMax = time.Duration(maxHours) * time.Hour
	if cfg.SessionIdle > cfg.SessionMax {
		errs = append(errs, errors.New("SESSION_IDLE_MINUTES must not exceed SESSION_MAX_HOURS"))
	}

	// Cookie Secure aktif sebagai bawaan; matikan hanya untuk uji lokal tanpa HTTPS.
	cfg.CookieSecure = true
	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		secure, err := strconv.ParseBool(raw)
		if err != nil {
			errs = append(errs, errors.New("COOKIE_SECURE must be true or false"))
		} else {
			cfg.CookieSecure = secure
		}
	}

	// Dokumentasi API mati sebagai bawaan; nyalakan hanya saat pengembangan.
	if raw := strings.TrimSpace(os.Getenv("API_DOCS")); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			errs = append(errs, errors.New("API_DOCS must be true or false"))
		} else {
			cfg.DocsEnabled = enabled
		}
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

// positiveInt membaca bilangan bulat positif dari variabel lingkungan; kosong berarti nilai bawaan.
func positiveInt(name string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return fallback, fmt.Errorf("%s must be a positive whole number", name)
	}
	return n, nil
}
