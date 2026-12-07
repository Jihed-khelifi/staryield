package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// Per-advisor commission, the share the advisor keeps (docs/advisor-commission.md): admin edit with
// step-up and audit, the split applied per advisor, snapshots on in-flight
// sessions and orders, and the admin totals.

func (c *client) setCommission(advisorID string, percent int) response {
	c.e.t.Helper()
	return c.call(http.MethodPatch, "/api/v1/admin/psychics/"+advisorID, map[string]any{"advisor_commission_percent": percent})
}

// settledChat starts a chat with the advisor, ends it right after the first
// (paid) minute and returns the session id's summary.
func settledChat(t *testing.T, e *env, advisor, client *client) service.SessionSummary {
	t.Helper()
	_, _, _, _, started := startedSessionOn(t, e, advisor, client)
	var sum service.SessionSummary
	client.must(http.StatusOK, http.MethodPost, "/api/v1/chat/sessions/"+started.ID.String()+"/end", nil, &sum)
	if sum.Session.Status != "settled" {
		t.Fatalf("summary: %+v", sum.Session)
	}
	return sum
}

func advisorEarnings(t *testing.T, advisor *client) service.EarningsReport {
	t.Helper()
	var r service.EarningsReport
	advisor.must(http.StatusOK, http.MethodGet, "/api/v1/psychic/earnings", nil, &r)
	return r
}

func TestAdminSetsAdvisorCommissionWithStepUpAndAudit(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()
	slug := uniq("comm")
	var created service.AdminPsychicView
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/psychics", map[string]any{"email": slug + "@example.com", "password": strongPassword,
		"name": "Comm " + slug, "slug": slug, "rate_per_minute": 30}, &created)
	if created.AdvisorCommissionPercent != e.app.Config.Billing.DefaultAdvisorCommissionPercent || created.AdvisorCommissionPercent != 60 {
		t.Fatalf("new advisors start at the configured default: %d", created.AdvisorCommissionPercent)
	}
	id := created.ID.String()

	// Creating with an explicit commission also needs step-up (the admin just logged in: window open).
	withCommission := uniq("comm")
	var custom service.AdminPsychicView
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/psychics", map[string]any{"email": withCommission + "@example.com", "password": strongPassword,
		"name": "Comm " + withCommission, "slug": withCommission, "rate_per_minute": 30, "advisor_commission_percent": 70}, &custom)
	if custom.AdvisorCommissionPercent != 70 {
		t.Fatalf("created with commission: %d", custom.AdvisorCommissionPercent)
	}

	// Step-up window passed: the field needs a fresh second factor; other fields do not.
	e.clock.Advance(11 * time.Minute)
	if r := admin.setCommission(id, 75); r.status != http.StatusForbidden || r.errCode(t) != "step_up_required" {
		t.Fatalf("commission without step-up: %d %s", r.status, r.body)
	}
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"headline": "Tarot"}, nil)

	admin.stepUp()
	for _, bad := range []int{101, -1} {
		r := admin.setCommission(id, bad)
		if r.status != http.StatusUnprocessableEntity {
			t.Fatalf("commission %d: %d %s", bad, r.status, r.body)
		}
		var body struct {
			Error struct {
				Details struct {
					Fields map[string]string `json:"fields"`
				} `json:"details"`
			} `json:"error"`
		}
		r.decode(t, &body)
		if body.Error.Details.Fields["advisor_commission_percent"] == "" {
			t.Fatalf("field error missing for %d: %s", bad, r.body)
		}
	}
	if r := admin.call(http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"advisor_commission_percent": "ten"}); r.status != http.StatusBadRequest && r.status != http.StatusUnprocessableEntity {
		t.Fatalf("non-numeric commission: %d %s", r.status, r.body)
	}

	var updated service.AdminPsychicView
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"advisor_commission_percent": 75}, &updated)
	if updated.AdvisorCommissionPercent != 75 {
		t.Fatalf("updated: %d", updated.AdvisorCommissionPercent)
	}
	// Saving the same value again is not a change: no second audit entry.
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"advisor_commission_percent": 75}, nil)
	// 0 and 100 are valid bounds.
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"advisor_commission_percent": 0}, nil)
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/psychics/"+id, map[string]any{"advisor_commission_percent": 100}, nil)

	var got service.AdminPsychicView
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/psychics/"+id, nil, &got)
	var list struct {
		Items []service.AdminPsychicView `json:"items"`
	}
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/psychics?q="+slug, nil, &list)
	if got.AdvisorCommissionPercent != 100 || len(list.Items) != 1 || list.Items[0].AdvisorCommissionPercent != 100 {
		t.Fatalf("detail %d, list %+v", got.AdvisorCommissionPercent, list.Items)
	}

	var audit service.Page[service.AuditView]
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/audit-logs?action=psychic.commission_changed&target_id="+id, nil, &audit)
	if len(audit.Items) != 3 {
		t.Fatalf("want 3 commission audits (60>75, 75>0, 0>100), got %d: %+v", len(audit.Items), audit.Items)
	}
	// Newest first.
	for i, want := range [][2]float64{{0, 100}, {75, 0}, {60, 75}} {
		m := audit.Items[i].Metadata
		if m["before"] != want[0] || m["after"] != want[1] {
			t.Fatalf("audit %d: %v, want before %v after %v", i, m, want[0], want[1])
		}
	}

	// The commission is never part of the public profile.
	var public map[string]any
	e.client().must(http.StatusOK, http.MethodGet, "/api/v1/psychics/"+slug, nil, &public)
	if _, leaked := public["advisor_commission_percent"]; leaked {
		t.Fatalf("public profile leaks the commission: %v", public)
	}
}

