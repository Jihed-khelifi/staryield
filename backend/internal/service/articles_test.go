package service

import (
	"strings"
	"testing"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

func TestArticleValidation(t *testing.T) {
	yes := true
	copy := func() domain.L10n { return domain.L10n{"en": "  Title ", "fr": "Titre", "es": "Título"} }
	input := func() ArticleInput {
		return ArticleInput{Slug: "venus-2", Title: copy(), Summary: copy(), Body: copy(), Published: &yes}
	}
	a := input()
	if err := a.validate(true); err != nil || a.Title["en"] != "Title" {
		t.Fatal(a, err)
	}
	for name, change := range map[string]func(*ArticleInput){
		"category":            func(a *ArticleInput) { a.Category = "unknown" },
		"external cover":      func(a *ArticleInput) { a.CoverURL = "https://example.org/assets/example.jpg"; a.CoverAlt = copy() },
		"untranslated cover":  func(a *ArticleInput) { a.CoverURL = "https://assets.staryield.net/assets/figma/47a9f.png" },
		"missing translation": func(a *ArticleInput) { delete(a.Title, "fr") },
		"path":                func(a *ArticleInput) { a.Slug = "../login" },
		"unexpected locale":   func(a *ArticleInput) { a.Body["de"] = "X" },
		"empty":               func(a *ArticleInput) { a.Body = nil },
		"limit":               func(a *ArticleInput) { a.Body["es"] = strings.Repeat("a", 8001) },
		"newlines":            func(a *ArticleInput) { a.Title["fr"] = "Hello\nworld" },
		"status":              func(a *ArticleInput) { a.Published = nil },
		"version":             func(a *ArticleInput) { a.ExpectedVersion = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			a := input()
			change(&a)
			if a.validate(true) == nil {
				t.Fatal("invalid article accepted")
			}
		})
	}
}
