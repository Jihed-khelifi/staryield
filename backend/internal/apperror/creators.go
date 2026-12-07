package apperror

import "net/http"

// The creator partner program (docs/creator-program.md §10).

// Creator error codes.
const (
	CodeNotACreator               Code = "not_a_creator"
	CodeCreatorCodeUnknown        Code = "creator_code_unknown"
	CodeCreatorCodeNotEligible    Code = "creator_code_not_eligible"
	CodeCodeTaken                 Code = "code_taken"
	CodeSlugTaken                 Code = "slug_taken"
	CodeFoundingSpotsFull         Code = "founding_spots_full"
	CodeInviteExpired             Code = "invite_expired"
	CodeInviteUsed                Code = "invite_used"
	CodeEmailMismatch             Code = "email_mismatch"
	CodeAgreementOutdated         Code = "agreement_outdated"
	CodePayoutBlocked             Code = "payout_blocked"
	CodePayoutProviderUnavailable Code = "payout_provider_unavailable"
	CodeSlotTaken                 Code = "slot_taken"
	CodeNotEnoughMinutes          Code = "not_enough_minutes"
	CodeAdvisorUnavailable        Code = "advisor_unavailable"
	CodeAdvisorOffline            Code = "advisor_offline"
	CodeInUse                     Code = "in_use"
	CodePayoutInFlight            Code = "payout_in_flight"
)

// NotACreator: the signed-in user has no creator record.
func NotACreator() *Error {
	return New(CodeNotACreator, http.StatusNotFound, "You are not part of the creator program.")
}

// CreatorCodeUnknown: no active creator code matches.
func CreatorCodeUnknown() *Error {
	return New(CodeCreatorCodeUnknown, http.StatusNotFound, "This creator code does not exist.")
}

// CreatorCodeNotEligible: the code cannot be applied to this account.
func CreatorCodeNotEligible() *Error {
	return New(CodeCreatorCodeNotEligible, http.StatusConflict, "This creator code cannot be applied to your account.")
}

// CodeIsTaken: the creator code is used by another creator.
func CodeIsTaken() *Error {
	return New(CodeCodeTaken, http.StatusConflict, "This creator code is already taken.")
}

// SlugIsTaken: the link slug is used by another creator.
func SlugIsTaken() *Error {
	return New(CodeSlugTaken, http.StatusConflict, "This link name is already taken.")
}

// EmailIsTaken: another creator record uses the address.
func EmailIsTaken() *Error {
	return New(CodeEmailTaken, http.StatusConflict, "A creator with this email address already exists.")
}

// FoundingSpotsFull: no founding partner spot is left.
func FoundingSpotsFull() *Error {
	return New(CodeFoundingSpotsFull, http.StatusConflict, "All founding partner spots are taken.")
}

// InviteExpired: the invitation link is no longer valid.
func InviteExpired() *Error {
	return New(CodeInviteExpired, http.StatusConflict, "This invitation has expired. Ask for a new one.")
}

// InviteUsed: the invitation was already accepted.
func InviteUsed() *Error {
	return New(CodeInviteUsed, http.StatusConflict, "This invitation has already been accepted.")
}

// EmailMismatch: the account's verified address differs from the invitation's.
func EmailMismatch() *Error {
	return New(CodeEmailMismatch, http.StatusForbidden, "Sign in with the email address the invitation was sent to.")
}

// AgreementOutdated: the client accepted a version other than the current one.
func AgreementOutdated() *Error {
	return New(CodeAgreementOutdated, http.StatusConflict, "The partner agreement was updated. Reload the page and read it again.")
}

// InUse: the item is referenced and cannot be deleted.
func InUse() *Error {
	return New(CodeInUse, http.StatusConflict, "This item is in use and cannot be deleted.")
}

// PayoutBlocked: the payout cannot be sent yet; details.blockers says why.
func PayoutBlocked(blockers []string) *Error {
	return New(CodePayoutBlocked, http.StatusConflict, "This payout cannot be sent yet.").WithDetails(map[string]any{"blockers": blockers})
}

// PayoutProviderUnavailable: the program's payout provider cannot send money.
func PayoutProviderUnavailable() *Error {
	return New(CodePayoutProviderUnavailable, http.StatusConflict, "The payout provider is not available right now.")
}

// PayoutInFlight: the payout was already sent to the bank provider and its
// outcome is not known yet, so it can be neither cancelled nor marked paid by hand.
func PayoutInFlight() *Error {
	return New(CodePayoutInFlight, http.StatusConflict, "This payout was already sent to the bank provider and its outcome isn't known yet. It updates automatically; you can cancel it if it fails.")
}

// SlotTaken: the booked time is no longer free.
func SlotTaken() *Error {
	return New(CodeSlotTaken, http.StatusConflict, "This time slot was just taken. Choose another one.")
}

// NotEnoughMinutes: the creator has fewer partner minutes than the reading needs.
func NotEnoughMinutes() *Error {
	return New(CodeNotEnoughMinutes, http.StatusConflict, "You do not have enough partner minutes for this reading.")
}

// AdvisorUnavailable: the advisor cannot give partner readings.
func AdvisorUnavailable() *Error {
	return New(CodeAdvisorUnavailable, http.StatusConflict, "This advisor does not give partner readings right now.")
}

// AdvisorOffline: the advisor is not online to start the reading.
func AdvisorOffline() *Error {
	return New(CodeAdvisorOffline, http.StatusConflict, "Your advisor is not online yet. Try again in a moment.")
}
