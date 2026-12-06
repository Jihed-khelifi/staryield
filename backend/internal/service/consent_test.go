package service

import "testing"

func TestDecodeConsent(t *testing.T) {
	c, ok := DecodeConsent("v=2026-11&a=0&m=1&p=1")
	if !ok || c.Analytics || !c.MarketingAttribution || !c.Personalization || c.Version != "2026-11" {
		t.Fatalf("decode: %+v %v", c, ok)
	}
	for _, bad := range []string{"", "v=2026-11&a=0&m=1", "v=&a=0&m=1&p=1", "v=a b&a=0&m=1&p=1", "v=1&a=2&m=1&p=1", "a=0&m=1&p=1",
		"v=0123456789012345678901234567890123&a=0&m=1&p=1"} {
		if _, ok := DecodeConsent(bad); ok {
			t.Errorf("%q should be malformed", bad)
		}
	}
}

func TestAttributionAllowed(t *testing.T) {
	cases := []struct {
		name, gpc, cookie string
		want              bool
	}{
		{"no signals", "", "", true},
		{"gpc", "1", "", false},
		{"gpc off", "0", "", true},
		{"marketing refused", "", "v=2026-11&a=1&m=0&p=1", false},
		{"marketing refused url-encoded", "", "v%3D2026-11%26a%3D1%26m%3D0%26p%3D1", false},
		{"marketing allowed", "", "v=2026-11&a=0&m=1&p=0", true},
		{"malformed cookie is ignored", "", "m=0", true},
		{"gpc beats allowed cookie", "1", "v=2026-11&a=1&m=1&p=1", false},
	}
	for _, c := range cases {
		if got := AttributionAllowed(c.gpc, c.cookie); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
