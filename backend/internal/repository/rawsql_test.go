package repository

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// allowedRawSQL lists every function that builds SQL by hand (.Raw / .Exec)
// and how many such calls it makes. Queries go through the GORM builder; the
// exceptions below are reporting aggregates (CTEs, FILTER, date_trunc
// buckets, window functions) the builder cannot express. All of them bind
// values as parameters, and identifiers they splice in come from allow-lists
// (validIntervals, groupColumns, bucketExpr) — never from user input.
//
// Adding a raw query means adding it here, in review, with that guarantee.
var allowedRawSQL = map[string]int{
	// Chat delivery. The data-modifying CTE must allocate the sequence,
	// update unread totals and insert atomically. LATERAL keeps the batch
	// probes index-bound per participant, including on sparsely populated
	// unique keys. All values are bound. Routes and projections are constants.
	"chat_append.go:GormChatRepository.writeMessages": 1,
	"chat_batch.go:GormChatRepository.loadReplays":    1,
	"chat_batch.go:GormChatRepository.loadUnread":     1,
	// revisions 4.0: notification hardening. Batched retention delete (ordered,
	// SKIP LOCKED), the idempotent broadcast chunk insert (multi-row INSERT …
	// ON CONFLICT … DO NOTHING RETURNING, which the builder cannot return
	// per-row), the cursor/heartbeat update in the same transaction and the
	// per-broadcast advisory lock. Every value is bound as a parameter; the only
	// spliced fragment is the constant retentionSelect.
	"notifications.go:GormNotificationRepository.BroadcastHeartbeat":   1,
	"notifications.go:GormNotificationRepository.DeleteOlderThan":      1,
	"notifications.go:GormNotificationRepository.ExpiredBatch":         1,
	"notifications.go:GormNotificationRepository.InsertBroadcastChunk": 2,
	"notifications.go:GormNotificationRepository.WithBroadcastLock":    2,
	// revisions 3.0: calculator analytics. Multi-row INSERT … ON CONFLICT
	// upserts of the visitor roll-up, UPDATE … FROM (VALUES …) user links and
	// report aggregates (CTEs, FILTER, LATERAL, DISTINCT ON, date_trunc with a
	// unit from the calUnits allow-list). Every value is bound as a parameter;
	// the only spliced fragments are constants and the dim/column allow-lists.
	"calculators.go:GormCalculatorRepository.ByLink":          1,
	"calculators.go:GormCalculatorRepository.BySource":        1,
	"calculators.go:GormCalculatorRepository.Conversions":     1,
	"calculators.go:GormCalculatorRepository.DeleteOlderThan": 1,
	"calculators.go:GormCalculatorRepository.LinkSignup":      1,
	"calculators.go:GormCalculatorRepository.PurgeForUser":    2,
	"calculators.go:GormCalculatorRepository.Series":          1,
	"calculators.go:GormCalculatorRepository.SignupSeries":    1,
	"calculators.go:GormCalculatorRepository.dimRows":         1,
	"calculators.go:GormCalculatorRepository.linkVisitors":    1,
	"calculators.go:GormCalculatorRepository.resolveLandings": 2,
	"calculators.go:GormCalculatorRepository.upsertVisitors":  1,
	"calculators.go:GormCalculatorRepository.upsertVisits":    1,
	// Product analytics and admin reports (time buckets from validIntervals).
	// One PostgreSQL grouping-sets report with per-account attribution windows and percentile_cont. All input is bound.
	"quiz.go:GormAnalyticsRepository.Quiz":            1,
	"analytics.go:GormAnalyticsRepository.Funnel":     1,
	"analytics.go:GormAnalyticsRepository.Timeseries": 1,
	"analytics.go:GormAnalyticsRepository.TopEvents":  1,
	"analytics.go:GormReportRepository.Daily":         1,
	"analytics.go:GormReportRepository.Overview":      6,
	"analytics.go:GormReportRepository.keyed":         1,
	// Advisor overview KPIs: DISTINCT ON + EXISTS cohorts and a lag()/
	// percentile_cont median; values are bound with sql.Named, no identifiers.
	"stats.go:GormStatsRepository.FreeToPaid":     1,
	"stats.go:GormStatsRepository.PaidToRetained": 1,
	"stats.go:GormStatsRepository.RepeatGap":      1,
	// Creator partner program: a transaction-scoped advisory lock (founding
	// quota), DISTINCT ON for the terms in force, EXISTS card matching and the
	// admin/portal aggregates (FILTER, one grouped statement per page instead of
	// per row). Every value is bound as a parameter; no identifiers are spliced.
	// Creator program phase 2 (payouts, reports, fraud checks, bookings): set-based
	// statements the builder cannot express (UPDATE … FROM (VALUES …), UPDATE …
	// RETURNING with SKIP LOCKED, CTEs with FILTER, advisory locks, make_interval).
	// Every value is bound as a parameter; nothing is spliced.
	"creators_payouts.go:GormCreatorRepository.BookingOverlaps":      2,
	"creators_payouts.go:GormCreatorRepository.ClaimPayoutRun":       2,
	"creators_payouts.go:GormCreatorRepository.ClaimTaxReminders":    1,
	"creators_payouts.go:GormCreatorRepository.CodeLeakRows":         1,
	"creators_payouts.go:GormCreatorRepository.ExpireBookings":       1,
	"creators_payouts.go:GormCreatorRepository.ExpiredTaxForms":      1,
	"creators_payouts.go:GormCreatorRepository.FarmingRows":          1,
	"creators_payouts.go:GormCreatorRepository.LinePayouts":          1,
	"creators_payouts.go:GormCreatorRepository.LinkLines":            1,
	"creators_payouts.go:GormCreatorRepository.LockPayableLines":     1,
	"creators_payouts.go:GormCreatorRepository.PayableBalances":      1,
	"creators_payouts.go:GormCreatorRepository.RefundActiveCreators": 1,
	"creators_payouts.go:GormCreatorRepository.RefundSpikeRows":      1,
	"creators_payouts.go:GormCreatorRepository.ReportRows":           1,
	"creators_payouts.go:GormCreatorRepository.ReservedMinutes":      1,
	"creators_payouts.go:GormCreatorRepository.SpendPartnerMinute":   1,
	"creators.go:GormCreatorRepository.CountFoundingUsed":            1,
	"creators.go:GormCreatorRepository.CurrentTerms":                 1,
	"creators.go:GormCreatorRepository.OwnCardUsed":                  1,
	"creators_admin.go:GormCreatorRepository.CustomersPage":          1,
	"creators_admin.go:GormCreatorRepository.LinkStats":              2,
	"creators_admin.go:GormCreatorRepository.Metrics":                1,
	"creators_admin.go:GormCreatorRepository.Summary":                3,
	"creators_admin.go:GormCreatorRepository.setRows":                1,
	"creators_portal.go:GormCreatorRepository.Earnings":              1,
	"creators_portal.go:GormCreatorRepository.Funnel":                3,
	// Growth reports (bucketExpr allow-list).
	"growth.go:GormGrowthRepository.ByCampaign":     1,
	"growth.go:GormGrowthRepository.ByLink":         1,
	"growth.go:GormGrowthRepository.BySource":       3,
	"growth.go:GormGrowthRepository.CampaignInUse":  1,
	"growth.go:GormGrowthRepository.Devices":        1,
	"growth.go:GormGrowthRepository.OrganicSignups": 1,
	"growth.go:GormGrowthRepository.Referrers":      1,
	"growth.go:GormGrowthRepository.Series":         3,
	"growth.go:GormGrowthRepository.Totals":         1,
	// Audience insights and advisor analytics (groupColumns, bucketExpr).
	"insights.go:GormInsightsRepository.ActiveUserSeries":      1,
	"insights.go:GormInsightsRepository.Activity":              1,
	"insights.go:GormInsightsRepository.AgeBuckets":            1,
	"insights.go:GormInsightsRepository.BirthDays":             1,
	"insights.go:GormInsightsRepository.ClientHistoryWith":     1,
	"insights.go:GormInsightsRepository.Devices":               1,
	"insights.go:GormInsightsRepository.Engagement":            1,
	"insights.go:GormInsightsRepository.GroupUsers":            1,
	"insights.go:GormInsightsRepository.PsychicClients":        1,
	"insights.go:GormInsightsRepository.PsychicEarningsSeries": 1,
	"insights.go:GormInsightsRepository.PsychicHours":          1,
	"insights.go:GormInsightsRepository.PsychicSessions":       1,
	"insights.go:GormInsightsRepository.PsychicTopClients":     1,
	"insights.go:GormInsightsRepository.PsychicsUsedBy":        1,
	"insights.go:GormInsightsRepository.Retention":             2,
	"insights.go:GormInsightsRepository.SignupSeries":          1,
	"insights.go:GormInsightsRepository.Sources":               1,
	"insights.go:GormInsightsRepository.TopUsers":              1,
	"insights.go:GormInsightsRepository.UserDevices":           1,
	"insights.go:GormInsightsRepository.UserStats":             1,
	// revisions 3.0: site settings. Sponsored (free mode) chat totals; every
	// value is a bound parameter.
	"analytics.go:GormReportRepository.SponsoredUsage": 1,
	"site.go:GormSiteRepository.SponsoredEarnings":     1,
	"site.go:GormSiteRepository.SponsoredTotals":       1,
	// revisions 3.3: messages outside a live chat. Index-backed counters and an
	// EXISTS probe (chat_messages_off_session_*_idx, chat_sessions_conversation_idx);
	// every value is a bound parameter, no identifiers.
	"chat.go:GormChatRepository.CountOffSession":     1,
	"chat.go:GormChatRepository.HasStartedSession":   1,
	"site.go:GormSiteRepository.OffSessionLimitHits": 1,
	"site.go:GormSiteRepository.OffSessionTotals":    1,
	// revisions 3.0: support desk. Index-only counters in one statement and a
	// batched DELETE ... FOR UPDATE SKIP LOCKED; every value is bound, no identifiers.
	"support.go:GormSupportRepository.DeleteClosed": 1,
	"support.go:GormSupportRepository.Summary":      1,
	// revisions 5.0: credit lots. ApplyDeltas is one statement (data-modifying
	// CTE: relative lot UPDATE … FROM (VALUES …) whose RETURNING rows feed the
	// append-only allocation INSERT), so a movement's lot work is one round trip
	// and an allocation exists only for a lot that really changed. Reconcile runs
	// two index-backed statements per chunk of wallets (bounds: the upper
	// bound of the chunk; Mismatches: one range aggregate of the chunk's lots
	// hash-joined to its wallets). Every value is bound
	// as a parameter; the only spliced fragment is the placeholder list of the
	// VALUES rows, built from the number of lots touched.
	"lots.go:GormLotRepository.ApplyDeltas": 1,
	"lots.go:GormLotRepository.Mismatches":  1,
	"lots.go:GormLotRepository.bounds":      1,
	// --- growth: lifecycle and onboarding ---
	// Due queries (EXISTS probes against lifecycle_messages and chat_sessions,
	// each starting from an index range), the claim insert (multi-row INSERT ...
	// ON CONFLICT DO NOTHING RETURNING), the idempotent reader upsert, the
	// statistics and funnel aggregates, the checklist facts and the job's
	// advisory lock. Every value is a bound parameter; the only spliced
	// fragments are constants and the placeholder list of the claim rows.
	"lifecycle.go:GormLifecycleRepository.Claim":         1,
	"lifecycle.go:GormLifecycleRepository.Due":           1,
	"lifecycle.go:GormLifecycleRepository.Funnel":        1,
	"lifecycle.go:GormLifecycleRepository.Onboarding":    1,
	"lifecycle.go:GormLifecycleRepository.RecordReaders": 1,
	"lifecycle.go:GormLifecycleRepository.Stats":         1,
	"lifecycle.go:GormLifecycleRepository.WithRunLock":   2,
	// --- end growth: lifecycle and onboarding ---
	// revisions 5.0: revenue report (§24.5). Period aggregates over indexed
	// columns (FILTER, percentile_cont, date_trunc with a unit from the
	// RevenueUnits allow-list, a UNION ALL of the two recognized-revenue
	// sources, EXISTS probes on the purchases index). Every value is a bound
	// parameter; the only spliced fragments are constants and the unit.
	"revenue.go:GormRevenueRepository.AdvisorNetCredits":  1,
	"revenue.go:GormRevenueRepository.DeferredMillicents": 2,
	"revenue.go:GormRevenueRepository.Disputes":           1,
	"revenue.go:GormRevenueRepository.FreeTrial":          1,
	"revenue.go:GormRevenueRepository.PackRefunds":        1,
	"revenue.go:GormRevenueRepository.Packs":              1,
	"revenue.go:GormRevenueRepository.RefundRequests":     1,
	"revenue.go:GormRevenueRepository.Sales":              1,
	"revenue.go:GormRevenueRepository.WelcomeOffer":       1,
	"revenue.go:GormRevenueRepository.series":             1,
}

