package repository

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// CreatorListFilter selects creators for the admin list.
type CreatorListFilter struct {
	Query    string
	Status   domain.CreatorStatus
	Platform string
	Founding *bool
	Cursor   *Cursor
	Limit    int
}

// CreatorMetrics are the all-time numbers of one creator (suspect sign-ups and
// reversed lines excluded). Money is cents.
type CreatorMetrics struct {
	Clicks          int64
	Signups         int64
	PayingCustomers int64
	NetSalesCents   int64
	// ApprovedNetCents is the net sales of approved and paid lines (milestones).
	ApprovedNetCents int64
	PendingCents     int64
	// ApprovedCents is approved and not yet in a payout.
	ApprovedCents int64
	PaidCents     int64
}

// CreatorSummaryRow is the admin KPI numbers.
type CreatorSummaryRow struct {
	ByStatus           map[domain.CreatorStatus]int64
	Clicks30d          int64
	BotClicks30d       int64
	NetSales30dCents   int64
	PayingCustomers30d int64
	PendingCents       int64
	ApprovedCents      int64
	PaidCents          int64
	OpenFlags          int64
}

// CreatorRef names a creator.
type CreatorRef struct {
	ID   uuid.UUID
	Name string
	Slug string
}

// CreatorLedgerFilter selects ledger lines of one creator.
type CreatorLedgerFilter struct {
	CreatorID uuid.UUID
	Types     []domain.CreatorLedgerType
	Status    domain.CreatorLedgerStatus
	From, To  *time.Time
	Cursor    *Cursor
	Limit     int
}

// CreatorCustomerRow is one bound customer with what they bought.
type CreatorCustomerRow struct {
	Attribution       domain.CreatorAttribution
	Name              string
	LinkLabel         string
	LinkUTMSource     string
	Purchases         int64
	RefundedPurchases int64
	TotalSpentCents   int64
}

// CreatorLinkStats is the funnel of one creator link (or the code, ID nil).
type CreatorLinkStats struct {
	LinkID        *uuid.UUID
	Source        string
	Clicks        int64
	Signups       int64
	Paying        int64
	NetSalesCents int64
}

// MilestoneSetRow is a set with its milestones and how many creators use it.
type MilestoneSetRow struct {
	Set        domain.CreatorMilestoneSet
	Milestones []domain.CreatorMilestone
	Creators   int64
}

// CreatorAdminRepository covers the admin list, summary, ledger, customers and milestone sets.
type CreatorAdminRepository interface {
	ListCreators(ctx context.Context, f CreatorListFilter) ([]domain.Creator, error)
	// Metrics returns the numbers of a page of creators (a few aggregate queries, never per row).
	Metrics(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CreatorMetrics, error)
	// AwardsOfMany returns the awards of several creators (batch).
	AwardsOfMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]domain.CreatorMilestoneAward, error)
	Summary(ctx context.Context, since time.Time) (CreatorSummaryRow, error)
	// HeldCreators lists creators with an open flag.
	HeldCreators(ctx context.Context, limit int) ([]CreatorRef, error)
	// CreatorRefs names creators (batch).
	CreatorRefs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CreatorRef, error)
	LedgerPage(ctx context.Context, f CreatorLedgerFilter) ([]domain.CreatorLedgerEntry, error)
	// PurchaseRefs returns the provider refs of purchases (masked by the service).
	PurchaseRefs(ctx context.Context, purchaseIDs []uuid.UUID) (map[uuid.UUID]string, error)
	// CustomerNames returns the display names of users (batch).
	CustomerNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
	CustomersPage(ctx context.Context, creatorID uuid.UUID, cursor *Cursor, limit int) ([]CreatorCustomerRow, error)
	// LinkStats returns clicks, sign-ups and sales per link of a creator in a range.
	LinkStats(ctx context.Context, creatorID uuid.UUID, from, to time.Time) ([]CreatorLinkStats, error)

	MilestoneSets(ctx context.Context) ([]MilestoneSetRow, error)
	MilestoneSet(ctx context.Context, id uuid.UUID) (*MilestoneSetRow, error)
	DefaultMilestoneSet(ctx context.Context) (*MilestoneSetRow, error)
	// MilestoneSetsByID returns sets with their milestones (batch).
	MilestoneSetsByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]MilestoneSetRow, error)
	// SaveMilestoneSet inserts or replaces a set and its milestones (by
	// threshold: existing thresholds keep their rows), optionally making it the default.
	SaveMilestoneSet(ctx context.Context, s *domain.CreatorMilestoneSet, ms []domain.CreatorMilestone, makeDefault bool, create bool) error
	// DeleteMilestoneSet deletes an unused set; ErrInUse when creators or settings reference it.
	DeleteMilestoneSet(ctx context.Context, id uuid.UUID) error
}

