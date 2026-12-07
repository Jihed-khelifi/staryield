package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/Jihed-khelifi/staryield/backend/internal/config"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/payout/mercurytest"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"github.com/Jihed-khelifi/staryield/backend/internal/seed"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// Creator partner program, phase 2 (docs/creator-program.md §4, §5, §8, §9):
// payout accounts, tax forms, the monthly payout run against a fake Mercury,
// Pay now, mark-paid, cancel, retry, status polling, reminders and erasure.

func withMercury(url string) option {
	return func(c *config.Config) {
		c.Mercury = config.MercuryConfig{APIToken: mercurytest.Token, AccountID: mercurytest.AccountID, BaseURL: url, Timeout: 5 * time.Second}
	}
}

var rome = func() *time.Location { l, _ := time.LoadLocation("Europe/Rome"); return l }()

func addressInput(country string) map[string]any {
	return map[string]any{"line1": "1 Main Street", "city": "Springfield", "region": "IL", "postal_code": "62701", "country": country}
}

func usAccountInput() map[string]any {
	return map[string]any{"country": "US", "currency": "USD", "account_holder": "Maya Rossi", "routing_number": "021000021",
		"account_number": "123456789", "account_type": "checking", "address": addressInput("US")}
}

func deAccountInput() map[string]any {
	return map[string]any{"country": "DE", "currency": "EUR", "account_holder": "Max Muster", "iban": "DE89 3704 0044 0532 0130 00",
		"swift_bic": "COBADEFF", "address": addressInput("DE")}
}

// withPassword adds the client's password to a payout account body (every save re-checks it).
func withPassword(c *client, in map[string]any) map[string]any {
	out := map[string]any{"password": c.pw}
	for k, v := range in {
		out[k] = v
	}
	return out
}

type payoutWorld struct {
	*creatorWorld
	merc *mercurytest.Server
}

func newPayoutWorld(t *testing.T) *payoutWorld {
	t.Helper()
	merc := mercurytest.New()
	t.Cleanup(merc.Close)
	w := &payoutWorld{creatorWorld: newCreatorWorldWith(t, withMercury(merc.URL)), merc: merc}
	// The tests of a database share its creators and runs: earlier runs must not be sent to this fake Mercury.
	for _, q := range []string{"DELETE FROM creator_payout_runs", "UPDATE creator_payouts SET status = 'cancelled' WHERE status IN ('pending', 'submitted')",
		"UPDATE creators SET tax_status = 'missing', tax_kind = ''"} {
		if err := w.e.app.DB.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// ready makes an invited creator payable: bank account saved, tax form external, balance funded.
type readyOpts struct {
	account  map[string]any
	tax      string // external (default) or "" to leave it missing
	cents    int64
	recipent string
}

func (w *payoutWorld) ready(o readyOpts) (*client, service.AdminCreator) {
	w.e.t.Helper()
	acct, cr := w.invite()
	if o.account == nil {
		o.account = usAccountInput()
	}
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, o.account), nil)
	w.admin.stepUp()
	if o.tax != "-" {
		w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-status", map[string]any{"status": "external", "note": "W-9 via Mercury"}, nil)
	}
	if o.recipent != "" {
		w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/payout-account/provider",
			map[string]any{"provider_recipient_id": o.recipent}, nil)
	}
	if o.cents != 0 {
		w.fund(cr.ID, o.cents)
	}
	return acct, cr
}

func (w *creatorWorld) fund(id uuid.UUID, cents int64) {
	w.e.t.Helper()
	w.admin.stepUp()
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+id.String()+"/adjustments",
		map[string]any{"amount_cents": cents, "reason": "Test balance", "idempotency_key": uniq("adj-")}, nil)
}

// posts returns the creating calls (POST) of the fake Mercury whose path contains substr.
func (w *payoutWorld) posts(substr string) []mercurytest.Request {
	var out []mercurytest.Request
	for _, r := range w.merc.Requests(substr) {
		if r.Method == http.MethodPost {
			out = append(out, r)
		}
	}
	return out
}

func (w *creatorWorld) runPayouts() {
	w.e.t.Helper()
	if err := w.e.app.Scheduler.RunJob(context.Background(), service.CreatorPayoutsJob); err != nil {
		w.e.t.Fatal(err)
	}
}

func (w *creatorWorld) payouts(creator uuid.UUID) []domain.CreatorPayout {
	w.e.t.Helper()
	var ps []domain.CreatorPayout
	if err := w.e.app.DB.Where("creator_id = ?", creator).Order("created_at, id").Find(&ps).Error; err != nil {
		w.e.t.Fatal(err)
	}
	return ps
}

// toRome moves the fake clock to a wall-clock time in Italy.
func (w *creatorWorld) toRome(y int, m time.Month, d, h int) {
	w.e.clock.Set(time.Date(y, m, d, h, 0, 0, 0, rome))
}

// nextMonthFirst is the first of the month after the fake clock's, 08:00 in Italy.
func (w *creatorWorld) nextMonthFirst() time.Time {
	n := w.e.clock.Now().In(rome)
	return time.Date(n.Year(), n.Month()+1, 1, 8, 0, 0, 0, rome)
}

type apiFail struct {
	Error struct {
		Code    string `json:"code"`
		Details struct {
			Fields   map[string]string `json:"fields"`
			Blockers []string          `json:"blockers"`
		} `json:"details"`
	} `json:"error"`
}

func failOf(t *testing.T, r response) apiFail {
	t.Helper()
	var f apiFail
	r.decode(t, &f)
	return f
}

// ---------------------------------------------------------------------------

