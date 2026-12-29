package auth

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/httpapi"
)

// Options mengatur cookie dan daftar rute yang boleh dibuka tanpa login.
type Options struct {
	CookieSecure   bool
	PublicPrefixes []string
	TrustedProxies []netip.Prefix
}

type UserBody struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type sessionBody struct {
	User UserBody `json:"user"`
}

type loginInput struct {
	Body struct {
		Username string `json:"username" minLength:"1" maxLength:"50"`
		Password string `json:"password" minLength:"1" maxLength:"128"`
	}
	remote    string
	forwarded []string
}

// Resolve mencatat alamat IP pemanggil untuk pembatas laju.
func (i *loginInput) Resolve(ctx huma.Context) []error {
	i.remote = ctx.RemoteAddr()
	ctx.EachHeader(func(name, value string) {
		if strings.EqualFold(name, "X-Forwarded-For") {
			i.forwarded = append(i.forwarded, value)
		}
	})
	return nil
}

type loginOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      sessionBody
}

type logoutInput struct {
	Token string `cookie:"cs_session"`
}

type logoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

type meOutput struct {
	Body sessionBody
}

func tooManyAttempts(wait time.Duration) error {
	seconds := int(math.Ceil(wait.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	headers := http.Header{}
	headers.Set("Retry-After", strconv.Itoa(seconds))
	return huma.ErrorWithHeaders(
		httpapi.NewCodedError(http.StatusTooManyRequests, "rate_limited", "Terlalu banyak percobaan login. Coba lagi nanti."),
		headers,
	)
}

// Register memasang middleware login dan rute /v1/auth/*.
// Harus dipanggil sebelum rute lain didaftarkan: middleware hanya berlaku untuk rute sesudahnya.
func Register(api huma.API, s *Service, opts Options, logger *slog.Logger) {
	public := append([]string{"/v1/auth/login", "/v1/auth/logout"}, opts.PublicPrefixes...)
	api.UseMiddleware(requireLogin(api, s, public, logger))

	limiter := newIPLimiter(6*time.Second, 10)

	cookie := func(value string, maxAge int) http.Cookie {
		return http.Cookie{
			Name:     CookieName,
			Value:    value,
			Path:     "/",
			MaxAge:   maxAge,
			HttpOnly: true,
			Secure:   opts.CookieSecure,
			SameSite: http.SameSiteLaxMode,
		}
	}

	huma.Post(api, "/v1/auth/login", func(ctx context.Context, in *loginInput) (*loginOutput, error) {
		if ok, wait := limiter.allow(clientIP(in.remote, in.forwarded, opts.TrustedProxies)); !ok {
			return nil, tooManyAttempts(wait)
		}

		token, user, err := s.login(ctx, in.Body.Username, in.Body.Password)
		switch {
		case err == nil:
		case errors.Is(err, errInvalidCredentials):
			return nil, httpapi.NewCodedError(http.StatusUnauthorized, "invalid_credentials", "Username atau password salah.")
		default:
			logger.Error("login failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}

		out := &loginOutput{SetCookie: cookie(token, int(s.max.Seconds()))}
		out.Body.User = UserBody{ID: user.ID, Username: user.Username}
		return out, nil
	})

	huma.Post(api, "/v1/auth/logout", func(ctx context.Context, in *logoutInput) (*logoutOutput, error) {
		if err := s.logout(ctx, in.Token); err != nil {
			logger.Error("logout failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}
		return &logoutOutput{SetCookie: cookie("", -1)}, nil
	})

	huma.Get(api, "/v1/auth/me", func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		user, ok := UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		out := &meOutput{}
		out.Body.User = UserBody{ID: user.ID, Username: user.Username}
		return out, nil
	})
	registerProfile(api, s, logger)
}
