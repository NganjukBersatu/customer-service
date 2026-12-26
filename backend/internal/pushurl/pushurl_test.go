package pushurl

import "testing"

func TestAllowed(t *testing.T) {
	cases := map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":           true,
		"https://updates.push.services.mozilla.com/wpush/a": true,
		"http://fcm.googleapis.com/a":                       false,
		"https://localhost/a":                               false,
		"https://192.168.1.1/a":                             false,
		"https://fcm.googleapis.com.evil.com/a":             false,
		"https://fcm.googleapis.com:8443/a":                 false,
	}
	for raw, want := range cases {
		if got := Allowed(raw); got != want {
			t.Errorf("Allowed(%q) = %v, want %v", raw, got, want)
		}
	}
}