func TestCreatorPayoutAccountValidationAndSealing(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.invite()

	if r := acct.call(http.MethodGet, "/api/v1/me/creator/payout-account", nil); r.status != http.StatusOK || strings.TrimSpace(string(r.body)) != "null" {
		t.Fatalf("no account yet: %d %q", r.status, r.body)
	}
	bad := usAccountInput()
	bad["routing_number"], bad["account_number"], bad["address"] = "021000022", "12", map[string]any{"line1": "", "country": "US"}
	r := acct.call(http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, bad))
	f := failOf(t, r)
	if r.status != http.StatusUnprocessableEntity || f.Error.Details.Fields["routing_number"] == "" || f.Error.Details.Fields["account_number"] == "" ||
		f.Error.Details.Fields["address.line1"] == "" || f.Error.Details.Fields["address.city"] == "" {
		t.Fatalf("field errors are keyed by path: %d %s", r.status, r.body)
	}
	usd := deAccountInput()
	usd["currency"] = "USD"
	if r := acct.call(http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, usd)); failOf(t, r).Error.Details.Fields["currency"] == "" {
		t.Fatalf("never USD outside the US: %d %s", r.status, r.body)
	}
	badIBAN := deAccountInput()
	badIBAN["iban"] = "DE89370400440532013001"
	if r := acct.call(http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, badIBAN)); failOf(t, r).Error.Details.Fields["iban"] == "" {
		t.Fatalf("IBAN checksum: %d %s", r.status, r.body)
	}

	var view service.PayoutAccountView
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, usAccountInput()), &view)
	if view.Method != "ach" || view.Hint != "•••• 6789" || view.AccountHolder != "Maya Rossi" {
		t.Fatalf("view: %+v", view)
	}
	r = acct.call(http.MethodGet, "/api/v1/me/creator/payout-account", nil)
	if r.status != http.StatusOK || bytes.Contains(r.body, []byte("123456789")) || bytes.Contains(r.body, []byte("021000021")) || r.header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("the portal sees the hint only: %d %s %q", r.status, r.body, r.header.Get("Cache-Control"))
	}
	var enc, hint string
	w.e.app.DB.Raw("SELECT details_enc, hint FROM creator_payout_accounts WHERE creator_id = ?", cr.ID).Row().Scan(&enc, &hint)
	if strings.Contains(enc, "123456789") || !strings.HasPrefix(enc, "enc:") && !strings.Contains(enc, ":") || hint != "•••• 6789" {
		t.Fatalf("sealed details: %q %q", enc, hint)
	}
	if got := w.detail(cr.ID); got.PayoutAccount == nil || got.PayoutAccount.Hint != "•••• 6789" || got.PayoutAccount.ProviderRecipientLinked ||
		strings.Contains(string(mustJSON(t, got)), "123456789") {
		t.Fatalf("admin detail shows the hint only: %+v", got.PayoutAccount)
	}

	// The admin view needs a fresh step-up and a reason, and is audited.
	w.lapseStepUp()
	path := "/api/v1/admin/creators/" + cr.ID.String() + "/payout-account"
	if r := w.admin.call(http.MethodGet, path+"?reason=Support+ticket+1234", nil); r.status == http.StatusOK {
		t.Fatal("decrypted bank details need a step-up")
	}
	w.admin.stepUp()
	if r := w.admin.call(http.MethodGet, path, nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("a reason is required: %d", r.status)
	}
	var det service.PayoutAccountDetails
	w.admin.must(http.StatusOK, http.MethodGet, path+"?reason=Support+ticket+1234", nil, &det)
	if det.Details.AccountNumber != "123456789" || det.Details.RoutingNumber != "021000021" || w.e.auditCount("creator.payout_account_viewed", cr.ID) != 1 {
		t.Fatalf("decrypted details: %+v", det)
	}

	// Changing the account drops the linked recipient; saving the same one keeps it.
	de := deAccountInput()
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, de), &view)
	if view.Method != "international_wire" || view.Hint != "•••• 3000" {
		t.Fatalf("international view: %+v", view)
	}
	w.admin.must(http.StatusOK, http.MethodPut, path+"/provider", map[string]any{"provider_recipient_id": "linked_de_1"}, nil)
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, de), nil)
	if got := w.detail(cr.ID); got.PayoutAccount == nil || !got.PayoutAccount.ProviderRecipientLinked {
		t.Fatalf("the same account keeps its recipient: %+v", got.PayoutAccount)
	}
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, usAccountInput()), nil)
	if got := w.detail(cr.ID); got.PayoutAccount.ProviderRecipientLinked {
		t.Fatal("a different account drops the recipient")
	}
	if r := w.admin.call(http.MethodPut, path+"/provider", map[string]any{"provider_recipient_id": "no good!"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("recipient id format: %d", r.status)
	}

	// Details are bound to their creator: a copied ciphertext does not open under another id.
	other, ocr := w.invite()
	other.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(other, usAccountInput()), nil)
	w.e.app.DB.Exec("UPDATE creator_payout_accounts SET details_enc = (SELECT details_enc FROM creator_payout_accounts WHERE creator_id = ?) WHERE creator_id = ?", cr.ID, ocr.ID)
	if r := w.admin.call(http.MethodGet, "/api/v1/admin/creators/"+ocr.ID.String()+"/payout-account?reason=Checking+binding", nil); r.status == http.StatusOK {
		t.Fatal("sealed details must not open under another creator's id")
	}
	// Another account cannot read or write this one's data: each portal call answers about its own creator.
	plain := w.e.registerClient()
	if r := plain.call(http.MethodGet, "/api/v1/me/creator/payout-account", nil); r.status != http.StatusNotFound || failOf(t, r).Error.Code != "not_a_creator" {
		t.Fatalf("not a creator: %d %s", r.status, r.body)
	}
}

