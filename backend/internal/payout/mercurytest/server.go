// Package mercurytest is a fake Mercury API for the adapter's unit tests and
// the end-to-end suite: an httptest server that implements exactly the
// endpoints package payout calls, honours idempotencyKey like Mercury and
// records every request (the bearer token is checked, never recorded). It
// listens on loopback only; no test ever reaches the real Mercury.
package mercurytest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// Token is the bearer token the fake accepts (Mercury's tokens start with "secret-token:").
const Token = "secret-token:mercury_test_token"

// AccountID is the account the fake serves.
const AccountID = "acct-test-1"

// Request is one recorded call.
type Request struct {
	Method string
	Path   string
	Body   map[string]any
}

// Server is the fake Mercury.
type Server struct {
	*httptest.Server
	mu         sync.Mutex
	requests   []Request
	recipients map[string]map[string]any
	recOrder   []string
	txns       map[string]*txn
	byKey      map[string]string // idempotencyKey -> txn or request id
	reqs       map[string]*txn
	seq        int
	fail       map[string]*failure
	drop       map[string]*failure
}

type txn struct {
	ID, Status, Reason, TransactionID string
	Body                              map[string]any
}

type failure struct {
	status int
	left   int
}

// New starts a fake Mercury.
func New() *Server {
	s := &Server{recipients: map[string]map[string]any{}, txns: map[string]*txn{}, byKey: map[string]string{}, reqs: map[string]*txn{},
		fail: map[string]*failure{}, drop: map[string]*failure{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// FailNext makes the next n calls whose "METHOD path" ends with suffix answer
// with status (and nothing created).
func (s *Server) FailNext(suffix string, status, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail[suffix] = &failure{status: status, left: n}
}

// DropAfterAccept makes the next n calls whose "METHOD path" ends with suffix
// be processed normally (the payment is created) and then cut off without an
// answer: the client sees a transport error although Mercury accepted the
// call, the case a lost response produces. n = 0 turns it off.
func (s *Server) DropAfterAccept(suffix string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop[suffix] = &failure{left: n}
}

// Requests returns the recorded calls whose path contains substr (all for "").
func (s *Server) Requests(substr string) []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Request
	for _, r := range s.requests {
		if strings.Contains(r.Path, substr) {
			out = append(out, r)
		}
	}
	return out
}

// SetTransactionStatus changes the status of a transaction ("sent", "failed", ...).
func (s *Server) SetTransactionStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.txns[id]; ok {
		t.Status = status
	}
}

// SetRequestStatus changes a send-money request; transactionID, when set, is
// the transaction the approved request became.
func (s *Server) SetRequestStatus(id, status, transactionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.reqs[id]; ok {
		t.Status, t.TransactionID = status, transactionID
	}
}

// AddTransaction registers a transaction with a status (the target of an approved request).
func (s *Server) AddTransaction(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.txns[id] = &txn{ID: id, Status: status}
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, Request{Method: r.Method, Path: r.URL.Path, Body: body})
	if r.Header.Get("Authorization") != "Bearer "+Token {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"message": "unauthorized"})
		return
	}
	key := r.Method + " " + r.URL.Path
	for suffix, f := range s.fail {
		if f.left > 0 && strings.HasSuffix(key, suffix) {
			f.left--
			writeJSON(w, f.status, map[string]any{"message": "injected failure"})
			return
		}
	}
	for suffix, f := range s.drop {
		if f.left > 0 && strings.HasSuffix(key, suffix) {
			f.left--
			if hj, ok := w.(http.Hijacker); ok {
				defer func(real http.ResponseWriter) {
					if conn, _, err := hj.Hijack(); err == nil {
						_ = conn.Close()
					}
				}(w)
				w = &sink{}
			}
			break
		}
	}
	prefix := "/account/" + AccountID
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/recipients":
		// Mercury's AddRecipientRequest requires name and emails.
		if emails, _ := body["emails"].([]any); body["name"] == nil || body["name"] == "" || len(emails) == 0 || emails[0] == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": map[string]any{"message": "name and emails are required"}})
			return
		}
		s.seq++
		id := fmt.Sprintf("rcp_%d", s.seq)
		s.recipients[id] = body
		s.recOrder = append(s.recOrder, id)
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "name": body["name"]})
	case r.Method == http.MethodGet && r.URL.Path == "/recipients":
		s.listRecipients(w, r.URL.Query())
	case r.Method == http.MethodPost && r.URL.Path == prefix+"/transactions":
		s.createPayment(w, body, s.txns, "txn_", "pending")
	case r.Method == http.MethodPost && r.URL.Path == prefix+"/request-send-money":
		s.createPayment(w, body, s.reqs, "req_", "pendingApproval")
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/transaction/"):
		if t, ok := s.txns[strings.TrimPrefix(r.URL.Path, "/transaction/")]; ok {
			writeJSON(w, http.StatusOK, map[string]any{"id": t.ID, "status": t.Status, "reasonForFailure": t.Reason})
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/request-send-money/"):
		if t, ok := s.reqs[strings.TrimPrefix(r.URL.Path, "/request-send-money/")]; ok {
			writeJSON(w, http.StatusOK, map[string]any{"id": t.ID, "status": t.Status, "transactionId": t.TransactionID})
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "no such endpoint"})
	}
}

// createPayment creates (or replays, by idempotencyKey) a transaction or request.
func (s *Server) createPayment(w http.ResponseWriter, body map[string]any, into map[string]*txn, idPrefix, status string) {
	key, _ := body["idempotencyKey"].(string)
	if key != "" {
		if id, ok := s.byKey[idPrefix+key]; ok {
			t := into[id]
			writeJSON(w, http.StatusOK, map[string]any{"id": t.ID, "status": t.Status})
			return
		}
	}
	if _, ok := s.recipients[fmt.Sprint(body["recipientId"])]; !ok && !strings.HasPrefix(fmt.Sprint(body["recipientId"]), "linked_") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": map[string]any{"message": "unknown recipient"}})
		return
	}
	s.seq++
	t := &txn{ID: fmt.Sprintf("%s%d", idPrefix, s.seq), Status: status, Body: body}
	into[t.ID] = t
	if key != "" {
		s.byKey[idPrefix+key] = t.ID
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": t.ID, "status": t.Status})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// sink swallows a response that is about to be cut off.
type sink struct{ h http.Header }

func (k *sink) Header() http.Header {
	if k.h == nil {
		k.h = http.Header{}
	}
	return k.h
}
func (k *sink) Write(b []byte) (int, error) { return len(b), nil }
func (k *sink) WriteHeader(int)             {}

// listRecipients serves GET /recipients like Mercury: oldest first, limit and
// start_after cursors, no filter.
func (s *Server) listRecipients(w http.ResponseWriter, q map[string][]string) {
	limit := 1000
	if v := q["limit"]; len(v) > 0 {
		fmt.Sscan(v[0], &limit)
	}
	start := 0
	if v := q["start_after"]; len(v) > 0 {
		for i, id := range s.recOrder {
			if id == v[0] {
				start = i + 1
			}
		}
	}
	out := []map[string]any{}
	next := ""
	for i := start; i < len(s.recOrder); i++ {
		if len(out) == limit {
			next = s.recOrder[i-1]
			break
		}
		id := s.recOrder[i]
		out = append(out, map[string]any{"id": id, "status": "active", "name": s.recipients[id]["name"], "nickname": s.recipients[id]["nickname"]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": len(out), "recipients": out, "page": map[string]any{"nextPage": next}})
}
