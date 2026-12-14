package domain

import "strings"

// PublicPage is one public, indexable marketing or tool page of the main
// site. Creating a platform link in the admin Links & UTM builder also
// creates one page link per entry (service.GrowthService).
type PublicPage struct {
	// Key is the stable identifier stored on a page link (short_links.page_key).
	Key string `json:"key"`
	// Label is the page's name in the admin console.
	Label string `json:"label"`
	// Path is the locale-less site path ("/" for the home page).
	Path string `json:"path"`
	// Short is the suffix of a page link's code (<parent code>-<short>).
	Short string `json:"-"`
}

// PublicPages is the one registry of the site's public pages, in display
// order. Every Path must be a real route of the frontend (TestPublicPagesExist
// reads the frontend sources, so a removed or renamed page fails the build).
// Legal pages and account screens are deliberately absent.
var PublicPages = []PublicPage{
	{Key: "home", Label: "Landing page", Path: "/", Short: "home"},
	{Key: "start", Label: "Getting started", Path: "/start", Short: "start"},
	{Key: "tools", Label: "Free tools", Path: "/tools", Short: "tools"},
	{Key: "articles", Label: "Articles", Path: "/articles", Short: "articles"},
	{Key: "tarot_reading", Label: "Free tarot reading", Path: "/tarot-reading", Short: "draw"},
	{Key: "psychics", Label: "Psychics", Path: "/psychics", Short: "psychics"},
	{Key: "natal_chart", Label: "Natal chart calculator", Path: "/calculators/natal-chart", Short: "natal"},
	{Key: "astrology", Label: "Astrology calculator", Path: "/calculators/astrology", Short: "astro"},
	{Key: "tarot_birth_card", Label: "Tarot birth card calculator", Path: "/calculators/tarot-birth-card", Short: "card"},
	{Key: "path_of_life", Label: "Path of life calculator", Path: "/calculators/path-of-life", Short: "path"},
	{Key: "pricing", Label: "Pricing", Path: "/pricing", Short: "pricing"},
	{Key: "life_path_number", Label: "Life path numbers", Path: "/life-path-number", Short: "lifepath"},
	{Key: "tarot_birth_cards", Label: "Tarot birth cards", Path: "/tarot-birth-card", Short: "cards"},
	{Key: "compatibility", Label: "Compatibility", Path: "/compatibility", Short: "compat"},
	{Key: "faq", Label: "FAQ", Path: "/faq", Short: "faq"},
	{Key: "about", Label: "About", Path: "/about", Short: "about"},
	{Key: "reviews", Label: "Reviews", Path: "/reviews", Short: "reviews"},
}

// PublicPageByKey returns the registry entry of a page key.
func PublicPageByKey(key string) (PublicPage, bool) {
	for _, p := range PublicPages {
		if p.Key == key {
			return p, true
		}
	}
	return PublicPage{}, false
}

// SplitLocale (locales: SiteLocales) splits a site path into its locale prefix ("" when absent) and
// the locale-less path ("/" for the home page). A trailing slash is ignored.
func SplitLocale(path string) (locale, rest string) {
	path = "/" + strings.Trim(path, "/")
	for _, l := range SiteLocales {
		prefix := "/" + l
		if path == prefix {
			return l, "/"
		}
		if strings.HasPrefix(path, prefix+"/") {
			return l, strings.TrimPrefix(path, prefix)
		}
	}
	return "", path
}

// LocalizedPath prefixes a locale-less site path with a locale ("" keeps it bare).
func LocalizedPath(locale, path string) string {
	if locale == "" {
		return path
	}
	if path == "/" {
		return "/" + locale
	}
	return "/" + locale + path
}
