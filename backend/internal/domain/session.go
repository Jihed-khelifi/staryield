package domain

import (
	"time"

	"github.com/google/uuid"
)

// SessionStatus is a live chat session state (spec §6).
type SessionStatus string

// Session states.
const (
	SessionRequested    SessionStatus = "requested"
	SessionAccepted     SessionStatus = "accepted"
	SessionActive       SessionStatus = "active"
	SessionDisconnected SessionStatus = "disconnected"
	SessionEnded        SessionStatus = "ended"
	SessionSettled      SessionStatus = "settled"
	SessionDeclined     SessionStatus = "declined"
	SessionExpired      SessionStatus = "expired"
	SessionCancelled    SessionStatus = "cancelled"
)

// SessionHeld: the next minute could not be paid and the reading waits for a
// top-up (revisions 6.0, §26.1). Not billed, not active time.
const SessionHeld SessionStatus = "held"

// EndReason explains how a session left the open states.
type EndReason string

// End reasons.
const (
	EndClientEnded      EndReason = "client_ended"
	EndPsychicEnded     EndReason = "psychic_ended"
	EndCreditsExhausted EndReason = "credits_exhausted"
	EndGraceExpired     EndReason = "grace_expired"
	EndAdminTerminated  EndReason = "admin_terminated"
	EndAccountDisabled  EndReason = "account_disabled"
	EndDeclined         EndReason = "declined"
	EndRequestTimeout   EndReason = "request_timeout"
	EndNotStarted       EndReason = "not_started"
	EndCancelled        EndReason = "cancelled"
	// EndHoldExpired: the hold ran out without a top-up (revisions 6.0, §26.1).
	EndHoldExpired EndReason = "hold_expired"
	// EndPartnerMinutes: a partner reading used up its booked duration or the
	// creator's partner minutes (creator program, docs/creator-program.md §1).
	EndPartnerMinutes EndReason = "partner_minutes"
)

// sessionTransitions encodes the state diagram. Extensions beyond the spec:
// Requested→Cancelled (client withdraws a pending request), Accepted→Expired
// (accepted but both parties never connected) and Accepted→Ended (a party
// ends before the session started; nothing is charged).
var sessionTransitions = map[SessionStatus][]SessionStatus{
	SessionRequested:    {SessionAccepted, SessionDeclined, SessionExpired, SessionCancelled},
	SessionAccepted:     {SessionActive, SessionExpired, SessionEnded},
	SessionActive:       {SessionDisconnected, SessionHeld, SessionEnded},
	SessionDisconnected: {SessionActive, SessionEnded},
	SessionHeld:         {SessionActive, SessionDisconnected, SessionEnded}, // revisions 6.0: a top-up, or the reading ends
	SessionEnded:        {SessionSettled},
}

// CanTransition reports whether from→to is allowed.
func (s SessionStatus) CanTransition(to SessionStatus) bool {
	for _, next := range sessionTransitions[s] {
		if next == to {
			return true
		}
	}
	return false
}

// IsOpen reports whether the session still blocks new sessions.
func (s SessionStatus) IsOpen() bool {
	switch s {
	case SessionRequested, SessionAccepted, SessionActive, SessionDisconnected, SessionHeld:
		return true
	}
	return false
}

// IsLive reports whether the session has been accepted and not yet ended.
func (s SessionStatus) IsLive() bool {
	return s == SessionAccepted || s == SessionActive || s == SessionDisconnected || s == SessionHeld
}

// IsFinal reports whether no further transition is possible.
func (s SessionStatus) IsFinal() bool { return len(sessionTransitions[s]) == 0 }

// OpenSessionStatuses lists the open states (for SQL filters).
var OpenSessionStatuses = []SessionStatus{SessionRequested, SessionAccepted, SessionActive, SessionDisconnected, SessionHeld}

