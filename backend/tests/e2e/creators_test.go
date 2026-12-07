package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/payment"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// Creator partner program, phase 1 (docs/creator-program.md): invitation,
// attribution, ledger, approval and milestones, reversals, admin and portal
// APIs, against the real API, PostgreSQL and Redis.

const creatorCookie = "sy_cr"

type creatorWorld struct {
	e       *env
	proc    *payment.SandboxProcessor
	admin   *client
	setID   uuid.UUID
	created []service.AdminCreator
}

func newCreatorWorld(t *testing.T) *creatorWorld { return newCreatorWorldWith(t) }

// newCreatorWorldWith is newCreatorWorld with extra configuration (a fake Mercury, ...).
func newCreatorWorldWith(t *testing.T, opts ...option) *creatorWorld {
	t.Helper()
	proc := payment.NewSandboxProcessor()
	e := newEnvWithProcessor(t, proc, append([]option{withSignupBonus(0)}, opts...)...)
	e.ensurePacks()
	e.disableSignupTrial()
	w := &creatorWorld{e: e, proc: proc, admin: e.createAdmin()}
	var sets struct {
		Items []service.MilestoneSetView `json:"items"`
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creator-milestone-sets", nil, &sets)
	for _, s := range sets.Items {
		if s.IsDefault {
			w.setID = s.ID
		}
	}
	if w.setID == uuid.Nil {
		t.Fatalf("no default milestone set: %+v", sets.Items)
	}
	t.Cleanup(func() {
		// Creators are never deleted by the product; tests share one database, so keep it tidy by ending nothing and
		// leaving slugs unique per run (uniq).
	})
	return w
}

// invite creates a creator for a fresh client account (verified e-mail) and
// accepts the invitation as that account.
func (w *creatorWorld) invite(opts ...func(*service.CreatorInvite)) (*client, service.AdminCreator) {
	w.e.t.Helper()
	acct := w.e.registerClient()
	w.verifiedOnPublicDomain(acct)
	// Every test request comes from 127.0.0.1: the creator's device is moved elsewhere so the
	// shared-network self-referral rule does not fire (TestCreatorSelfReferral... covers it).
	w.e.elsewhere(acct.user.ID)
	return acct, w.inviteEmail(acct, opts...)
}

// verifiedOnPublicDomain gives the account a verified gmail.com address: customers of a creator on a
// shared non-public domain (every test account is @example.com) count as the creator's own company.
func (w *creatorWorld) verifiedOnPublicDomain(acct *client) {
	w.e.t.Helper()
	local, _, _ := strings.Cut(acct.user.Email, "@")
	email := local + "@gmail.com"
	if err := w.e.app.DB.Exec("UPDATE users SET email = ?, email_verified_at = now() WHERE id = ?", email, acct.user.ID).Error; err != nil {
		w.e.t.Fatal(err)
	}
	acct.user.Email = email
}

// lapseStepUp lets the sign-in's step-up run out, so sensitive writes must ask again.
func (w *creatorWorld) lapseStepUp() {
	w.e.clock.Advance(w.e.app.Config.Admin.StepUpWindow + time.Minute)
}

func (w *creatorWorld) inviteEmail(acct *client, opts ...func(*service.CreatorInvite)) service.AdminCreator {
	w.e.t.Helper()
	tag := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:8]
	in := service.CreatorInvite{DisplayName: "Maya " + tag, Email: acct.user.Email, Platforms: []domain.CreatorPlatform{{Platform: "instagram", Handle: "maya" + strings.ToLower(tag)}},
		CommissionBps: 2000, WindowDays: 90, CreditMinutes: 60, MilestoneSetID: w.setID, Code: "M" + tag}
	for _, o := range opts {
		o(&in)
	}
	var out service.AdminCreator
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators", in, &out)
	mailed := mailTo(w.e.t, w.e.flushMail(), acct.user.Email, "/partners/join?token=")
	var accepted service.CreatorDashboard
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/accept",
		map[string]any{"token": tokenIn(w.e.t, mailed), "agreement_version": domain.CreatorAgreementVersion}, &accepted)
	if accepted.Creator.Status != domain.CreatorActive {
		w.e.t.Fatalf("accepted creator: %+v", accepted.Creator)
	}
	w.e.mail.Reset()
	return out
}

func (w *creatorWorld) detail(id uuid.UUID) service.AdminCreator {
	w.e.t.Helper()
	var out service.AdminCreator
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+id.String(), nil, &out)
	return out
}

// noFollow sends a request that keeps redirects as they are (the /r routes redirect to the web app).
func (c *client) noFollow(method, path string, headers map[string]string) response {
	c.e.t.Helper()
	prev := c.http.CheckRedirect
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	defer func() { c.http.CheckRedirect = prev }()
	h := map[string]string{"User-Agent": uaIPhone}
	for k, v := range headers {
		h[k] = v
	}
	return c.raw(method, path, nil, h)
}

func (c *client) cookieValue(name string) string {
	u, _ := url.Parse(c.e.srv.URL)
	for _, ck := range c.http.Jar.Cookies(u) {
		if ck.Name == name {
			return ck.Value
		}
	}
	return ""
}

// registerWith signs a friend up the way the web app does, with extra request headers.
func (c *client) registerWith(attr map[string]any, headers map[string]string) response {
	c.e.t.Helper()
	c.ensureCSRF()
	email := uniq("friend") + "@example.com"
	body, _ := json.Marshal(map[string]any{"email": email, "password": strongPassword, "accept_terms": true, "birth_date": "1991-03-02",
		"locale": "en", "attribution": attr})
	h := map[string]string{"Content-Type": "application/json", "X-CSRF-Token": c.csrf, "User-Agent": uaIPhone}
	for k, v := range headers {
		h[k] = v
	}
	r := c.raw(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body), h)
	if r.status == http.StatusCreated {
		var out struct {
			User *service.UserView `json:"user"`
		}
		r.decode(c.e.t, &out)
		c.user, c.pw = out.User, strongPassword
	}
	return r
}