func TestAdvisorCommissionAppliesPerAdvisorAndSnapshots(t *testing.T) {
	e := newEnv(t)
	e.ensurePacks()
	admin := e.createAdmin()
	a, b := e.createPsychic(40), e.createPsychic(40)
	if r := admin.setCommission(a.user.ID.String(), 75); r.status != http.StatusOK {
		t.Fatalf("set A: %d %s", r.status, r.body)
	}
	client := e.registerClient()
	client.buyCredits(600)
	e.app.DB.Exec("UPDATE wallets SET free_minutes = 0 WHERE user_id = ?", client.user.ID)

	var overviewBefore struct {
		Net        int64 `json:"psychic_net_credits"`
		Commission int64 `json:"platform_commission_credits"`
	}
	window := "?from=" + e.clock.Now().Add(-time.Hour).Format(time.RFC3339) + "&to=" + e.clock.Now().Add(24*time.Hour).Format(time.RFC3339)
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/reports/overview"+window, nil, &overviewBefore)

	// One billed minute is 40 credits: A (75 %) keeps 30, B (60 %, the default) keeps 24.
	settledChat(t, e, a, client)
	settledChat(t, e, b, client)
	ea, eb := advisorEarnings(t, a), advisorEarnings(t, b)
	if ea.Summary.NetCredits != 30 || ea.Summary.CommissionCredits != 10 || ea.Entries.Items[0].Share != 75 {
		t.Fatalf("A: %+v %+v", ea.Summary, ea.Entries.Items[0])
	}
	if eb.Summary.NetCredits != 24 || eb.Summary.CommissionCredits != 16 || eb.Entries.Items[0].Share != 60 {
		t.Fatalf("B: %+v %+v", eb.Summary, eb.Entries.Items[0])
	}

	// In flight: the session keeps the 75 % it was requested at, whatever the
	// admin sets while it runs; the live payload and the final earning agree.
	_, _, _, _, started := startedSessionOn(t, e, a, client)
	admin.stepUp()
	if r := admin.setCommission(a.user.ID.String(), 90); r.status != http.StatusOK {
		t.Fatalf("change A mid-session: %d %s", r.status, r.body)
	}
	var live service.SessionView
	a.must(http.StatusOK, http.MethodGet, "/api/v1/chat/sessions/"+started.ID.String(), nil, &live)
	if live.PsychicEarnings == nil || *live.PsychicEarnings != 30 {
		t.Fatalf("live earnings use the snapshot: %+v", live.PsychicEarnings)
	}
	client.must(http.StatusOK, http.MethodPost, "/api/v1/chat/sessions/"+started.ID.String()+"/end", nil, nil)
	a.must(http.StatusOK, http.MethodGet, "/api/v1/chat/sessions/"+started.ID.String(), nil, &live)
	if live.Status != "settled" || live.PsychicEarnings == nil || *live.PsychicEarnings != 30 {
		t.Fatalf("in-flight session settled at the new rate: %+v", live.PsychicEarnings)
	}
	// A new session picks up the new 90 % (36 credits).
	settledChat(t, e, a, client)
	ea = advisorEarnings(t, a)
	if ea.Summary.NetCredits != 30+30+36 || ea.Summary.CommissionCredits != 10+10+4 {
		t.Fatalf("A after change: %+v", ea.Summary)
	}

	// The admin's totals add up row by row: A 96 + B 24 net, 24 + 16 platform fee.
	var overviewAfter struct {
		Net        int64 `json:"psychic_net_credits"`
		Commission int64 `json:"platform_commission_credits"`
	}
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/reports/overview"+window, nil, &overviewAfter)
	if overviewAfter.Net-overviewBefore.Net != 96+24 || overviewAfter.Commission-overviewBefore.Commission != 24+16 {
		t.Fatalf("overview deltas: net %d commission %d", overviewAfter.Net-overviewBefore.Net, overviewAfter.Commission-overviewBefore.Commission)
	}
	var adminEarnings service.EarningsReport
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/psychics/"+a.user.ID.String()+"/earnings", nil, &adminEarnings)
	if adminEarnings.Summary.NetCredits != 96 || adminEarnings.Summary.CommissionCredits != 24 {
		t.Fatalf("admin earnings: %+v", adminEarnings.Summary)
	}
}

