package seed

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// Creator is the demo partner "Luna": an invited creator whose invite link
// is /creators/invite?token=<InviteToken> (dev only; the token is a dev
// secret chosen by the operator).
type Creator struct {
	Email       string
	InviteToken string
}

// Luna's fixed deal and public identifiers.
const (
	lunaSlug          = "luna"
	lunaCode          = "LUNA"
	lunaName          = "Luna Rivera"
	lunaCommissionBps = 1500
	lunaWindowDays    = 365
	lunaCreditMinutes = 30
	lunaBonusMinutes  = 5
	lunaInviteTTL     = 365 * 24 * time.Hour
	minInviteToken    = 16
)

// ensureCreator adds Luna once (found by slug); a second run changes nothing,
// so an invite that was accepted stays accepted.
func ensureCreator(ctx context.Context, db *gorm.DB, c Creator, log *zap.Logger) error {
	if strings.TrimSpace(c.Email) == "" {
		return nil
	}
	if len(c.InviteToken) < minInviteToken {
		return fmt.Errorf("seed creator: STARYIELD_SEED_CREATOR_INVITE_TOKEN must have at least %d characters", minInviteToken)
	}
	repo := repository.NewCreatorRepository(db)
	if _, err := repo.CreatorBySlug(ctx, lunaSlug); err == nil {
		return nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	set, err := repo.DefaultMilestoneSet(ctx)
	if err != nil {
		return fmt.Errorf("seed creator: default milestone set: %w", err)
	}
	now := time.Now().UTC()
	exp := now.Add(lunaInviteTTL)
	creator := &domain.Creator{ID: domain.NewID(), DisplayName: lunaName, Email: strings.ToLower(strings.TrimSpace(c.Email)), Slug: lunaSlug,
		Platforms: domain.CreatorPlatformList{{Platform: "instagram", Handle: "luna.reads"}}, Status: domain.CreatorInvited,
		InviteTokenHash: security.HashToken(c.InviteToken), InviteExpiresAt: &exp, InvitedAt: now, TaxStatus: domain.TaxMissing,
		CreatedAt: now, UpdatedAt: now}
	if err := repo.InsertCreator(ctx, creator); err != nil {
		return fmt.Errorf("seed creator: %w", err)
	}
	if err := repo.InsertTerms(ctx, &domain.CreatorTerms{ID: domain.NewID(), CreatorID: creator.ID, Version: 1, CommissionBps: lunaCommissionBps,
		WindowDays: lunaWindowDays, MilestoneSetID: set.Set.ID, CreditMinutes: lunaCreditMinutes, ValidFrom: now, Reason: "Seed", CreatedAt: now}); err != nil {
		return fmt.Errorf("seed creator terms: %w", err)
	}
	if err := repo.InsertCode(ctx, &domain.CreatorCode{ID: domain.NewID(), CreatorID: creator.ID, Code: lunaCode,
		BonusMinutes: lunaBonusMinutes, Active: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		return fmt.Errorf("seed creator code: %w", err)
	}
	log.Info("seeded creator", zap.String("slug", lunaSlug), zap.String("code", lunaCode))
	return nil
}