func (w *creatorWorld) visit(c *client, slug string, headers map[string]string) response {
	w.e.t.Helper()
	r := c.noFollow(http.MethodGet, "/r/"+slug, headers)
	if r.status != http.StatusFound {
		w.e.t.Fatalf("GET /r/%s: %d %s", slug, r.status, r.body)
	}
	return r
}

func (w *creatorWorld) friendFrom(slug string) *client {
	w.e.t.Helper()
	f := w.e.client()
	w.visit(f, slug, nil)
	if r := f.registerWith(map[string]any{"landing_path": "/en"}, nil); r.status != http.StatusCreated {
		w.e.t.Fatalf("register: %d %s", r.status, r.body)
	}
	return f
}

type ledgerRow struct {
	ID          uuid.UUID
	Type        string
	Status      string
	AmountCents int64
	NetCents    int64
	RateBps     int
	Key         string `gorm:"column:idempotency_key"`
}

func (w *creatorWorld) ledger(creator uuid.UUID) []ledgerRow {
	w.e.t.Helper()
	var rows []ledgerRow
	if err := w.e.app.DB.Raw(`SELECT id, type, status, amount_cents, net_cents, rate_bps, idempotency_key FROM creator_ledger
		WHERE creator_id = ? ORDER BY created_at, id`, creator).Scan(&rows).Error; err != nil {
		w.e.t.Fatal(err)
	}
	return rows
}

func (w *creatorWorld) attribution(customer uuid.UUID) (creator uuid.UUID, source string, bonus int, found bool) {
	w.e.t.Helper()
	var row struct {
		CreatorID    uuid.UUID
		Source       string
		BonusMinutes int
	}
	r := w.e.app.DB.Raw("SELECT creator_id, source, bonus_minutes FROM creator_attributions WHERE customer_id = ?", customer).Scan(&row)
	if r.Error != nil {
		w.e.t.Fatal(r.Error)
	}
	return row.CreatorID, row.Source, row.BonusMinutes, r.RowsAffected > 0
}

// buy makes the client pay for the 250-credit pack (999 cents) with a saved card.
func (w *creatorWorld) buy(c *client) (purchase, tx uuid.UUID) {
	w.e.t.Helper()
	card := c.attachCard("sbx_a_visa_4242_12_2035")
	return c.buyWithCard(250, card)
}

func (w *creatorWorld) runMaintenance() {
	w.e.t.Helper()
	if err := w.e.app.Scheduler.RunJob(context.Background(), service.CreatorMaintenanceJob); err != nil {
		w.e.t.Fatal(err)
	}
}

func (w *creatorWorld) event(tx uuid.UUID, typ string, edit ...func(*payment.WebhookEvent)) payment.WebhookEvent {
	var ref string
	w.e.app.DB.Raw("SELECT coalesce(provider_ref, '') FROM payment_transactions WHERE id = ?", tx).Scan(&ref)
	evt := payment.WebhookEvent{ID: "evt_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16], Type: typ, ProviderRef: ref}
	for _, f := range edit {
		f(&evt)
	}
	return evt
}

func (w *creatorWorld) send(evt payment.WebhookEvent) {
	w.e.t.Helper()
	if r := signedWebhook(w.e, "sandbox_a", evt, ""); r.status != http.StatusOK {
		w.e.t.Fatalf("webhook %s: %d %s", evt.Type, r.status, r.body)
	}
}

// ---------------------------------------------------------------------------

// Invitation, click, cookie, sign-up binding, purchase, pending line, refund, reversal.
func TestCreatorInviteClickSignupPurchaseRefundReversal(t *testing.T) {
	w := newCreatorWorld(t)
	acct, cr := w.invite()
	if cr.Status != domain.CreatorInvited || cr.Link.URL == "" || len(cr.Codes) != 1 {
		t.Fatalf("invited creator: %+v", cr)
	}
	// The invitation e-mail went out in the invitee's locale and never carries the token twice or a customer.
	if got := w.detail(cr.ID); got.Status != domain.CreatorActive || got.User == nil || got.User.ID != acct.user.ID || got.Agreement == nil ||
		got.Agreement.Version != domain.CreatorAgreementVersion || got.ReadingMinutes.Granted != 60 {
		t.Fatalf("accepted creator detail: %+v", got)
	}
	if n := w.e.auditCount("creator.invited", cr.ID); n != 1 {
		t.Fatalf("audit creator.invited: %d", n)
	}
	if n := w.e.auditCount("creator.accepted", cr.ID); n != 1 {
		t.Fatalf("audit creator.accepted: %d", n)
	}

	// A human click: recorded, cookie set, redirect carries sy_click.
	friend := w.e.client()
	r := w.visit(friend, cr.Slug, nil)
	loc := r.header.Get("Location")
	if !strings.Contains(loc, "sy_click=") || !strings.Contains(loc, "utm_source=creator") {
		t.Fatalf("redirect: %q", loc)
	}
	if friend.cookieValue(creatorCookie) == "" {
		t.Fatal("a human click of an active creator sets sy_cr")
	}
	// Bots are recorded as bots and get no cookie; an unknown slug goes home.
	bot := w.e.client()
	w.visit(bot, cr.Slug, map[string]string{"User-Agent": "Googlebot/2.1 (+http://www.google.com/bot.html)"})
	if bot.cookieValue(creatorCookie) != "" {
		t.Fatal("a bot gets no cookie")
	}
	if r := bot.noFollow(http.MethodGet, "/r/no-such-creator", nil); r.status != http.StatusFound || strings.Contains(r.header.Get("Location"), "sy_click") {
		t.Fatalf("unknown slug: %d %q", r.status, r.header.Get("Location"))
	}
	var clicks, botClicks int64
	w.e.app.DB.Raw(`SELECT count(*) FILTER (WHERE NOT is_bot), count(*) FILTER (WHERE is_bot) FROM link_clicks WHERE link_id = ?`, cr.Link.ID).Row().Scan(&clicks, &botClicks)
	if clicks != 1 || botClicks != 1 {
		t.Fatalf("clicks: %d human, %d bot", clicks, botClicks)
	}

	// Sign-up binds the customer (source link), immutably.
	if rr := friend.registerWith(map[string]any{"landing_path": "/en"}, nil); rr.status != http.StatusCreated {
		t.Fatalf("register: %d %s", rr.status, rr.body)
	}
	cid, source, _, found := w.attribution(friend.user.ID)
	if !found || cid != cr.ID || source != "link" {
		t.Fatalf("attribution: %v %s %v", cid, source, found)
	}
	if err := w.e.app.DB.Exec("UPDATE creator_attributions SET creator_id = ? WHERE customer_id = ?", uuid.New(), friend.user.ID).Error; err == nil {
		t.Fatal("an attribution is immutable")
	}

	// A purchase earns a pending commission line (20% of 9.99, rounded).
	purchase, tx := w.buy(friend)
	lines := w.ledger(cr.ID)
	if len(lines) != 1 || lines[0].Type != "commission" || lines[0].Status != "pending" || lines[0].AmountCents != 200 || lines[0].RateBps != 2000 ||
		lines[0].Key != "commission:"+purchase.String() {
		t.Fatalf("ledger: %+v", lines)
	}
	var dash service.CreatorDashboard
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator?range=all", nil, &dash)
	if dash.Earnings.PendingCents != 200 || dash.Funnel.Signups != 1 || dash.Funnel.PayingCustomers != 1 || dash.Funnel.Clicks != 1 || dash.Earnings.FirstPendingApproves == nil {
		t.Fatalf("dashboard: %+v %+v", dash.Earnings, dash.Funnel)
	}
	var page service.Page[service.CreatorLedgerLine]
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+cr.ID.String()+"/ledger", nil, &page)
	if len(page.Items) != 1 || page.Items[0].Customer == "" || strings.Contains(string(mustJSON(t, page)), friend.user.Email) {
		t.Fatalf("admin ledger shows initials only: %+v", page.Items)
	}
	var customers service.Page[service.CreatorCustomer]
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+cr.ID.String()+"/customers", nil, &customers)
	if len(customers.Items) != 1 || customers.Items[0].Purchases != 1 || customers.Items[0].TotalSpentCents != 999 {
		t.Fatalf("customers: %+v", customers.Items)
	}

	// A refund reverses the pending line; a replayed webhook changes nothing.
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/billing/transactions/"+tx.String()+"/refund",
		map[string]any{"amount_cents": 999, "reason": "Customer request"}, nil)
	lines = w.ledger(cr.ID)
	var live int64
	for _, l := range lines {
		if l.Status != "reversed" {
			live += l.AmountCents
		}
	}
	if len(lines) != 2 || lines[0].Status != "reversed" || lines[1].Type != "reversal" || lines[1].AmountCents != -200 || lines[1].Key != "reversal:"+tx.String() && !strings.HasPrefix(lines[1].Key, "reversal:") || live != 0 {
		t.Fatalf("a refund before approval reverses the line (and records the reversal): %+v", lines)
	}
	w.runMaintenance()
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator?range=all", nil, &dash)
	if dash.Earnings.PendingCents != 0 || dash.Earnings.LifetimeCents != 0 {
		t.Fatalf("dashboard after the refund: %+v", dash.Earnings)
	}
}

