package e2e

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

const desktopUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/141.0"

// Creating a platform link creates one page link per public page, in one
// transaction; the list shows platform links only; edits and deletes go
// through the platform link.
func TestLinkPagesLifecycle(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()

	var settings service.LinkSettings
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/settings", nil, &settings)
	if len(settings.PublicPages) != len(domain.PublicPages) || settings.PublicPages[0].Key != "home" {
		t.Fatalf("settings pages: %+v", settings.PublicPages)
	}

	code := strings.ToLower(uniq("ig"))
	var created service.LinkDetail
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/links", map[string]any{"destination": "/fr/pricing", "code": code,
		"utm_source": "instagram", "utm_medium": "social", "utm_content": "bio", "label": "Instagram bio", "page_links": true}, &created)
	want := len(domain.PublicPages) - 1 // every page but its own
	if created.ChildrenCount != want || len(created.Children) != want || created.ParentID != nil {
		t.Fatalf("created: %d children, count %d", len(created.Children), created.ChildrenCount)
	}
	seen := map[string]bool{}
	for _, c := range created.Children {
		seen[c.PageKey] = true
		if c.ParentID == nil || *c.ParentID != created.ID || c.PageKey == "pricing" || !strings.HasPrefix(c.Code, code+"-") ||
			!strings.HasPrefix(c.Destination, "/fr") || c.UTMSource != "instagram" || c.UTMContent != "bio" ||
			!strings.HasPrefix(c.Label, "Instagram bio · ") || c.ChildrenCount != 0 || !c.Active {
			t.Fatalf("child: %+v", c)
		}
	}
	if len(seen) != want {
		t.Fatalf("duplicate pages: %v", seen)
	}

	// A link without the flag has no page links.
	var plain service.LinkDetail
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/links", map[string]any{"destination": "/en", "utm_source": "x", "utm_medium": "social"}, &plain)
	if plain.ChildrenCount != 0 || len(plain.Children) != 0 {
		t.Fatalf("plain: %+v", plain.Children)
	}

	// The list holds platform links only, with their counts.
	var list service.Page[service.LinkView]
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links?limit=200", nil, &list)
	var listed bool
	for _, l := range list.Items {
		if l.ParentID != nil {
			t.Fatalf("page link listed: %+v", l)
		}
		switch l.ID {
		case created.ID:
			listed = l.ChildrenCount == want
		case plain.ID:
			if l.ChildrenCount != 0 {
				t.Fatalf("plain count: %d", l.ChildrenCount)
			}
		}
	}
	if !listed {
		t.Fatal("platform link missing or wrong children_count")
	}
	// Searching for a page link's code does not list it either.
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links?q="+code+"-faq", nil, &list)
	if len(list.Items) != 0 {
		t.Fatalf("search lists page links: %+v", list.Items)
	}

	// The detail carries the page links in registry order.
	var detail service.LinkDetail
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/"+created.ID.String(), nil, &detail)
	if len(detail.Children) != want || detail.Children[0].PageKey != "home" || detail.Children[0].Destination != "/fr" {
		t.Fatalf("detail: %+v", detail.Children[0])
	}
	var child service.LinkDetail
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/"+detail.Children[1].ID.String(), nil, &child)
	if child.ParentID == nil || len(child.Children) != 0 {
		t.Fatalf("child detail: %+v", child)
	}

	// Editing the platform link reaches its page links, which keep their own
	// destination and label suffix.
	exp := e.clock.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	var patched service.LinkDetail
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/links/"+created.ID.String(), map[string]any{"utm_medium": "story", "utm_campaign": "launch",
		"active": false, "expires_at": exp, "label": "IG"}, &patched)
	for _, c := range patched.Children {
		if c.UTMMedium != "story" || c.UTMCampaign != "launch" || c.Active || c.ExpiresAt == nil || !c.ExpiresAt.Equal(exp) ||
			!strings.HasPrefix(c.Label, "IG · ") || !strings.HasPrefix(c.Destination, "/fr") {
			t.Fatalf("propagation: %+v", c)
		}
	}
	if patched.UTMMedium != "story" || patched.Label != "IG" || patched.Active {
		t.Fatalf("parent: %+v", patched.LinkView)
	}
	if page, _ := domain.PublicPageByKey(patched.Children[1].PageKey); patched.Children[1].Label != "IG · "+page.Label {
		t.Fatalf("label: %q", patched.Children[1].Label)
	}
	var reactivated service.LinkDetail
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/links/"+created.ID.String(), map[string]any{"active": true, "expires_at": nil}, &reactivated)
	if !reactivated.Children[0].Active || reactivated.Children[0].ExpiresAt != nil || reactivated.ExpiresAt != nil {
		t.Fatalf("reactivate: %+v", reactivated.Children[0])
	}

	// Page links are managed through the platform link.
	childPath := "/api/v1/admin/links/" + patched.Children[0].ID.String()
	if r := admin.call(http.MethodPatch, childPath, map[string]any{"active": false}); r.status != http.StatusConflict || r.errCode(t) != "link_managed_by_parent" {
		t.Fatalf("child patch: %d %s", r.status, r.body)
	}
	if r := admin.call(http.MethodDelete, childPath, nil); r.status != http.StatusConflict || r.errCode(t) != "link_managed_by_parent" {
		t.Fatalf("child delete: %d %s", r.status, r.body)
	}
	if r := admin.call(http.MethodPost, childPath+"/page-links", nil); r.status != http.StatusConflict || r.errCode(t) != "link_managed_by_parent" {
		t.Fatalf("child backfill: %d %s", r.status, r.body)
	}
	// The database refuses a third level.
	if err := e.app.DB.Exec(`UPDATE short_links SET parent_id = ?, page_key = 'x' WHERE id = ?`, patched.Children[0].ID, plain.ID).Error; err == nil {
		t.Fatal("a page link became a parent")
	}
	if err := e.app.DB.Exec(`UPDATE short_links SET parent_id = ?, page_key = 'x' WHERE id = ?`, plain.ID, created.ID).Error; err == nil {
		t.Fatal("a link with page links became a page link")
	}

	// Deleting an unused platform link deletes its page links.
	admin.must(http.StatusNoContent, http.MethodDelete, "/api/v1/admin/links/"+created.ID.String(), nil, nil)
	var left int64
	e.app.DB.Table("short_links").Where("parent_id = ? OR id = ?", created.ID, created.ID).Count(&left)
	if left != 0 {
		t.Fatalf("%d rows left after delete", left)
	}
	if r := admin.call(http.MethodGet, "/api/v1/admin/links/"+created.ID.String(), nil); r.status != http.StatusNotFound {
		t.Fatalf("deleted link: %d", r.status)
	}
}

