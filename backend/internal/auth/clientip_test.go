package auth

import (
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.1/32")}
	cases := []struct{ remote, header, want string }{
		{"8.8.8.8:1", "1.1.1.1", "8.8.8.8"},
		{"10.0.0.1:1", "1.1.1.1", "1.1.1.1"},
		{"10.0.0.1:1", "9.9.9.9, 1.1.1.1", "1.1.1.1"},
		{"10.0.0.1:1", "", "10.0.0.1"},
	}
	for _, c := range cases {
		if got := clientIP(c.remote, []string{c.header}, trusted); got != c.want {
			t.Errorf("clientIP(%q, %q) = %q, want %q", c.remote, c.header, got, c.want)
		}
	}
}
