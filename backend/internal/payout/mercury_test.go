package payout_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/payout"
	"github.com/Jihed-khelifi/staryield/backend/internal/payout/mercurytest"
)

func newMercury(srv *mercurytest.Server, token string) *payout.MercuryProvider {
	return payout.NewMercury(payout.MercuryOptions{Token: token, AccountID: mercurytest.AccountID, BaseURL: srv.URL, Attempts: 3, Backoff: time.Millisecond})
}

var usDest = payout.Destination{Method: payout.MethodACH, Country: "US", Currency: "USD", AccountHolder: "Maya Lee", Email: "maya@example.com", RoutingNumber: "021000021",
	AccountNumber: "123456789", AccountType: "checking", Address: payout.Address{Line1: "1 Main St", City: "Austin", Region: "TX", PostalCode: "73301", Country: "US"}}

func TestDollars(t *testing.T) {
	for cents, want := range map[int64]string{0: "0.00", 5: "0.05", 1230: "12.30", 100000: "1000.00", -250: "-2.50"} {
		if got := payout.Dollars(cents); got != want {
			t.Errorf("Dollars(%d) = %s, want %s", cents, got, want)
		}
	}
}

func TestMercuryACHCreatesRecipientAndIsIdempotent(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	p := payout.Payout{ID: uuid.New(), AmountCents: 2550, Currency: "USD", Memo: "Staryield creator commission"}
	sub, err := m.Submit(context.Background(), p, usDest)
	if err != nil || sub.State != payout.StateSubmitted || sub.RecipientID == "" || !strings.HasPrefix(sub.Ref, "txn:") {
		t.Fatalf("submit: %+v %v", sub, err)
	}
	recs := srv.Requests("/recipients")
	if len(recs) != 1 {
		t.Fatalf("recipients created: %d", len(recs))
	}
	info := recs[0].Body["electronicRoutingInfo"].(map[string]any)
	if emails, _ := recs[0].Body["emails"].([]any); info["routingNumber"] != "021000021" || info["electronicAccountType"] != "personalChecking" ||
		recs[0].Body["name"] != "Maya Lee" || len(emails) != 1 || emails[0] != "maya@example.com" {
		t.Fatalf("recipient body: %+v", recs[0].Body)
	}
	tx := srv.Requests("/transactions")[0].Body
	if tx["idempotencyKey"] != p.ID.String() || tx["paymentMethod"] != "ach" || tx["recipientId"] != sub.RecipientID || tx["amount"].(float64) != 25.5 {
		t.Fatalf("transaction body: %+v", tx)
	}
	// Submitting again with the stored recipient replays the same transaction.
	dest := usDest
	dest.RecipientID = sub.RecipientID
	again, err := m.Submit(context.Background(), p, dest)
	if err != nil || again.Ref != sub.Ref || again.RecipientID != "" {
		t.Fatalf("replay: %+v %v", again, err)
	}
	if n := len(srv.Requests("/recipients")); n != 1 {
		t.Fatalf("a stored recipient is reused: %d created", n)
	}
}

func TestMercuryRetriesOnlyIdempotentCalls(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	// The transaction call survives two 500s.
	srv.FailNext("/transactions", http.StatusInternalServerError, 2)
	dest := usDest
	dest.RecipientID = "linked_1"
	sub, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, dest)
	if err != nil || sub.Ref == "" {
		t.Fatalf("retried submit: %+v %v", sub, err)
	}
	if n := len(srv.Requests("/transactions")); n != 3 {
		t.Fatalf("attempts: %d", n)
	}
	// Creating a recipient is never retried, and the error is transient (not a refusal).
	srv.FailNext("/recipients", http.StatusBadGateway, 1)
	_, err = m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, usDest)
	if err == nil {
		t.Fatal("a failed recipient call fails the submit")
	}
	if _, rejected := payout.IsRejected(err); rejected {
		t.Fatalf("a 502 is not a refusal: %v", err)
	}
	if n := len(srv.Requests("/recipients")); n != 1 {
		t.Fatalf("recipient attempts: %d", n)
	}
}

func TestMercuryKeepsTheRecipientWhenTheTransactionFails(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	srv.FailNext("/transactions", http.StatusServiceUnavailable, 3)
	sub, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, usDest)
	if err == nil || sub.RecipientID == "" {
		t.Fatalf("the created recipient must be reported even when the payment failed: %+v %v", sub, err)
	}
}

