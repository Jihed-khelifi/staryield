package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// AttributionSignalRepository answers the self-referral questions every
// sign-up attribution asks (referrals and the creator program share them).
type AttributionSignalRepository interface {
	// SharesSessionNetwork reports whether the user has an active device
	// seen since a time from the given keyed IP hash.
	SharesSessionNetwork(ctx context.Context, userID uuid.UUID, ipHash string, since time.Time) (bool, error)
	// VisitorOwner returns the account a browser (anonymous id) was first
	// linked to; uuid.Nil when the browser is unknown or linked to nobody.
	VisitorOwner(ctx context.Context, anonymousID string) (uuid.UUID, error)
}

// SignalRepository implements AttributionSignalRepository; repositories embed it.
type SignalRepository struct{ db *gorm.DB }

// NewSignalRepository returns the shared signal queries.
func NewSignalRepository(db *gorm.DB) SignalRepository { return SignalRepository{db: db} }

// SharesSessionNetwork implements AttributionSignalRepository (user_sessions_active_idx).
func (r SignalRepository) SharesSessionNetwork(ctx context.Context, userID uuid.UUID, ipHash string, since time.Time) (bool, error) {
	if ipHash == "" {
		return false, nil
	}
	var n int64
	err := database.Conn(ctx, r.db).Model(&domain.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL AND last_seen_at >= ? AND ip_hash = ?", userID, since, ipHash).
		Limit(1).Count(&n).Error
	return n > 0, err
}

// VisitorOwner implements AttributionSignalRepository (web_visitors primary key).
func (r SignalRepository) VisitorOwner(ctx context.Context, anonymousID string) (uuid.UUID, error) {
	var owners []uuid.UUID
	err := database.Conn(ctx, r.db).Table("web_visitors").Where("anonymous_id = ? AND user_id IS NOT NULL", anonymousID).
		Limit(1).Pluck("user_id", &owners).Error
	if err != nil || len(owners) == 0 {
		return uuid.Nil, err
	}
	return owners[0], nil
}