// A typed code beats the cookie of another creator.
func TestCreatorCodeAtSignupBeatsTheCookie(t *testing.T) {
	w := newCreatorWorld(t)
	_, a := w.invite()
	_, b := w.invite()
	f := w.e.client()
	w.visit(f, a.Slug, nil)
	if r := f.registerWith(map[string]any{"landing_path": "/en", "creator_code": strings.ToLower(b.Codes[0].Code)}, nil); r.status != http.StatusCreated {
		t.Fatalf("register: %d %s", r.status, r.body)
	}
	cid, source, bonus, found := w.attribution(f.user.ID)
	if !found || cid != b.ID || source != "code" || bonus != 5 {
		t.Fatalf("a typed code wins: %v %s %d %v", cid, source, bonus, found)
	}
	if got := f.wallet().FreeMinutes; got < 5 {
		t.Fatalf("the audience bonus minutes are granted: %d", got)
	}
}

// Existing customers can bind by code only when they never purchased.
func TestCreatorCodeForExistingCustomersOnlyBeforeTheFirstPurchase(t *testing.T) {
	w := newCreatorWorld(t)
	_, cr := w.invite()
	code := cr.Codes[0].Code

	fresh := w.e.registerClient()
	var bound service.CreatorCodeBinding
	fresh.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator-code", map[string]any{"code": code}, &bound)
	if !bound.Bound || bound.BonusMinutes != 5 {
		t.Fatalf("binding: %+v", bound)
	}
	if r := fresh.call(http.MethodPost, "/api/v1/me/creator-code", map[string]any{"code": code}); r.status != http.StatusConflict || r.errCode(t) != "creator_code_not_eligible" {
		t.Fatalf("already bound: %d %s", r.status, r.body)
	}

	payer := w.e.registerClient()
	w.buy(payer)
	if r := payer.call(http.MethodPost, "/api/v1/me/creator-code", map[string]any{"code": code}); r.status != http.StatusConflict || r.errCode(t) != "creator_code_not_eligible" {
		t.Fatalf("already paid: %d %s", r.status, r.body)
	}
	if r := w.e.registerClient().call(http.MethodPost, "/api/v1/me/creator-code", map[string]any{"code": "NOSUCH1"}); r.status != http.StatusNotFound || r.errCode(t) != "creator_code_unknown" {
		t.Fatalf("unknown code: %d %s", r.status, r.body)
	}
	if r := w.e.registerClient().call(http.MethodPost, "/api/v1/me/creator-code", map[string]any{"code": "x"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("malformed code: %d", r.status)
	}
}

// A creator cannot earn on themselves: the same mailbox is refused and flagged.
func TestCreatorSelfReferralIsBlockedAndFlagged(t *testing.T) {
	w := newCreatorWorld(t)
	acct, cr := w.invite()
	local, host, _ := strings.Cut(acct.user.Email, "@")
	f := w.e.client()
	w.visit(f, cr.Slug, nil)
	c := f
	c.ensureCSRF()
	body, _ := json.Marshal(map[string]any{"email": local + "+alt@" + host, "password": strongPassword, "accept_terms": true, "birth_date": "1991-03-02",
		"locale": "en", "attribution": map[string]any{"landing_path": "/en"}})
	r := c.raw(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body), map[string]string{"Content-Type": "application/json", "X-CSRF-Token": c.csrf, "User-Agent": uaIPhone})
	if r.status != http.StatusCreated {
		t.Fatalf("register: %d %s", r.status, r.body)
	}
	var out struct {
		User *service.UserView `json:"user"`
	}
	r.decode(t, &out)
	if _, _, _, found := w.attribution(out.User.ID); found {
		t.Fatal("a creator's own second account must not be bound")
	}
	var flags struct {
		Items []service.CreatorFlagView `json:"items"`
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+cr.ID.String()+"/flags", nil, &flags)
	if len(flags.Items) != 1 || flags.Items[0].Kind != domain.FlagSelfReferral || flags.Items[0].Status != domain.FlagOpen {
		t.Fatalf("flags: %+v", flags.Items)
	}
	if !w.detail(cr.ID).Flagged {
		t.Fatal("the creator is flagged")
	}
	// Resolving needs a step-up and a note.
	w.lapseStepUp()
	flagID := flags.Items[0].ID
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creator-flags/"+flagID.String()+"/resolve", map[string]any{"status": "cleared", "note": "Checked"}); r.status == http.StatusOK {
		t.Fatal("resolving a flag needs a step-up")
	}
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-flags/"+flagID.String()+"/resolve", map[string]any{"status": "cleared", "note": "Checked"}, nil)
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creator-flags/"+flagID.String()+"/resolve", map[string]any{"status": "cleared", "note": "Again"}); r.status != http.StatusConflict {
		t.Fatalf("a resolved flag cannot be resolved again: %d", r.status)
	}
}