func TestMercuryRefusals(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	dest := usDest
	dest.RecipientID = "unknown-recipient"
	_, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, dest)
	r, ok := payout.IsRejected(err)
	if !ok || !strings.Contains(r.Reason, "unknown recipient") {
		t.Fatalf("a 400 is a permanent refusal: %v", err)
	}
	if n := len(srv.Requests("/transactions")); n != 1 {
		t.Fatalf("a refusal is not retried: %d", n)
	}
	// Mercury requires an e-mail address for every recipient: without one
	// nothing is created and the payout is refused, not retried.
	noEmail := usDest
	noEmail.Email = ""
	_, err = m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, noEmail)
	if _, ok := payout.IsRejected(err); !ok {
		t.Fatalf("a recipient without e-mail: %v", err)
	}
	if n := len(srv.Requests("/recipients")); n != 0 {
		t.Fatalf("no recipient request without an e-mail: %d", n)
	}
	// An international payout needs the linked recipient.
	_, err = m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, payout.Destination{Method: payout.MethodInternationalWire, Country: "DE", Currency: "EUR"})
	if _, ok := payout.IsRejected(err); !ok {
		t.Fatalf("no linked recipient: %v", err)
	}
	// Other methods are not Mercury's.
	if _, err = m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, payout.Destination{Method: payout.MethodManual}); err == nil {
		t.Fatal("manual method")
	}
}

func TestMercuryTokenWithoutItsPrefixStillAuthenticates(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, " "+strings.TrimPrefix(mercurytest.Token, "secret-token:")+"\n")
	if _, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, usDest); err != nil {
		t.Fatalf("a token pasted without its prefix: %v", err)
	}
}

func TestMercuryAuthFailureIsNotARefusalAndNeverLeaksTheToken(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, "wrong-secret-token")
	_, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 100}, usDest)
	if err == nil {
		t.Fatal("unauthorized")
	}
	if _, rejected := payout.IsRejected(err); rejected {
		t.Fatalf("an unauthorized token must not fail the payout for good: %v", err)
	}
	if strings.Contains(err.Error(), "wrong-secret-token") || strings.Contains(err.Error(), srv.URL) {
		t.Fatalf("the error leaks: %v", err)
	}
	// A connection error does not carry the URL either.
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	m2 := payout.NewMercury(payout.MercuryOptions{Token: "tok-123", AccountID: "a", BaseURL: dead.URL, Attempts: 1})
	_, err = m2.Refresh(context.Background(), "txn:x")
	if err == nil || strings.Contains(err.Error(), "tok-123") || strings.Contains(err.Error(), dead.URL) {
		t.Fatalf("connection error: %v", err)
	}
}

func TestMercuryInternationalWire(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	dest := payout.Destination{Method: payout.MethodInternationalWire, Country: "DE", Currency: "EUR", RecipientID: "linked_de"}
	sub, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 7500}, dest)
	if err != nil || sub.State != payout.StateSubmitted || sub.ProviderStatus != "pendingApproval" || !strings.HasPrefix(sub.Ref, "req:") {
		t.Fatalf("submit: %+v %v", sub, err)
	}
	if len(srv.Requests("/recipients")) != 0 {
		t.Fatal("international recipients are never created through the API")
	}
	body := srv.Requests("/request-send-money")[0].Body
	purpose := body["purpose"].(map[string]any)["simple"].(map[string]any)
	if body["paymentMethod"] != "internationalWire" || purpose["category"] != "contractor" || purpose["additionalInfo"] != "creator commission" || body["amount"].(float64) != 75 {
		t.Fatalf("request body: %+v", body)
	}
	// Waiting for approval, then approved into a transaction, then sent.
	st, err := m.Refresh(context.Background(), sub.Ref)
	if err != nil || st.State != payout.StateSubmitted || st.ProviderStatus != "pendingApproval" {
		t.Fatalf("pending approval: %+v %v", st, err)
	}
	id := strings.TrimPrefix(sub.Ref, "req:")
	srv.AddTransaction("txn_wire", "pending")
	srv.SetRequestStatus(id, "approved", "txn_wire")
	st, _ = m.Refresh(context.Background(), sub.Ref)
	if st.State != payout.StateSubmitted || st.Ref != "txn:txn_wire" {
		t.Fatalf("approved request moves on to its transaction: %+v", st)
	}
	srv.SetTransactionStatus("txn_wire", "sent")
	if st, _ = m.Refresh(context.Background(), st.Ref); st.State != payout.StatePaid {
		t.Fatalf("sent: %+v", st)
	}
	srv.SetRequestStatus(id, "rejected", "")
	if st, _ = m.Refresh(context.Background(), sub.Ref); st.State != payout.StateFailed || st.Reason == "" {
		t.Fatalf("rejected: %+v", st)
	}
}

