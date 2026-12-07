package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

func (w *creatorWorld) flagCount(creator uuid.UUID, kind string) int64 {
	var n int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_flags WHERE creator_id = ? AND kind = ?", creator, kind).Scan(&n)
	return n
}

// romeAt returns the instant of a wall-clock time in Italy.
func romeAt(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, rome) }

func TestCreatorTaxRemindersOn20thAnd28th(t *testing.T) {
	w := newPayoutWorld(t)
	owing, _ := w.ready(readyOpts{tax: "-", cents: 5000})
	_, doneCr := w.ready(readyOpts{cents: 5000}) // external tax form: never reminded
	_, brokeCr := w.invite()                     // no balance: never reminded
	_ = brokeCr
	count := func(c *client) int64 { return w.notifications(c.user.ID, "creator.tax_form_reminder") }
	reminded := func(c *client) int64 { // after the dispatcher flushed, how many reminders exist
		time.Sleep(600 * time.Millisecond)
		var n int64
		w.e.app.DB.Raw("SELECT count(*) FROM notifications WHERE user_id = ? AND kind = 'creator.tax_form_reminder'", c.user.ID).Scan(&n)
		return n
	}

	now := w.e.clock.Now().In(rome)
	w.e.clock.Set(romeAt(now.Year(), now.Month(), 19, 12))
	w.runMaintenance()
	if n := reminded(owing); n != 0 {
		t.Fatalf("the 19th: %d", n)
	}
	w.e.clock.Set(romeAt(now.Year(), now.Month(), 20, 9))
	w.runMaintenance()
	if n := count(owing); n != 1 {
		t.Fatalf("the 20th reminds a creator who is owed money and has no form: %d", n)
	}
	w.runMaintenance()
	w.e.clock.Advance(3 * time.Hour)
	w.runMaintenance()
	if n := reminded(owing); n != 1 {
		t.Fatalf("one reminder per date: %d", n)
	}
	w.e.clock.Set(romeAt(now.Year(), now.Month(), 28, 9))
	w.runMaintenance()
	if n := reminded(owing); n != 2 {
		t.Fatalf("the 28th reminds again: %d", n)
	}
	var doneCount int64
	w.e.app.DB.Raw("SELECT count(*) FROM notifications n JOIN creators c ON c.user_id = n.user_id WHERE c.id = ? AND n.kind = 'creator.tax_form_reminder'", doneCr.ID).Scan(&doneCount)
	if doneCount != 0 {
		t.Fatalf("an external form needs no reminder: %d", doneCount)
	}

	// The admin's manual reminder is limited to one a day.
	admin := w.e.createAdmin()
	admin.stepUp()
	var d service.AdminCreator
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+brokeCr.ID.String()+"/tax-reminder", map[string]any{}, &d)
	if r := admin.call(http.MethodPost, "/api/v1/admin/creators/"+brokeCr.ID.String()+"/tax-reminder", map[string]any{}); r.status != http.StatusTooManyRequests {
		t.Fatalf("a second manual reminder: %d", r.status)
	}
	if r := admin.call(http.MethodPost, "/api/v1/admin/creators/"+doneCr.ID.String()+"/tax-reminder", map[string]any{}); r.status != http.StatusConflict {
		t.Fatalf("a creator with a form: %d", r.status)
	}
}

