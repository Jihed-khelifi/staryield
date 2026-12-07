package payout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultMercuryBaseURL is Mercury's production API.
const DefaultMercuryBaseURL = "https://api.mercury.com/api/v1"

// MercuryOptions configure the Mercury adapter.
type MercuryOptions struct {
	// Token is the API token (secret: never logged, never part of an error).
	Token string
	// AccountID is the Mercury account the money leaves.
	AccountID string
	// BaseURL defaults to DefaultMercuryBaseURL.
	BaseURL string
	// Timeout bounds one HTTP call (default 20 s).
	Timeout time.Duration
	// Attempts is how many times an idempotent call is tried (default 3).
	Attempts int
	// Backoff is the wait before the second attempt, doubling afterwards
	// (default 300 ms).
	Backoff time.Duration
	// HTTPClient replaces the default client (tests).
	HTTPClient *http.Client
}

// MercuryProvider pays through Mercury's API. US creators are paid by ACH to a
// recipient the adapter creates on first use. Mercury's API cannot create
// international-wire recipients nor choose a currency, so an international
// payout needs the recipient an administrator set up in Mercury's dashboard
// (Destination.RecipientID); it is sent as a send-money request that waits for
// approval in the dashboard.
type MercuryProvider struct {
	token, account, base string
	attempts             int
	backoff              time.Duration
	http                 *http.Client
}

// NewMercury returns the Mercury adapter.
func NewMercury(o MercuryOptions) *MercuryProvider {
	if o.BaseURL == "" {
		o.BaseURL = DefaultMercuryBaseURL
	}
	if o.Timeout <= 0 {
		o.Timeout = 20 * time.Second
	}
	if o.Attempts <= 0 {
		o.Attempts = 3
	}
	if o.Backoff <= 0 {
		o.Backoff = 300 * time.Millisecond
	}
	client := o.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: o.Timeout}
	}
	return &MercuryProvider{token: mercuryToken(o.Token), account: o.AccountID, base: strings.TrimRight(o.BaseURL, "/"), attempts: o.Attempts, backoff: o.Backoff, http: client}
}

// mercuryTokenPrefix starts every Mercury API token ("secret-token:mercury_production_…"),
// and the bearer header carries the whole token.
const mercuryTokenPrefix = "secret-token:"

// mercuryToken is the configured token with its prefix, so a token pasted
// without it still authenticates; "" stays "" (not configured).
func mercuryToken(t string) string {
	t = strings.TrimSpace(t)
	if t == "" || strings.HasPrefix(t, mercuryTokenPrefix) {
		return t
	}
	return mercuryTokenPrefix + t
}

// Name implements Provider.
func (*MercuryProvider) Name() string { return Mercury }

// Available implements Provider: the token and the account id are configured.
func (m *MercuryProvider) Available() bool { return m != nil && m.token != "" && m.account != "" }

// Provider references: a transaction ("txn:") or a send-money request ("req:").
const (
	refTransaction = "txn:"
	refRequest     = "req:"
)

// Submit implements Provider.
func (m *MercuryProvider) Submit(ctx context.Context, p Payout, dest Destination) (Submission, error) {
	if !m.Available() {
		return Submission{}, ErrUnavailable
	}
	switch dest.Method {
	case MethodACH:
		return m.submitACH(ctx, p, dest)
	case MethodInternationalWire:
		return m.submitWire(ctx, p, dest)
	}
	return Submission{}, &RejectedError{Reason: "this payout method cannot be sent through Mercury"}
}

func (m *MercuryProvider) submitACH(ctx context.Context, p Payout, dest Destination) (Submission, error) {
	out := Submission{}
	recipient := dest.RecipientID
	if recipient == "" {
		id, err := m.createRecipient(ctx, p, dest)
		if err != nil {
			return out, err
		}
		recipient, out.RecipientID = id, id
	}
	var tx struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	body := map[string]any{"recipientId": recipient, "amount": json.Number(Dollars(p.AmountCents)), "paymentMethod": "ach",
		"idempotencyKey": p.ID.String(), "note": p.Memo, "externalMemo": p.Memo}
	if err := m.do(ctx, http.MethodPost, "/account/"+url.PathEscape(m.account)+"/transactions", body, &tx, true); err != nil {
		return out, err
	}
	if tx.ID == "" {
		return out, errors.New("mercury: the transaction has no id")
	}
	out.Ref, out.ProviderStatus = refTransaction+tx.ID, tx.Status
	out.State = transactionState(tx.Status).State
	return out, nil
}