func TestCustomRequestKeepsTheCommissionItWasOrderedAt(t *testing.T) {
	e := newEnv(t)
	e.ensurePacks()
	admin := e.createAdmin()
	advisor := e.createPsychic(30)
	if r := admin.setCommission(advisor.user.ID.String(), 80); r.status != http.StatusOK {
		t.Fatalf("set commission: %d %s", r.status, r.body)
	}
	var svc service.ServiceView
	admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/psychics/"+advisor.user.ID.String()+"/services",
		map[string]any{"name": "Dream Decode", "subtitle": "Symbolic Analysis", "description": "Send your dream.", "price_credits": 100}, &svc)
	client := e.registerClient()
	client.buyCredits(250)

	order := func() service.CustomRequestView {
		var o service.CustomRequestView
		client.must(http.StatusCreated, http.MethodPost, "/api/v1/custom-requests", map[string]any{"service_id": svc.ID, "idempotency_key": uniq("order-key-")}, &o)
		return o
	}
	first := order()
	// The admin lowers the commission after the order and before delivery: the order keeps 80 %.
	admin.stepUp()
	if r := admin.setCommission(advisor.user.ID.String(), 50); r.status != http.StatusOK {
		t.Fatalf("lower commission: %d %s", r.status, r.body)
	}
	advisor.must(http.StatusOK, http.MethodPost, "/api/v1/custom-requests/"+first.ID.String()+"/accept", nil, nil)
	advisor.must(http.StatusOK, http.MethodPost, "/api/v1/custom-requests/"+first.ID.String()+"/deliver", map[string]any{"delivery": "Your answer."}, nil)
	if r := advisorEarnings(t, advisor); r.Summary.NetCredits != 80 || r.Summary.CommissionCredits != 20 || r.Entries.Items[0].Share != 80 {
		t.Fatalf("delivered at the snapshot: %+v %+v", r.Summary, r.Entries.Items[0])
	}
	// A refund reverses exactly what was credited, not what the current rate would give.
	client.must(http.StatusOK, http.MethodPost, "/api/v1/custom-requests/"+first.ID.String()+"/dispute", map[string]any{"reason": "Not what I asked for."}, nil)
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/custom-requests/"+first.ID.String()+"/resolve", map[string]any{"refund": true, "note": "Goodwill"}, nil)
	if r := advisorEarnings(t, advisor); r.Summary.NetCredits != 0 || r.Summary.CommissionCredits != 0 {
		t.Fatalf("reversal: %+v", r.Summary)
	}
	// A new order uses the new 50 %.
	second := order()
	advisor.must(http.StatusOK, http.MethodPost, "/api/v1/custom-requests/"+second.ID.String()+"/accept", nil, nil)
	advisor.must(http.StatusOK, http.MethodPost, "/api/v1/custom-requests/"+second.ID.String()+"/deliver", map[string]any{"delivery": "Another."}, nil)
	if r := advisorEarnings(t, advisor); r.Summary.NetCredits != 50 || r.Summary.CommissionCredits != 50 {
		t.Fatalf("second order: %+v", r.Summary)
	}
}
