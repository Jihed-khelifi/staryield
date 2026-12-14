package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

func TestSiteArticleLifecycle(t *testing.T) {
	e := newEnv(t)
	a := e.createAdmin()
	guest := e.client()
	const path = "/api/v1/admin/site/articles"
	slug := "test-" + domain.NewID().String()
	url := "/api/v1/articles/" + slug
	if status := guest.call(http.MethodGet, path, nil).status; status != 401 && status != 403 {
		t.Fatal(status)
	}
	copy := map[string]string{"en": "English", "es": "Español", "fr": "Français"}
	input := map[string]any{"author": slug, "slug": slug, "title": copy, "summary": copy, "body": copy, "published": false}
	e.clock.Advance(11 * time.Minute)
	a.must(403, http.MethodPost, path, input, nil)
	a.stepUp()
	var article domain.SiteArticle
	a.must(201, http.MethodPost, path, input, &article)
	var usage service.ArticleIndex
	a.must(200, http.MethodGet, "/api/v1/admin/site/article-index/authors?q="+slug, nil, &usage)
	if len(usage.Items) != 1 || usage.Items[0].Value != slug || usage.Items[0].Articles != 1 || usage.Items[0].Published != 0 {
		t.Fatal(usage)
	}
	a.must(422, http.MethodGet, "/api/v1/admin/site/article-index/invalid", nil, nil)
	endpoint := path + "/" + article.ID.String()
	if article.Version != 1 || article.Published {
		t.Fatal(article)
	}
	a.must(422, http.MethodPost, path, input, nil)
	guest.must(404, http.MethodGet, url, nil, nil)
	var list service.ArticlePage[service.PublicArticle]
	guest.must(200, http.MethodGet, "/api/v1/articles", nil, &list)
	for _, item := range list.Items {
		if item.Slug == slug {
			t.Fatal("draft exposed")
		}
	}
	a.must(200, http.MethodGet, endpoint, nil, &article)
	input["published"] = true
	input["expected_version"] = 1
	a.must(200, http.MethodPut, endpoint, input, &article)
	if !article.Published || article.Version != 2 {
		t.Fatal(article)
	}
	a.must(409, http.MethodPut, endpoint, input, nil)
	for lang, title := range copy {
		var out map[string]any
		guest.must(200, http.MethodGet, url+"?locale="+lang, nil, &out)
		if out["title"] != title || out["body"] != title || out["version"] != nil || out["id"] != nil {
			t.Fatal(out)
		}
	}
	guest.must(200, http.MethodGet, "/api/v1/articles?locale=es&limit=1", nil, &list)
	if len(list.Items) != 1 || list.Items[0].Body != "" || list.Items[0].Title != "Español" {
		t.Fatal(list)
	}
	guest.must(422, http.MethodGet, "/api/v1/articles?cursor=bad", nil, nil)
	e.clock.Advance(11 * time.Minute)
	a.must(403, http.MethodPut, endpoint, input, nil)
	a.must(403, http.MethodDelete, endpoint, map[string]int{"expected_version": 2}, nil)
	a.stepUp()
	a.must(409, http.MethodDelete, endpoint, map[string]int{"expected_version": 1}, nil)
	a.must(204, http.MethodDelete, endpoint, map[string]int{"expected_version": 2}, nil)
	guest.must(404, http.MethodGet, url, nil, nil)
	a.must(404, http.MethodGet, endpoint, nil, nil)
}

func TestPublicArticlePaginationWithDrafts(t *testing.T) {
	e := newEnv(t)
	copy := domain.L10n{"en": "Title", "fr": "Titre", "es": "Título"}
	const count = 2400
	rows := make([]domain.SiteArticle, count)
	expected := make(map[string]bool)
	for i := range rows {
		id := domain.NewID()
		rows[i] = domain.SiteArticle{ID: id, Slug: "batch-" + id.String(), Title: copy, Summary: copy, Body: copy, Version: 1, Published: i%3 != 0}
		if rows[i].Published {
			expected[rows[i].Slug] = true
		}
	}
	if err := e.app.DB.CreateInBatches(&rows, 200).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := e.app.DB.Unscoped().Delete(&rows).Error; err != nil {
			t.Error(err)
		}
	})
	guest := e.client()
	const base = "/api/v1/articles?limit=100&locale=fr"
	url := base
	for page := 0; page < count; page++ {
		var list service.ArticlePage[service.PublicArticle]
		guest.must(200, http.MethodGet, url, nil, &list)
		if len(list.Items) > 100 {
			t.Fatal("limit ignored")
		}
		for _, item := range list.Items {
			if !expected[item.Slug] || item.Body != "" || item.Title != "Titre" {
				t.Fatalf("unexpected, repeated or nonpublic item %s", item.Slug)
			}
			delete(expected, item.Slug)
		}
		if list.Next == nil {
			if len(expected) > 0 {
				t.Fatalf("lost %d articles", len(expected))
			}
			return
		}
		url = base + "&cursor=" + list.Next.String()
	}
	t.Fatal("cursor loop")
}

func TestScheduledArticleVisibilityAndFilters(t *testing.T) {
	e := newEnv(t)
	a := e.createAdmin()
	guest := e.client()
	slug := "future-" + domain.NewID().String()
	titles := map[string]string{"fr": "Lune " + slug, "en": "Moon " + slug, "es": "Luna " + slug}
	input := map[string]any{"slug": slug, "title": titles, "summary": titles, "body": titles, "published": true, "publish_at": e.clock.Now().Add(time.Hour), "category": "moon", "author": "Sky", "cover_url": "https://assets.staryield.net/assets/figma/47a9f.png", "cover_alt": titles}
	var row domain.SiteArticle
	a.must(201, http.MethodPost, "/api/v1/admin/site/articles", input, &row)
	path := "/api/v1/articles"
	q := "?locale=fr&category=moon&author=Sky&q=Lune%20" + slug
	var page service.ArticlePage[service.PublicArticle]
	guest.must(200, http.MethodGet, path+q+"&status=scheduled", nil, &page)
	if len(page.Items) != 0 {
		t.Fatal("scheduled content exposed")
	}
	guest.must(404, http.MethodGet, path+"/"+slug, nil, nil)
	var scheduled service.ArticlePage[domain.SiteArticle]
	a.must(200, http.MethodGet, "/api/v1/admin/site/articles"+q+"&status=scheduled", nil, &scheduled)
	if len(scheduled.Items) != 1 {
		t.Fatal(scheduled)
	}
	e.clock.Advance(time.Hour)
	guest.must(200, http.MethodGet, path+q, nil, &page)
	if len(page.Items) != 1 || page.Items[0].CoverAlt != titles["fr"] || page.Items[0].Author != "Sky" {
		t.Fatal(page)
	}
	guest.must(200, http.MethodGet, path+"/"+slug, nil, nil)
	guest.must(200, http.MethodGet, path+"?q=%25"+slug, nil, &page)
	if len(page.Items) != 0 {
		t.Fatal("wildcard interpreted")
	}
	guest.must(422, http.MethodGet, path+"?category=unknown", nil, nil)
}