func TestCreatorTaxFormUploadReviewAndStatus(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.invite()
	png := pngBytes(t, 8, 8)
	upload := func(c *client, kind string, data []byte) response {
		body, ct := multipartForm(t, "file", "form.png", data, map[string]string{"kind": kind})
		c.ensureCSRF()
		return c.raw(http.MethodPost, "/api/v1/me/creator/tax-form", body, map[string]string{"Content-Type": ct, "X-CSRF-Token": c.csrf})
	}
	if r := upload(acct, "w9", []byte("plain text, not a form")); r.status != http.StatusUnsupportedMediaType {
		t.Fatalf("content is sniffed: %d %s", r.status, r.body)
	}
	if r := upload(acct, "w8ben", png); r.status != http.StatusUnprocessableEntity || failOf(t, r).Error.Details.Fields["kind"] == "" {
		t.Fatalf("a US creator owes a W-9: %d %s", r.status, r.body)
	}
	huge := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("x"), service.TaxFormMaxBytes)...)
	if r := upload(acct, "w9", huge); r.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("10 MB limit: %d", r.status)
	}
	var out struct {
		Tax service.PortalTax `json:"tax"`
	}
	r := upload(acct, "w9", png)
	r.decode(t, &out)
	if r.status != http.StatusOK || out.Tax.Status != "submitted" || out.Tax.Kind != "w9" || out.Tax.RequiredKind != "w9" {
		t.Fatalf("upload: %d %s", r.status, r.body)
	}
	var key string
	var form struct{ ID uuid.UUID }
	w.e.app.DB.Raw("SELECT id, storage_key FROM creator_tax_forms WHERE creator_id = ?", cr.ID).Row().Scan(&form.ID, &key)
	if !strings.HasPrefix(key, "creator-tax-forms/"+cr.ID.String()+"/") {
		t.Fatalf("storage key: %q", key)
	}
	stored, _, err := w.e.chat.Get(context.Background(), key, 1<<20)
	if err != nil || bytes.Contains(stored, []byte("PNG")) {
		t.Fatalf("the stored bytes are sealed: %v", err)
	}

	// The admin file view: step-up, reason, audited, never cached.
	path := "/api/v1/admin/creators/" + cr.ID.String() + "/tax-forms/" + form.ID.String()
	w.admin.stepUp()
	if r := w.admin.call(http.MethodGet, path+"/file", nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("a reason is required: %d", r.status)
	}
	fr := w.admin.call(http.MethodGet, path+"/file?reason=Review+the+form", nil)
	if fr.status != http.StatusOK || !bytes.Equal(fr.body, png) || fr.header.Get("Cache-Control") != "private, no-store" ||
		!strings.HasPrefix(fr.header.Get("Content-Disposition"), "attachment") || fr.header.Get("Content-Type") != "image/png" || w.e.auditCount("creator.tax_form_viewed", cr.ID) != 1 {
		t.Fatalf("file view: %d %v", fr.status, fr.header)
	}
	if r := w.admin.call(http.MethodGet, "/api/v1/admin/creators/"+uuid.NewString()+"/tax-forms/"+form.ID.String()+"/file?reason=Wrong+creator", nil); r.status != http.StatusNotFound {
		t.Fatalf("a form of another creator is not found: %d", r.status)
	}

	// Rejecting needs a reason, tells the creator and sets the status; a new upload goes back to review; approving settles.
	if r := w.admin.call(http.MethodPost, path+"/review", map[string]any{"status": "rejected"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("a rejection needs a reason: %d", r.status)
	}
	var detail service.AdminCreator
	w.admin.must(http.StatusOK, http.MethodPost, path+"/review", map[string]any{"status": "rejected", "reason": "The signature is missing"}, &detail)
	if detail.TaxStatus != "rejected" || detail.TaxForms[0].RejectReason != "The signature is missing" {
		t.Fatalf("rejected: %+v", detail.TaxForms)
	}
	if r := w.admin.call(http.MethodPost, path+"/review", map[string]any{"status": "approved"}); r.status != http.StatusConflict {
		t.Fatalf("a form is reviewed once: %d", r.status)
	}
	waitReferralNotice(t, acct, "creator.tax_form_rejected")
	var dash service.CreatorDashboard
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator", nil, &dash)
	if dash.Tax.Status != "rejected" || dash.Tax.RejectReason != "The signature is missing" {
		t.Fatalf("portal tax: %+v", dash.Tax)
	}
	if r := upload(acct, "w9", png); r.status != http.StatusOK {
		t.Fatalf("re-upload: %d %s", r.status, r.body)
	}
	var second uuid.UUID
	w.e.app.DB.Raw("SELECT id FROM creator_tax_forms WHERE creator_id = ? AND status = 'submitted'", cr.ID).Row().Scan(&second)
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-forms/"+second.String()+"/review", map[string]any{"status": "approved"}, &detail)
	if detail.TaxStatus != "approved" || detail.TaxKind != "w9" {
		t.Fatalf("approved: %s %s", detail.TaxStatus, detail.TaxKind)
	}

	// External (collected through Mercury) and missing are admin decisions with a note.
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-status", map[string]any{"status": "external", "note": "W-9 collected in Mercury"}, &detail)
	if detail.TaxStatus != "external" {
		t.Fatalf("external: %s", detail.TaxStatus)
	}
	if r := w.admin.call(http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-status", map[string]any{"status": "approved", "note": "no way"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("only external or missing: %d", r.status)
	}
}