// ListCreators implements CreatorAdminRepository (creators_recent_idx and friends).
func (r *GormCreatorRepository) ListCreators(ctx context.Context, f CreatorListFilter) ([]domain.Creator, error) {
	q := r.conn(ctx).Model(&domain.Creator{})
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Founding != nil {
		q = q.Where("founding = ?", *f.Founding)
	}
	if f.Platform != "" {
		q = q.Where("platforms @> ?::jsonb", `[{"platform":"`+f.Platform+`"}]`)
	}
	if qs := strings.TrimSpace(f.Query); qs != "" {
		like := likeAny(qs)
		q = q.Where(`(lower(display_name) LIKE ? ESCAPE '\' OR email LIKE ? ESCAPE '\' OR slug LIKE ? ESCAPE '\'
			OR lower(platforms::text) LIKE ? ESCAPE '\'
			OR EXISTS (SELECT 1 FROM creator_codes cc WHERE cc.creator_id = creators.id AND lower(cc.code) LIKE ? ESCAPE '\'))`,
			like, like, like, like, like)
	}
	q = applyCursor(q, f.Cursor, "created_at", "id")
	var out []domain.Creator
	err := q.Order("created_at DESC, id DESC").Limit(clampLimit(f.Limit, 50, 100)).Find(&out).Error
	return out, err
}