// Session is a live chat session between one client and one psychic.
type Session struct {
	ID                uuid.UUID     `gorm:"type:uuid;primaryKey"`
	ConversationID    uuid.UUID     `gorm:"type:uuid;not null"`
	ClientID          uuid.UUID     `gorm:"type:uuid;not null"`
	PsychicID         uuid.UUID     `gorm:"type:uuid;not null"`
	Status            SessionStatus `gorm:"not null"`
	EndReason         EndReason     `gorm:"not null"`
	RatePerMinute     int64         `gorm:"not null"`
	RequestKey        string        `gorm:"not null"`
	RequestedAt       time.Time     `gorm:"not null"`
	ExpiresAt         time.Time     `gorm:"not null"`
	AcceptedAt        *time.Time
	StartedAt         *time.Time
	LastResumedAt     *time.Time
	DisconnectedAt    *time.Time
	DisconnectedParty string `gorm:"not null"`
	GraceExpiresAt    *time.Time
	EndedAt           *time.Time
	SettledAt         *time.Time
	NextBillingAt     *time.Time
	ActiveSeconds     int64 `gorm:"not null"`
	BilledMinutes     int   `gorm:"not null"`
	PauseOnHold       bool  `gorm:"not null"`
	FreeMinutesUsed   int   `gorm:"not null"`
	// ListRatePerMinute is the advisor's rate when the session was
	// requested; RatePerMinute is what the client pays per minute after a
	// member discount of DiscountBps (platform-funded: advisor earnings use
	// the list rate).
	ListRatePerMinute int64 `gorm:"not null"`
	DiscountBps       int   `gorm:"not null"`
	// AdvisorCommissionPercent snapshots the advisor's commission (the share
	// they keep) when the session was requested; every earning of the session
	// uses it.
	AdvisorCommissionPercent int   `gorm:"not null"`
	CreditsCharged           int64 `gorm:"not null"`
	PsychicEarnings          int64 `gorm:"not null"`
	Reconnects               int   `gorm:"not null"`
	// revisions 3.0: site settings. A session requested while free mode
	// was active is Sponsored for its whole life: every started minute is
	// recorded in SponsoredMinutes/SponsoredCredits (at the rate the client
	// would have paid) and nothing is taken from the client's wallet.
	Sponsored        bool  `gorm:"not null"`
	SponsoredMinutes int   `gorm:"not null"`
	SponsoredCredits int64 `gorm:"not null"`
	// RevenueMillicents is the revenue basis of the paid credits this chat
	// consumed (revisions 5.0, credit lots), accumulated minute by minute.
	RevenueMillicents int64 `gorm:"not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time

	// revisions 6.0 (§26.1): HoldExpiresAt is when the open hold runs out (set
	// only while Held); LastHoldID is the reading's newest hold.
	HoldExpiresAt *time.Time
	LastHoldID    *uuid.UUID `gorm:"type:uuid"`

	// CreatorBookingID marks a partner reading (creator program): a sponsored
	// session whose minutes come out of the creator's partner minutes.
	CreatorBookingID *uuid.UUID `gorm:"type:uuid"`
}

func (Session) TableName() string { return "chat_sessions" }

// AdvisorGross is the credit amount the advisor's share is computed on:
// the paid minutes at the list rate. A member discount lowers what the
// client pays (CreditsCharged) but not the advisor's earnings; the
// platform funds the difference. Free minutes earn nothing, as before.
// Sponsored minutes (free mode) are platform-funded too and earn the list
// rate, exactly like a paid minute.
func (s *Session) AdvisorGross() int64 {
	sponsored := int64(max(s.SponsoredMinutes, 0)) * s.ListRatePerMinute
	if s.ListRatePerMinute <= s.RatePerMinute || s.CreditsCharged == 0 {
		return s.CreditsCharged + sponsored
	}
	paid := int64(max(s.BilledMinutes-s.FreeMinutesUsed-s.SponsoredMinutes, 0))
	return max(paid*s.ListRatePerMinute, s.CreditsCharged) + sponsored
}

// IsParticipant reports whether userID takes part in the session.
func (s *Session) IsParticipant(userID uuid.UUID) bool {
	return s.ClientID == userID || s.PsychicID == userID
}

// Counterpart returns the other participant.
func (s *Session) Counterpart(userID uuid.UUID) uuid.UUID {
	if s.ClientID == userID {
		return s.PsychicID
	}
	return s.ClientID
}

// ElapsedActive returns accumulated active time at now, including the
// current active stretch.
func (s *Session) ElapsedActive(now time.Time) time.Duration {
	d := time.Duration(s.ActiveSeconds) * time.Second
	if s.Status == SessionActive && s.LastResumedAt != nil && now.After(*s.LastResumedAt) {
		d += now.Sub(*s.LastResumedAt)
	}
	return d
}

// TimePrecision is the database's timestamp precision. Billing boundaries are
// compared at this precision so Go and SQL (which stores truncated
// microseconds) always reach the same answer.
const TimePrecision = time.Microsecond

// MinuteStarted reports whether the next billing minute of an Active
// session has started at now. A minute starts strictly after its boundary:
// at exactly NextBillingAt the elapsed time is a whole number of minutes, so
// a zero-length minute is never charged (BR-02, consistent with
// StartedMinutes). The billing worker (ClaimDueBilling: next_billing_at <
// now) and the end flow both use this boundary, at database precision, so
// they always agree.
func (s *Session) MinuteStarted(now time.Time) bool {
	return s.Status == SessionActive && s.NextBillingAt != nil &&
		s.NextBillingAt.Truncate(TimePrecision).Before(now.Truncate(TimePrecision))
}

// PaidCoverage returns how much active time the billed minutes cover.
func (s *Session) PaidCoverage(interval time.Duration) time.Duration {
	return time.Duration(s.BilledMinutes) * interval
}

// StartedMinutes returns the number of started billing minutes for an
// active duration (BR-02: every started minute counts, no pro-rating).
func StartedMinutes(active, interval time.Duration) int {
	if active <= 0 {
		return 0
	}
	n := int(active / interval)
	if active%interval != 0 {
		n++
	}
	return n
}

// CustomRequestStatus is the lifecycle of an ordered custom request (§5.1).
type CustomRequestStatus string

// Custom request statuses.
const (
	RequestPending   CustomRequestStatus = "pending"
	RequestAccepted  CustomRequestStatus = "accepted"
	RequestDelivered CustomRequestStatus = "delivered"
	RequestDeclined  CustomRequestStatus = "declined"
	RequestCancelled CustomRequestStatus = "cancelled"
	RequestExpired   CustomRequestStatus = "expired"
	RequestDisputed  CustomRequestStatus = "disputed"
	RequestRefunded  CustomRequestStatus = "refunded"
)

var requestTransitions = map[CustomRequestStatus][]CustomRequestStatus{
	RequestPending:   {RequestAccepted, RequestDeclined, RequestCancelled, RequestExpired, RequestRefunded},
	RequestAccepted:  {RequestDelivered, RequestExpired, RequestRefunded},
	RequestDelivered: {RequestDisputed},
	RequestDisputed:  {RequestRefunded, RequestDelivered},
}

// CanTransition reports whether from→to is allowed.
func (s CustomRequestStatus) CanTransition(to CustomRequestStatus) bool {
	for _, next := range requestTransitions[s] {
		if next == to {
			return true
		}
	}
	return false
}

// HoldsCredits reports whether credits are still held for this request.
func (s CustomRequestStatus) HoldsCredits() bool {
	return s == RequestPending || s == RequestAccepted
}

// CustomRequest is an order for a psychic's listed service.
type CustomRequest struct {
	ID             uuid.UUID           `gorm:"type:uuid;primaryKey"`
	ClientID       uuid.UUID           `gorm:"type:uuid;not null"`
	PsychicID      uuid.UUID           `gorm:"type:uuid;not null"`
	ServiceID      uuid.UUID           `gorm:"type:uuid;not null"`
	ServiceName    string              `gorm:"not null"`
	PriceCredits   int64               `gorm:"not null"`
	Status         CustomRequestStatus `gorm:"not null"`
	ClientNote     string              `gorm:"not null"`
	PreferredAt    *time.Time
	Delivery       string `gorm:"not null"`
	DeclineReason  string `gorm:"not null"`
	DisputeReason  string `gorm:"not null"`
	ResolutionNote string `gorm:"not null"`
	IdempotencyKey string `gorm:"not null"`
	AcceptBy       time.Time
	DeliverBy      *time.Time
	AcceptedAt     *time.Time
	DeliveredAt    *time.Time
	ClosedAt       *time.Time
	ResolvedBy     *uuid.UUID `gorm:"type:uuid"`
	// RevenueMillicents is the revenue basis of the paid credits held for
	// this order (revisions 5.0, credit lots); it returns to 0 when the hold
	// is refunded.
	RevenueMillicents int64 `gorm:"not null"`
	// AdvisorCommissionPercent snapshots the advisor's commission (the share
	// they keep) when the order was placed; the earning and its reversal use it.
	AdvisorCommissionPercent int `gorm:"not null"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

func (CustomRequest) TableName() string { return "custom_requests" }
