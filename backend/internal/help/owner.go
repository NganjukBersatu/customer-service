package help

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type reporter struct{ ID, Name string }

type reporterKey struct{}

// reporterFrom mengambil pelapor dari sesi. Kosong berarti tidak cocok dengan data apa pun.
func reporterFrom(ctx context.Context) reporter {
	r, _ := ctx.Value(reporterKey{}).(reporter)
	return r
}

// requireReporter mewajibkan sesi di semua rute Bantuan,
// kecuali info produk dan pembuatan sesi.
func (h *handler) requireReporter(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		path := c.Operation().Path
		if !strings.HasPrefix(path, "/v1/help/") ||
			path == "/v1/help/{code}" || path == "/v1/help/{code}/session" {
			next(c)
			return
		}
		r, ok := h.store.sessionReporter(c.Context(), c.Param("code"), c)
		if !ok {
			huma.WriteErr(api, c, http.StatusUnauthorized, "Buka Bantuan lewat aplikasi Anda.")
			return
		}
		next(huma.WithValue(c, reporterKey{}, r))
	}
}

func (s *Store) sessionReporter(ctx context.Context, code string, c huma.Context) (reporter, bool) {
	var r reporter
	cookie, err := huma.ReadCookie(c, "bantuan_"+code)
	if err != nil {
		return r, false
	}
	sum := sha256.Sum256([]byte(cookie.Value))
	err = s.db.QueryRow(ctx,
		`SELECT cs.reporter_id, COALESCE(cs.reporter_name, '')
		 FROM client_sessions cs JOIN products p ON p.id = cs.product_id
		 WHERE cs.token_hash = $1 AND p.code = $2 AND cs.expires_at > now()
		   AND p.is_active AND p.deleted_at IS NULL`,
		hex.EncodeToString(sum[:]), code,
	).Scan(&r.ID, &r.Name)
	return r, err == nil
}