// Metrics implements CreatorAdminRepository: the ledger aggregate
// (creator_ledger_creator_idx), clicks (short_links_creator_post_key) and
// sign-ups (creator_attributions_creator_idx), three queries for the page.
func (r *GormCreatorRepository) Metrics(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CreatorMetrics, error) {
	out := make(map[uuid.UUID]CreatorMetrics, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var led []struct {
		CreatorID       uuid.UUID
		NetSales        int64
		ApprovedNet     int64
		Pending         int64
		Approved        int64
		Paid            int64
		PayingCustomers int64
	}
	err := r.conn(ctx).Raw(`SELECT creator_id,
		COALESCE(SUM(net_cents) FILTER (WHERE status <> 'reversed'), 0) AS net_sales,
		COALESCE(SUM(net_cents) FILTER (WHERE status IN ('approved', 'paid')), 0) AS approved_net,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'pending'), 0) AS pending,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'approved' AND payout_id IS NULL), 0) AS approved,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'paid' OR (status = 'approved' AND payout_id IS NOT NULL)), 0) AS paid,
		COUNT(DISTINCT customer_id) FILTER (WHERE type = 'commission' AND status <> 'reversed') AS paying_customers
		FROM creator_ledger WHERE creator_id IN ? GROUP BY creator_id`, ids).Scan(&led).Error
	if err != nil {
		return nil, err
	}
	for _, v := range led {
		out[v.CreatorID] = CreatorMetrics{NetSalesCents: v.NetSales, ApprovedNetCents: v.ApprovedNet, PendingCents: v.Pending,
			ApprovedCents: v.Approved, PaidCents: v.Paid, PayingCustomers: v.PayingCustomers}
	}
	var clicks []struct {
		CreatorID uuid.UUID
		N         int64
	}
	if err := r.conn(ctx).Model(&domain.ShortLink{}).Select("creator_id, COALESCE(SUM(clicks), 0) AS n").
		Where("creator_id IN ?", ids).Group("creator_id").Scan(&clicks).Error; err != nil {
		return nil, err
	}
	for _, v := range clicks {
		m := out[v.CreatorID]
		m.Clicks = v.N
		out[v.CreatorID] = m
	}
	var signups []struct {
		CreatorID uuid.UUID
		N         int64
	}
	if err := r.conn(ctx).Model(&domain.CreatorAttribution{}).Select("creator_id, COUNT(*) AS n").
		Where("creator_id IN ? AND NOT suspect", ids).Group("creator_id").Scan(&signups).Error; err != nil {
		return nil, err
	}
	for _, v := range signups {
		m := out[v.CreatorID]
		m.Signups = v.N
		out[v.CreatorID] = m
	}
	return out, nil
}

// AwardsOfMany implements CreatorAdminRepository (creator_milestone_awards_key).
func (r *GormCreatorRepository) AwardsOfMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]domain.CreatorMilestoneAward, error) {
	out := map[uuid.UUID][]domain.CreatorMilestoneAward{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.CreatorMilestoneAward
	if err := r.conn(ctx).Where("creator_id IN ?", ids).Order("threshold_cents").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, a := range rows {
		out[a.CreatorID] = append(out[a.CreatorID], a)
	}
	return out, nil
}

// Summary implements CreatorAdminRepository.
func (r *GormCreatorRepository) Summary(ctx context.Context, since time.Time) (CreatorSummaryRow, error) {
	s := CreatorSummaryRow{ByStatus: map[domain.CreatorStatus]int64{}}
	var st []struct {
		Status domain.CreatorStatus
		N      int64
	}
	if err := r.conn(ctx).Model(&domain.Creator{}).Select("status, COUNT(*) AS n").Group("status").Scan(&st).Error; err != nil {
		return s, err
	}
	for _, v := range st {
		s.ByStatus[v.Status] = v.N
	}
	var clicks struct{ Human, Bot int64 }
	if err := r.conn(ctx).Raw(`SELECT COUNT(*) FILTER (WHERE NOT c.is_bot) AS human, COUNT(*) FILTER (WHERE c.is_bot) AS bot
		FROM link_clicks c WHERE c.created_at >= ? AND c.link_id IN (SELECT id FROM short_links WHERE creator_id IS NOT NULL)`, since).Scan(&clicks).Error; err != nil {
		return s, err
	}
	s.Clicks30d, s.BotClicks30d = clicks.Human, clicks.Bot
	var sales struct{ Net, Paying int64 }
	if err := r.conn(ctx).Raw(`SELECT COALESCE(SUM(net_cents) FILTER (WHERE status <> 'reversed'), 0) AS net,
		COUNT(DISTINCT customer_id) FILTER (WHERE type = 'commission' AND status <> 'reversed') AS paying
		FROM creator_ledger WHERE created_at >= ?`, since).Scan(&sales).Error; err != nil {
		return s, err
	}
	s.NetSales30dCents, s.PayingCustomers30d = sales.Net, sales.Paying
	var owed struct{ Pending, Approved, Paid int64 }
	if err := r.conn(ctx).Raw(`SELECT COALESCE(SUM(amount_cents) FILTER (WHERE status = 'pending'), 0) AS pending,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'approved' AND payout_id IS NULL), 0) AS approved,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'paid' OR (status = 'approved' AND payout_id IS NOT NULL)), 0) AS paid
		FROM creator_ledger WHERE status IN ('pending', 'approved', 'paid')`).Scan(&owed).Error; err != nil {
		return s, err
	}
	s.PendingCents, s.ApprovedCents, s.PaidCents = owed.Pending, owed.Approved, owed.Paid
	err := r.conn(ctx).Model(&domain.CreatorFlag{}).Where("status = 'open'").Count(&s.OpenFlags).Error
	return s, err
}

// HeldCreators implements CreatorAdminRepository (creator_flags_open_creator_idx).
func (r *GormCreatorRepository) HeldCreators(ctx context.Context, limit int) ([]CreatorRef, error) {
	var rows []domain.Creator
	err := r.conn(ctx).Select("id, display_name, slug").
		Where("id IN (SELECT creator_id FROM creator_flags WHERE status = 'open')").Order("display_name, id").Limit(clampLimit(limit, 20, 100)).Find(&rows).Error
	out := make([]CreatorRef, 0, len(rows))
	for _, c := range rows {
		out = append(out, CreatorRef{ID: c.ID, Name: c.DisplayName, Slug: c.Slug})
	}
	return out, err
}

// CreatorRefs implements CreatorAdminRepository.
func (r *GormCreatorRepository) CreatorRefs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CreatorRef, error) {
	out := map[uuid.UUID]CreatorRef{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.Creator
	if err := r.conn(ctx).Select("id, display_name, slug").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, c := range rows {
		out[c.ID] = CreatorRef{ID: c.ID, Name: c.DisplayName, Slug: c.Slug}
	}
	return out, nil
}

// LedgerPage implements CreatorAdminRepository (creator_ledger_creator_idx, creator_ledger_creator_type_idx).
func (r *GormCreatorRepository) LedgerPage(ctx context.Context, f CreatorLedgerFilter) ([]domain.CreatorLedgerEntry, error) {
	q := r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Where("creator_id = ?", f.CreatorID)
	if len(f.Types) > 0 {
		q = q.Where("type IN ?", f.Types)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.From != nil {
		q = q.Where("created_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("created_at < ?", *f.To)
	}
	q = applyCursor(q, f.Cursor, "created_at", "id")
	var out []domain.CreatorLedgerEntry
	err := q.Order("created_at DESC, id DESC").Limit(clampLimit(f.Limit, 50, 100)).Find(&out).Error
	return out, err
}

// PurchaseRefs implements CreatorAdminRepository.
func (r *GormCreatorRepository) PurchaseRefs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.CreditPurchase
	if err := r.conn(ctx).Select("id, provider_ref").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, p := range rows {
		if p.ProviderRef != nil {
			out[p.ID] = *p.ProviderRef
		}
	}
	return out, nil
}

// CustomerNames implements CreatorAdminRepository.
func (r *GormCreatorRepository) CustomerNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.User
	if err := r.conn(ctx).Select("id, display_name").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, u := range rows {
		out[u.ID] = u.DisplayName
	}
	return out, nil
}

// CustomersPage implements CreatorAdminRepository (creator_attributions_creator_idx).
func (r *GormCreatorRepository) CustomersPage(ctx context.Context, creatorID uuid.UUID, cursor *Cursor, limit int) ([]CreatorCustomerRow, error) {
	q := r.conn(ctx).Model(&domain.CreatorAttribution{}).Where("creator_id = ?", creatorID)
	q = applyCursor(q, cursor, "created_at", "customer_id")
	var atts []domain.CreatorAttribution
	if err := q.Order("created_at DESC, customer_id DESC").Limit(clampLimit(limit, 50, 100)).Find(&atts).Error; err != nil {
		return nil, err
	}
	rows := make([]CreatorCustomerRow, len(atts))
	if len(atts) == 0 {
		return rows, nil
	}
	custIDs := make([]uuid.UUID, 0, len(atts))
	linkIDs := []uuid.UUID{}
	for i, a := range atts {
		rows[i].Attribution = a
		custIDs = append(custIDs, a.CustomerID)
		if a.LinkID != nil {
			linkIDs = append(linkIDs, *a.LinkID)
		}
	}
	names, err := r.CustomerNames(ctx, custIDs)
	if err != nil {
		return nil, err
	}
	links := map[uuid.UUID]domain.ShortLink{}
	if len(linkIDs) > 0 {
		var ls []domain.ShortLink
		if err := r.conn(ctx).Select("id, label, utm_source").Where("id IN ?", linkIDs).Find(&ls).Error; err != nil {
			return nil, err
		}
		for _, l := range ls {
			links[l.ID] = l
		}
	}
	var agg []struct {
		CustomerID uuid.UUID
		Purchases  int64
		Refunded   int64
		Spent      int64
	}
	err = r.conn(ctx).Raw(`SELECT customer_id,
		COUNT(*) FILTER (WHERE type = 'commission') AS purchases,
		COUNT(DISTINCT related_entry_id) FILTER (WHERE type IN ('reversal', 'adjustment') AND amount_cents < 0 AND related_entry_id IS NOT NULL) AS refunded,
		COALESCE(SUM(gross_cents) FILTER (WHERE status <> 'reversed' AND type IN ('commission', 'reversal', 'adjustment')), 0) AS spent
		FROM creator_ledger WHERE creator_id = ? AND customer_id IN ? GROUP BY customer_id`, creatorID, custIDs).Scan(&agg).Error
	if err != nil {
		return nil, err
	}
	byCust := map[uuid.UUID]int{}
	for i := range rows {
		byCust[rows[i].Attribution.CustomerID] = i
		rows[i].Name = names[rows[i].Attribution.CustomerID]
		if a := rows[i].Attribution; a.LinkID != nil {
			rows[i].LinkLabel, rows[i].LinkUTMSource = links[*a.LinkID].Label, links[*a.LinkID].UTMSource
		}
	}
	for _, v := range agg {
		if i, ok := byCust[v.CustomerID]; ok {
			rows[i].Purchases, rows[i].RefundedPurchases, rows[i].TotalSpentCents = v.Purchases, v.Refunded, v.Spent
		}
	}
	return rows, nil
}

// LinkStats implements CreatorAdminRepository: clicks per link
// (link_clicks_link_idx), sign-ups and sales per attribution source.
func (r *GormCreatorRepository) LinkStats(ctx context.Context, creatorID uuid.UUID, from, to time.Time) ([]CreatorLinkStats, error) {
	byKey := map[string]*CreatorLinkStats{}
	key := func(link *uuid.UUID, source string) string {
		if link == nil {
			return source
		}
		return link.String()
	}
	get := func(link *uuid.UUID, source string) *CreatorLinkStats {
		k := key(link, source)
		if byKey[k] == nil {
			byKey[k] = &CreatorLinkStats{LinkID: link, Source: source}
		}
		return byKey[k]
	}
	var clicks []struct {
		LinkID uuid.UUID
		N      int64
	}
	if err := r.conn(ctx).Raw(`SELECT c.link_id, COUNT(*) AS n FROM link_clicks c
		WHERE c.link_id IN (SELECT id FROM short_links WHERE creator_id = ?) AND NOT c.is_bot AND c.created_at >= ? AND c.created_at < ?
		GROUP BY c.link_id`, creatorID, from, to).Scan(&clicks).Error; err != nil {
		return nil, err
	}
	for _, v := range clicks {
		id := v.LinkID
		get(&id, domain.CreatorSourceLink).Clicks = v.N
	}
	var signups []struct {
		LinkID *uuid.UUID
		Source string
		N      int64
	}
	if err := r.conn(ctx).Model(&domain.CreatorAttribution{}).Select("link_id, source, COUNT(*) AS n").
		Where("creator_id = ? AND NOT suspect AND attributed_at >= ? AND attributed_at < ?", creatorID, from, to).
		Group("link_id, source").Scan(&signups).Error; err != nil {
		return nil, err
	}
	for _, v := range signups {
		get(v.LinkID, v.Source).Signups = v.N
	}
	var sales []struct {
		LinkID *uuid.UUID
		Source string
		Paying int64
		Net    int64
	}
	if err := r.conn(ctx).Raw(`SELECT a.link_id, a.source,
		COUNT(DISTINCT l.customer_id) FILTER (WHERE l.type = 'commission') AS paying,
		COALESCE(SUM(l.net_cents), 0) AS net
		FROM creator_ledger l JOIN creator_attributions a ON a.customer_id = l.customer_id
		WHERE l.creator_id = ? AND l.status <> 'reversed' AND l.type IN ('commission', 'reversal', 'adjustment')
		  AND l.created_at >= ? AND l.created_at < ? AND NOT a.suspect
		GROUP BY a.link_id, a.source`, creatorID, from, to).Scan(&sales).Error; err != nil {
		return nil, err
	}
	for _, v := range sales {
		s := get(v.LinkID, v.Source)
		s.Paying, s.NetSalesCents = v.Paying, v.Net
	}
	out := make([]CreatorLinkStats, 0, len(byKey))
	for _, v := range byKey {
		out = append(out, *v)
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Milestone sets
// ---------------------------------------------------------------------------

func (r *GormCreatorRepository) setRows(ctx context.Context, sets []domain.CreatorMilestoneSet) ([]MilestoneSetRow, error) {
	rows := make([]MilestoneSetRow, len(sets))
	if len(sets) == 0 {
		return rows, nil
	}
	ids := make([]uuid.UUID, len(sets))
	idx := map[uuid.UUID]int{}
	for i, s := range sets {
		rows[i].Set, ids[i], idx[s.ID] = s, s.ID, i
	}
	var ms []domain.CreatorMilestone
	if err := r.conn(ctx).Where("set_id IN ?", ids).Order("threshold_cents").Find(&ms).Error; err != nil {
		return nil, err
	}
	for _, m := range ms {
		rows[idx[m.SetID]].Milestones = append(rows[idx[m.SetID]].Milestones, m)
	}
	var users []struct {
		SetID uuid.UUID
		N     int64
	}
	// The newest terms of each creator decide which set it uses.
	err := r.conn(ctx).Raw(`SELECT t.milestone_set_id AS set_id, COUNT(*) AS n FROM (
		SELECT DISTINCT ON (creator_id) milestone_set_id FROM creator_terms ORDER BY creator_id, version DESC) t
		WHERE t.milestone_set_id IN ? GROUP BY t.milestone_set_id`, ids).Scan(&users).Error
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		rows[idx[u.SetID]].Creators = u.N
	}
	return rows, nil
}

// MilestoneSets implements CreatorAdminRepository.
func (r *GormCreatorRepository) MilestoneSets(ctx context.Context) ([]MilestoneSetRow, error) {
	var sets []domain.CreatorMilestoneSet
	if err := r.conn(ctx).Where("archived_at IS NULL").Order("is_default DESC, name, id").Find(&sets).Error; err != nil {
		return nil, err
	}
	return r.setRows(ctx, sets)
}

// MilestoneSet implements CreatorAdminRepository.
func (r *GormCreatorRepository) MilestoneSet(ctx context.Context, id uuid.UUID) (*MilestoneSetRow, error) {
	var s domain.CreatorMilestoneSet
	if err := r.conn(ctx).First(&s, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	rows, err := r.setRows(ctx, []domain.CreatorMilestoneSet{s})
	if err != nil {
		return nil, err
	}
	return &rows[0], nil
}

// DefaultMilestoneSet implements CreatorAdminRepository (creator_milestone_sets_default_key).
func (r *GormCreatorRepository) DefaultMilestoneSet(ctx context.Context) (*MilestoneSetRow, error) {
	var s domain.CreatorMilestoneSet
	if err := r.conn(ctx).First(&s, "is_default").Error; err != nil {
		return nil, notFound(err)
	}
	rows, err := r.setRows(ctx, []domain.CreatorMilestoneSet{s})
	if err != nil {
		return nil, err
	}
	return &rows[0], nil
}

// MilestoneSetsByID implements CreatorAdminRepository.
func (r *GormCreatorRepository) MilestoneSetsByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]MilestoneSetRow, error) {
	out := map[uuid.UUID]MilestoneSetRow{}
	if len(ids) == 0 {
		return out, nil
	}
	var sets []domain.CreatorMilestoneSet
	if err := r.conn(ctx).Where("id IN ?", ids).Find(&sets).Error; err != nil {
		return nil, err
	}
	rows, err := r.setRows(ctx, sets)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.Set.ID] = row
	}
	return out, nil
}

