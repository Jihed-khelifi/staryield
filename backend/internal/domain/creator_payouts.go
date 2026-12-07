package domain

import (
	"time"

	"github.com/google/uuid"
)

// Creator payouts and partner reading bookings (migration 0046, docs/creator-program.md §2, §9).

// Payout kinds and statuses.
const (
	PayoutScheduled = "scheduled"
	PayoutManual    = "manual"

	PayoutPending   = "pending"
	PayoutSubmitted = "submitted"
	PayoutPaid      = "paid"
	PayoutFailed    = "failed"
	PayoutCancelled = "cancelled"
)

// CreatorPayout is money sent (or to be sent) to a creator; the ledger lines
// it covers point at it with payout_id.
type CreatorPayout struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID      uuid.UUID  `gorm:"type:uuid;not null"`
	Kind           string     `gorm:"not null"`
	Period         string     `gorm:"not null"`
	AmountCents    int64      `gorm:"not null"`
	Currency       string     `gorm:"not null"`
	TargetCurrency string     `gorm:"not null"`
	Method         string     `gorm:"not null"`
	Provider       string     `gorm:"not null"`
	Status         string     `gorm:"not null"`
	ProviderRef    string     `gorm:"not null"`
	ProviderStatus string     `gorm:"not null"`
	FailureReason  string     `gorm:"not null"`
	IdempotencyKey string     `gorm:"not null"`
	InitiatedBy    *uuid.UUID `gorm:"type:uuid"`
	SubmittedAt    *time.Time
	PaidAt         *time.Time
	// SubmitAttemptedAt is set just before the provider is called: from then
	// on the provider may have accepted the transfer, whatever answer came back.
	SubmitAttemptedAt *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (CreatorPayout) TableName() string { return "creator_payouts" }

// CreatorPayoutRun records that a month's scheduled payouts were built.
type CreatorPayoutRun struct {
	Period     string `gorm:"primaryKey"`
	StartedAt  time.Time
	FinishedAt *time.Time
	Payouts    int
	Held       int
	TotalCents int64
}

func (CreatorPayoutRun) TableName() string { return "creator_payout_runs" }

// Booking statuses.
const (
	BookingBooked    = "booked"
	BookingCancelled = "cancelled"
	BookingCompleted = "completed"
	BookingMissed    = "missed"
)

// CreatorBooking is a partner reading a creator booked with a designated advisor.
type CreatorBooking struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID       uuid.UUID  `gorm:"type:uuid;not null"`
	PsychicID       uuid.UUID  `gorm:"type:uuid;not null"`
	StartsAt        time.Time  `gorm:"not null"`
	DurationMinutes int        `gorm:"not null"`
	Note            string     `gorm:"not null"`
	Status          string     `gorm:"not null"`
	SessionID       *uuid.UUID `gorm:"type:uuid"`
	CancelledBy     *uuid.UUID `gorm:"type:uuid"`
	CancelReason    string     `gorm:"not null"`
	IdempotencyKey  string     `gorm:"not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (CreatorBooking) TableName() string { return "creator_bookings" }

// Partner reading start window around a booking's start.
const (
	BookingStartBefore = 10 * time.Minute
	BookingStartAfter  = 15 * time.Minute
)

// CanStart reports whether a booked reading may be started at now (10 minutes
// before to 15 minutes after its start).
func (b *CreatorBooking) CanStart(now time.Time) bool {
	return b.Status == BookingBooked && !now.Before(b.StartsAt.Add(-BookingStartBefore)) && !now.After(b.StartsAt.Add(BookingStartAfter))
}

// Expired reports whether the start window passed without the reading starting.
func (b *CreatorBooking) Expired(now time.Time) bool {
	return b.Status == BookingBooked && now.After(b.StartsAt.Add(BookingStartAfter))
}

// Tax form statuses.
const (
	TaxFormSubmitted = "submitted"
	TaxFormApproved  = "approved"
	TaxFormRejected  = "rejected"
)
