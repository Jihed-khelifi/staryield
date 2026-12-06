//go:build load

package load

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// growth: the Links & UTM builder's page links (migration 0044). The platform
// list filters parent_id IS NULL (short_links_parents_created_idx), the counts
// and children read short_links_parent_idx, and a link group's report reads
// link_clicks through the group's ids (id or parent_id).
func linkPageChecks(db *gorm.DB) []queryCheck {
	parent := uuid.New()
	var id uuid.UUID
	if db.Raw(`SELECT id FROM short_links WHERE parent_id IS NULL ORDER BY clicks DESC LIMIT 1`).Row().Scan(&id) == nil {
		parent = id
	}
	ids := []uuid.UUID{parent}
	var page []uuid.UUID
	if db.Raw(`SELECT id FROM short_links WHERE parent_id IS NULL ORDER BY created_at DESC, id DESC LIMIT 50`).Scan(&page).Error == nil && len(page) > 0 {
		ids = page
	}
	from, to := time.Now().AddDate(0, 0, -30), time.Now().Add(time.Hour)
	growth := func(f func(ctx context.Context, r repository.GrowthRepository)) func(context.Context, *gorm.DB) {
		return func(ctx context.Context, d *gorm.DB) { f(ctx, repository.NewGrowthRepository(d)) }
	}
	return []queryCheck{
		{"links: platform list (parents only)", 25 * time.Millisecond, growth(func(ctx context.Context, r repository.GrowthRepository) {
			_, _ = r.ListLinks(ctx, repository.LinkFilter{Limit: 50})
		})},
		{"links: page link counts of a page", 25 * time.Millisecond, growth(func(ctx context.Context, r repository.GrowthRepository) {
			_, _ = r.PageLinkCounts(ctx, ids)
		})},
		{"links: page links of one parent", 10 * time.Millisecond, growth(func(ctx context.Context, r repository.GrowthRepository) {
			_, _ = r.ListPageLinks(ctx, parent)
		})},
		{"links: group report totals", 100 * time.Millisecond, growth(func(ctx context.Context, r repository.GrowthRepository) {
			_, _ = r.Totals(ctx, repository.GrowthScope{GroupID: &parent}, from, to, "USD")
		})},
		{"links: group report by page", 100 * time.Millisecond, growth(func(ctx context.Context, r repository.GrowthRepository) {
			_, _ = r.ByLink(ctx, repository.GrowthScope{GroupID: &parent}, from, to, "USD", 100)
		})},
	}
}
