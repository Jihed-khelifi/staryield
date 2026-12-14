package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// EventFilter narrows analytics event listings.
type EventFilter struct {
	Name     string
	Source   string
	UserID   *uuid.UUID
	From, To time.Time
	AfterID  int64
	Limit    int
}

// SeriesPoint is one bucket of a time series.
type SeriesPoint struct {
	Bucket time.Time `json:"bucket"`
	Count  int64     `json:"count"`
	Users  int64     `json:"users"`
}

// FunnelStep is the reach of one funnel step.
type FunnelStep struct {
	Name   string `json:"name"`
	Actors int64  `json:"actors"`
}

// NameCount is an aggregated count by event name.
type NameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
	Users int64  `json:"users"`
}

// AnalyticsRepository persists and aggregates analytics events.
type AnalyticsRepository interface {
	Quiz(context.Context, time.Time, time.Time, QuizFilter) ([]QuizRow, error)
	InsertBatch(ctx context.Context, events []domain.AnalyticsEvent) (int64, error)
	List(ctx context.Context, f EventFilter) ([]domain.AnalyticsEvent, error)
	Timeseries(ctx context.Context, name string, from, to time.Time, interval string) ([]SeriesPoint, error)
	Funnel(ctx context.Context, steps []string, from, to time.Time) ([]FunnelStep, error)
	TopEvents(ctx context.Context, from, to time.Time, limit int) ([]NameCount, error)
}

// GormAnalyticsRepository implements AnalyticsRepository.
type GormAnalyticsRepository struct{ db *gorm.DB }

// NewAnalyticsRepository returns a GORM analytics repository.
func NewAnalyticsRepository(db *gorm.DB) *GormAnalyticsRepository {
	return &GormAnalyticsRepository{db: db}
}

// InsertBatch inserts events, silently skipping duplicates (client retries).
func (r *GormAnalyticsRepository) InsertBatch(ctx context.Context, events []domain.AnalyticsEvent) (int64, error) {
	if len(events) == 0 {
		return 0, nil
	}
	res := database.Conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "event_id"}}, DoNothing: true,
	}).CreateInBatches(events, 500)
	return res.RowsAffected, res.Error
}

