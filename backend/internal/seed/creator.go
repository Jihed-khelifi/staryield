package seed

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// Creators is the demo partner program data (dev only). Each part is skipped
// when its e-mail is empty.
//
//   - Luna: an active founding partner who signs in with Email/Password
//     (agreement accepted, tax form missing, no bank details yet).
//   - Nova: a standard creator invited at InviteEmail. The seed also creates
//     her verified site account (InviteEmail/InvitePassword), so the invite can
//     be accepted at /<locale>/partners/join?token=<InviteToken>.
type Creators struct {
	Email          string
	Password       string
	InviteEmail    string
	InvitePassword string
	InviteToken    string
}

// demoCreator is one seeded creator's fixed identity and deal. The deals are the
// program's documented defaults (docs/creator-program.md §3).
type demoCreator struct {
	slug, name, code, platform, handle string
	founding                           bool
	commissionBps, windowDays          int
	creditMinutes, bonusMinutes        int
}

var (
	luna = demoCreator{slug: "luna", name: "Luna Rivera", code: "LUNA", platform: "instagram", handle: "luna.reads",
		founding: true, commissionBps: 2000, windowDays: 365, creditMinutes: 60, bonusMinutes: 5}
	nova = demoCreator{slug: "nova", name: "Nova Sterling", code: "NOVA", platform: "tiktok", handle: "nova.stars",
		commissionBps: 2000, windowDays: 90, creditMinutes: 60, bonusMinutes: 5}
)

const (
	inviteTTL      = 365 * 24 * time.Hour
	minInviteToken = 16
)

// partnerReaders are the seeded advisors the demo creators can book partner
// readings with (their advisor commission, seedAdvisorCommissionPercent, is
// above the program's 20% minimum).
var partnerReaders = []string{"ramone", "theo"}

// accountEnsurer finds or creates a site account (see Run).
type accountEnsurer func(ctx context.Context, email, password string, role domain.Role, name string, freeMinutes int) (*domain.User, bool, error)

// ensureCreators adds Luna and Nova once each (found by slug); a later run
// changes nothing, so an accepted invite stays accepted.
func ensureCreators(ctx context.Context, db *gorm.DB, c Creators, ensure accountEnsurer, log *zap.Logger) error {
	if strings.TrimSpace(c.InviteEmail) != "" && len(c.InviteToken) < minInviteToken {
		return fmt.Errorf("seed creator: STARYIELD_SEED_CREATOR_INVITE_TOKEN must have at least %d characters", minInviteToken)
	}
	repo := repository.NewCreatorRepository(db)
	txm := database.NewTxManager(db)
	if strings.TrimSpace(c.Email) != "" {
		if err := ensureCreator(ctx, db, repo, txm, luna, c.Email, c.Password, "", ensure, log); err != nil {
			return err
		}
	}
	if strings.TrimSpace(c.InviteEmail) != "" {
		if err := ensureCreator(ctx, db, repo, txm, nova, c.InviteEmail, c.InvitePassword, c.InviteToken, ensure, log); err != nil {
			return err
		}
	}
	return ensurePartnerReaders(ctx, db, txm, log)
}