func (m *MercuryProvider) submitWire(ctx context.Context, p Payout, dest Destination) (Submission, error) {
	if dest.RecipientID == "" {
		return Submission{}, &RejectedError{Reason: "link the Mercury recipient of this creator first"}
	}
	var req struct {
		ID        string `json:"id"`
		RequestID string `json:"requestId"`
		Status    string `json:"status"`
	}
	body := map[string]any{"recipientId": dest.RecipientID, "amount": json.Number(Dollars(p.AmountCents)), "paymentMethod": "internationalWire",
		"idempotencyKey": p.ID.String(), "note": p.Memo, "externalMemo": p.Memo,
		"purpose": map[string]any{"simple": map[string]any{"category": "contractor", "additionalInfo": "creator commission"}}}
	if err := m.do(ctx, http.MethodPost, "/account/"+url.PathEscape(m.account)+"/request-send-money", body, &req, true); err != nil {
		return Submission{}, err
	}
	id := req.ID
	if id == "" {
		id = req.RequestID
	}
	if id == "" {
		return Submission{}, errors.New("mercury: the request has no id")
	}
	st := requestState(req.Status)
	return Submission{Ref: refRequest + id, State: StateSubmitted, ProviderStatus: firstNonEmpty(req.Status, "pendingApproval")}, failIf(st)
}

// failIf turns a failed state at submission into a permanent refusal.
func failIf(s Status) error {
	if s.State == StateFailed {
		return &RejectedError{Reason: s.Reason}
	}
	return nil
}

func (m *MercuryProvider) createRecipient(ctx context.Context, p Payout, dest Destination) (string, error) {
	kind := "personalChecking"
	if dest.AccountType == "savings" {
		kind = "personalSavings"
	}
	addr := map[string]any{"address1": dest.Address.Line1, "city": dest.Address.City, "region": dest.Address.Region,
		"postalCode": dest.Address.PostalCode, "country": dest.Address.Country}
	if dest.Address.Line2 != "" {
		addr["address2"] = dest.Address.Line2
	}
	if dest.Email == "" {
		return "", &RejectedError{Reason: "The creator has no e-mail address for the bank recipient."}
	}
	// name and emails are what Mercury requires of every recipient.
	body := map[string]any{"name": dest.AccountHolder, "emails": []string{dest.Email}, "nickname": recipientNickname(dest, p),
		"electronicRoutingInfo": map[string]any{"accountNumber": dest.AccountNumber, "routingNumber": dest.RoutingNumber,
			"electronicAccountType": kind, "address": addr}}
	// Creating a recipient is not idempotent and its answer can be lost after
	// Mercury created it: look for the deterministic nickname first, so a retry
	// reuses that recipient instead of creating a duplicate.
	if dest.RecipientKey != "" {
		id, err := m.findRecipient(ctx, body["nickname"].(string))
		if err != nil || id != "" {
			return id, err
		}
	}
	var rec struct {
		ID string `json:"id"`
	}
	// Creating a recipient is not idempotent: never retried here.
	if err := m.do(ctx, http.MethodPost, "/recipients", body, &rec, false); err != nil {
		return "", err
	}
	if rec.ID == "" {
		return "", errors.New("mercury: the recipient has no id")
	}
	return rec.ID, nil
}

// recipientNickname is the nickname a recipient is created with: derived from
// the destination's key when it has one (so it can be found again), else from
// the payout.
func recipientNickname(dest Destination, p Payout) string {
	if dest.RecipientKey != "" {
		return "staryield-creator-" + dest.RecipientKey
	}
	return "Staryield creator " + shortID(p.ID.String())
}

// recipientPages bounds the scan of Mercury's recipients (1000 per page).
const recipientPages = 50

// findRecipient scans the active recipients (GET /recipients has no filter,
// only cursors) for the nickname; "" when there is none. An error means the
// scan could not be completed: the caller must not create a recipient then.
func (m *MercuryProvider) findRecipient(ctx context.Context, nickname string) (string, error) {
	cursor := ""
	for page := 0; page < recipientPages; page++ {
		path := "/recipients?limit=1000"
		if cursor != "" {
			path += "&start_after=" + url.QueryEscape(cursor)
		}
		var out struct {
			Recipients []struct {
				ID       string `json:"id"`
				Status   string `json:"status"`
				Nickname string `json:"nickname"`
			} `json:"recipients"`
			Page struct {
				Next string `json:"nextPage"`
			} `json:"page"`
		}
		if err := m.do(ctx, http.MethodGet, path, nil, &out, true); err != nil {
			return "", err
		}
		for _, r := range out.Recipients {
			if r.Nickname == nickname && r.Status != "deleted" && r.ID != "" {
				return r.ID, nil
			}
		}
		if out.Page.Next == "" || len(out.Recipients) < 1000 {
			return "", nil
		}
		cursor = out.Page.Next
	}
	return "", errors.New("mercury: too many recipients to search")
}