// A page link's code redirects to its page with the UTM tags and click id; the
// platform link's report sums the link and its page links, page by page.
func TestLinkPagesClicksAndGroupReport(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()

	code := strings.ToLower(uniq("tt"))
	var parent service.LinkDetail
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/links", map[string]any{"destination": "/en", "code": code,
		"utm_source": "tiktok", "utm_medium": "paid_social", "utm_campaign": "winter", "label": "TikTok", "page_links": true}, &parent)
	byPage := map[string]service.LinkView{}
	for _, c := range parent.Children {
		byPage[c.PageKey] = c
	}
	pricing, ok := byPage["pricing"]
	if !ok || pricing.Code != code+"-pricing" {
		t.Fatalf("pricing child: %+v", pricing)
	}
	if _, ok := byPage["home"]; ok {
		// The parent points at the English home page: that page gets no page link.
		t.Fatal("the parent's own page got a page link")
	}

	target := e.visit(pricing.Code, desktopUA, "https://www.tiktok.com/", "")
	if target.Path != "/en/pricing" || target.Query().Get("utm_source") != "tiktok" || target.Query().Get("utm_medium") != "paid_social" ||
		target.Query().Get("utm_campaign") != "winter" || target.Query().Get("sy_click") == "" {
		t.Fatalf("page link redirect: %s", target)
	}
	e.visit(pricing.Code, desktopUA, "", "")
	e.visit(byPage["faq"].Code, desktopUA, "", "")
	e.visit(code, desktopUA, "", "")
	e.visit(code, botUA, "", "") // crawlers are not counted

	from := url.QueryEscape(e.clock.Now().Add(-time.Hour).Format(time.RFC3339))
	to := url.QueryEscape(e.clock.Now().Add(time.Hour).Format(time.RFC3339))
	var rep service.GrowthReport
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/"+parent.ID.String()+"/report?interval=hour&from="+from+"&to="+to, nil, &rep)
	if rep.Totals.Clicks != 4 || rep.Totals.BotClicks != 1 {
		t.Fatalf("group totals: %+v", rep.Totals)
	}
	clicks := map[string]int64{}
	for _, l := range rep.ByLink {
		clicks[l.PageKey] += l.Clicks
	}
	if len(rep.ByLink) != len(parent.Children)+1 || clicks[""] != 1 || clicks["pricing"] != 2 || clicks["faq"] != 1 {
		t.Fatalf("by page: %+v", rep.ByLink)
	}
	// A page link's own report covers only itself.
	var own service.GrowthReport
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/"+pricing.ID.String()+"/report?from="+from+"&to="+to, nil, &own)
	if own.Totals.Clicks != 2 || len(own.ByLink) != 1 {
		t.Fatalf("page link report: %+v", own.Totals)
	}

	// A platform link with history is deactivated with its page links.
	admin.must(http.StatusNoContent, http.MethodDelete, "/api/v1/admin/links/"+parent.ID.String(), nil, nil)
	var after service.LinkDetail
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links/"+parent.ID.String(), nil, &after)
	if after.Active || len(after.Children) != len(parent.Children) {
		t.Fatalf("deactivate: %+v", after.LinkView)
	}
	for _, c := range after.Children {
		if c.Active {
			t.Fatalf("page link still active: %+v", c)
		}
	}
	if u := e.visit(pricing.Code, desktopUA, "", ""); u.String() != "http://localhost:3000" {
		t.Fatalf("inactive page link redirect: %s", u)
	}
}

