//go:build load

package load

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Creator partner program (migration 0046). The hot queries are the admin
// list (filters, keyset pages) with its batched page metrics, the summary
// cards, the ledger pages, the customers page, the portal dashboard's
// aggregates, the approval job's claim and the click/sign-up lookups.
// TestExplainCreatorsPopulated gives them production-like volume inside a
// rolled-back transaction and asserts that no query reads a big table
// sequentially (the summary is one pass over the ledger by design) and that
// each stays within its budget. The multi-statement repository methods are
// executed against the transaction and every SELECT they run is explained.

// creatorBigTables are the tables a sequential scan must never read.
var creatorBigTables = map[string]bool{"creator_ledger": true, "creator_attributions": true, "link_clicks": true, "short_links": true, "users": true,
	"creator_payouts": true, "creator_bookings": true}

type creatorSample struct {
	busy       uuid.UUID
	page       []uuid.UUID
	customer   uuid.UUID
	slug, post string
	code       string
	cursor     repository.Cursor
	ledgerCur  repository.Cursor
	psychic    uuid.UUID
}

type creatorPlan struct {
	name   string
	budget time.Duration
	// run executes the repository call against the transaction-bound store.
	run func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample)
}

func creatorPlans() []creatorPlan {
	since := time.Now().AddDate(0, 0, -30)
	return []creatorPlan{
		{"creators: admin list", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListCreators(ctx, repository.CreatorListFilter{Limit: 51})
		}},
		{"creators: admin list (active)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListCreators(ctx, repository.CreatorListFilter{Status: domain.CreatorActive, Limit: 51})
		}},
		{"creators: admin list (page 25)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListCreators(ctx, repository.CreatorListFilter{Limit: 51, Cursor: &s.cursor})
		}},
		{"creators: admin list (search)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListCreators(ctx, repository.CreatorListFilter{Query: "explain-creator-12", Limit: 51})
		}},
		{"creators: page metrics (50 rows)", 100 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.Metrics(ctx, s.page)
		}},
		{"creators: page awards, flags and terms", 50 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.AwardsOfMany(ctx, s.page)
			_, _ = r.OpenFlagCreators(ctx, s.page)
			_, _ = r.CurrentTerms(ctx, s.page)
			_, _ = r.CodesOf(ctx, s.page)
		}},
		{"creators: summary", 400 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.Summary(ctx, since)
		}},
		{"creators: held creators", 50 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.HeldCreators(ctx, 20)
		}},
		{"creators: ledger page", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.LedgerPage(ctx, repository.CreatorLedgerFilter{CreatorID: s.busy, Limit: 51})
		}},
		{"creators: ledger page (commission, page 2)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.LedgerPage(ctx, repository.CreatorLedgerFilter{CreatorID: s.busy, Types: []domain.CreatorLedgerType{domain.LedgerCommission}, Cursor: &s.ledgerCur, Limit: 51})
		}},
		{"creators: customers page", 100 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.CustomersPage(ctx, s.busy, nil, 51)
		}},
		{"creators: dashboard funnel", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.Funnel(ctx, s.busy, time.Now().AddDate(0, 0, -30), time.Now())
		}},
		{"creators: dashboard earnings", 100 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.Earnings(ctx, s.busy)
			_, _ = r.ApprovedNetSales(ctx, s.busy)
		}},
		{"creators: link stats", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.LinkStats(ctx, s.busy, time.Now().AddDate(0, 0, -30), time.Now())
		}},
		{"creators: approval claim", 50 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ClaimDue(ctx, time.Now(), 500)
		}},
		{"creators: recently active (milestones)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.LedgerActiveCreators(ctx, time.Now().Add(-time.Hour))
		}},
		{"creators: click resolve", 10 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _, _ = r.ResolveLink(ctx, s.slug, s.post)
		}},
		{"creators: code lookup", 10 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ActiveCodeByCode(ctx, s.code)
		}},
		// Phase 2: payouts, reminders, fraud checks and bookings.
		{"payouts: payable balances (page of 500)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.PayableBalances(ctx, uuid.Nil, 500)
		}},
		{"payouts: lock payable lines (500 creators)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.LockPayableLines(ctx, s.page)
		}},
		{"payouts: global list (status)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListPayouts(ctx, repository.PayoutFilter{Status: "submitted", Limit: 51})
		}},
		{"payouts: creator page", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ListPayouts(ctx, repository.PayoutFilter{CreatorID: &s.busy, Limit: 51})
		}},
		{"payouts: open (polling)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.OpenPayouts(ctx, "mercury", []string{"submitted"}, time.Now(), 100)
		}},
		{"payouts: period lookup (page)", 50 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.PayoutsOfPeriod(ctx, "2027-01", s.page)
		}},
		{"payouts: monthly report rows (50)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ReportRows(ctx, s.page, time.Now().AddDate(0, -1, 0), time.Now())
		}},
		{"payouts: tax reminder claim", 100 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ClaimTaxReminders(ctx, time.Now().Add(-24*time.Hour), time.Now(), 500)
		}},
		{"fraud: farming rows (24 h)", 200 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.FarmingRows(ctx, time.Now().Add(-24*time.Hour), 5)
		}},
		{"fraud: code leak rows (48 h)", 200 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.CodeLeakRows(ctx, time.Now().Add(-48*time.Hour), []string{"coupons.example"})
		}},
		{"fraud: refund-active creators", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.RefundActiveCreators(ctx, time.Now().AddDate(0, 0, -30))
		}},
		{"fraud: refund spike rows (500)", 150 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.RefundSpikeRows(ctx, s.page, time.Now().AddDate(0, 0, -30), time.Now())
		}},
		{"bookings: advisor overlap and reserved minutes", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _, _ = r.BookingOverlaps(ctx, s.psychic, s.busy, time.Now().Add(48*time.Hour), time.Now().Add(49*time.Hour))
			_, _ = r.ReservedMinutes(ctx, s.busy)
		}},
		{"bookings: advisor slots (14 days)", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.BookedBetween(ctx, s.busy, []uuid.UUID{s.psychic}, time.Now(), time.Now().AddDate(0, 0, 14))
		}},
		{"bookings: next booking", 25 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.NextBooking(ctx, s.busy, time.Now())
		}},
		{"bookings: expire", 50 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.ExpireBookings(ctx, time.Now(), 500)
		}},
		{"creators: attribution of a customer", 10 * time.Millisecond, func(ctx context.Context, r *repository.GormCreatorRepository, s creatorSample) {
			_, _ = r.AttributionOf(ctx, s.customer)
		}},
	}
}