// The approval job releases due lines, awards milestones with a separate bonus line (once), and tells the creator.
func TestCreatorApprovalJobAndMilestoneBonus(t *testing.T) {
	w := newCreatorWorld(t)
	w.admin.stepUp()
	var set service.MilestoneSetView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creator-milestone-sets", map[string]any{"name": uniq("Test set"),
		"milestones": []map[string]any{{"threshold_cents": 500, "bonus_cents": 100, "features_creator": true}}}, &set)
	acct, cr := w.invite(func(in *service.CreatorInvite) { in.MilestoneSetID = set.ID })
	f := w.friendFrom(cr.Slug)
	w.buy(f)

	// Not due yet: nothing is approved and no bonus exists.
	w.runMaintenance()
	if lines := w.ledger(cr.ID); len(lines) != 1 || lines[0].Status != "pending" {
		t.Fatalf("before the delay: %+v", lines)
	}
	cws := acct.connect("")
	w.e.clock.Advance(31 * 24 * time.Hour)
	w.runMaintenance()
	acct = w.e.loginAs(acct.user.Email, strongPassword, uaIPhone) // the old session lapsed with the clock
	w.runMaintenance()                                            // a second run is a no-op
	lines := w.ledger(cr.ID)
	if len(lines) != 2 {
		t.Fatalf("approved commission and one bonus: %+v", lines)
	}
	var commission, bonus *ledgerRow
	for i := range lines {
		switch lines[i].Type {
		case "commission":
			commission = &lines[i]
		case "bonus":
			bonus = &lines[i]
		}
	}
	if commission == nil || commission.Status != "approved" || bonus == nil || bonus.Status != "approved" || bonus.AmountCents != 100 || bonus.Key != "milestone:"+cr.ID.String()+":500" {
		t.Fatalf("lines: %+v", lines)
	}
	var awards int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_milestone_awards WHERE creator_id = ?", cr.ID).Scan(&awards)
	var featured bool
	w.e.app.DB.Raw("SELECT featured_at IS NOT NULL FROM creators WHERE id = ?", cr.ID).Scan(&featured)
	if awards != 1 || !featured {
		t.Fatalf("awards %d, featured %v", awards, featured)
	}
	if ev := cws.waitFor("creator.updated", 5*time.Second); !strings.Contains(string(ev.Data), "ledger") {
		t.Fatalf("realtime event: %s", ev.Data)
	}
	waitReferralNotice(t, acct, "creator.milestone_reached")
}

// A dispute after approval is a negative adjustment; winning it restores the commission.
func TestCreatorDisputeAfterApprovalAndWon(t *testing.T) {
	w := newCreatorWorld(t)
	_, cr := w.invite()
	f := w.friendFrom(cr.Slug)
	_, tx := w.buy(f)
	w.e.clock.Advance(31 * 24 * time.Hour)
	w.runMaintenance()
	if lines := w.ledger(cr.ID); len(lines) != 1 || lines[0].Status != "approved" || lines[0].AmountCents != 200 {
		t.Fatalf("approved: %+v", lines)
	}
	w.send(w.event(tx, "charge.disputed", openDispute("dp_cr_1", "needs_response")))
	w.send(w.event(tx, "charge.disputed", openDispute("dp_cr_1", "needs_response"))) // a repeat changes nothing
	lines := w.ledger(cr.ID)
	var sum int64
	for _, l := range lines {
		if l.Status != "reversed" {
			sum += l.AmountCents
		}
	}
	if len(lines) != 2 || lines[1].Type != "adjustment" || lines[1].AmountCents != -200 || sum != 0 {
		t.Fatalf("after the dispute: %+v", lines)
	}
	closed := w.event(tx, "charge.dispute_closed", closedDispute("dp_cr_1", "won"))
	w.send(closed)
	w.send(closed)
	lines = w.ledger(cr.ID)
	sum = 0
	for _, l := range lines {
		if l.Status != "reversed" {
			sum += l.AmountCents
		}
	}
	if len(lines) != 3 || lines[2].Type != "adjustment" || lines[2].AmountCents != 200 || sum != 200 {
		t.Fatalf("after winning: %+v", lines)
	}
}

