package domain

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestPublicPagesAreWellFormed(t *testing.T) {
	keys, shorts, paths := map[string]bool{}, map[string]bool{}, map[string]bool{}
	short := regexp.MustCompile(`^[a-z0-9]{2,12}$`)
	for _, p := range PublicPages {
		if p.Key == "" || p.Label == "" || !strings.HasPrefix(p.Path, "/") || !short.MatchString(p.Short) {
			t.Fatalf("malformed page %+v", p)
		}
		if keys[p.Key] || shorts[p.Short] || paths[p.Path] {
			t.Fatalf("duplicate page %+v", p)
		}
		if l, _ := SplitLocale(p.Path); l != "" {
			t.Fatalf("%s must be locale-less", p.Path)
		}
		keys[p.Key], shorts[p.Short], paths[p.Path] = true, true, true
	}
	if got, ok := PublicPageByKey("pricing"); !ok || got.Path != "/pricing" {
		t.Fatalf("lookup: %+v %v", got, ok)
	}
	if _, ok := PublicPageByKey("nope"); ok {
		t.Fatal("unknown key found")
	}
}

func TestSplitAndLocalizePaths(t *testing.T) {
	for in, want := range map[string][2]string{
		"/":              {"", "/"},
		"/pricing":       {"", "/pricing"},
		"/fr":            {"fr", "/"},
		"/fr/":           {"fr", "/"},
		"/es/pricing":    {"es", "/pricing"},
		"/en/a/b":        {"en", "/a/b"},
		"/french":        {"", "/french"},
		"/fr/pricing/":   {"fr", "/pricing"},
		"/calculators/x": {"", "/calculators/x"},
	} {
		if l, rest := SplitLocale(in); l != want[0] || rest != want[1] {
			t.Errorf("SplitLocale(%q) = %q %q, want %v", in, l, rest, want)
		}
	}
	if LocalizedPath("fr", "/") != "/fr" || LocalizedPath("fr", "/faq") != "/fr/faq" || LocalizedPath("", "/faq") != "/faq" {
		t.Fatal("LocalizedPath")
	}
}

// TestPublicPagesExist fails when a registry path has no page in the
// frontend, so the registry cannot drift silently from the site.
func TestPublicPagesExist(t *testing.T) {
	root := filepath.Join("..", "..", "..", "frontend", "src")
	read := func(rel ...string) string {
		b, err := os.ReadFile(filepath.Join(append([]string{root}, rel...)...))
		if err != nil {
			t.Skipf("frontend sources are not available: %v", err)
		}
		return string(b)
	}
	seo := read("lib", "seo", "pages.ts")
	screens := read("app", "[lang]", "[...screen]", "page.tsx")
	for _, p := range PublicPages {
		route := strings.TrimPrefix(p.Path, "/")
		if route == "" {
			if _, err := os.Stat(filepath.Join(root, "app", "[lang]", "page.tsx")); err != nil {
				t.Errorf("%s (%s): no home page: %v", p.Key, p.Path, err)
			}
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "app", "[lang]", filepath.FromSlash(route), "page.tsx")); err == nil {
			continue // a dedicated route
		}
		// A [...screen] route: described in PAGE_SEO or matched by the screen page.
		inSEO := regexp.MustCompile(`(?m)^\s*"?` + regexp.QuoteMeta(route) + `"?:`).MatchString(seo)
		inScreens := strings.Contains(screens, `route === "`+route+`"`) || strings.Contains(screens, `"`+route+`"`)
		if !inSEO && !inScreens {
			t.Errorf("%s: path %s has no frontend page", p.Key, p.Path)
		}
	}
}
