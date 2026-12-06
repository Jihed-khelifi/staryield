package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CreatorFunnel is the portal funnel of a range (suspect sign-ups, bots and
// reversed lines excluded).
type CreatorFunnel struct {
	Clicks  int64
	Signups int64
	Paying  int64
	Repeat  int64
}

// CreatorEarnings are the portal's money totals (cents of the program currency).
type CreatorEarnings struct {
	PendingCents         int64
	FirstPendingApproves *time.Time
	ApprovedCents        int64
	ApprovedBonusCents   int64
	PaidCents            int64
	LifetimeCents        int64
}

// CreatorPortalRepository covers the creator dashboard aggregates.
type CreatorPortalRepository interface {
	Funnel(ctx context.Context, creatorID uuid.UUID, from, to time.Time) (CreatorFunnel, error)
	Earnings(ctx context.Context, creatorID uuid.UUID) (CreatorEarnings, error)
}

// Funnel implements CreatorPortalRepository (link_clicks_link_idx, creator_attributions_creator_idx, creator_ledger_creator_type_idx).
func (r *GormCreatorRepository) Funnel(ctx context.Context, creatorID uuid.UUID, from, to time.Time) (CreatorFunnel, error) {
	var f CreatorFunnel
	db := r.conn(ctx)
	if err := db.Raw(`SELECT COUNT(*) FROM link_clicks c WHERE NOT c.is_bot AND c.created_at >= ? AND c.created_at < ?
		AND c.link_id IN (SELECT id FROM short_links WHERE creator_id = ?)`, from, to, creatorID).Scan(&f.Clicks).Error; err != nil {
		return f, err
	}
	if err := db.Raw(`SELECT COUNT(*) FROM creator_attributions WHERE creator_id = ? AND NOT suspect AND attributed_at >= ? AND attributed_at < ?`,
		creatorID, from, to).Scan(&f.Signups).Error; err != nil {
		return f, err
	}
	var p struct{ Paying, Repeat int64 }
	if err := db.Raw(`SELECT COUNT(*) AS paying, COUNT(*) FILTER (WHERE n >= 2) AS repeat FROM (
		SELECT customer_id, COUNT(*) AS n FROM creator_ledger
		WHERE creator_id = ? AND type = 'commission' AND status <> 'reversed' AND customer_id IS NOT NULL AND created_at >= ? AND created_at < ?
		GROUP BY customer_id) x`, creatorID, from, to).Scan(&p).Error; err != nil {
		return f, err
	}
	f.Paying, f.Repeat = p.Paying, p.Repeat
	return f, nil
}

// Earnings implements CreatorPortalRepository.
func (r *GormCreatorRepository) Earnings(ctx context.Context, creatorID uuid.UUID) (CreatorEarnings, error) {
	var e struct {
		Pending       int64
		FirstPending  *time.Time
		Approved      int64
		ApprovedBonus int64
		Paid          int64
		Lifetime      int64
	}
	err := r.conn(ctx).Raw(`SELECT
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'pending'), 0) AS pending,
		MIN(approve_after) FILTER (WHERE status = 'pending') AS first_pending,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'approved' AND payout_id IS NULL), 0) AS approved,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'approved' AND payout_id IS NULL AND type = 'bonus'), 0) AS approved_bonus,
		COALESCE(SUM(amount_cents) FILTER (WHERE status = 'paid' OR (status = 'approved' AND payout_id IS NOT NULL)), 0) AS paid,
		COALESCE(SUM(amount_cents) FILTER (WHERE status <> 'reversed'), 0) AS lifetime
		FROM creator_ledger WHERE creator_id = ?`, creatorID).Scan(&e).Error
	return CreatorEarnings{PendingCents: e.Pending, FirstPendingApproves: e.FirstPending, ApprovedCents: e.Approved,
		ApprovedBonusCents: e.ApprovedBonus, PaidCents: e.Paid, LifetimeCents: e.Lifetime}, err
}
