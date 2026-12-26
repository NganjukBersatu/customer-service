package auth

import (
	"net"
	"net/netip"
	"slices"
	"strings"
)

// clientIP memakai X-Forwarded-For hanya bila permintaan datang dari proxy tepercaya.
// Dibaca dari kanan, karena bagian kiri bisa dikarang oleh pengirim.
func clientIP(remote string, forwarded []string, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	isTrusted := func(a netip.Addr) bool {
		return slices.ContainsFunc(trusted, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || !isTrusted(addr.Unmap()) {
		return host
	}
	parts := strings.Split(strings.Join(forwarded, ","), ",")
	for _, part := range slices.Backward(parts) {
		next, err := netip.ParseAddr(strings.TrimSpace(part))
		if err != nil {
			break
		}
		host = next.Unmap().String()
		if !isTrusted(next.Unmap()) {
			break
		}
	}
	return host
}