func TestCreatorMonthlyPayoutRun(t *testing.T) {
	w := newPayoutWorld(t)
	usA, a := w.ready(readyOpts{cents: 3000})
	deB, b := w.ready(readyOpts{account: deAccountInput(), cents: 6000, recipent: "linked_b1"})
	_, c := w.ready(readyOpts{cents: 1000})           // below the US minimum: rolls over
	_, d := w.ready(readyOpts{cents: 3000, tax: "-"}) // no tax form: held
	_, e := w.ready(readyOpts{cents: 3000})           // an open flag: held
	_, noBank := w.invite()                           // no bank details at all
	w.fund(noBank.ID, 3000)
	w.admin.stepUp()
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+e.ID.String()+"/flags", map[string]any{"note": "Looks odd"}, nil)

	if pv := w.detail(d.ID).NextPayout; len(pv.Blockers) != 1 || pv.Blockers[0] != service.BlockerTaxFormMissing || pv.AmountCents != 3000 {
		t.Fatalf("preview of a creator without a tax form: %+v", pv)
	}

	// Not the payout day: nothing happens.
	w.runPayouts()
	if len(w.payouts(a.ID)) != 0 || len(w.merc.Requests("")) != 0 {
		t.Fatal("no run before the payout day")
	}

	w.e.clock.Set(w.nextMonthFirst())
	period := w.e.clock.Now().In(rome).Format("2006-01")
	w.runPayouts()
	pa, pb := w.payouts(a.ID), w.payouts(b.ID)
	if len(pa) != 1 || pa[0].Status != "submitted" || pa[0].Method != "ach" || pa[0].AmountCents != 3000 || pa[0].Kind != "scheduled" || pa[0].Period != period ||
		!strings.HasPrefix(pa[0].ProviderRef, "txn:") || pa[0].Provider != "mercury" || pa[0].TargetCurrency != "USD" {
		t.Fatalf("US payout: %+v", pa)
	}
	if len(pb) != 1 || pb[0].Status != "submitted" || pb[0].Method != "international_wire" || pb[0].AmountCents != 6000 || pb[0].TargetCurrency != "EUR" ||
		!strings.HasPrefix(pb[0].ProviderRef, "req:") {
		t.Fatalf("international payout: %+v", pb)
	}
	for _, id := range []uuid.UUID{c.ID, d.ID, e.ID, noBank.ID} {
		if ps := w.payouts(id); len(ps) != 0 {
			t.Fatalf("no payout for %s: %+v", id, ps)
		}
	}
	recs := w.posts("/recipients")
	if len(recs) != 1 {
		t.Fatalf("one ACH recipient was created: %d", len(recs))
	}
	// Mercury requires the payee's e-mail address: the creator's.
	if emails, _ := recs[0].Body["emails"].([]any); len(emails) != 1 || emails[0] != a.Email {
		t.Fatalf("recipient e-mail: %+v, want %s", recs[0].Body["emails"], a.Email)
	}
	txs, reqs := w.posts("/transactions"), w.posts("/request-send-money")
	if len(txs) != 1 || txs[0].Body["paymentMethod"] != "ach" || txs[0].Body["idempotencyKey"] != pa[0].ID.String() || len(reqs) != 1 ||
		reqs[0].Body["paymentMethod"] != "internationalWire" || reqs[0].Body["recipientId"] != "linked_b1" {
		t.Fatalf("mercury calls: %+v %+v", txs, reqs)
	}
	var recipient string
	w.e.app.DB.Raw("SELECT provider_recipient_id FROM creator_payout_accounts WHERE creator_id = ?", a.ID).Scan(&recipient)
	if recipient == "" {
		t.Fatal("the created ACH recipient is stored")
	}
	var linked, paidLines int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE payout_id = ?", pa[0].ID).Scan(&linked)
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE creator_id = ? AND payout_id IS NULL AND status = 'approved'", c.ID).Scan(&paidLines)
	if linked != 1 || paidLines != 1 {
		t.Fatalf("lines linked %d, rolled over %d", linked, paidLines)
	}
	run, err := w.e.app.Services.Creators, error(nil)
	_ = run
	var runRow domain.CreatorPayoutRun
	if err = w.e.app.DB.First(&runRow, "period = ?", period).Error; err != nil || runRow.FinishedAt == nil || runRow.Payouts != 2 || runRow.Held < 3 || runRow.TotalCents != 9000 {
		t.Fatalf("run: %+v %v", runRow, err)
	}

	// The portal shows the next payout of a held creator and the history of a paid one.
	// (Sessions lapsed with the clock jump: sign in again.)
	deB = w.e.loginAs(deB.user.Email, strongPassword, uaIPhone)
	var mine service.PortalPayouts
	deB.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/payouts", nil, &mine)
	if len(mine.Items) != 1 || mine.Items[0].Status != "submitted" || mine.Items[0].TargetCurrency != "EUR" || mine.Next.Status == "" {
		t.Fatalf("portal payouts: %+v", mine)
	}
	if strings.Contains(string(mustJSON(t, mine)), "req:") {
		t.Fatal("the portal never shows provider references")
	}

	// A second tick is a no-op: nothing is built or sent twice.
	before := len(w.merc.Requests(""))
	w.runPayouts()
	if len(w.merc.Requests("")) != before || len(w.payouts(a.ID)) != 1 || len(w.payouts(b.ID)) != 1 {
		t.Fatal("the run happens once per period")
	}

	// Monthly reports went to the creators with something to report.
	usA = w.e.loginAs(usA.user.Email, strongPassword, uaIPhone)
	waitReferralNotice(t, usA, "creator.monthly_report")

	// Polling: sent → paid (lines paid, payout e-mail); the wire request is approved, then fails.
	w.e.clock.Advance(10 * time.Minute) // payouts are polled once they are a few minutes old
	w.merc.SetTransactionStatus(strings.TrimPrefix(pa[0].ProviderRef, "txn:"), "sent")
	w.merc.SetRequestStatus(strings.TrimPrefix(pb[0].ProviderRef, "req:"), "approved", "txn-wire-1")
	w.runPayouts()
	pa, pb = w.payouts(a.ID), w.payouts(b.ID)
	if pa[0].Status != "paid" || pa[0].PaidAt == nil || pb[0].Status != "submitted" || pb[0].ProviderRef != "txn:txn-wire-1" {
		t.Fatalf("after the first poll: %+v %+v", pa[0], pb[0])
	}
	var stillApproved int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE payout_id = ? AND status <> 'paid'", pa[0].ID).Scan(&stillApproved)
	if stillApproved != 0 {
		t.Fatal("a paid payout pays its lines")
	}
	waitReferralNotice(t, usA, "creator.payout_sent")
	w.merc.AddTransaction("txn-wire-1", "failed")
	w.e.clock.Advance(10 * time.Minute)
	w.runPayouts()
	if pb = w.payouts(b.ID); pb[0].Status != "failed" || pb[0].FailureReason == "" {
		t.Fatalf("a failed transfer: %+v", pb[0])
	}

	// Retry sends it again as a new transfer; cancelling releases the lines.
	admin := w.e.createAdmin()
	w.admin = admin
	admin.stepUp()
	var view service.CreatorPayoutView
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+pb[0].ID.String()+"/retry", nil, &view)
	if view.Status != "submitted" || len(w.posts("/request-send-money")) != 2 {
		t.Fatalf("retry: %+v", view)
	}
	if r := admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+pb[0].ID.String()+"/retry", nil); r.status != http.StatusConflict {
		t.Fatalf("only a failed payout can be retried: %d", r.status)
	}
	if r := admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+pb[0].ID.String()+"/cancel", map[string]any{"reason": "Not allowed now"}); r.status != http.StatusConflict {
		t.Fatalf("a submitted payout cannot be cancelled: %d", r.status)
	}

	// The global list and the creator's page.
	var all service.Page[service.CreatorPayoutWithCreator]
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creator-payouts?status=paid", nil, &all)
	if len(all.Items) < 1 || all.Items[0].Creator.Name == "" {
		t.Fatalf("global list: %+v", all.Items)
	}
	var page service.AdminPayoutPage
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+a.ID.String()+"/payouts", nil, &page)
	if len(page.Items) != 1 || page.Next == nil {
		t.Fatalf("creator payouts: %+v", page)
	}
	// Ledger lines show the payout they were paid in.
	var ledger service.Page[service.CreatorLedgerLine]
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/"+a.ID.String()+"/ledger", nil, &ledger)
	if len(ledger.Items) != 1 || ledger.Items[0].Payout == nil || ledger.Items[0].Payout.Status != "paid" {
		t.Fatalf("ledger payout ref: %+v", ledger.Items)
	}
	if r := admin.call(http.MethodGet, "/api/v1/admin/creator-payouts?status=bogus", nil); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("status filter: %d", r.status)
	}
}

func TestCreatorPayNowMarkPaidCancel(t *testing.T) {
	w := newPayoutWorld(t)
	_, held := w.ready(readyOpts{cents: 3000, tax: "-"})
	w.admin.stepUp()
	key := uniq("pay-")
	r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+held.ID.String()+"/payouts", map[string]any{"idempotency_key": key})
	f := failOf(t, r)
	if r.status != http.StatusConflict || f.Error.Code != "payout_blocked" || len(f.Error.Details.Blockers) != 1 || f.Error.Details.Blockers[0] != "tax_form_missing" {
		t.Fatalf("blocked: %d %s", r.status, r.body)
	}

	_, cr := w.ready(readyOpts{cents: 3000})
	path := "/api/v1/admin/creators/" + cr.ID.String() + "/payouts"
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, path, map[string]any{"idempotency_key": key}, &p)
	if p.Kind != "manual" || p.Status != "submitted" || p.AmountCents != 3000 || p.Method != "ach" {
		t.Fatalf("pay now: %+v", p)
	}
	var again service.CreatorPayoutView
	w.admin.stepUp()
	w.admin.must(http.StatusCreated, http.MethodPost, path, map[string]any{"idempotency_key": key}, &again)
	if again.ID != p.ID || len(w.posts("/transactions")) != 1 {
		t.Fatalf("idempotent: %v %v", again.ID, p.ID)
	}
	if r := w.admin.call(http.MethodPost, path, map[string]any{"idempotency_key": uniq("pay-")}); failOf(t, r).Error.Code != "payout_blocked" {
		t.Fatalf("the lines are taken: %d %s", r.status, r.body)
	}
	if r := w.admin.call(http.MethodPost, path, map[string]any{"idempotency_key": "x"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("key format: %d", r.status)
	}

	// Mercury owns a submitted payout: it can be neither marked paid nor cancelled by hand.
	for action, body := range map[string]map[string]any{"mark-paid": {"reference": "MERC-1234"}, "cancel": {"reason": "Nope, just checking"}} {
		r := w.admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/"+action, body)
		if r.status != http.StatusConflict || failOf(t, r).Error.Code != "payout_in_flight" {
			t.Fatalf("%s of a submitted provider payout: %d %s", action, r.status, r.body)
		}
	}
	// Once Mercury reports it failed it is the administrator's again; the provider's reference is kept.
	w.merc.SetTransactionStatus(strings.TrimPrefix(p.ProviderRef, "txn:"), "failed")
	w.e.clock.Advance(10 * time.Minute)
	w.runPayouts()
	w.admin.stepUp()
	var done service.CreatorPayoutView
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/mark-paid", map[string]any{"reference": "MERC-1234"}, &done)
	if done.Status != "paid" || done.ProviderRef != p.ProviderRef || done.PaidAt == nil {
		t.Fatalf("mark paid: %+v", done)
	}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/mark-paid", map[string]any{"reference": "again"}); r.status != http.StatusConflict {
		t.Fatalf("a paid payout cannot be marked again: %d", r.status)
	}
	if n := w.e.auditCount("creator.payout_marked_paid", cr.ID); n != 1 {
		t.Fatalf("audit: %d", n)
	}
}