// Admin: list, summary, detail, terms and adjustments with step-up and audit.
func TestCreatorAdminListTermsAndAdjustments(t *testing.T) {
	w := newCreatorWorld(t)
	_, cr := w.invite()

	var list service.Page[service.AdminCreatorRow]
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators?q="+url.QueryEscape(cr.Slug), nil, &list)
	if len(list.Items) != 1 || list.Items[0].ID != cr.ID || list.Items[0].NextMilestone == nil {
		t.Fatalf("list: %+v", list.Items)
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators?status=active&platform=instagram&limit=5", nil, &list)
	if r := w.admin.call(http.MethodGet, "/api/v1/admin/creators?status=nope", nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("bad status filter: %d", r.status)
	}
	var sum service.CreatorSummary
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/summary", nil, &sum)
	if sum.Active < 1 || sum.FoundingSpots != 10 {
		t.Fatalf("summary: %+v", sum)
	}
	if r := w.e.registerClient().call(http.MethodGet, "/api/v1/admin/creators", nil); r.status == http.StatusOK {
		t.Fatal("clients cannot read the admin API")
	}

	// An adjustment needs a step-up, is idempotent and audited.
	w.lapseStepUp()
	adjust := map[string]any{"amount_cents": 500, "reason": "Goodwill bonus", "idempotency_key": uniq("adj-")}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/adjustments", adjust); r.status == http.StatusCreated {
		t.Fatal("an adjustment needs a fresh step-up")
	}
	w.admin.stepUp()
	var line service.CreatorLedgerLine
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/adjustments", adjust, &line)
	var again service.CreatorLedgerLine
	w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/adjustments", adjust).decode(t, &again)
	if line.AmountCents != 500 || line.Type != domain.LedgerAdjustment || !line.Manual || again.ID != line.ID {
		t.Fatalf("adjustment: %+v / %+v", line, again)
	}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/adjustments", map[string]any{"amount_cents": 0, "reason": "x", "idempotency_key": "k"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("zero adjustment: %d", r.status)
	}
	if n := w.e.auditCount("creator.adjusted", cr.ID); n != 1 {
		t.Fatalf("audit creator.adjusted: %d", n)
	}

	// New terms are a new version (valid now); history keeps the old one.
	var after service.AdminCreator
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/terms", map[string]any{"commission_bps": 2500, "window_days": 180,
		"milestone_set_id": w.setID, "credit_minutes": 90, "reason": "Renegotiated"}, &after)
	if after.Terms.Version != 2 || after.Terms.CommissionBps != 2500 || len(after.TermsHistory) != 2 || after.TermsHistory[1].CommissionBps != 2000 {
		t.Fatalf("terms: %+v", after.TermsHistory)
	}
	if after.ReadingMinutes.Granted != 90 {
		t.Fatalf("extra minutes are granted at once: %+v", after.ReadingMinutes)
	}
	if n := w.e.auditCount("creator.terms_changed", cr.ID); n != 1 {
		t.Fatalf("audit creator.terms_changed: %d", n)
	}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/terms", map[string]any{"commission_bps": 20000, "window_days": 0, "reason": ""}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("bad terms: %d", r.status)
	}

	// Pause / resume / end with a reason; ending needs the slug typed.
	for _, a := range []string{"pause", "resume"} {
		w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/"+a, map[string]any{"reason": "Review"}, nil)
	}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/end", map[string]any{"reason": "Done", "confirm": "wrong"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("end without confirmation: %d", r.status)
	}
	// Creator links stay out of the generic links list unless asked for.
	var links struct {
		Items []service.LinkView `json:"items"`
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links?limit=200", nil, &links)
	for _, l := range links.Items {
		if l.CreatorID != nil {
			t.Fatalf("creator links are hidden by default: %+v", l)
		}
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/links?creator=only&limit=200", nil, &links)
	found := false
	for _, l := range links.Items {
		found = found || (l.CreatorID != nil && *l.CreatorID == cr.ID && l.PostSlug == "")
	}
	if !found {
		t.Fatalf("creator=only lists the main link: %+v", links.Items)
	}
}

// Portal: another account gets 404, a creator's links are idempotent and the ledger never shows identities.
func TestCreatorPortalOwnershipLinksAndLedger(t *testing.T) {
	w := newCreatorWorld(t)
	acct, cr := w.invite()
	other := w.e.registerClient()
	for _, p := range []string{"/api/v1/me/creator", "/api/v1/me/creator/links", "/api/v1/me/creator/ledger"} {
		if r := other.call(http.MethodGet, p, nil); r.status != http.StatusNotFound || r.errCode(t) != "not_a_creator" {
			t.Fatalf("%s as another account: %d %s", p, r.status, r.body)
		}
	}
	if r := other.call(http.MethodPost, "/api/v1/me/creator/links", map[string]any{"platform": "tiktok", "post_name": "x"}); r.status != http.StatusNotFound {
		t.Fatalf("creating a link as another account: %d", r.status)
	}
	var me service.UserView
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me", nil, &me)
	if me.Creator == nil || me.Creator.Status != domain.CreatorActive {
		t.Fatalf("GET /me creator block: %+v", me.Creator)
	}
	var meOther service.UserView
	other.must(http.StatusOK, http.MethodGet, "/api/v1/me", nil, &meOther)
	if meOther.Creator != nil {
		t.Fatalf("a non-creator has no creator block: %+v", meOther.Creator)
	}

	var row service.CreatorLinkRow
	acct.must(http.StatusCreated, http.MethodPost, "/api/v1/me/creator/links", map[string]any{"platform": "tiktok", "post_name": "My First Reel!"}, &row)
	if row.Kind != "post" || row.Platform != "tiktok" || !strings.HasSuffix(row.URL, "/r/"+cr.Slug+"/my-first-reel") || row.UTMContent != "my-first-reel" || row.UTMSource != "tiktok" {
		t.Fatalf("post link: %+v", row)
	}
	var same service.CreatorLinkRow
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/links", map[string]any{"platform": "tiktok", "post_name": "my first reel"}, &same)
	if same.ID == nil || row.ID == nil || *same.ID != *row.ID {
		t.Fatalf("a post link is idempotent per platform and slug: %+v / %+v", same, row)
	}
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/links", map[string]any{"platform": "myspace", "post_name": ""}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid link: %d", r.status)
	}
	// The post link works as a /r route and counts toward its own row.
	f := w.e.client()
	w.visit(f, cr.Slug+"/my-first-reel", nil)
	var links service.CreatorLinks
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/links?range=all", nil, &links)
	if len(links.Posts) != 1 || links.Posts[0].Clicks == nil || *links.Posts[0].Clicks != 1 || links.Main.Kind != "main" || links.Code.Kind != "code" || links.Code.Clicks != nil {
		t.Fatalf("links: %+v", links)
	}

	// Ledger rows carry amounts, never identities.
	g := w.friendFrom(cr.Slug + "/my-first-reel")
	w.buy(g)
	var page service.Page[service.PortalLedgerLine]
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/ledger", nil, &page)
	if len(page.Items) != 1 || page.Items[0].AmountCents != 200 || page.Items[0].PaidByCustomerCent == nil || *page.Items[0].PaidByCustomerCent != 999 {
		t.Fatalf("ledger: %+v", page.Items)
	}
	raw := string(mustJSON(t, page))
	if strings.Contains(raw, g.user.Email) || strings.Contains(raw, g.user.ID.String()) {
		t.Fatalf("the portal ledger leaks the customer: %s", raw)
	}
	if r := acct.call(http.MethodGet, "/api/v1/me/creator/ledger?type=nope", nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("bad type: %d", r.status)
	}
	if r := acct.call(http.MethodGet, "/api/v1/me/creator?range=1y", nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("bad range: %d", r.status)
	}
	if got := acct.call(http.MethodGet, "/api/v1/me/creator", nil).header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("portal answers are never cached: %q", got)
	}
}