func TestCreatorFraudFlags(t *testing.T) {
	w := newCreatorWorld(t)
	w.setProgram(func(in *service.CreatorProgramInput) {
		in.Fraud.FarmingSignupsPerIP = 2
		in.Fraud.CouponHosts = []string{"coupons.example"}
		in.Fraud.RefundSpikePercent = 20
		in.Fraud.RefundSpikeMinPays = 2
	})
	w.e.ensurePacks()
	_, cr := w.invite()
	code := cr.Codes[0].Code

	// Code leak: sign-ups with the code whose first visit came from a coupon site.
	for i := 0; i < 2; i++ {
		aid := "leak" + uuid.NewString()[:12]
		if err := w.e.app.DB.Exec(`INSERT INTO web_visitors (anonymous_id, first_seen_at, last_seen_at, referrer_host) VALUES (?, now(), now(), 'coupons.example')`, aid).Error; err != nil {
			t.Fatal(err)
		}
		f := w.e.client()
		if r := f.registerWith(map[string]any{"landing_path": "/en", "creator_code": code, "anonymous_id": aid}, nil); r.status != http.StatusCreated {
			t.Fatalf("register: %d %s", r.status, r.body)
		}
	}
	// Farming: two sign-ups from one network that only used their free minutes.
	var farmers []*client
	for i := 0; i < 2; i++ {
		f := w.friendFrom(cr.Slug)
		w.e.app.DB.Exec("UPDATE wallets SET free_minutes = 5 WHERE user_id = ?", f.user.ID)
		startedSessionOn(t, w.e, w.e.createPsychic(40), f)
		farmers = append(farmers, f)
	}
	// Refund spike: two paying customers, both refunded.
	admin := w.admin
	for i := 0; i < 2; i++ {
		f := w.friendFrom(cr.Slug)
		_, tx := w.buy(f)
		admin.stepUp()
		admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/billing/transactions/"+tx.String()+"/refund", map[string]any{"amount_cents": 999, "reason": "Customer request"}, nil)
	}

	w.runMaintenance()
	for _, kind := range []string{"code_leak", "free_minute_farming", "refund_spike"} {
		if n := w.flagCount(cr.ID, kind); n < 1 {
			t.Fatalf("%s: no flag", kind)
		}
	}
	var suspect int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_attributions WHERE customer_id IN (?, ?) AND suspect", farmers[0].user.ID, farmers[1].user.ID).Scan(&suspect)
	if suspect != 2 {
		t.Fatalf("farming marks the sign-ups suspect: %d", suspect)
	}
	before := map[string]int64{}
	for _, kind := range []string{"code_leak", "free_minute_farming", "refund_spike"} {
		before[kind] = w.flagCount(cr.ID, kind)
	}
	w.runMaintenance()
	for kind, n := range before {
		if got := w.flagCount(cr.ID, kind); got != n {
			t.Fatalf("%s is deduplicated: %d then %d", kind, n, got)
		}
	}
	var open int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_flags WHERE creator_id = ? AND status = 'open'", cr.ID).Scan(&open)
	if pv := w.detail(cr.ID).NextPayout; open == 0 || len(pv.Blockers) == 0 {
		t.Fatalf("open flags hold payouts: %d %+v", open, pv)
	}
	var customers int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_attributions WHERE creator_id = ?", cr.ID).Scan(&customers)
	if customers != 6 {
		t.Fatalf("nothing is deleted: %d attributions", customers)
	}
}

func TestCreatorTaxFormErasureAndRetention(t *testing.T) {
	w := newPayoutWorld(t)
	svc := w.e.app.Services.Creators
	png := pngBytes(t, 8, 8)
	upload := func(c *client) {
		body, ct := multipartForm(t, "file", "form.png", png, map[string]string{"kind": "w9"})
		c.ensureCSRF()
		if r := c.raw(http.MethodPost, "/api/v1/me/creator/tax-form", body, map[string]string{"Content-Type": ct, "X-CSRF-Token": c.csrf}); r.status != http.StatusOK {
			t.Fatalf("upload: %d %s", r.status, r.body)
		}
	}
	forms := func(id uuid.UUID) (n int64) {
		w.e.app.DB.Raw("SELECT count(*) FROM creator_tax_forms WHERE creator_id = ?", id).Scan(&n)
		return
	}

	// Never paid: erasure deletes the forms and their files.
	a, aCr := w.invite()
	upload(a)
	var key string
	w.e.app.DB.Raw("SELECT storage_key FROM creator_tax_forms WHERE creator_id = ?", aCr.ID).Scan(&key)
	if _, err := svc.PurgeForUser(t.Context(), a.user.ID); err != nil {
		t.Fatal(err)
	}
	if forms(aCr.ID) != 0 {
		t.Fatal("an unpaid creator's forms are deleted on erasure")
	}
	if _, _, err := w.e.chat.Get(t.Context(), key, 1<<20); err == nil {
		t.Fatal("the stored file is deleted")
	}

	// Paid: the form is kept for the 7-year retention, then removed.
	b, bCr := w.ready(readyOpts{tax: "-", cents: 3000})
	upload(b)
	var formID uuid.UUID
	w.e.app.DB.Raw("SELECT id FROM creator_tax_forms WHERE creator_id = ?", bCr.ID).Row().Scan(&formID)
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+bCr.ID.String()+"/tax-forms/"+formID.String()+"/review", map[string]any{"status": "approved"}, nil)
	w.setProvider("manual")
	w.admin.stepUp()
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+bCr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/mark-paid", map[string]any{"reference": "WIRE-1"}, nil)
	if _, err := svc.PurgeForUser(t.Context(), b.user.ID); err != nil {
		t.Fatal(err)
	}
	if forms(bCr.ID) != 1 {
		t.Fatal("a paid creator's form is retained after erasure")
	}
	if err := svc.PurgeExpiredTaxForms(t.Context()); err != nil {
		t.Fatal(err)
	}
	if forms(bCr.ID) != 1 {
		t.Fatal("retention has not run out")
	}
	w.e.app.DB.Exec("UPDATE creators SET ended_at = ? WHERE id = ?", w.e.clock.Now().AddDate(-7, 0, -1), bCr.ID)
	if err := svc.PurgeExpiredTaxForms(t.Context()); err != nil {
		t.Fatal(err)
	}
	if forms(bCr.ID) != 0 {
		t.Fatal("forms are deleted 7 years after the program ended")
	}
}