func TestCreatorManualProviderCancelReleasesLines(t *testing.T) {
	w := newPayoutWorld(t)
	_, cr := w.ready(readyOpts{cents: 3000})
	w.setProvider("manual")
	w.admin.stepUp()
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	if p.Provider != "manual" || p.Status != "pending" || p.Method != "manual" || len(w.merc.Requests("")) != 0 {
		t.Fatalf("a manual payout waits for the admin: %+v", p)
	}
	var linked int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE payout_id = ?", p.ID).Scan(&linked)
	if linked != 1 {
		t.Fatalf("lines linked: %d", linked)
	}
	if r := w.admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/cancel", map[string]any{"reason": "x"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("a reason is required: %d", r.status)
	}
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/cancel", map[string]any{"reason": "Wrong account"}, &p)
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE payout_id = ?", p.ID).Scan(&linked)
	var free int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE creator_id = ? AND payout_id IS NULL AND status = 'approved'", cr.ID).Scan(&free)
	if p.Status != "cancelled" || linked != 0 || free != 1 {
		t.Fatalf("cancel releases the lines: %+v linked %d free %d", p, linked, free)
	}
	// A new payout can be made from the released lines and recorded as paid.
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/mark-paid", map[string]any{"reference": "PP-1"}, &p)
	if p.Status != "paid" {
		t.Fatalf("manual payout recorded: %+v", p)
	}
}

// setProgram edits the program settings through the API. The settings row is
// shared by the tests of a database, so the previous value comes back at cleanup.
func (w *creatorWorld) setProgram(edit func(*service.CreatorProgramInput)) {
	w.e.t.Helper()
	var cur service.CreatorSettingsView
	w.admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/creators/settings", nil, &cur)
	before, err := json.Marshal(cur.CreatorProgram)
	if err != nil {
		w.e.t.Fatal(err)
	}
	in := service.CreatorProgramInput{CreatorProgram: cur.CreatorProgram, Version: &cur.Version}
	edit(&in)
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/settings", in, nil)
	w.e.t.Cleanup(func() {
		w.e.app.DB.Exec(`UPDATE site_settings SET value = ?::jsonb, version = version + 1 WHERE key = 'creator_program'`, string(before))
	})
}

// setProvider changes the program's payout provider through the settings API.
func (w *creatorWorld) setProvider(provider string) {
	w.e.t.Helper()
	w.setProgram(func(in *service.CreatorProgramInput) { in.PayoutProvider = provider })
}

func TestCreatorPayoutProviderUnavailableAndTransientFailure(t *testing.T) {
	// Without Mercury credentials the program's default provider cannot send money.
	w := newCreatorWorld(t)
	acct, cr := w.invite()
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, usAccountInput()), nil)
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-status", map[string]any{"status": "external", "note": "W-9 in Mercury"}, nil)
	w.fund(cr.ID, 3000)
	if pv := w.detail(cr.ID).NextPayout; len(pv.Blockers) != 1 || pv.Blockers[0] != service.BlockerProviderDown {
		t.Fatalf("preview: %+v", pv)
	}
	r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")})
	if r.status != http.StatusConflict || failOf(t, r).Error.Code != "payout_provider_unavailable" {
		t.Fatalf("unavailable: %d %s", r.status, r.body)
	}

	// A transient Mercury error leaves the payout pending; the next tick sends it once.
	pw := newPayoutWorld(t)
	_, c2 := pw.ready(readyOpts{cents: 3000})
	_, c3 := pw.ready(readyOpts{}) // funded after the clock moved: creators are never created in the future
	pw.merc.FailNext("/recipients", http.StatusServiceUnavailable, 5)
	pw.e.clock.Set(pw.nextMonthFirst())
	pw.runPayouts()
	ps := pw.payouts(c2.ID)
	if len(ps) != 1 || ps[0].Status != "pending" {
		t.Fatalf("a transient error keeps the payout pending: %+v", ps)
	}
	pw.merc.FailNext("/recipients", http.StatusServiceUnavailable, 0)
	pw.e.clock.Advance(10 * time.Minute)
	pw.runPayouts()
	pw.runPayouts()
	if ps = pw.payouts(c2.ID); len(ps) != 1 || ps[0].Status != "submitted" || len(pw.posts("/transactions")) != 1 {
		t.Fatalf("resubmitted once: %+v", ps)
	}

	// A refusal (bad details) is a failure the admin sees.
	pw.admin = pw.e.createAdmin() // the clock moved: the first admin's session lapsed
	pw.fund(c3.ID, 3000)
	pw.merc.FailNext("/recipients", http.StatusUnprocessableEntity, 1)
	pw.admin.stepUp()
	var p service.CreatorPayoutView
	pw.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+c3.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	if p.Status != "failed" || p.FailureReason == "" || strings.Contains(p.FailureReason, mercurytest.Token) {
		t.Fatalf("refused: %+v", p)
	}
}