// Refresh implements Provider.
func (m *MercuryProvider) Refresh(ctx context.Context, ref string) (Status, error) {
	if !m.Available() {
		return Status{}, ErrUnavailable
	}
	switch {
	case strings.HasPrefix(ref, refTransaction):
		var tx struct {
			Status        string `json:"status"`
			FailureReason string `json:"reasonForFailure"`
		}
		if err := m.do(ctx, http.MethodGet, "/transaction/"+url.PathEscape(strings.TrimPrefix(ref, refTransaction)), nil, &tx, true); err != nil {
			return Status{}, err
		}
		st := transactionState(tx.Status)
		if st.State == StateFailed && tx.FailureReason != "" {
			st.Reason = "Mercury: " + truncate(tx.FailureReason, 200)
		}
		return st, nil
	case strings.HasPrefix(ref, refRequest):
		var req struct {
			Status        string `json:"status"`
			TransactionID string `json:"transactionId"`
		}
		if err := m.do(ctx, http.MethodGet, "/request-send-money/"+url.PathEscape(strings.TrimPrefix(ref, refRequest)), nil, &req, true); err != nil {
			return Status{}, err
		}
		st := requestState(req.Status)
		if req.TransactionID != "" && st.State != StateFailed {
			st.Ref = refTransaction + req.TransactionID
		}
		return st, nil
	}
	return Status{}, fmt.Errorf("mercury: unknown payout reference %q", truncate(ref, 40))
}

// transactionState maps a Mercury transaction status: sent is paid;
// failed, cancelled, reversed and blocked are failures.
func transactionState(status string) Status {
	switch strings.ToLower(status) {
	case "sent":
		return Status{State: StatePaid, ProviderStatus: status}
	case "failed", "cancelled", "reversed", "blocked":
		return Status{State: StateFailed, ProviderStatus: status, Reason: "Mercury reported the payment as " + strings.ToLower(status) + "."}
	}
	return Status{State: StateSubmitted, ProviderStatus: firstNonEmpty(status, "pending")}
}

// requestState maps a send-money request: it waits for approval in Mercury's
// dashboard, then becomes a transaction.
func requestState(status string) Status {
	switch strings.ToLower(status) {
	case "rejected", "cancelled", "canceled", "expired", "failed":
		return Status{State: StateFailed, ProviderStatus: status, Reason: "The Mercury request was " + strings.ToLower(status) + "."}
	}
	return Status{State: StateSubmitted, ProviderStatus: firstNonEmpty(status, "pendingApproval")}
}

// do sends one JSON request. Idempotent calls are retried on transport errors,
// 429 and 5xx; 4xx answers are permanent refusals (*RejectedError), except
// authentication failures, which are the deployment's problem and stay
// transient so the payout waits instead of failing.
func (m *MercuryProvider) do(ctx context.Context, method, path string, in, out any, idempotent bool) error {
	var payload []byte
	if in != nil {
		var err error
		if payload, err = json.Marshal(in); err != nil {
			return fmt.Errorf("mercury: encode request: %w", err)
		}
	}
	attempts := 1
	if idempotent {
		attempts = m.attempts
	}
	var last error
	delay := m.backoff
	for i := 0; i < attempts; i++ {
		if i > 0 {
			t := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			delay *= 2
		}
		retry, err := m.once(ctx, method, path, payload, out)
		if err == nil {
			return nil
		}
		last = err
		if !retry || ctx.Err() != nil {
			return err
		}
	}
	return last
}

func (m *MercuryProvider) once(ctx context.Context, method, path string, payload []byte, out any) (retry bool, err error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, m.base+path, body)
	if err != nil {
		return false, fmt.Errorf("mercury: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := m.http.Do(req)
	if err != nil {
		// The URL and headers (the token) are not part of the message.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return true, fmt.Errorf("mercury: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		if out == nil {
			return false, nil
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return true, fmt.Errorf("mercury: unreadable answer (%d)", resp.StatusCode)
		}
		return false, nil
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return true, fmt.Errorf("mercury: temporary error (%d)", resp.StatusCode)
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return false, fmt.Errorf("mercury: the API token was refused (%d)", resp.StatusCode)
	case resp.StatusCode == http.StatusNotFound && method == http.MethodGet:
		return false, fmt.Errorf("mercury: not found (%d)", resp.StatusCode)
	}
	return false, &RejectedError{Reason: "Mercury refused the request: " + errorMessage(raw, resp.StatusCode)}
}

// errorMessage extracts Mercury's message from an error body (several shapes
// exist), capped; the raw body is never returned.
func errorMessage(raw []byte, status int) string {
	var e struct {
		Message string `json:"message"`
		Error   string `json:"error"`
		Errors  struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal(raw, &e) == nil {
		if msg := firstNonEmpty(e.Errors.Message, e.Message, e.Error); msg != "" {
			return truncate(msg, 200)
		}
	}
	return fmt.Sprintf("status %d", status)
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func shortID(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}
