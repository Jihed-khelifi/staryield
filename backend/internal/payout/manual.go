package payout

import "context"

// ManualProvider sends nothing: the payout stays pending until an
// administrator records the transfer (mark-paid). It is always available.
type ManualProvider struct{}

// Name implements Provider.
func (ManualProvider) Name() string { return Manual }

// Available implements Provider.
func (ManualProvider) Available() bool { return true }

// Submit implements Provider: the payout waits for a person.
func (ManualProvider) Submit(context.Context, Payout, Destination) (Submission, error) {
	return Submission{State: StatePending, ProviderStatus: "awaiting_manual_transfer"}, nil
}

// Refresh implements Provider: there is nothing to ask.
func (ManualProvider) Refresh(context.Context, string) (Status, error) {
	return Status{State: StatePending, ProviderStatus: "awaiting_manual_transfer"}, nil
}
