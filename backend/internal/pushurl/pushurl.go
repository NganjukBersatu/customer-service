// Package pushurl memeriksa alamat langganan notifikasi (mencegah SSRF).
package pushurl

import (
	"net/url"
	"strings"
)

// Allowed hanya menerima layanan push resmi browser.
func Allowed(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	h := u.Hostname()
	return h == "fcm.googleapis.com" || h == "web.push.apple.com" ||
		strings.HasSuffix(h, ".push.services.mozilla.com") ||
		strings.HasSuffix(h, ".notify.windows.com")
}