func (r *GormAnalyticsRepository) List(ctx context.Context, f EventFilter) ([]domain.AnalyticsEvent, error) {
	q := database.Conn(ctx, r.db).Model(&domain.AnalyticsEvent{}).Where("occurred_at >= ? AND occurred_at < ?", f.From, f.To)
	if f.Name != "" {
		q = q.Where("name = ?", f.Name)
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if f.UserID != nil {
		q = q.Where("user_id = ?", *f.UserID)
	}
	if f.AfterID > 0 {
		q = q.Where("id < ?", f.AfterID)
	}
	var out []domain.AnalyticsEvent
	err := q.Order("id DESC").Limit(clampLimit(f.Limit, 100, 1000)).Find(&out).Error
	return out, err
}

// validIntervals maps API intervals to date_trunc units.
var validIntervals = map[string]string{"hour": "hour", "day": "day", "week": "week", "month": "month"}

func (r *GormAnalyticsRepository) Timeseries(ctx context.Context, name string, from, to time.Time, interval string) ([]SeriesPoint, error) {
	unit, ok := validIntervals[interval]
	if !ok {
		return nil, fmt.Errorf("repository: invalid interval %q", interval)
	}
	var out []SeriesPoint
	// unit comes from the allow-list above, never from user input directly.
	err := database.Conn(ctx, r.db).Raw(`
		SELECT date_trunc('`+unit+`', occurred_at) AS bucket,
		       count(*) AS count,
		       count(DISTINCT COALESCE(user_id::text, NULLIF(anonymous_id, ''))) AS users
		FROM analytics_events
		WHERE name = ? AND occurred_at >= ? AND occurred_at < ?
		GROUP BY 1 ORDER BY 1`, name, from, to).Scan(&out).Error
	return out, err
}

// funnelActor resolves who performed an event: its account, else the account
// its browser was linked to (web_visitors, looked up by primary key only for
// events that carry no account), else the browser id. Resolution happens at
// query time, so history is stitched as soon as a browser is linked;
// analytics_events itself is append-only and never updated. The lookup is a
// correlated subquery rather than a join so the planner cannot choose a hash
// join that scans the whole of web_visitors.
const funnelActor = `COALESCE(e.user_id::text, (SELECT wv.user_id::text FROM web_visitors wv WHERE wv.anonymous_id = e.anonymous_id), e.anonymous_id)`

// Funnel counts actors (accounts, or anonymous visitors that never signed in)
// that performed each step in order within the window. Step i requires step
// i-1 earlier in time. A visitor's pre-sign-up events and the account's own
// events count as one actor once the browser is linked to the account.
func (r *GormAnalyticsRepository) Funnel(ctx context.Context, steps []string, from, to time.Time) ([]FunnelStep, error) {
	out := make([]FunnelStep, 0, len(steps))
	if len(steps) == 0 {
		return out, nil
	}
	// Build: first occurrence per actor for step 1, then for each next step the
	// first occurrence after the previous step's time. Every step reads its
	// events through (name, occurred_at) in the window (a later step cannot
	// happen before the window opens, since it follows step 1).
	query := `WITH s0 AS (
		SELECT actor, min(occurred_at) AS at FROM (
			SELECT ` + funnelActor + ` AS actor, e.occurred_at
			FROM analytics_events e
			WHERE e.name = ? AND e.occurred_at >= ? AND e.occurred_at < ?
			  AND (e.user_id IS NOT NULL OR e.anonymous_id <> '')) ev
		GROUP BY actor)`
	args := []any{steps[0], from, to}
	for i := 1; i < len(steps); i++ {
		query += fmt.Sprintf(`, s%d AS (
		SELECT p.actor, min(ev.occurred_at) AS at
		FROM (SELECT `+funnelActor+` AS actor, e.occurred_at
			FROM analytics_events e
			WHERE e.name = ? AND e.occurred_at >= ? AND e.occurred_at < ?) ev
		JOIN s%d p ON p.actor = ev.actor AND ev.occurred_at >= p.at
		GROUP BY p.actor)`, i, i-1)
		args = append(args, steps[i], from, to)
	}
	query += " SELECT "
	for i := range steps {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("(SELECT count(*) FROM s%d) AS c%d", i, i)
	}
	rows, err := database.Conn(ctx, r.db).Raw(query, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := make([]int64, len(steps))
	ptrs := make([]any, len(steps))
	for i := range counts {
		ptrs[i] = &counts[i]
	}
	if rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
	}
	for i, name := range steps {
		out = append(out, FunnelStep{Name: name, Actors: counts[i]})
	}
	return out, rows.Err()
}

func (r *GormAnalyticsRepository) TopEvents(ctx context.Context, from, to time.Time, limit int) ([]NameCount, error) {
	var out []NameCount
	err := database.Conn(ctx, r.db).Raw(`
		SELECT name, count(*) AS count, count(DISTINCT COALESCE(user_id::text, NULLIF(anonymous_id, ''))) AS users
		FROM analytics_events WHERE occurred_at >= ? AND occurred_at < ?
		GROUP BY name ORDER BY count DESC LIMIT ?`, from, to, clampLimit(limit, 50, 200)).Scan(&out).Error
	return out, err
}

// Overview is the headline business report for the admin dashboard.
type Overview struct {
	From                 time.Time         `json:"from"`
	To                   time.Time         `json:"to"`
	NewUsers             map[string]int64  `json:"new_users"`
	TotalUsers           map[string]int64  `json:"total_users"`
	RevenueCents         map[string]int64  `json:"revenue_cents"`
	Purchases            int64             `json:"purchases"`
	PayingClients        int64             `json:"paying_clients"`
	CreditsPurchased     int64             `json:"credits_purchased"`
	CreditsSpentChat     int64             `json:"credits_spent_chat"`
	CreditsSpentRequests int64             `json:"credits_spent_requests"`
	CreditsRefunded      int64             `json:"credits_refunded"`
	Sessions             map[string]int64  `json:"sessions_by_status"`
	SessionEndReasons    map[string]int64  `json:"session_end_reasons"`
	AvgSessionSeconds    float64           `json:"avg_session_seconds"`
	AvgResponseSeconds   float64           `json:"avg_accept_seconds"`
	AcceptanceRate       float64           `json:"acceptance_rate"`
	Messages             int64             `json:"messages"`
	CustomRequests       map[string]int64  `json:"custom_requests_by_status"`
	PsychicNetCredits    int64             `json:"psychic_net_credits"`
	PlatformCommission   int64             `json:"platform_commission_credits"`
	TopPsychics          []PsychicEarnings `json:"top_psychics"`
	// revisions 3.0: site settings. Chats sponsored by free mode: kept out
	// of revenue and credits_spent (they never touch a wallet).
	Sponsored SponsoredUsage `json:"sponsored"`

	// revisions 5.0 (§24.5): money paid back in the period and what is left of
	// revenue after it, per currency. revenue_cents is what was charged
	// (refunded purchases included): a refund is a separate, visible figure.
	RefundsCents    map[string]int64 `json:"refunds_cents"`
	NetRevenueCents map[string]int64 `json:"net_revenue_cents"`
}

// SponsoredUsage totals the sponsored (free mode) chats of a period: chats
// that billed at least one sponsored minute, those minutes and the credits
// the clients would have paid.
type SponsoredUsage struct {
	Sessions int64 `json:"sessions"`
	Minutes  int64 `json:"minutes"`
	Credits  int64 `json:"credits"`
}

// PsychicEarnings ranks psychics by earnings.
type PsychicEarnings struct {
	PsychicID  uuid.UUID `json:"psychic_id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	Sessions   int64     `json:"sessions"`
	NetCredits int64     `json:"net_credits"`
}

// DailyMetric is one day of key business metrics.
type DailyMetric struct {
	Day          time.Time `json:"day"`
	Signups      int64     `json:"signups"`
	RevenueCents int64     `json:"revenue_cents"`
	Sessions     int64     `json:"sessions"`
	ChatMinutes  int64     `json:"chat_minutes"`
	CreditsSpent int64     `json:"credits_spent"`
}

// ReportRepository computes reports from the transactional tables.
type ReportRepository interface {
	Overview(ctx context.Context, from, to time.Time) (*Overview, error)
	Daily(ctx context.Context, from, to time.Time) ([]DailyMetric, error)
}

// GormReportRepository implements ReportRepository.
type GormReportRepository struct{ db *gorm.DB }

// NewReportRepository returns a GORM report repository.
func NewReportRepository(db *gorm.DB) *GormReportRepository { return &GormReportRepository{db: db} }

type keyCount struct {
	Key   string
	Count int64
}

func (r *GormReportRepository) keyed(ctx context.Context, query string, args ...any) (map[string]int64, error) {
	var rows []keyCount
	if err := database.Conn(ctx, r.db).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Count
	}
	return out, nil
}

func (r *GormReportRepository) Overview(ctx context.Context, from, to time.Time) (*Overview, error) {
	o := &Overview{From: from, To: to}
	var err error
	conn := database.Conn(ctx, r.db)

	if o.NewUsers, err = r.keyed(ctx, `SELECT role AS key, count(*) AS count FROM users WHERE created_at >= ? AND created_at < ? GROUP BY role`, from, to); err != nil {
		return nil, err
	}
	if o.TotalUsers, err = r.keyed(ctx, `SELECT role AS key, count(*) AS count FROM users WHERE created_at < ? GROUP BY role`, to); err != nil {
		return nil, err
	}
	if o.RevenueCents, err = r.keyed(ctx, `SELECT currency AS key, COALESCE(sum(price_cents),0) AS count FROM credit_purchases
		WHERE status IN ('succeeded', 'refunded') AND completed_at >= ? AND completed_at < ? GROUP BY currency`, from, to); err != nil {
		return nil, err
	}
	// revisions 5.0: refunds of credit purchases and net revenue (§24.5).
	if o.RefundsCents, err = r.keyed(ctx, `SELECT currency AS key, COALESCE(sum(amount_cents),0) AS count FROM payment_transactions
		WHERE kind = 'refund' AND status = 'succeeded' AND credit_purchase_id IS NOT NULL AND created_at >= ? AND created_at < ?
		GROUP BY currency`, from, to); err != nil {
		return nil, err
	}
	o.NetRevenueCents = make(map[string]int64, len(o.RevenueCents))
	for cur, v := range o.RevenueCents {
		o.NetRevenueCents[cur] = v - o.RefundsCents[cur]
	}
	for cur, v := range o.RefundsCents {
		if _, ok := o.NetRevenueCents[cur]; !ok {
			o.NetRevenueCents[cur] = -v
		}
	}
	var purchases struct {
		Purchases        int64
		PayingClients    int64
		CreditsPurchased int64
	}
	if err := conn.Raw(`SELECT count(*) AS purchases, count(DISTINCT user_id) AS paying_clients, COALESCE(sum(credits),0) AS credits_purchased
		FROM credit_purchases WHERE status IN ('succeeded', 'refunded') AND completed_at >= ? AND completed_at < ?`, from, to).Scan(&purchases).Error; err != nil {
		return nil, err
	}
	o.Purchases, o.PayingClients, o.CreditsPurchased = purchases.Purchases, purchases.PayingClients, purchases.CreditsPurchased

	var ledger struct {
		Chat     int64
		Requests int64
		Refunded int64
	}
	if err := conn.Raw(`SELECT
		COALESCE(-sum(amount) FILTER (WHERE entry_type IN ('chat_charge', 'chat_reveal')), 0) AS chat,
		COALESCE(sum(-held_amount) FILTER (WHERE entry_type = 'hold_release'), 0) AS requests,
		COALESCE(sum(amount) FILTER (WHERE entry_type IN ('hold_refund', 'refund')), 0) AS refunded
		FROM credit_ledger WHERE created_at >= ? AND created_at < ?`, from, to).Scan(&ledger).Error; err != nil {
		return nil, err
	}
	o.CreditsSpentChat, o.CreditsSpentRequests, o.CreditsRefunded = ledger.Chat, ledger.Requests, ledger.Refunded

	if o.Sessions, err = r.keyed(ctx, `SELECT status AS key, count(*) AS count FROM chat_sessions WHERE requested_at >= ? AND requested_at < ? GROUP BY status`, from, to); err != nil {
		return nil, err
	}
	if o.SessionEndReasons, err = r.keyed(ctx, `SELECT end_reason AS key, count(*) AS count FROM chat_sessions
		WHERE requested_at >= ? AND requested_at < ? AND end_reason <> '' GROUP BY end_reason`, from, to); err != nil {
		return nil, err
	}
	var sess struct {
		AvgSeconds float64
		AvgAccept  float64
		Accepted   int64
		Decided    int64
	}
	if err := conn.Raw(`SELECT
		COALESCE(avg(active_seconds) FILTER (WHERE started_at IS NOT NULL AND status IN ('ended','settled')), 0) AS avg_seconds,
		COALESCE(avg(EXTRACT(EPOCH FROM accepted_at - requested_at)) FILTER (WHERE accepted_at IS NOT NULL), 0) AS avg_accept,
		count(*) FILTER (WHERE accepted_at IS NOT NULL) AS accepted,
		count(*) FILTER (WHERE accepted_at IS NOT NULL OR status IN ('declined','expired')) AS decided
		FROM chat_sessions WHERE requested_at >= ? AND requested_at < ?`, from, to).Scan(&sess).Error; err != nil {
		return nil, err
	}
	o.AvgSessionSeconds, o.AvgResponseSeconds = sess.AvgSeconds, sess.AvgAccept
	if sess.Decided > 0 {
		o.AcceptanceRate = float64(sess.Accepted) / float64(sess.Decided)
	}
	if err := conn.Raw(`SELECT count(*) FROM chat_messages WHERE kind = 'text' AND created_at >= ? AND created_at < ?`, from, to).Scan(&o.Messages).Error; err != nil {
		return nil, err
	}
	if o.CustomRequests, err = r.keyed(ctx, `SELECT status AS key, count(*) AS count FROM custom_requests WHERE created_at >= ? AND created_at < ? GROUP BY status`, from, to); err != nil {
		return nil, err
	}
	var earn struct {
		Net        int64
		Commission int64
	}
	if err := conn.Raw(`SELECT COALESCE(sum(net_credits),0) AS net, COALESCE(sum(commission_credits),0) AS commission
		FROM psychic_earnings WHERE created_at >= ? AND created_at < ?`, from, to).Scan(&earn).Error; err != nil {
		return nil, err
	}
	o.PsychicNetCredits, o.PlatformCommission = earn.Net, earn.Commission
	if err := conn.Raw(`SELECT p.user_id AS psychic_id, p.name, p.slug,
		count(*) FILTER (WHERE e.source_type = 'chat_session' AND e.entry_kind = 'earning') AS sessions,
		COALESCE(sum(e.net_credits),0) AS net_credits
		FROM psychic_earnings e JOIN psychics p ON p.user_id = e.psychic_id
		WHERE e.created_at >= ? AND e.created_at < ?
		GROUP BY p.user_id, p.name, p.slug ORDER BY net_credits DESC LIMIT 10`, from, to).Scan(&o.TopPsychics).Error; err != nil {
		return nil, err
	}
	if o.Sponsored, err = r.SponsoredUsage(ctx, from, to); err != nil { // revisions 3.0: site settings
		return nil, err
	}
	return o, nil
}

// SponsoredUsage totals the sponsored chats requested in [from, to).
func (r *GormReportRepository) SponsoredUsage(ctx context.Context, from, to time.Time) (SponsoredUsage, error) {
	var u SponsoredUsage
	err := database.Conn(ctx, r.db).Raw(`SELECT count(*) AS sessions, COALESCE(sum(sponsored_minutes), 0) AS minutes,
		COALESCE(sum(sponsored_credits), 0) AS credits
		FROM chat_sessions WHERE sponsored AND creator_booking_id IS NULL AND sponsored_minutes > 0 AND requested_at >= ? AND requested_at < ?`, from, to).Scan(&u).Error
	return u, err
}

func (r *GormReportRepository) Daily(ctx context.Context, from, to time.Time) ([]DailyMetric, error) {
	var out []DailyMetric
	err := database.Conn(ctx, r.db).Raw(`
		WITH days AS (SELECT generate_series(date_trunc('day', ?::timestamptz), date_trunc('day', ?::timestamptz - interval '1 microsecond'), interval '1 day') AS day)
		SELECT d.day,
		  (SELECT count(*) FROM users u WHERE u.created_at >= d.day AND u.created_at < d.day + interval '1 day') AS signups,
		  (SELECT COALESCE(sum(price_cents),0) FROM credit_purchases p WHERE p.status = 'succeeded' AND p.completed_at >= d.day AND p.completed_at < d.day + interval '1 day') AS revenue_cents,
		  (SELECT count(*) FROM chat_sessions s WHERE s.started_at >= d.day AND s.started_at < d.day + interval '1 day') AS sessions,
		  (SELECT COALESCE(sum(billed_minutes),0) FROM chat_sessions s WHERE s.started_at >= d.day AND s.started_at < d.day + interval '1 day') AS chat_minutes,
		  (SELECT COALESCE(-sum(amount),0) FROM credit_ledger l WHERE l.entry_type IN ('chat_charge', 'chat_reveal') AND l.created_at >= d.day AND l.created_at < d.day + interval '1 day') AS credits_spent
		FROM days d ORDER BY d.day`, from, to).Scan(&out).Error
	return out, err
}
