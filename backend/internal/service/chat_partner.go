package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// SetPartnerLookup installs the creator-program check behind the advisor's
// client card (CreatorService.IsActivePartner). Wired at start-up.
func (c *ChatService) SetPartnerLookup(fn func(ctx context.Context, userID uuid.UUID) bool) {
	c.partnerLookup = fn
}

// PartnerSessionView is what the advisor sees of a partner reading (creator
// program, docs/creator-program.md §7): the minutes left of the booked
// duration and of the creator's partner minutes.
type PartnerSessionView struct {
	MinutesLeft  int       `json:"minutes_left"`
	MinutesTotal int       `json:"minutes_total"`
	BookingID    uuid.UUID `json:"booking_id"`
}

// PartnerReadings are the creator program's hooks into live chat.
type PartnerReadings struct {
	// Minute is called inside the billing transaction before each started
	// minute of a partner reading; false ends the reading (the booked duration
	// or the creator's partner minutes ran out). It counts the minute.
	Minute func(ctx context.Context, s *domain.Session) (bool, error)
	// View describes the reading for the advisor (nil when unknown).
	View func(ctx context.Context, s *domain.Session) *PartnerSessionView
}

// SetPartnerReadings installs the partner reading hooks (CreatorService). Wired at start-up.
func (c *ChatService) SetPartnerReadings(h PartnerReadings) {
	c.partnerMinute, c.partnerView = h.Minute, h.View
}

// RequestPartnerSession requests the live chat of a booked partner reading as
// a sponsored session: the platform pays the advisor, the client's wallet is
// never touched and the minutes are never sales. requestKey makes retries idempotent.
func (c *ChatService) RequestPartnerSession(ctx context.Context, clientID, psychicID, bookingID uuid.UUID, requestKey string) (*SessionView, error) {
	if !ValidIdempotencyKey(requestKey) {
		return nil, apperror.Validation(map[string]string{"request_key": "A valid request key is required."})
	}
	if existing, err := c.chat.GetSessionByRequestKey(ctx, clientID, requestKey); err == nil {
		v := c.sessionView(ctx, c.newParticipants(), existing, viewer{ID: clientID})
		return &v, nil
	} else if !isNotFound(err) {
		return nil, apperror.Internal(err)
	}
	psychic, err := c.psychicsRepo.GetByUserID(ctx, psychicID)
	if err != nil || !psychic.Listed {
		return nil, apperror.AdvisorUnavailable()
	}
	return c.requestFor(ctx, clientID, psychic, requestKey, &bookingID, true)
}

// partnerOf is the advisor's partner payload of a session ("" booking: none).
func (c *ChatService) partnerOf(ctx context.Context, s *domain.Session) *PartnerSessionView {
	if s.CreatorBookingID == nil || c.partnerView == nil {
		return nil
	}
	return c.partnerView(ctx, s)
}
