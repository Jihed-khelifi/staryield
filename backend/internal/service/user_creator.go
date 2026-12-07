package service

import (
	"context"

	"github.com/google/uuid"
)

// SetCreatorLookup installs the creator block of GET /me
// (CreatorService.CreatorOf). Wired at start-up.
func (s *UserService) SetCreatorLookup(fn func(ctx context.Context, userID uuid.UUID) *CreatorMe) {
	s.creatorLookup = fn
}
