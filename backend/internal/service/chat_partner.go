package service

import (
	"context"

	"github.com/google/uuid"
)

// SetPartnerLookup installs the creator-program check behind the advisor's
// client card (CreatorService.IsActivePartner). Wired at start-up.
func (c *ChatService) SetPartnerLookup(fn func(ctx context.Context, userID uuid.UUID) bool) {
	c.partnerLookup = fn
}
