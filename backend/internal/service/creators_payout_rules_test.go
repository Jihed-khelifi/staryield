package service

import (
	"testing"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

func TestPayoutAdminRules(t *testing.T) {
	at := time.Now()
	p := func(provider, status string, attempted bool) domain.CreatorPayout {
		out := domain.CreatorPayout{Provider: provider, Status: status}
		if attempted {
			out.SubmitAttemptedAt = &at
		}
		return out
	}
	const (
		ok, flight, state = "ok", "in_flight", "invalid_state"
	)
	verdict := func(err error) string {
		switch {
		case err == nil:
			return ok
		}
		if e, isApp := apperror.As(err); isApp && e.Code == apperror.CodePayoutInFlight {
			return flight
		}
		return state
	}
	cases := []struct {
		name         string
		payout       domain.CreatorPayout
		cancel, mark string
	}{
		{"failed mercury", p("mercury", "failed", true), ok, ok},
		{"failed manual", p("manual", "failed", false), ok, ok},
		{"pending manual", p("manual", "pending", true), ok, ok},
		{"submitted manual", p("manual", "submitted", false), flight, ok},
		{"pending never attempted", p("mercury", "pending", false), ok, ok},
		{"pending attempted", p("mercury", "pending", true), flight, flight},
		{"submitted", p("mercury", "submitted", true), flight, flight},
		{"paid", p("mercury", "paid", true), state, state},
		{"cancelled", p("manual", "cancelled", false), state, state},
	}
	for _, c := range cases {
		if got := verdict(payoutCancelError(c.payout)); got != c.cancel {
			t.Errorf("%s: cancel = %s, want %s", c.name, got, c.cancel)
		}
		if got := verdict(payoutMarkPaidError(c.payout)); got != c.mark {
			t.Errorf("%s: mark paid = %s, want %s", c.name, got, c.mark)
		}
	}
}

func TestAccountRecentlyChanged(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *domain.CreatorPayoutAccount {
		t := now.Add(-d)
		return &domain.CreatorPayoutAccount{DetailsChangedAt: &t}
	}
	for _, c := range []struct {
		name string
		a    *domain.CreatorPayoutAccount
		want bool
	}{
		{"no account", nil, false},
		{"never replaced", &domain.CreatorPayoutAccount{}, false},
		{"just now", at(0), true},
		{"71h", at(71 * time.Hour), true},
		{"72h", at(72 * time.Hour), false},
	} {
		if got := accountRecentlyChanged(c.a, now); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestBookingAttemptState(t *testing.T) {
	live, held := bookingAttemptState(nil)
	if live != [16]byte{} || held {
		t.Fatal("no attempts")
	}
	a, b := domain.Session{ID: domain.NewID(), Status: domain.SessionExpired}, domain.Session{ID: domain.NewID(), Status: domain.SessionRequested}
	if live, held = bookingAttemptState([]domain.Session{a, b}); live != b.ID || held {
		t.Fatalf("a live second attempt: %v %v", live, held)
	}
	a.BilledMinutes = 2
	a.Status = domain.SessionEnded
	if live, held = bookingAttemptState([]domain.Session{a}); live != [16]byte{} || !held {
		t.Fatalf("a billed attempt: %v %v", live, held)
	}
}