func TestMercuryStatusMapping(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	cases := map[string]payout.State{"pending": payout.StateSubmitted, "sent": payout.StatePaid, "failed": payout.StateFailed,
		"cancelled": payout.StateFailed, "reversed": payout.StateFailed, "blocked": payout.StateFailed, "somethingnew": payout.StateSubmitted}
	for status, want := range cases {
		srv.AddTransaction("t_"+status, status)
		st, err := m.Refresh(context.Background(), "txn:t_"+status)
		if err != nil || st.State != want || st.ProviderStatus != status {
			t.Errorf("%s: %+v %v (want %s)", status, st, err, want)
		}
	}
	if _, err := m.Refresh(context.Background(), "txn:missing"); err == nil {
		t.Error("a missing transaction is an error, not a status")
	}
	if _, err := m.Refresh(context.Background(), "garbage"); err == nil {
		t.Error("unknown reference")
	}
}

func TestMercuryAvailabilityAndTimeout(t *testing.T) {
	if (payout.NewMercury(payout.MercuryOptions{Token: "t"})).Available() || (payout.NewMercury(payout.MercuryOptions{AccountID: "a"})).Available() {
		t.Fatal("the token and the account are both required")
	}
	m := payout.NewMercury(payout.MercuryOptions{})
	if _, err := m.Submit(context.Background(), payout.Payout{}, usDest); !errors.Is(err, payout.ErrUnavailable) {
		t.Fatalf("unconfigured: %v", err)
	}
	var calls atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(300 * time.Millisecond)
	}))
	defer slow.Close()
	m = payout.NewMercury(payout.MercuryOptions{Token: "t", AccountID: "a", BaseURL: slow.URL, Timeout: 50 * time.Millisecond, Attempts: 2, Backoff: time.Millisecond})
	if _, err := m.Refresh(context.Background(), "txn:x"); err == nil {
		t.Fatal("a slow provider times out")
	}
	if calls.Load() != 2 {
		t.Fatalf("idempotent calls are retried after a timeout: %d", calls.Load())
	}
}

func TestManualProviderAndRegistry(t *testing.T) {
	reg := payout.NewRegistry(payout.ManualProvider{}, payout.NewMercury(payout.MercuryOptions{}))
	if !reg.Available(payout.Manual) || reg.Available(payout.Mercury) || reg.Available("wise") {
		t.Fatal("availability")
	}
	p, _ := reg.Get(payout.Manual)
	sub, err := p.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 1}, usDest)
	if err != nil || sub.State != payout.StatePending || sub.Ref != "" {
		t.Fatalf("manual submit: %+v %v", sub, err)
	}
	if st, _ := p.Refresh(context.Background(), ""); st.State != payout.StatePending {
		t.Fatalf("manual refresh: %+v", st)
	}
	var nilReg *payout.Registry
	if nilReg.Available(payout.Manual) {
		t.Fatal("a nil registry has nothing")
	}
}

func TestMercuryRecipientLostAnswerIsFoundByNickname(t *testing.T) {
	srv := mercurytest.New()
	defer srv.Close()
	m := newMercury(srv, mercurytest.Token)
	dest := usDest
	dest.RecipientKey = uuid.NewString() + "-1700000000"
	p := payout.Payout{ID: uuid.New(), AmountCents: 2550, Currency: "USD", Memo: "Staryield creator commission"}
	created := func() (n int) {
		for _, r := range srv.Requests("/recipients") {
			if r.Method == http.MethodPost {
				n++
			}
		}
		return n
	}
	// Mercury creates the recipient, the answer is lost: nothing is submitted.
	srv.DropAfterAccept("POST /recipients", 1)
	if _, err := m.Submit(context.Background(), p, dest); err == nil || created() != 1 {
		t.Fatalf("first attempt: %v created %d", err, created())
	}
	// The retry finds it by its deterministic nickname instead of creating a second one.
	sub, err := m.Submit(context.Background(), p, dest)
	if err != nil || sub.RecipientID == "" || created() != 1 {
		t.Fatalf("retry: %+v %v created %d", sub, err, created())
	}
	// Another account of the same creator (another key) is a different recipient.
	other := dest
	other.RecipientKey = strings.Split(dest.RecipientKey, "-1700")[0] + "-1700000001"
	if sub2, err := m.Submit(context.Background(), payout.Payout{ID: uuid.New(), AmountCents: 2550, Currency: "USD"}, other); err != nil || sub2.RecipientID == sub.RecipientID || created() != 2 {
		t.Fatalf("new account: %+v %v created %d", sub2, err, created())
	}
}