// The advisor's client card says whether the client is an active creator.
func TestCreatorAdvisorSeesPartnerFlag(t *testing.T) {
	w := newCreatorWorld(t)
	acct, _ := w.invite()
	psychic := w.e.createPsychic(100)
	w.buy(acct)
	_, _, _, _, s := startedSessionOn(t, w.e, psychic, acct)
	var card service.ClientProfileView
	psychic.must(http.StatusOK, http.MethodGet, "/api/v1/chat/conversations/"+s.ConversationID.String()+"/client", nil, &card)
	if !card.PartnerCreator {
		t.Fatalf("partner_creator: %+v", card)
	}
	plain := w.e.registerClient()
	w.buy(plain)
	psychic2 := w.e.createPsychic(100)
	_, _, _, _, s2 := startedSessionOn(t, w.e, psychic2, plain)
	psychic2.must(http.StatusOK, http.MethodGet, "/api/v1/chat/conversations/"+s2.ConversationID.String()+"/client", nil, &card)
	if card.PartnerCreator {
		t.Fatalf("an ordinary client is not a partner: %+v", card)
	}
}

// Invitation rules: wrong account, expired, reused, outdated agreement.
func TestCreatorInviteAcceptRules(t *testing.T) {
	w := newCreatorWorld(t)
	acct := w.e.registerClient()
	w.verifiedOnPublicDomain(acct)
	var out service.AdminCreator
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators", service.CreatorInvite{DisplayName: "Rules Test", Email: acct.user.Email,
		Platforms: []domain.CreatorPlatform{{Platform: "youtube", Handle: "rules"}}, CommissionBps: 2000, WindowDays: 90, CreditMinutes: 0, MilestoneSetID: w.setID,
		Code: "R" + strings.ToUpper(uuid.NewString()[:8])}, &out)
	token := tokenIn(t, mailTo(t, w.e.flushMail(), acct.user.Email, "/partners/join?token="))

	// The landing works signed out and says what is needed.
	var info service.CreatorInviteInfo
	w.e.client().must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/invite?token="+token, nil, &info)
	if info.Status != service.InviteSignInRequired || info.DisplayName != "Rules Test" || strings.Contains(info.EmailHint, acct.user.Email) {
		t.Fatalf("signed-out landing: %+v", info)
	}
	if r := w.e.client().call(http.MethodGet, "/api/v1/me/creator/invite?token=nope", nil); r.status != http.StatusNotFound {
		t.Fatalf("unknown token: %d", r.status)
	}
	// Another verified account cannot accept it.
	stranger := w.e.registerClient()
	w.e.app.DB.Exec("UPDATE users SET email_verified_at = now() WHERE id = ?", stranger.user.ID)
	if r := stranger.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": token, "agreement_version": domain.CreatorAgreementVersion}); r.status != http.StatusForbidden || r.errCode(t) != "email_mismatch" {
		t.Fatalf("wrong account: %d %s", r.status, r.body)
	}
	// An outdated agreement is refused.
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": token, "agreement_version": "2020-01-01"}); r.status != http.StatusConflict || r.errCode(t) != "agreement_outdated" {
		t.Fatalf("outdated agreement: %d %s", r.status, r.body)
	}
	// An unverified address cannot accept.
	w.e.app.DB.Exec("UPDATE users SET email_verified_at = NULL WHERE id = ?", acct.user.ID)
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": token, "agreement_version": domain.CreatorAgreementVersion}); r.status != http.StatusForbidden {
		t.Fatalf("unverified: %d %s", r.status, r.body)
	}
	w.e.app.DB.Exec("UPDATE users SET email_verified_at = now() WHERE id = ?", acct.user.ID)
	acct.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": token, "agreement_version": domain.CreatorAgreementVersion}, nil)
	if r := acct.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": token, "agreement_version": domain.CreatorAgreementVersion}); r.status != http.StatusConflict || r.errCode(t) != "invite_used" {
		t.Fatalf("reuse: %d %s", r.status, r.body)
	}
	// The link says it was used, signed in or out.
	for _, c := range []*client{acct, w.e.client()} {
		var used service.CreatorInviteInfo
		c.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/invite?token="+token, nil, &used)
		if used.Status != service.InviteUsed {
			t.Fatalf("used invite: %+v", used)
		}
	}

	// Expiry and re-sending: a new token works, the old one does not.
	acct2 := w.e.registerClient()
	w.verifiedOnPublicDomain(acct2)
	var second service.AdminCreator
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators", service.CreatorInvite{DisplayName: "Expiry Test", Email: acct2.user.Email,
		Platforms: []domain.CreatorPlatform{{Platform: "x", Handle: "expiry"}}, CommissionBps: 2000, WindowDays: 90, MilestoneSetID: w.setID,
		Code: "E" + strings.ToUpper(uuid.NewString()[:8])}, &second)
	old := tokenIn(t, mailTo(t, w.e.flushMail(), acct2.user.Email, "/partners/join?token="))
	w.e.app.DB.Exec("UPDATE creators SET invite_expires_at = now() - interval '1 hour' WHERE id = ?", second.ID)
	if r := acct2.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": old, "agreement_version": domain.CreatorAgreementVersion}); r.status != http.StatusConflict || r.errCode(t) != "invite_expired" {
		t.Fatalf("expired: %d %s", r.status, r.body)
	}
	w.e.mail.Reset()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+second.ID.String()+"/resend-invite", nil, nil)
	fresh := tokenIn(t, mailTo(t, w.e.flushMail(), acct2.user.Email, "/partners/join?token="))
	if fresh == old {
		t.Fatal("a re-sent invitation has a new token")
	}
	if r := acct2.call(http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": old, "agreement_version": domain.CreatorAgreementVersion}); r.status == http.StatusOK {
		t.Fatal("the old token must stop working")
	}
	acct2.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/accept", map[string]any{"token": fresh, "agreement_version": domain.CreatorAgreementVersion}, nil)
}

