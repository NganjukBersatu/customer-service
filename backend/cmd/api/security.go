package main

import (
	"net/http"
	"strings"
)

// secureHeaders memasang header keamanan dan menutup dokumentasi API bila tidak diaktifkan.
func secureHeaders(docsEnabled bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		isDocs := path == "/docs" || strings.HasPrefix(path, "/docs/") ||
			strings.HasPrefix(path, "/openapi") || strings.HasPrefix(path, "/schemas/")

		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")

		if isDocs && !docsEnabled {
			http.NotFound(w, r)
			return
		}
		// Halaman /docs memuat skrip dari luar, jadi CSP ketat tidak dipasang di sana.
		if !isDocs {
			h.Set("Content-Security-Policy",
				"default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		}
		next.ServeHTTP(w, r)
	})
}