func init() {
	// The summary aggregates the whole ledger by design (admin-only, one query per page view, covered
	// by creator_ledger_summary_idx and read index-only once vacuumed; a plain scan right after bulk writes).
	seqScanAllowed["creators: summary"] = true
}

func TestExplainCreatorsPopulated(t *testing.T) {
	cfg := LoadConfig()
	live, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("database %s: %v", cfg.DSN, err)
	}
	var ready bool
	live.Raw(`SELECT to_regclass('creators') IS NOT NULL`).Scan(&ready)
	if !ready {
		t.Skip("migration 0046 is not applied to the load database")
	}
	var setID uuid.UUID
	if live.Raw(`SELECT id FROM creator_milestone_sets WHERE is_default`).Row().Scan(&setID) != nil {
		t.Skip("no default milestone set")
	}

	// Record every SELECT the repository runs (the callbacks live on the shared registry; the flag keeps
	// the seeding statements out).
	var mu sync.Mutex
	var recording bool
	var captured []string
	capture := func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.SQL.Len() == 0 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !recording {
			return
		}
		sql := tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...)
		if u := strings.ToUpper(strings.TrimSpace(sql)); strings.HasPrefix(u, "SELECT") || strings.HasPrefix(u, "WITH") || strings.HasPrefix(u, "UPDATE") { // claims are UPDATE ... RETURNING (rolled back with the transaction)
			captured = append(captured, sql)
		}
	}
	_ = live.Callback().Query().After("gorm:query").Register("load:creator_capture_query", capture)
	_ = live.Callback().Row().After("gorm:row").Register("load:creator_capture_row", capture)

	var psychic uuid.UUID
	if live.Raw(`SELECT user_id FROM psychics LIMIT 1`).Row().Scan(&psychic) != nil {
		t.Skip("the load database has no advisor")
	}
	tx := live.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	analyzed := []string{"users", "creators", "creator_terms", "creator_codes", "short_links", "link_clicks", "creator_attributions", "creator_ledger", "creator_flags", "creator_payouts", "creator_bookings"}
	defer func() {
		// nothing of this test is ever committed, but ANALYZE writes its statistics outside the transaction:
		// refresh them so the seeded volume does not skew the planner for later tests on this database
		_ = tx.Rollback()
		for _, table := range analyzed {
			live.Exec("ANALYZE " + table)
		}
	}()

	steps := []struct {
		name string
		sql  string
		args []any
	}{
		{"customers", `INSERT INTO users (id, email, password_hash, role, terms_accepted_at, email_verified_at, created_at, updated_at)
			SELECT gen_random_uuid(), 'explain-customer-' || lpad(g::text, 6, '0') || '@load.staryield.test', 'x', 'client', now(), now(),
				now() - (g || ' minutes')::interval, now()
			FROM generate_series(1, 60000) g`, nil},
		{"numbering", `CREATE TEMP TABLE explain_creator_users ON COMMIT DROP AS
			SELECT id, row_number() OVER (ORDER BY email) AS n FROM users WHERE email LIKE 'explain-customer-%'`, nil},
		{"creators", `INSERT INTO creators (id, display_name, email, slug, platforms, status, founding, invited_at, created_at, updated_at)
			SELECT gen_random_uuid(), 'Explain Creator ' || g, 'explain-creator-' || g || '@load.staryield.test', 'explain-creator-' || g,
				'[{"platform":"instagram","handle":"explain"}]'::jsonb,
				(ARRAY['active','active','active','active','active','active','invited','paused','ended','active'])[1 + g % 10],
				g % 40 = 0, now() - (g || ' minutes')::interval, now() - (g || ' minutes')::interval, now()
			FROM generate_series(1, 6000) g`, nil},
		{"numbering creators", `CREATE TEMP TABLE explain_creators ON COMMIT DROP AS
			SELECT id, row_number() OVER (ORDER BY created_at, id) AS n FROM creators WHERE slug LIKE 'explain-creator-%'`, nil},
		{"terms", `INSERT INTO creator_terms (id, creator_id, version, commission_bps, window_days, milestone_set_id, credit_minutes, valid_from, reason)
			SELECT gen_random_uuid(), id, 1, 2000, 90, ?, 60, now() - interval '400 days', 'explain' FROM explain_creators`, []any{setID}},
		{"codes", `INSERT INTO creator_codes (id, creator_id, code, bonus_minutes, active)
			SELECT gen_random_uuid(), id, 'EX' || lpad(n::text, 6, '0'), 5, true FROM explain_creators`, nil},
		{"links", `INSERT INTO short_links (id, code, destination, label, clicks, creator_id, post_slug, created_at, updated_at)
			SELECT gen_random_uuid(), 'exc' || c.n || 'p' || k, '/', 'explain', 50, c.id, CASE WHEN k = 0 THEN '' ELSE 'post-' || k END, now(), now()
			FROM explain_creators c CROSS JOIN generate_series(0, 2) k`, nil},
		{"clicks", `INSERT INTO link_clicks (id, link_id, visitor_hash, device, is_bot, created_at)
			SELECT gen_random_uuid(), l.id, 'v' || g, 'mobile', g % 17 = 0, now() - (g || ' minutes')::interval
			FROM generate_series(1, 150000) g
			JOIN (SELECT id, row_number() OVER (ORDER BY id) AS r, count(*) OVER () AS total FROM short_links WHERE creator_id IN (SELECT id FROM explain_creators)) l
				ON l.r = 1 + (CASE WHEN g % 50 = 0 THEN 0 ELSE g * 7 END) % l.total`, nil},
		{"attributions", `INSERT INTO creator_attributions (customer_id, creator_id, source, attributed_at, window_ends_at)
			SELECT u.id, c.id, 'link', now() - (u.n || ' minutes')::interval, now() - (u.n || ' minutes')::interval + interval '90 days'
			FROM explain_creator_users u JOIN explain_creators c ON c.n = CASE WHEN u.n % 20 = 0 THEN 1 ELSE 1 + (u.n * 17) % 6000 END`, nil},
		{"ledger", `INSERT INTO creator_ledger (id, creator_id, type, status, customer_id, product, gross_cents, net_cents, rate_bps, amount_cents,
				approve_after, approved_at, paid_at, reversed_at, idempotency_key, created_at, updated_at)
			SELECT gen_random_uuid(), c.id, 'commission', s.status, u.id, 'starter pack', 999, 999, 2000, 200,
				CASE WHEN s.status = 'pending' THEN now() + ((g % 40) - 10 || ' days')::interval END,
				CASE WHEN s.status IN ('approved', 'paid') THEN now() - interval '1 day' END,
				CASE WHEN s.status = 'paid' THEN now() - interval '1 hour' END,
				CASE WHEN s.status = 'reversed' THEN now() - interval '1 hour' END,
				'explain:' || g, now() - (g || ' minutes')::interval, now()
			FROM generate_series(1, 150000) g
			JOIN LATERAL (SELECT (ARRAY['approved','approved','approved','approved','paid','paid','reversed','pending','pending','pending'])[1 + g % 10] AS status) s ON true
			JOIN explain_creators c ON c.n = CASE WHEN g % 50 = 0 THEN 1 ELSE 1 + (g * 31) % 6000 END
			JOIN explain_creator_users u ON u.n = 1 + g % 60000`, nil},
		{"flags", `INSERT INTO creator_flags (id, creator_id, kind, status, dedupe_key, resolved_at, created_at, updated_at)
			SELECT gen_random_uuid(), c.id, 'manual', CASE WHEN g % 3 = 0 THEN 'cleared' ELSE 'open' END, 'explain:' || g,
				CASE WHEN g % 3 = 0 THEN now() END, now() - (g || ' minutes')::interval, now()
			FROM generate_series(1, 400) g JOIN explain_creators c ON c.n = 1 + (g * 13) % 6000`, nil},
		// Phase 2: five scheduled payouts per creator (a tenth of them still open) and bookings of one advisor.
		{"payouts", `INSERT INTO creator_payouts (id, creator_id, kind, period, amount_cents, currency, target_currency, method, provider, status,
				provider_ref, idempotency_key, created_at, updated_at)
			SELECT gen_random_uuid(), c.id, 'scheduled', to_char(date '2027-01-01' + (p || ' months')::interval, 'YYYY-MM'), 2500 + p, 'USD', 'USD', 'ach', 'mercury',
				CASE WHEN (c.n + p) % 10 = 0 THEN 'submitted' ELSE 'paid' END, 'txn:' || c.n || '-' || p, '',
				now() - ((6 - p) || ' months')::interval, now() - ((6 - p) || ' days')::interval
			FROM explain_creators c CROSS JOIN generate_series(0, 4) p`, nil},
		{"bookings", `INSERT INTO creator_bookings (id, creator_id, psychic_id, starts_at, duration_minutes, status, idempotency_key, created_at, updated_at)
			SELECT gen_random_uuid(), c.id, ?, now() + (c.n || ' hours')::interval, 30, CASE WHEN c.n % 5 = 0 THEN 'missed' ELSE 'booked' END, 'explain-' || c.n, now(), now()
			FROM explain_creators c WHERE c.n <= 2000`, []any{psychic}},
	}
	for _, st := range steps {
		if err := tx.Exec(st.sql, st.args...).Error; err != nil {
			t.Fatalf("%s: %v", st.name, err)
		}
	}
	for _, table := range analyzed {
		tx.Exec("ANALYZE " + table)
	}
	var count int64
	tx.Raw(`SELECT count(*) FROM creator_ledger WHERE idempotency_key LIKE 'explain:%'`).Scan(&count)
	if count < 100000 {
		t.Fatalf("only %d ledger lines were generated", count)
	}

	// Sample: the busiest creator (slug explain-creator-1), a page of 50 creators, a customer of theirs.
	s := creatorSample{slug: "explain-creator-1", post: "post-1", code: "EX000001", psychic: psychic}
	tx.Raw(`SELECT id FROM creators WHERE slug = 'explain-creator-1'`).Row().Scan(&s.busy)
	rows, _ := tx.Raw(`SELECT id FROM creators WHERE slug LIKE 'explain-creator-%' ORDER BY created_at DESC, id DESC LIMIT 50`).Rows()
	for rows.Next() {
		var id uuid.UUID
		_ = rows.Scan(&id)
		s.page = append(s.page, id)
	}
	rows.Close()
	tx.Raw(`SELECT customer_id FROM creator_attributions WHERE creator_id = ? LIMIT 1`, s.busy).Row().Scan(&s.customer)
	var at time.Time
	var id string
	if tx.Raw(`SELECT created_at, id::text FROM creators ORDER BY created_at DESC, id DESC OFFSET 1000 LIMIT 1`).Row().Scan(&at, &id) == nil {
		s.cursor = repository.Cursor{At: at, ID: id}
	}
	if tx.Raw(`SELECT created_at, id::text FROM creator_ledger WHERE creator_id = ? ORDER BY created_at DESC, id DESC OFFSET 3 LIMIT 1`, s.busy).Row().Scan(&at, &id) == nil {
		s.ledgerCur = repository.Cursor{At: at, ID: id}
	} else {
		t.Fatalf("creator %s has too few ledger lines for a second page", s.busy)
	}
	if len(s.page) == 0 || s.busy == uuid.Nil {
		t.Fatalf("no sample: %+v", s)
	}

	repo := repository.NewCreatorRepository(tx)
	ctx := context.Background()
	for _, p := range creatorPlans() {
		mu.Lock()
		captured, recording = nil, true
		mu.Unlock()
		p.run(ctx, repo, s)
		mu.Lock()
		recording = false
		stmts := append([]string(nil), captured...)
		mu.Unlock()
		if len(stmts) == 0 {
			t.Fatalf("%s: no SQL captured", p.name)
		}
		var total float64
		for _, sql := range stmts {
			plan := explainTx(t, tx, p.name, sql)
			_, label := usesIndexOn(plan, "", "")
			total += plan.ExecutionTime
			if !seqScanAllowed[p.name] {
				walk(plan.Plan, func(n planNode) {
					if n.NodeType == "Seq Scan" && creatorBigTables[n.Relation] {
						t.Errorf("%s: sequential scan on %s: %s\n%s", p.name, n.Relation, label, sql)
					}
				})
			}
		}
		if d := time.Duration(total * float64(time.Millisecond)); d > p.budget {
			t.Errorf("%s: execution %s exceeds %s over %d statements", p.name, d, p.budget, len(stmts))
		}
		t.Logf("%-48s %7.2f ms  %d statements", p.name, total, len(stmts))
	}
}