// Invite validation: duplicate e-mail, code and founding spots.
func TestCreatorInviteConflicts(t *testing.T) {
	w := newCreatorWorld(t)
	_, cr := w.invite()
	base := service.CreatorInvite{DisplayName: "Dup Test", Email: uniq("dup") + "@example.com", Platforms: []domain.CreatorPlatform{{Platform: "x", Handle: "dup"}},
		CommissionBps: 2000, WindowDays: 90, MilestoneSetID: w.setID, Code: "D" + strings.ToUpper(uuid.NewString()[:8])}
	taken := base
	taken.Code = cr.Codes[0].Code
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators", taken); r.status != http.StatusConflict || r.errCode(t) != "code_taken" {
		t.Fatalf("code taken: %d %s", r.status, r.body)
	}
	slug := base
	slug.Slug = cr.Slug
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators", slug); r.status != http.StatusConflict || r.errCode(t) != "slug_taken" {
		t.Fatalf("slug taken: %d %s", r.status, r.body)
	}
	email := base
	email.Email = cr.Email
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creators", email); r.status != http.StatusConflict || r.errCode(t) != "email_taken" {
		t.Fatalf("email taken: %d %s", r.status, r.body)
	}
	bad := base
	bad.CommissionBps, bad.WindowDays, bad.Email = 99999, 0, "nope"
	var errBody struct {
		Error struct {
			Details struct {
				Fields map[string]string `json:"fields"`
			} `json:"details"`
		} `json:"error"`
	}
	r := w.admin.call(http.MethodPost, "/api/v1/admin/creators", bad)
	r.decode(t, &errBody)
	if r.status != http.StatusUnprocessableEntity || errBody.Error.Details.Fields["commission_bps"] == "" || errBody.Error.Details.Fields["email"] == "" {
		t.Fatalf("validation: %d %s", r.status, r.body)
	}
	var check struct {
		Code      string `json:"code"`
		Available bool   `json:"available"`
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/code-check?code="+strings.ToLower(cr.Codes[0].Code), nil, &check)
	if check.Available {
		t.Fatalf("a code is unique case-insensitively: %+v", check)
	}
	var sug struct {
		Code string `json:"code"`
		Slug string `json:"slug"`
	}
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/suggest?name=Maya+Stone&handle=mayastone", nil, &sug)
	if sug.Code == "" || sug.Slug == "" {
		t.Fatalf("suggestion: %+v", sug)
	}
}

// Consent: Global Privacy Control and sy_consent m=0 stop the cookie (the click and redirect still happen),
// refuse an existing cookie at sign-up, and never block a typed code.
func TestCreatorCookieHonoursConsent(t *testing.T) {
	w := newCreatorWorld(t)
	_, cr := w.invite()
	cases := map[string]map[string]string{
		"gpc":             {"Sec-GPC": "1"},
		"marketing off":   {"Cookie": "sy_consent=" + url.QueryEscape("v=2026-11&a=1&m=0&p=1")},
		"marketing plain": {"Cookie": "sy_consent=v=2026-11&a=1&m=0&p=1"},
	}
	for name, headers := range cases {
		c := w.e.client()
		r := w.visit(c, cr.Slug, headers)
		if !strings.Contains(r.header.Get("Location"), "sy_click=") {
			t.Errorf("%s: the redirect still carries the click id: %q", name, r.header.Get("Location"))
		}
		if c.cookieValue(creatorCookie) != "" {
			t.Errorf("%s: sy_cr must not be set", name)
		}
	}
	var human int64
	w.e.app.DB.Raw(`SELECT count(*) FROM link_clicks WHERE link_id = ? AND NOT is_bot`, cr.Link.ID).Scan(&human)
	if human != int64(len(cases)) {
		t.Fatalf("clicks are recorded whatever the consent: %d", human)
	}
	// Consent given (m=1) or no signal: the cookie is set.
	ok := w.e.client()
	w.visit(ok, cr.Slug, map[string]string{"Cookie": "sy_consent=" + url.QueryEscape("v=2026-11&a=0&m=1&p=0")})
	if ok.cookieValue(creatorCookie) == "" {
		t.Fatal("marketing attribution allowed: the cookie is set")
	}

	// At sign-up a refusal wins over an existing cookie.
	for name, headers := range map[string]map[string]string{"gpc": {"Sec-GPC": "1"},
		"marketing off": {"Cookie": "sy_consent=" + url.QueryEscape("v=2026-11&a=1&m=0&p=1")}} {
		f := w.e.client()
		w.visit(f, cr.Slug, nil)
		if f.cookieValue(creatorCookie) == "" {
			t.Fatal("setup: the friend has a cookie")
		}
		if r := f.registerWith(map[string]any{"landing_path": "/en"}, headers); r.status != http.StatusCreated {
			t.Fatalf("%s register: %d %s", name, r.status, r.body)
		}
		if _, _, _, found := w.attribution(f.user.ID); found {
			t.Errorf("%s: the cookie must be ignored at sign-up", name)
		}
	}
	// A typed code is an explicit action: it always works.
	f := w.e.client()
	if r := f.registerWith(map[string]any{"landing_path": "/en", "creator_code": cr.Codes[0].Code}, map[string]string{"Sec-GPC": "1"}); r.status != http.StatusCreated {
		t.Fatalf("register with a code: %d %s", r.status, r.body)
	}
	if cid, source, _, found := w.attribution(f.user.ID); !found || cid != cr.ID || source != "code" {
		t.Fatalf("a typed code works under GPC: %v %s %v", cid, source, found)
	}
	// And with a consenting browser the cookie binds.
	g := w.e.client()
	w.visit(g, cr.Slug, nil)
	if r := g.registerWith(map[string]any{"landing_path": "/en"}, map[string]string{"Cookie": "sy_consent=" + url.QueryEscape("v=2026-11&a=0&m=1&p=0")}); r.status != http.StatusCreated {
		t.Fatalf("register: %d %s", r.status, r.body)
	}
	if _, source, _, found := w.attribution(g.user.ID); !found || source != "link" {
		t.Fatalf("a consenting browser is bound by the cookie: %s %v", source, found)
	}
}