// multipartForm builds a multipart body with one file and text values.
func multipartForm(t *testing.T, field, name string, data []byte, values map[string]string) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range values {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile(field, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

// The dev seed adds the demo partners once: Luna is active and signs in to her
// portal with the founding deal; Nova is invited, has her own verified account
// and can accept. A second seed run neither duplicates nor resets them.
func TestSeedCreatesDemoCreatorsIdempotently(t *testing.T) {
	e := newEnv(t)
	db := e.app.DB
	const (
		lunaEmail, lunaPassword = "luna@creators.staryield.test", "Lun4!Partner#2026"
		novaEmail, novaPassword = "nova@creators.staryield.test", "N0va!Partner#2026"
		token                   = "nova-test-invite-token-1"
	)
	clean := func() {
		for _, q := range []string{
			`DELETE FROM creator_codes WHERE creator_id IN (SELECT id FROM creators WHERE slug IN ('luna','nova'))`,
			`DELETE FROM creator_terms WHERE creator_id IN (SELECT id FROM creators WHERE slug IN ('luna','nova'))`,
			`DELETE FROM creators WHERE slug IN ('luna','nova')`,
		} {
			db.Exec(q)
		}
	}
	clean()
	t.Cleanup(clean)
	// The seed names partner readers only while the program has none: start from none, and put the program back.
	var program domain.SiteSetting
	if err := db.First(&program, "key = ?", domain.SiteSettingCreatorProgram).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Model(&domain.SiteSetting{}).Where("key = ?", program.Key).Updates(map[string]any{"value": program.Value, "version": gorm.Expr("version + 1")})
		e.siteChanged()
	})
	setReaders := func(ids []string) {
		t.Helper()
		if err := db.Exec(`UPDATE site_settings SET value = jsonb_set(value, '{partner_advisor_ids}', ?::jsonb), version = version + 1 WHERE key = ?`,
			string(mustJSON(t, ids)), domain.SiteSettingCreatorProgram).Error; err != nil {
			t.Fatal(err)
		}
	}
	readers := func() []string {
		t.Helper()
		var raw string
		db.Raw(`SELECT coalesce(value->>'partner_advisor_ids', '') FROM site_settings WHERE key = ?`, domain.SiteSettingCreatorProgram).Scan(&raw)
		var ids []string
		_ = json.Unmarshal([]byte(raw), &ids)
		return ids
	}
	setReaders([]string{})
	opts := seed.Options{Creators: &seed.Creators{Email: lunaEmail, Password: lunaPassword,
		InviteEmail: novaEmail, InvitePassword: novaPassword, InviteToken: token}}
	for i := 0; i < 2; i++ {
		if err := seed.Run(context.Background(), db, security.NewPasswordHasher(1024, 1, 1), opts, zap.NewNop()); err != nil {
			t.Fatalf("seed run %d: %v", i, err)
		}
	}
	var n int64
	db.Raw(`SELECT count(*) FROM creators WHERE slug IN ('luna','nova')`).Scan(&n)
	if n != 2 {
		t.Fatalf("creators: %d", n)
	}

	// Luna: the portal opens with the founding deal and her partner minutes.
	var dash struct {
		Creator struct {
			Status   string `json:"status"`
			Founding bool   `json:"founding"`
		} `json:"creator"`
		Terms struct {
			CommissionPercent float64 `json:"commission_percent"`
			WindowDays        int     `json:"window_days"`
		} `json:"terms"`
		Credits struct {
			Granted int `json:"granted"`
		} `json:"credits"`
		PayoutAccountSaved bool `json:"payout_account_saved"`
	}
	luna := e.login(lunaEmail, lunaPassword)
	luna.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator", nil, &dash)
	if dash.Creator.Status != "active" || !dash.Creator.Founding || dash.Terms.CommissionPercent != 20 || dash.Terms.WindowDays != 365 ||
		dash.Credits.Granted != 60 || dash.PayoutAccountSaved {
		t.Fatalf("luna dashboard: %+v", dash)
	}

	// She can book a partner reading with the seeded readers, Ramone and Theo.
	e.siteChanged()
	var slugs []string
	for deadline := time.Now().Add(3 * time.Second); ; {
		var options service.BookingOptions
		luna.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/booking-options", nil, &options)
		slugs = slugs[:0]
		for _, a := range options.Advisors {
			slugs = append(slugs, a.Slug)
		}
		if len(slugs) == 2 && len(options.Days) > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if strings.Join(slugs, ",") != "ramone,theo" {
		t.Fatalf("partner readers: %v", slugs)
	}
	// A list an admin chose is kept by a later run.
	chosen := readers()[1:]
	setReaders(chosen)
	if err := seed.Run(context.Background(), db, security.NewPasswordHasher(1024, 1, 1), opts, zap.NewNop()); err != nil {
		t.Fatal(err)
	}
	if got := readers(); len(got) != 1 || got[0] != chosen[0] {
		t.Fatalf("the seed replaced the admin's readers: %v", got)
	}

	// Nova: her own account sees a valid invitation and accepts it.
	novaClient := e.login(novaEmail, novaPassword)
	var info struct {
		Status string `json:"status"`
	}
	novaClient.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/invite?token="+token, nil, &info)
	if info.Status != "valid" {
		t.Fatalf("invite: %+v", info)
	}
	novaClient.must(http.StatusOK, http.MethodPost, "/api/v1/me/creator/accept",
		map[string]any{"token": token, "agreement_version": domain.CreatorAgreementVersion}, &dash)
	if dash.Creator.Status != "active" || dash.Creator.Founding || dash.Terms.WindowDays != 90 {
		t.Fatalf("nova after accepting: %+v", dash)
	}

	bad := seed.Options{Creators: &seed.Creators{InviteEmail: "x@y.test", InviteToken: "short"}}
	if seed.Run(context.Background(), db, security.NewPasswordHasher(1024, 1, 1), bad, zap.NewNop()) == nil {
		t.Fatal("short token accepted")
	}
}

// ---------------------------------------------------------------------------
// Hardening (security review): in-flight payouts, payout account re-auth and
// cooldown, cancelled scheduled payouts.
// ---------------------------------------------------------------------------

func (w *payoutWorld) payoutAction(id uuid.UUID, action string, body map[string]any) response {
	w.e.t.Helper()
	w.admin.stepUp()
	return w.admin.call(http.MethodPost, "/api/v1/admin/creator-payouts/"+id.String()+"/"+action, body)
}

// A response lost after Mercury accepted the transfer leaves the payout
// pending but attempted: cancelling it (or marking it paid) would pay twice.
func TestCreatorPayoutLostAnswerCannotBeCancelledOrMarkedPaid(t *testing.T) {
	w := newPayoutWorld(t)
	_, cr := w.ready(readyOpts{cents: 3000})
	w.merc.DropAfterAccept("/transactions", 100)
	w.admin.stepUp()
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	if p.Status != "pending" {
		t.Fatalf("a lost answer leaves the payout pending: %+v", p)
	}
	var attempted *time.Time
	w.e.app.DB.Raw("SELECT submit_attempted_at FROM creator_payouts WHERE id = ?", p.ID).Scan(&attempted)
	if attempted == nil {
		t.Fatal("the attempt is marked before the provider is called")
	}
	for action, body := range map[string]map[string]any{"cancel": {"reason": "Looks stuck"}, "mark-paid": {"reference": "BANK-1"}} {
		r := w.payoutAction(p.ID, action, body)
		if r.status != http.StatusConflict || failOf(t, r).Error.Code != "payout_in_flight" {
			t.Fatalf("%s while in flight: %d %s", action, r.status, r.body)
		}
	}
	var linked int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_ledger WHERE payout_id = ?", p.ID).Scan(&linked)
	if linked != 1 {
		t.Fatalf("the lines stay linked: %d", linked)
	}

	// The hourly resubmit keeps the idempotency key: Mercury replays the transfer it accepted.
	w.merc.DropAfterAccept("/transactions", 0)
	w.e.clock.Advance(10 * time.Minute)
	w.runPayouts()
	w.runPayouts()
	keys := map[any]bool{}
	for _, r := range w.posts("/transactions") {
		keys[r.Body["idempotencyKey"]] = true
	}
	var got domain.CreatorPayout
	w.e.app.DB.First(&got, "id = ?", p.ID)
	if got.Status != "submitted" || len(keys) != 1 || !keys[p.ID.String()] {
		t.Fatalf("resolved by the same key: %s %v", got.Status, keys)
	}

	// Mercury refuses it later: now the administrator may cancel it.
	w.merc.SetTransactionStatus(strings.TrimPrefix(got.ProviderRef, "txn:"), "failed")
	w.e.clock.Advance(10 * time.Minute)
	w.runPayouts()
	var cancelled service.CreatorPayoutView
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/cancel", map[string]any{"reason": "Mercury refused it"}, &cancelled)
	if cancelled.Status != "cancelled" {
		t.Fatalf("a failed payout can be cancelled: %+v", cancelled)
	}
}

func TestCreatorMarkPaidKeepsProviderReference(t *testing.T) {
	w := newPayoutWorld(t)
	_, cr := w.ready(readyOpts{cents: 3000})
	w.admin.stepUp()
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	w.merc.SetTransactionStatus(strings.TrimPrefix(p.ProviderRef, "txn:"), "failed")
	w.e.clock.Advance(10 * time.Minute)
	w.runPayouts()
	var done service.CreatorPayoutView
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/creator-payouts/"+p.ID.String()+"/mark-paid", map[string]any{"reference": "WIRE-77"}, &done)
	var ref string
	w.e.app.DB.Raw("SELECT metadata->>'reference' FROM audit_logs WHERE action = 'creator.payout_marked_paid' AND target_id = ?", cr.ID.String()).Scan(&ref)
	if done.Status != "paid" || done.ProviderRef != p.ProviderRef || ref != "WIRE-77" {
		t.Fatalf("the provider's reference stays, the admin's is audited: %+v audit %q", done, ref)
	}
}

func TestCreatorPayoutAccountNeedsPasswordAndNotifiesChange(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.invite()
	path := "/api/v1/me/creator/payout-account"
	noPw := usAccountInput()
	if r := acct.call(http.MethodPut, path, noPw); r.status != http.StatusUnprocessableEntity || failOf(t, r).Error.Details.Fields["password"] == "" {
		t.Fatalf("no password: %d %s", r.status, r.body)
	}
	bad := withPassword(acct, usAccountInput())
	bad["password"] = "Not-the-password-1"
	if r := acct.call(http.MethodPut, path, bad); r.status != http.StatusUnprocessableEntity || failOf(t, r).Error.Details.Fields["password"] == "" {
		t.Fatalf("wrong password: %d %s", r.status, r.body)
	}
	var none int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_payout_accounts WHERE creator_id = ?", cr.ID).Scan(&none)
	if none != 0 {
		t.Fatal("nothing is saved without the password")
	}
	acct.must(http.StatusOK, http.MethodPut, path, withPassword(acct, usAccountInput()), nil)
	acct.must(http.StatusOK, http.MethodPut, path, withPassword(acct, usAccountInput()), nil) // the same account again
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/tax-status", map[string]any{"status": "external", "note": "W-9 via Mercury"}, nil)
	w.fund(cr.ID, 3000)
	if pv := w.detail(cr.ID).NextPayout; len(pv.Blockers) != 0 {
		t.Fatalf("a first save and a re-save hold nothing: %+v", pv)
	}
	if n := w.e.auditCount("creator.payout_account_saved", cr.ID); n != 2 {
		t.Fatalf("audit: %d", n)
	}

	// A different account: notice (in-app + e-mail) and a hold.
	acct.must(http.StatusOK, http.MethodPut, path, withPassword(acct, deAccountInput()), nil)
	if n := w.notifications(acct.user.ID, "creator.payout_account_changed"); n != 1 {
		t.Fatalf("the change is announced once: %d", n)
	}
	var changed string
	w.e.app.DB.Raw("SELECT metadata->>'changed' FROM audit_logs WHERE action = 'creator.payout_account_saved' AND target_id = ? ORDER BY created_at DESC LIMIT 1", cr.ID.String()).Scan(&changed)
	if changed != "true" {
		t.Fatalf("audit changed flag: %q", changed)
	}
	w.admin.stepUp()
	w.admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/creators/"+cr.ID.String()+"/payout-account/provider", map[string]any{"provider_recipient_id": "linked_de_1"}, nil)
	w.fund(cr.ID, 3000) // the international minimum is higher
	pv := w.detail(cr.ID).NextPayout
	if len(pv.Blockers) != 1 || pv.Blockers[0] != service.BlockerAccountRecentlyChanged {
		t.Fatalf("hold after a change: %+v", pv)
	}
	var portal service.PortalPayouts
	acct.must(http.StatusOK, http.MethodGet, "/api/v1/me/creator/payouts", nil, &portal)
	if portal.Next.Status != "on_hold" || len(portal.Next.HoldReasons) != 1 || portal.Next.HoldReasons[0] != "account_recently_changed" {
		t.Fatalf("portal hold: %+v", portal.Next)
	}
	w.admin.stepUp()
	r := w.admin.call(http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")})
	if r.status != http.StatusConflict || failOf(t, r).Error.Code != "payout_blocked" {
		t.Fatalf("pay now during the cooldown: %d %s", r.status, r.body)
	}
	if pv = w.detail(cr.ID).NextPayout; len(pv.Blockers) != 1 {
		t.Fatalf("still held: %+v", pv)
	}
	w.e.clock.Advance(73 * time.Hour)
	w.admin = w.e.createAdmin()
	if pv = w.detail(cr.ID).NextPayout; len(pv.Blockers) == 1 && pv.Blockers[0] == service.BlockerAccountRecentlyChanged {
		t.Fatalf("the hold ends after 72 hours: %+v", pv)
	}
}

// A payout created before the account changed waits out the cooldown and then goes to the new account.
func TestCreatorPendingPayoutWaitsOutAccountCooldown(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.ready(readyOpts{cents: 3000})
	w.merc.FailNext("/transactions", http.StatusServiceUnavailable, 100)
	w.admin.stepUp()
	var p service.CreatorPayoutView
	w.admin.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/creators/"+cr.ID.String()+"/payouts", map[string]any{"idempotency_key": uniq("pay-")}, &p)
	// Simulate a crash between creating and sending: the provider was never called for it.
	w.e.app.DB.Exec("UPDATE creator_payouts SET submit_attempted_at = NULL WHERE id = ?", p.ID)
	w.merc.FailNext("/transactions", http.StatusServiceUnavailable, 0)
	before := len(w.posts("/transactions"))
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, deAccountInput()), nil)
	w.e.clock.Advance(time.Hour)
	w.runPayouts()
	var got domain.CreatorPayout
	w.e.app.DB.First(&got, "id = ?", p.ID)
	if got.Status != "pending" || got.SubmitAttemptedAt != nil || len(w.posts("/transactions")) != before {
		t.Fatalf("held during the cooldown: %+v posts %d/%d", got, before, len(w.posts("/transactions")))
	}
	w.e.clock.Advance(73 * time.Hour)
	w.runPayouts()
	w.e.app.DB.First(&got, "id = ?", p.ID)
	if got.Status == "pending" && got.SubmitAttemptedAt == nil {
		t.Fatalf("sent after the cooldown: %+v", got)
	}
}

