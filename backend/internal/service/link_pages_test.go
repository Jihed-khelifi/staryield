package service

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

func TestPageLinkCodeDerivation(t *testing.T) {
	page := domain.PublicPage{Key: "pricing", Short: "pricing"}
	if got := pageLinkCode("ig-bio", page); got != "ig-bio-pricing" {
		t.Fatalf("got %q", got)
	}
	// 32 characters fits; 33 overflows and falls back to random ("").
	fits := strings.Repeat("a", 32-len("-pricing"))
	if got := pageLinkCode(fits, page); len(got) != 32 {
		t.Fatalf("fit: %q", got)
	}
	if got := pageLinkCode(fits+"a", page); got != "" {
		t.Fatalf("overflow: %q", got)
	}
	for _, p := range domain.PublicPages {
		if c := pageLinkCode("abc", p); !ValidLinkCode(c) {
			t.Errorf("%s: invalid code %q", p.Key, c)
		}
	}
}

func TestPageLinkLabel(t *testing.T) {
	page := domain.PublicPage{Label: "Pricing"}
	if got := pageLinkLabel("Instagram bio", page); got != "Instagram bio · Pricing" {
		t.Fatalf("got %q", got)
	}
	if got := pageLinkLabel("", page); got != "Pricing" {
		t.Fatalf("empty: %q", got)
	}
	long := strings.Repeat("é", 120)
	got := pageLinkLabel(long, page)
	if utf8.RuneCountInString(got) != 120 || !strings.HasSuffix(got, " · Pricing") || !utf8.ValidString(got) {
		t.Fatalf("long label: %d runes %q", utf8.RuneCountInString(got), got)
	}
}

func TestOwnPageKeyAndLocale(t *testing.T) {
	for dest, want := range map[string][2]string{
		"/en":                             {"home", "en"},
		"/fr/pricing?ref=1":               {"pricing", "fr"},
		"/es/calculators/natal-chart#top": {"natal_chart", "es"},
		"/psychics":                       {"psychics", ""},
		"/en/psychics/theo":               {"", "en"},
		"https://staryield.net/fr/faq":    {"faq", "fr"},
		"/life-path-number/5":             {"", ""},
		"https://blog.staryield.net/moon": {"", ""},
		"/":                               {"home", ""},
	} {
		if key, locale := ownPageKey(dest); key != want[0] || locale != want[1] {
			t.Errorf("ownPageKey(%q) = %q %q, want %v", dest, key, locale, want)
		}
	}
}

func TestPlanPageLinks(t *testing.T) {
	campaign := uuid.New()
	exp := time.Now().Add(time.Hour)
	parent := &domain.ShortLink{ID: uuid.New(), Code: "tiktok", Destination: "/fr/pricing", UTMSource: "tiktok", UTMMedium: "social",
		UTMCampaign: "launch", UTMContent: "c", UTMTerm: "t", Label: "TikTok", Active: false, ExpiresAt: &exp, CampaignID: &campaign}
	plan := planPageLinks(parent, map[string]bool{"faq": true}, time.Now())
	// Every page except its own (pricing) and the existing one (faq).
	if want := len(domain.PublicPages) - 2; len(plan) != want {
		t.Fatalf("got %d links, want %d", len(plan), want)
	}
	seen := map[string]bool{}
	for _, c := range plan {
		if c.PageKey == "pricing" || c.PageKey == "faq" || seen[c.PageKey] {
			t.Fatalf("unexpected page %s", c.PageKey)
		}
		seen[c.PageKey] = true
		if c.ParentID == nil || *c.ParentID != parent.ID || !strings.HasPrefix(c.Destination, "/fr") ||
			c.UTMSource != "tiktok" || c.UTMMedium != "social" || c.UTMCampaign != "launch" || c.UTMContent != "c" || c.UTMTerm != "t" ||
			c.Active || c.ExpiresAt == nil || c.CampaignID == nil || !strings.HasPrefix(c.Label, "TikTok · ") {
			t.Fatalf("child not copied from the parent: %+v", c)
		}
		if c.PageKey == "home" && c.Destination != "/fr" {
			t.Fatalf("home destination %q", c.Destination)
		}
	}
	// No locale prefix on the parent: none on the children.
	bare := &domain.ShortLink{ID: uuid.New(), Destination: "/en/psychics/theo"}
	for _, c := range planPageLinks(bare, nil, time.Now()) {
		if !strings.HasPrefix(c.Destination, "/en") {
			t.Fatalf("locale lost: %q", c.Destination)
		}
	}
	if n := len(planPageLinks(&domain.ShortLink{ID: uuid.New(), Destination: "/pricing"}, nil, time.Now())); n != len(domain.PublicPages)-1 {
		t.Fatalf("bare parent: %d", n)
	}
}
