package help

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type reporter struct{ ID, Name string }

type reporterKey struct{}

// reporterHeader menyebut untuk pelapor siapa halaman dibuka. Cookie dipakai semua tab,
// jadi tanpa ini tab lama bisa mengirim atas nama orang yang masuk sesudahnya.
const reporterHeader = "X-Bantuan-Reporter"

// samePage menolak halaman milik pelapor lain. Kiriman wajib menyebut pelapornya.
func samePage(method, sent, reporterID string) bool {
	if sent == "" {
		return method == http.MethodGet || method == http.MethodHead
	}
	id, err := url.PathUnescape(sent)
	return err == nil && id == reporterID
}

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
		var token string
		if cookie, err := huma.ReadCookie(c, "bantuan_"+c.Param("code")); err == nil {
			token = cookie.Value
		}
		r, ok := h.store.sessionReporter(c.Context(), c.Param("code"), token)
		if !ok {
			huma.WriteErr(api, c, http.StatusUnauthorized, "Buka Bantuan lewat aplikasi Anda.")
			return
		}
		if !samePage(c.Method(), c.Header(reporterHeader), r.ID) {
			huma.WriteErr(api, c, http.StatusPreconditionFailed, "Sesi di perangkat ini sudah berganti.")
			return
		}
		next(huma.WithValue(c, reporterKey{}, r))
	}
}

func (s *Store) sessionReporter(ctx context.Context, code, token string) (reporter, bool) {
	var r reporter
	if token == "" {
		return r, false
	}
	sum := sha256.Sum256([]byte(token))
	err := s.db.QueryRow(ctx,
		`SELECT cs.reporter_id, COALESCE(cs.reporter_name, '')
		 FROM client_sessions cs JOIN products p ON p.id = cs.product_id
		 WHERE cs.token_hash = $1 AND p.code = $2 AND cs.expires_at > now()
		   AND p.deleted_at IS NULL`,
		hex.EncodeToString(sum[:]), code,
	).Scan(&r.ID, &r.Name)
	return r, err == nil
}
