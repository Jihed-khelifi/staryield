package service

import (
	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// Which payouts an administrator may still change by hand (contract §4). A
// provider payout that was ever attempted may have been accepted by the bank
// even when the answer was lost, so cancelling it or marking it paid would
// risk paying twice (the hourly resubmit keeps the payout's idempotency key,
// which is what resolves it). Only a definite refusal (failed), a payout the
// provider was never called for, or a manual payout is the administrator's.

// payoutOnItsOwn reports whether the provider decides this payout's outcome:
// it is unsettled, not manual, and was attempted (pending) or accepted (submitted).
func payoutOnItsOwn(p domain.CreatorPayout) bool {
	if p.Provider == PayoutProviderManual {
		return false
	}
	switch p.Status {
	case domain.PayoutSubmitted:
		return true
	case domain.PayoutPending:
		return p.SubmitAttemptedAt != nil
	}
	return false
}

// payoutCancelError is nil when the payout may be cancelled: failed, or
// pending and either manual or never attempted.
func payoutCancelError(p domain.CreatorPayout) error {
	switch p.Status {
	case domain.PayoutFailed:
		return nil
	case domain.PayoutPending:
		if !payoutOnItsOwn(p) {
			return nil
		}
		return apperror.PayoutInFlight()
	case domain.PayoutSubmitted:
		return apperror.PayoutInFlight()
	}
	return apperror.InvalidState("Only a pending or failed payout can be cancelled.")
}

// payoutMarkPaidError is nil when the payout may be marked paid: failed (any
// provider), manual pending or submitted, or pending and never attempted.
func payoutMarkPaidError(p domain.CreatorPayout) error {
	switch p.Status {
	case domain.PayoutFailed:
		return nil
	case domain.PayoutPending, domain.PayoutSubmitted:
		if !payoutOnItsOwn(p) {
			return nil
		}
		return apperror.PayoutInFlight()
	}
	return apperror.InvalidState("Only an unsettled payout can be marked as paid.")
}