// The backfill creates the page links a platform link lacks and only those.
func TestLinkPagesBackfillIsIdempotent(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()

	// A link created without page links, whose derived code is taken for one page.
	code := strings.ToLower(uniq("yt"))
	var blocker service.LinkDetail
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/links", map[string]any{"destination": "/en", "code": code + "-faq",
		"utm_source": "z", "utm_medium": "social"}, &blocker)
	var parent service.LinkDetail
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/links", map[string]any{"destination": "/es/about", "code": code,
		"utm_source": "youtube", "utm_medium": "video"}, &parent)
	if parent.ChildrenCount != 0 {
		t.Fatalf("children: %d", parent.ChildrenCount)
	}
	want := len(domain.PublicPages) - 1

	var res service.PageLinksResult
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/links/"+parent.ID.String()+"/page-links", nil, &res)
	if res.Created != want || len(res.Link.Children) != want {
		t.Fatalf("first run: created %d, children %d", res.Created, len(res.Link.Children))
	}
	for _, c := range res.Link.Children {
		if c.PageKey == "faq" && (c.Code == code+"-faq" || len(c.Code) != 7) {
			t.Fatalf("a taken derived code must fall back to a random one: %q", c.Code)
		}
		if !strings.HasPrefix(c.Destination, "/es") {
			t.Fatalf("locale: %+v", c)
		}
	}
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/links/"+parent.ID.String()+"/page-links", nil, &res)
	if res.Created != 0 || len(res.Link.Children) != want {
		t.Fatalf("second run: created %d, children %d", res.Created, len(res.Link.Children))
	}

	// A missing page link (a page added to the registry later) is the only one created.
	if err := e.app.DB.Exec(`DELETE FROM short_links WHERE parent_id = ? AND page_key = 'reviews'`, parent.ID).Error; err != nil {
		t.Fatal(err)
	}
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/links/"+parent.ID.String()+"/page-links", nil, &res)
	if res.Created != 1 || len(res.Link.Children) != want {
		t.Fatalf("third run: created %d, children %d", res.Created, len(res.Link.Children))
	}

	// Unknown links and non-admins.
	if r := admin.call(http.MethodPost, "/api/v1/admin/links/"+uuidString()+"/page-links", nil); r.status != http.StatusNotFound {
		t.Fatalf("unknown link: %d", r.status)
	}
	if r := e.client().call(http.MethodPost, "/api/v1/admin/links/"+parent.ID.String()+"/page-links", nil); r.status != http.StatusUnauthorized && r.status != http.StatusForbidden {
		t.Fatalf("anonymous backfill: %d", r.status)
	}
}
