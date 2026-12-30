package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// CookieName adalah nama cookie sesi.
const CookieName = "cs_session"

type ctxKey struct{}

// UserFromContext mengambil penangan yang sedang login; hanya terisi di rute yang wajib login.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

// bearer mengambil token dari header "Authorization: Bearer <token>".
func bearer(header string) string {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return ""
	}
	return token
}

func sessionToken(ctx huma.Context) string {
	return bearer(ctx.Header("Authorization"))
}

// isPublic: entri berakhiran "/" cocok sebagai awalan, entri lain harus sama persis.
func isPublic(path string, public []string) bool {
	for _, p := range public {
		if path == p || (strings.HasSuffix(p, "/") && strings.HasPrefix(path, p)) {
			return true
		}
	}
	return false
}

// requireLogin menolak semua rute yang tidak terdaftar publik bila sesi tidak sah (akses ditolak sebagai bawaan).
func requireLogin(api huma.API, s *Service, public []string, logger *slog.Logger) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		if op == nil || isPublic(op.Path, public) {
			next(ctx)
			return
		}

		user, err := s.authenticate(ctx.Context(), sessionToken(ctx))
		switch {
		case err == nil:
			next(huma.WithValue(ctx, ctxKey{}, user))
		case errors.Is(err, errNoSession):
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Silakan login dulu.")
		default:
			logger.Error("session check failed", "error", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "Terjadi kesalahan di server. Coba lagi.")
		}
	}
}