func TestCreatorCancelledScheduledPayoutIsReplacedByTheRun(t *testing.T) {
	w := newPayoutWorld(t)
	_, cr := w.ready(readyOpts{cents: 3000})
	w.setProvider("manual") // pending manual payouts are the administrator's: cancellable
	w.e.clock.Set(w.nextMonthFirst())
	w.admin = w.e.createAdmin()
	w.runPayouts()
	ps := w.payouts(cr.ID)
	if len(ps) != 1 || ps[0].Kind != "scheduled" || ps[0].Status != "pending" {
		t.Fatalf("the run makes the payout: %+v", ps)
	}
	if r := w.payoutAction(ps[0].ID, "cancel", map[string]any{"reason": "Wrong account"}); r.status != http.StatusOK {
		t.Fatalf("cancel: %d %s", r.status, r.body)
	}
	// The run was interrupted before it finished (or is caught up): the creator is not blocked for the period.
	w.e.app.DB.Exec("UPDATE creator_payout_runs SET finished_at = NULL, started_at = started_at - interval '2 hours'")
	w.runPayouts()
	ps = w.payouts(cr.ID)
	var cancelled, pending int
	for _, p := range ps {
		switch p.Status {
		case "cancelled":
			cancelled++
		case "pending":
			pending++
		}
	}
	if len(ps) != 2 || cancelled != 1 || pending != 1 || ps[0].Period != ps[1].Period {
		t.Fatalf("a new scheduled payout replaces the cancelled one: %+v", ps)
	}
	var open int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_payouts WHERE creator_id = ? AND kind = 'scheduled' AND status <> 'cancelled'", cr.ID).Scan(&open)
	if open != 1 {
		t.Fatalf("one open scheduled payout per period: %d", open)
	}
}