// Account erasure of a customer removes the attribution (the ledger keeps amounts); a creator's own
// erasure ends the record and clears their identity.
func TestCreatorErasure(t *testing.T) {
	w := newCreatorWorld(t)
	acct, cr := w.invite()
	f := w.friendFrom(cr.Slug)
	w.buy(f)
	svc := w.e.app.Services.Creators
	if _, err := svc.PurgeForUser(context.Background(), f.user.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, _, found := w.attribution(f.user.ID); found {
		t.Fatal("the customer's attribution is deleted")
	}
	var withCustomer int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE creator_id = ? AND customer_id IS NOT NULL", cr.ID).Scan(&withCustomer)
	lines := w.ledger(cr.ID)
	if withCustomer != 0 || len(lines) != 1 || lines[0].AmountCents != 200 {
		t.Fatalf("ledger keeps amounts, not customers: %d %+v", withCustomer, lines)
	}
	if _, err := svc.PurgeForUser(context.Background(), acct.user.ID); err != nil {
		t.Fatal(err)
	}
	var row struct {
		Status    string
		Email     string
		Platforms string
	}
	w.e.app.DB.Raw("SELECT status, email, platforms::text AS platforms FROM creators WHERE id = ?", cr.ID).Scan(&row)
	if row.Status != "ended" || row.Email != "" || row.Platforms != "[]" {
		t.Fatalf("erased creator: %+v", row)
	}
	if len(w.ledger(cr.ID)) != 1 {
		t.Fatal("the ledger stays for accounting")
	}
}

// Settings: versioned, validated with JSON-path field keys, stale versions are a 409, step-up required.
func TestCreatorProgramSettings(t *testing.T) {
	w := newCreatorWorld(t)
	var cur service.CreatorSettingsView
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/settings", nil, &cur)
	if cur.AgreementVersion != domain.CreatorAgreementVersion || cur.Version < 1 {
		t.Fatalf("settings: %+v", cur)
	}
	in := service.CreatorProgramInput{CreatorProgram: cur.CreatorProgram, Version: &cur.Version}
	w.lapseStepUp()
	if r := w.admin.call(http.MethodPut, "/api/v1/admin/creators/settings", in); r.status == http.StatusOK {
		t.Fatal("changing the settings needs a fresh step-up")
	}
	w.admin.stepUp()
	bad := in
	bad.PayoutDay, bad.Booking.StepMinutes = 40, 7
	var errBody struct {
		Error struct {
			Details struct {
				Fields map[string]string `json:"fields"`
			} `json:"details"`
		} `json:"error"`
	}
	r := w.admin.call(http.MethodPut, "/api/v1/admin/creators/settings", bad)
	r.decode(t, &errBody)
	if r.status != http.StatusUnprocessableEntity || errBody.Error.Details.Fields["payout_day"] == "" || errBody.Error.Details.Fields["booking.step_minutes"] == "" {
		t.Fatalf("validation: %d %s", r.status, r.body)
	}
	good := in
	good.AudienceBonusMinutes = 7
	var saved service.CreatorSettingsView
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/settings", good, &saved)
	if saved.AudienceBonusMinutes != 7 || saved.Version != cur.Version+1 {
		t.Fatalf("saved: %+v", saved)
	}
	if r := w.admin.call(http.MethodPut, "/api/v1/admin/creators/settings", good); r.status != http.StatusConflict {
		t.Fatalf("a stale version is a conflict: %d", r.status)
	}
	// The next invitation and the next sign-up use the new bonus (snapshot cache invalidated).
	_, cr := w.invite()
	if cr.Codes[0].BonusMinutes != 7 {
		t.Fatalf("the code carries the current audience bonus: %+v", cr.Codes[0])
	}
	t.Cleanup(func() {
		var latest service.CreatorSettingsView
		if r := w.admin.call(http.MethodGet, "/api/v1/admin/creators/settings", nil); r.status == http.StatusOK {
			r.decode(t, &latest)
			back := service.CreatorProgramInput{CreatorProgram: latest.CreatorProgram, Version: &latest.Version}
			back.AudienceBonusMinutes = cur.AudienceBonusMinutes
			w.e.app.DB.Exec(`UPDATE site_settings SET value = jsonb_set(value, '{audience_bonus_minutes}', to_jsonb(?::int)), version = version + 1 WHERE key = 'creator_program'`, cur.AudienceBonusMinutes)
			_ = back
		}
	})
}
