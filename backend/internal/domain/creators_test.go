package domain

import (
	"testing"
	"time"
)

func TestCommissionCents(t *testing.T) {
	cases := []struct {
		net  int64
		bps  int
		want int64
	}{
		{10000, 2000, 2000}, {999, 2000, 200}, {995, 1000, 100}, {994, 1000, 99}, {0, 2000, 0}, {10000, 0, 0},
		{-10000, 2000, -2000}, {-995, 1000, -100}, {1, 5000, 1}, {1, 4999, 0},
	}
	for _, c := range cases {
		if got := CommissionCents(c.net, c.bps); got != c.want {
			t.Errorf("CommissionCents(%d, %d) = %d, want %d", c.net, c.bps, got, c.want)
		}
	}
}

func TestProportionalCents(t *testing.T) {
	cases := []struct{ amount, part, whole, want int64 }{
		{2000, 5000, 10000, 1000}, {2000, 10000, 10000, 2000}, {2000, 20000, 10000, 2000}, {100, 1, 3, 33}, {100, 2, 3, 67},
		{2000, 1, 0, 0}, {0, 1, 2, 0},
	}
	for _, c := range cases {
		if got := ProportionalCents(c.amount, c.part, c.whole); got != c.want {
			t.Errorf("ProportionalCents(%d, %d, %d) = %d, want %d", c.amount, c.part, c.whole, got, c.want)
		}
	}
}

func TestCreatorWindowEnd(t *testing.T) {
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if got := CreatorWindowEnd(at, 90); !got.Equal(time.Date(2027, 3, 6, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("90 days: %v", got)
	}
	if got := CreatorWindowEnd(at, 365); !got.Equal(time.Date(2027, 12, 6, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("365 days: %v", got)
	}
}

func TestNormalizeCreatorCode(t *testing.T) {
	for in, ok := range map[string]bool{"MAYA20": true, "  maya20 ": true, "ab": false, "has space": false, "dash-ed": false,
		"123456789012345678901": false, "12345678901234567890": true, "": false, "émile": false} {
		if _, got := NormalizeCreatorCode(in); got != ok {
			t.Errorf("NormalizeCreatorCode(%q) ok = %v, want %v", in, got, ok)
		}
	}
	if code, _ := NormalizeCreatorCode("  Maya20 "); code != "Maya20" {
		t.Fatalf("trimmed code = %q", code)
	}
}

func TestCreatorSlug(t *testing.T) {
	cases := map[string]string{"Maya Stone": "maya-stone", "  --Maya__Stone!! ": "maya-stone", "Été à Rome": "t-rome", "###": "", "My 1st Post": "my-1st-post"}
	for in, want := range cases {
		if got := CreatorSlugify(in, 40); got != want {
			t.Errorf("CreatorSlugify(%q) = %q, want %q", in, got, want)
		}
	}
	if got := CreatorSlugify("abcdefghij-klmnop", 11); got != "abcdefghij" {
		t.Fatalf("truncation must not leave a trailing hyphen: %q", got)
	}
	for in, want := range map[string]bool{"maya": true, "maya-stone": true, "-maya": false, "maya-": false, "ma--ya": false, "Maya": false, "": false} {
		if got := ValidCreatorSlug(in, 40); got != want {
			t.Errorf("ValidCreatorSlug(%q) = %v, want %v", in, got, want)
		}
	}
	if ValidCreatorSlug("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", 40) {
		t.Fatal("a slug above the limit must be refused")
	}
}

func TestCreatorStatusRules(t *testing.T) {
	cases := []struct {
		status      CreatorStatus
		earns, bind bool
	}{{CreatorActive, true, true}, {CreatorPaused, true, false}, {CreatorInvited, false, false}, {CreatorEnded, false, false}}
	for _, c := range cases {
		cr := &Creator{Status: c.status}
		if cr.EarnsNew() != c.earns || cr.BindsNew() != c.bind {
			t.Errorf("%s: earns %v binds %v", c.status, cr.EarnsNew(), cr.BindsNew())
		}
	}
}