// ensurePartnerReaders names the partnerReaders as the program's partner
// advisors while the program has none, so a demo creator can book a reading.
// A list an admin chose is kept.
func ensurePartnerReaders(ctx context.Context, db *gorm.DB, txm *database.GormTxManager, log *zap.Logger) error {
	var ids []uuid.UUID
	if err := db.WithContext(ctx).Model(&domain.Psychic{}).Where("slug IN ?", partnerReaders).Order("sort_order").Pluck("user_id", &ids).Error; err != nil {
		return fmt.Errorf("seed partner readers: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	site := repository.NewSiteRepository(db)
	saved := false
	err := txm.WithinTx(ctx, func(ctx context.Context) error {
		st, err := site.SettingForUpdate(ctx, domain.SiteSettingCreatorProgram)
		if errors.Is(err, repository.ErrNotFound) {
			return nil // migration 0046 adds the row; without it the program runs on its defaults
		} else if err != nil {
			return err
		}
		if current, ok := st.Value["partner_advisor_ids"].([]any); ok && len(current) > 0 {
			return nil
		}
		value := domain.JSONMap{}
		for k, v := range st.Value {
			value[k] = v
		}
		list := make([]string, len(ids))
		for i, id := range ids {
			list[i] = id.String()
		}
		value["partner_advisor_ids"] = list
		saved = true
		return site.SaveSetting(ctx, domain.SiteSettingCreatorProgram, value, st.Version+1, nil, time.Now().UTC())
	})
	if err != nil {
		return fmt.Errorf("seed partner readers: %w", err)
	}
	if saved {
		log.Info("seeded partner readers", zap.Strings("slugs", partnerReaders))
	}
	return nil
}

// ensureCreator seeds one creator with a verified site account. With an
// invite token the creator stays invited; without one the agreement is
// accepted and the creator is active, as after a real invite.
func ensureCreator(ctx context.Context, db *gorm.DB, repo *repository.GormCreatorRepository, txm *database.GormTxManager,
	d demoCreator, email, password, inviteToken string, ensure accountEnsurer, log *zap.Logger) error {
	if _, err := repo.CreatorBySlug(ctx, d.slug); err == nil {
		return nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	set, err := repo.DefaultMilestoneSet(ctx)
	if err != nil {
		return fmt.Errorf("seed creator %s: default milestone set: %w", d.slug, err)
	}
	u, _, err := ensure(ctx, email, password, domain.RoleClient, d.name, 3)
	if err != nil {
		return fmt.Errorf("seed creator %s account: %w", d.slug, err)
	}
	now := time.Now().UTC()
	if u.EmailVerifiedAt == nil {
		// Accepting an invite needs a verified address; the seeded mailbox is the creator's own.
		if err := db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", u.ID).Update("email_verified_at", now).Error; err != nil {
			return fmt.Errorf("seed creator %s: verify the e-mail: %w", d.slug, err)
		}
	}
	creator := &domain.Creator{ID: domain.NewID(), DisplayName: d.name, Email: strings.ToLower(strings.TrimSpace(email)), Slug: d.slug,
		Platforms: domain.CreatorPlatformList{{Platform: d.platform, Handle: d.handle}}, Founding: d.founding,
		InvitedAt: now, TaxStatus: domain.TaxMissing, CreatedAt: now, UpdatedAt: now}
	if inviteToken != "" {
		exp := now.Add(inviteTTL)
		creator.Status, creator.InviteTokenHash, creator.InviteExpiresAt = domain.CreatorInvited, security.HashToken(inviteToken), &exp
	} else {
		creator.Status, creator.UserID, creator.AcceptedAt = domain.CreatorActive, &u.ID, &now
		creator.AgreementVersion, creator.AgreementAcceptedAt = domain.CreatorAgreementVersion, &now
		creator.ReadingMinutesGranted = d.creditMinutes
	}
	err = txm.WithinTx(ctx, func(ctx context.Context) error {
		if err := repo.InsertCreator(ctx, creator); err != nil {
			return err
		}
		if err := repo.InsertTerms(ctx, &domain.CreatorTerms{ID: domain.NewID(), CreatorID: creator.ID, Version: 1, CommissionBps: d.commissionBps,
			WindowDays: d.windowDays, MilestoneSetID: set.Set.ID, CreditMinutes: d.creditMinutes, ValidFrom: now, Reason: "Seed", CreatedAt: now}); err != nil {
			return err
		}
		return repo.InsertCode(ctx, &domain.CreatorCode{ID: domain.NewID(), CreatorID: creator.ID, Code: d.code,
			BonusMinutes: d.bonusMinutes, Active: true, CreatedAt: now, UpdatedAt: now})
	})
	if err != nil {
		return fmt.Errorf("seed creator %s: %w", d.slug, err)
	}
	log.Info("seeded creator", zap.String("slug", d.slug), zap.String("code", d.code), zap.String("status", string(creator.Status)))
	return nil
}