// rawSQLInventory returns "file:Receiver.Func" → number of .Raw/.Exec calls
// in the non-test files of this package.
func rawSQLInventory(t *testing.T) map[string]int {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	out := map[string]int{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			name := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) == 1 {
				typ := fn.Recv.List[0].Type
				if star, ok := typ.(*ast.StarExpr); ok {
					typ = star.X
				}
				if id, ok := typ.(*ast.Ident); ok {
					name = id.Name + "." + name
				}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Raw" || sel.Sel.Name == "Exec") {
					out[path+":"+name]++
				}
				return true
			})
		}
	}
	return out
}

// TestRawSQLIsAllowListed fails when a repository builds SQL by hand outside
// the reviewed allow-list (or an allow-listed query disappeared, so the list
// stays exact).
func TestRawSQLIsAllowListed(t *testing.T) {
	got := rawSQLInventory(t)
	if os.Getenv("RAWSQL_DUMP") != "" {
		keys := make([]string, 0, len(got))
		for k := range got {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("\t%q: %d,\n", k, got[k])
		}
	}
	var problems []string
	for k, n := range got {
		allowed, ok := allowedRawSQL[k]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("%s builds %d raw SQL statement(s); use the GORM builder or allow-list it with a justification", k, n))
		case n > allowed:
			problems = append(problems, fmt.Sprintf("%s builds %d raw SQL statements (allowed %d)", k, n, allowed))
		}
	}
	for k, allowed := range allowedRawSQL {
		if got[k] < allowed {
			problems = append(problems, fmt.Sprintf("%s is allow-listed for %d raw SQL statement(s) but has %d; tighten the allow-list", k, allowed, got[k]))
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Fatalf("raw SQL guard:\n%s", strings.Join(problems, "\n"))
	}
}
