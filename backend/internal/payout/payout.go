// Package payout sends creator payouts through a payment provider
// (docs/creator-program.md §9). A provider is an adapter behind the Provider
// interface: Mercury (ACH and international wires, over its HTTP API) and the
// manual provider (an administrator records the transfer). The package knows
// nothing of creators, ledgers or the database: the service hands it the
// amount and the destination and stores what comes back.
package payout

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Provider names (the values of the payout_provider program setting and of
// creator_payouts.provider).
const (
	Mercury = "mercury"
	Manual  = "manual"
)

// Payment methods (creator_payout_accounts.method, creator_payouts.method).
const (
	MethodACH               = "ach"
	MethodInternationalWire = "international_wire"
	MethodManual            = "manual"
)

// State is where a payout stands at the provider.
type State string

// States. Pending: nothing was sent (the manual provider waits for an
// administrator). Submitted: the provider has the payout and owes an answer.
const (
	StatePending   State = "pending"
	StateSubmitted State = "submitted"
	StatePaid      State = "paid"
	StateFailed    State = "failed"
)

// Payout is what is sent. ID is the idempotency key at the provider: submitting
// the same payout twice never pays twice.
type Payout struct {
	ID uuid.UUID
	// AmountCents is in Currency (the program currency, USD).
	AmountCents int64
	Currency    string
	// Memo is a short description for the statement (no personal data).
	Memo string
}

// Address is a postal address.
type Address struct {
	Line1, Line2, City, Region, PostalCode, Country string
}

// Destination is where the money goes: the decrypted payout account plus the
// provider's recipient id when one is linked.
type Destination struct {
	Method        string
	Country       string
	Currency      string
	AccountHolder string
	// Email is the payee's e-mail address: Mercury requires one for every
	// recipient it creates and tells the payee there when a payment is sent.
	Email string
	// ACH.
	RoutingNumber string
	AccountNumber string
	AccountType   string // checking | savings
	Address       Address
	// RecipientKey names this payee at the provider, stable for one creator and
	// one set of bank details (a new account gets a new key). It lets a
	// provider find a recipient it already created whose creation answer was lost.
	RecipientKey string
	// RecipientID is the provider's id of the payee ("" until created or linked).
	RecipientID string
}

// Submission is the provider's answer to Submit.
type Submission struct {
	// Ref identifies the payout at the provider (stored as provider_ref).
	Ref string
	// State is submitted, paid or (manual provider) pending.
	State State
	// ProviderStatus is the provider's own word for the state ("pending", "pendingApproval").
	ProviderStatus string
	// RecipientID is set when Submit created a recipient the caller must keep.
	RecipientID string
}

// Status is the provider's current view of a submitted payout.
type Status struct {
	State          State
	ProviderStatus string
	// Reason explains a failure (provider text, never a secret).
	Reason string
	// Ref replaces the stored reference when the provider moved the payout on
	// (a request that became a transaction); "" keeps it.
	Ref string
}

// Provider sends payouts.
type Provider interface {
	// Name is "mercury" or "manual".
	Name() string
	// Available reports whether the provider can send money (configured).
	Available() bool
	// Submit sends the payout. It is idempotent on p.ID. A permanent refusal
	// is a *RejectedError; any other error is transient and Submit may be
	// called again with the same payout.
	Submit(ctx context.Context, p Payout, dest Destination) (Submission, error)
	// Refresh reads the provider's current status of a submitted payout.
	Refresh(ctx context.Context, ref string) (Status, error)
}

// RejectedError is a permanent refusal: the provider will never accept this
// payout as it is (bad details, a closed account). The text is safe to show
// to administrators.
type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "payout rejected: " + e.Reason }

// IsRejected reports whether err is a permanent refusal.
func IsRejected(err error) (*RejectedError, bool) {
	var r *RejectedError
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

// ErrUnavailable is returned when the provider is not configured.
var ErrUnavailable = errors.New("payout: provider unavailable")

// Registry maps provider names to adapters.
type Registry struct{ providers map[string]Provider }

// NewRegistry returns a registry of the given providers.
func NewRegistry(ps ...Provider) *Registry {
	r := &Registry{providers: map[string]Provider{}}
	for _, p := range ps {
		r.providers[p.Name()] = p
	}
	return r
}

// Get returns the provider by name.
func (r *Registry) Get(name string) (Provider, bool) {
	if r == nil {
		return nil, false
	}
	p, ok := r.providers[name]
	return p, ok
}

// Available reports whether the named provider exists and can send money.
func (r *Registry) Available(name string) bool {
	p, ok := r.Get(name)
	return ok && p.Available()
}

// Dollars formats cents as a decimal amount ("12.30") for provider APIs.
func Dollars(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