// SaveMilestoneSet implements CreatorAdminRepository. Must run in a transaction.
func (r *GormCreatorRepository) SaveMilestoneSet(ctx context.Context, s *domain.CreatorMilestoneSet, ms []domain.CreatorMilestone, makeDefault, create bool) error {
	db := r.conn(ctx)
	if makeDefault {
		if err := db.Model(&domain.CreatorMilestoneSet{}).Where("is_default AND id <> ?", s.ID).Update("is_default", false).Error; err != nil {
			return err
		}
		s.IsDefault = true
	}
	if create {
		if err := db.Create(s).Error; err != nil {
			return err
		}
	} else if err := db.Model(&domain.CreatorMilestoneSet{}).Where("id = ?", s.ID).
		Updates(map[string]any{"name": s.Name, "is_default": s.IsDefault}).Error; err != nil {
		return err
	}
	// Replace by threshold: rows whose threshold stays are updated in place
	// (awards keep pointing at them), the others are removed or added.
	keep := make([]int64, 0, len(ms))
	for _, m := range ms {
		keep = append(keep, m.ThresholdCents)
	}
	del := db.Where("set_id = ?", s.ID)
	if len(keep) > 0 {
		del = del.Where("threshold_cents NOT IN ?", keep)
	}
	if err := del.Delete(&domain.CreatorMilestone{}).Error; err != nil {
		return err
	}
	for i := range ms {
		m := ms[i]
		res := db.Model(&domain.CreatorMilestone{}).Where("set_id = ? AND threshold_cents = ?", s.ID, m.ThresholdCents).
			Updates(map[string]any{"bonus_cents": m.BonusCents, "features_creator": m.FeaturesCreator})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			m.SetID = s.ID
			if err := db.Create(&m).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// DeleteMilestoneSet implements CreatorAdminRepository.
func (r *GormCreatorRepository) DeleteMilestoneSet(ctx context.Context, id uuid.UUID) error {
	db := r.conn(ctx)
	var n int64
	if err := db.Model(&domain.CreatorTerms{}).Where("milestone_set_id = ?", id).Limit(1).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrInUse
	}
	var set domain.CreatorMilestoneSet
	if err := db.First(&set, "id = ?", id).Error; err != nil {
		return notFound(err)
	}
	if set.IsDefault {
		return ErrInUse
	}
	return db.Delete(&domain.CreatorMilestoneSet{}, "id = ?", id).Error
}