// Reads of bank details and tax forms are audited first: with no audit row nothing is decrypted or returned.
func TestCreatorPersonalDataViewsFailClosedWithoutAudit(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.invite()
	acct.must(http.StatusOK, http.MethodPut, "/api/v1/me/creator/payout-account", withPassword(acct, usAccountInput()), nil)
	png := pngBytes(t, 8, 8)
	body, ct := multipartForm(t, "file", "form.png", png, map[string]string{"kind": "w9"})
	acct.ensureCSRF()
	if r := acct.raw(http.MethodPost, "/api/v1/me/creator/tax-form", body, map[string]string{"Content-Type": ct, "X-CSRF-Token": acct.csrf}); r.status != http.StatusOK {
		t.Fatalf("upload: %d %s", r.status, r.body)
	}
	var formID uuid.UUID
	w.e.app.DB.Raw("SELECT id FROM creator_tax_forms WHERE creator_id = ?", cr.ID).Row().Scan(&formID)

	for _, q := range []string{
		`CREATE OR REPLACE FUNCTION test_block_view_audit() RETURNS trigger AS $$ BEGIN
			IF NEW.action IN ('creator.payout_account_viewed', 'creator.tax_form_viewed') THEN RAISE EXCEPTION 'audit is down'; END IF; RETURN NEW; END $$ LANGUAGE plpgsql`,
		`CREATE TRIGGER test_block_view_audit BEFORE INSERT ON audit_logs FOR EACH ROW EXECUTE FUNCTION test_block_view_audit()`,
	} {
		if err := w.e.app.DB.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	dropped := false
	drop := func() {
		if !dropped {
			dropped = true
			w.e.app.DB.Exec("DROP TRIGGER test_block_view_audit ON audit_logs")
			w.e.app.DB.Exec("DROP FUNCTION test_block_view_audit()")
		}
	}
	t.Cleanup(drop)
	w.admin.stepUp()
	base := "/api/v1/admin/creators/" + cr.ID.String()
	for _, path := range []string{base + "/payout-account?reason=Support+ticket+1", base + "/tax-forms/" + formID.String() + "/file?reason=Support+ticket+1"} {
		r := w.admin.call(http.MethodGet, path, nil)
		if r.status != http.StatusServiceUnavailable || failOf(t, r).Error.Code != "service_unavailable" || bytes.Contains(r.body, []byte("123456789")) || bytes.Contains(r.body, []byte("PNG")) {
			t.Fatalf("%s must fail closed: %d %s", path, r.status, r.body)
		}
	}
	drop()
	if r := w.admin.call(http.MethodGet, base+"/payout-account?reason=Support+ticket+1", nil); r.status != http.StatusOK {
		t.Fatalf("with the audit back: %d %s", r.status, r.body)
	}
}

// Parallel uploads cannot get past the daily cap, and refused ones leave no stored file behind.
func TestCreatorTaxFormDailyCapHoldsUnderConcurrency(t *testing.T) {
	w := newPayoutWorld(t)
	acct, cr := w.invite()
	png := pngBytes(t, 8, 8)
	acct.ensureCSRF()
	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, ct := multipartForm(t, "file", "form.png", png, map[string]string{"kind": "w9"})
			statuses[i] = acct.raw(http.MethodPost, "/api/v1/me/creator/tax-form", body, map[string]string{"Content-Type": ct, "X-CSRF-Token": acct.csrf}).status
		}()
	}
	wg.Wait()
	var rows int64
	w.e.app.DB.Raw("SELECT count(*) FROM creator_tax_forms WHERE creator_id = ?", cr.ID).Scan(&rows)
	if rows != 5 {
		t.Fatalf("exactly the daily cap is stored: %d (statuses %v)", rows, statuses)
	}
}