// creatorChecks adds the single-statement creator queries to TestExplainHotQueries (on the dataset as it is;
// TestExplainCreatorsPopulated gives them volume and covers the multi-statement ones).
func creatorChecks(db *gorm.DB) []queryCheck {
	var ready bool
	db.Raw(`SELECT to_regclass('creators') IS NOT NULL`).Scan(&ready)
	if !ready {
		return nil // migration 0046 is not applied to the load database
	}
	s := creatorSample{busy: uuid.New(), slug: "explain-creator-1", post: "post-1", code: "EX000001", customer: uuid.New(),
		cursor: repository.Cursor{At: time.Now(), ID: uuid.NewString()}, ledgerCur: repository.Cursor{At: time.Now(), ID: uuid.NewString()}}
	var busy uuid.UUID
	if db.Raw(`SELECT creator_id FROM creator_ledger GROUP BY creator_id ORDER BY count(*) DESC LIMIT 1`).Row().Scan(&busy) == nil && busy != uuid.Nil {
		s.busy = busy
	}
	single := map[string]bool{"creators: admin list": true, "creators: admin list (active)": true, "creators: admin list (page 25)": true,
		"creators: ledger page": true, "creators: ledger page (commission, page 2)": true, "creators: approval claim": true,
		"creators: click resolve": true, "creators: code lookup": true, "creators: attribution of a customer": true,
		"payouts: global list (status)": true, "payouts: creator page": true, "payouts: open (polling)": true, "bookings: next booking": true,
		"bookings: advisor slots (14 days)": true}
	var out []queryCheck
	for _, p := range creatorPlans() {
		if !single[p.name] {
			continue
		}
		out = append(out, queryCheck{p.name, p.budget, func(ctx context.Context, d *gorm.DB) {
			p.run(ctx, repository.NewCreatorRepository(d), s)
		}})
	}
	return out
}
