package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// The creator-maintenance job (every 15 minutes, safe on several instances):
// approve pending lines whose delay has passed, award milestones, tell the
// portals. Phase 2 adds its steps (fraud checks, tax reminders, booking
// expiry) with AddMaintenanceStep, which run after these.

const (
	// creatorApproveBatch is how many lines one claim takes (FOR UPDATE SKIP LOCKED).
	creatorApproveBatch = 500
	// creatorMaxBatches bounds one run, so a backlog is worked off over a few runs.
	creatorMaxBatches = 40
	// creatorActivityLookback finds creators whose ledger moved since the last runs.
	creatorActivityLookback = time.Hour
)

// CreatorMaintenanceJob is the worker job name of CreatorService.Maintain.
const CreatorMaintenanceJob = "creator-maintenance"

// CreatorMaintenanceStep is an extra step of the maintenance job.
type CreatorMaintenanceStep struct {
	Name string
	Run  func(ctx context.Context) error
}

// AddMaintenanceStep appends a step run after approvals and milestones.
func (s *CreatorService) AddMaintenanceStep(step CreatorMaintenanceStep) {
	s.steps = append(s.steps, step)
}

// Maintain runs one pass of the job. A failing step does not stop the others;
// the errors are joined and returned for the worker to log.
func (s *CreatorService) Maintain(ctx context.Context) error {
	var errs []error
	touched, err := s.approveDue(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("approve: %w", err))
	}
	// Creators whose ledger moved recently may have crossed a threshold too
	// (restores and manual adjustments are approved on the spot).
	recent, err := s.d.Repo.LedgerActiveCreators(ctx, s.d.Clock.Now().Add(-creatorActivityLookback))
	if err != nil {
		errs = append(errs, fmt.Errorf("recent: %w", err))
	}
	set := map[uuid.UUID]bool{}
	for _, id := range append(touched, recent...) {
		set[id] = true
	}
	ids := make([]uuid.UUID, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	for _, id := range ids {
		if err := s.awardMilestones(ctx, id); err != nil {
			errs = append(errs, fmt.Errorf("milestones %s: %w", id, err))
		}
	}
	for _, step := range s.steps {
		if err := step.Run(ctx); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", step.Name, err))
		}
	}
	return joinErrors(errs)
}

func joinErrors(errs []error) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	}
	msg := errs[0].Error()
	for _, e := range errs[1:] {
		msg += "; " + e.Error()
	}
	return fmt.Errorf("%s", msg)
}

// approveDue approves due pending lines in batches and tells the portals; it
// returns the creators whose lines were approved.
func (s *CreatorService) approveDue(ctx context.Context) ([]uuid.UUID, error) {
	seen := map[uuid.UUID]bool{}
	var out []uuid.UUID
	for i := 0; i < creatorMaxBatches; i++ {
		now := s.d.Clock.Now()
		var claimed []domain.CreatorLedgerEntry
		err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
			var err error
			if claimed, err = s.d.Repo.ClaimDue(ctx, now, creatorApproveBatch); err != nil {
				return err
			}
			ids := make([]uuid.UUID, len(claimed))
			for j, l := range claimed {
				ids[j] = l.ID
			}
			return s.d.Repo.ApproveLines(ctx, ids, now)
		})
		if err != nil {
			return out, err
		}
		batch := []uuid.UUID{}
		for _, l := range claimed {
			if !seen[l.CreatorID] {
				seen[l.CreatorID] = true
				batch = append(batch, l.CreatorID)
			}
		}
		out = append(out, batch...)
		s.notifyBatch(ctx, batch)
		if len(claimed) < creatorApproveBatch {
			break
		}
	}
	return out, nil
}

// notifyBatch publishes creator.updated (ledger) to the accounts of creators.
func (s *CreatorService) notifyBatch(ctx context.Context, creatorIDs []uuid.UUID) {
	if len(creatorIDs) == 0 {
		return
	}
	users, err := s.d.Repo.CreatorUserIDs(ctx, creatorIDs)
	if err != nil {
		warnErr(ctx, "creators: find the creators' accounts", err)
		return
	}
	for _, uid := range users {
		uid := uid
		s.publishUpdated(ctx, &uid, "ledger")
	}
}

// milestoneLabel is the product text of a bonus line.
func milestoneLabel(thresholdCents int64, currency string) string {
	return "milestone: " + formatWholeMoney(thresholdCents, currency) + " in sales"
}

// formatWholeMoney formats cents as "$1,000" (USD) or "1,000 EUR" without decimals when whole.
func formatWholeMoney(cents int64, currency string) string {
	whole, frac := cents/100, cents%100
	digits := fmt.Sprintf("%d", whole)
	var grouped []byte
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			grouped = append(grouped, ',')
		}
		grouped = append(grouped, digits[i])
	}
	num := string(grouped)
	if frac != 0 {
		num += fmt.Sprintf(".%02d", frac)
	}
	if currency == "USD" || currency == "" {
		return "$" + num
	}
	return num + " " + currency
}

// reachedMilestones are the milestones of a set whose threshold the creator's
// approved net sales reached and that were not awarded before, ascending.
func reachedMilestones(set []domain.CreatorMilestone, approvedNet int64, awarded map[int64]bool) []domain.CreatorMilestone {
	var out []domain.CreatorMilestone
	for _, m := range set {
		if m.ThresholdCents <= approvedNet && !awarded[m.ThresholdCents] {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ThresholdCents < out[j].ThresholdCents })
	return out
}

// awardMilestones awards every threshold the creator reached (once each: the
// award is unique per creator and threshold, so concurrent runs cannot double
// pay). The bonus is its own approved ledger line.
func (s *CreatorService) awardMilestones(ctx context.Context, creatorID uuid.UUID) error {
	now := s.d.Clock.Now()
	var awarded []domain.CreatorMilestoneAward
	var creator *domain.Creator
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		awarded = nil
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, creatorID)
		if err != nil {
			return err
		}
		creator = c
		if c.Status == domain.CreatorEnded || c.Status == domain.CreatorInvited {
			return nil
		}
		net, err := s.d.Repo.ApprovedNetSales(ctx, creatorID)
		if err != nil {
			return err
		}
		terms, err := s.d.Repo.TermsAt(ctx, creatorID, now)
		if errors.Is(err, repository.ErrNotFound) {
			return nil // no deal in force (terms dated after a clock correction): nothing to award
		}
		if err != nil {
			return err
		}
		sets, err := s.d.Repo.MilestoneSetsByID(ctx, []uuid.UUID{terms.MilestoneSetID})
		if err != nil {
			return err
		}
		have, err := s.d.Repo.AwardsOf(ctx, creatorID)
		if err != nil {
			return err
		}
		done := map[int64]bool{}
		for _, a := range have {
			done[a.ThresholdCents] = true
		}
		for _, m := range reachedMilestones(sets[terms.MilestoneSetID].Milestones, net, done) {
			a := domain.CreatorMilestoneAward{ID: domain.NewID(), CreatorID: creatorID, MilestoneID: &m.ID, ThresholdCents: m.ThresholdCents,
				BonusCents: m.BonusCents, FeaturesCreator: m.FeaturesCreator, AwardedAt: now, CreatedAt: now}
			inserted, err := s.d.Repo.InsertAward(ctx, &a)
			if err != nil {
				return err
			}
			if !inserted {
				continue
			}
			if m.BonusCents > 0 {
				line := &domain.CreatorLedgerEntry{ID: domain.NewID(), CreatorID: creatorID, Type: domain.LedgerBonus, Status: domain.LineApproved,
					AwardID: &a.ID, Product: milestoneLabel(m.ThresholdCents, s.currency()), AmountCents: m.BonusCents, ApprovedAt: &now,
					Reason: "Milestone reached", IdempotencyKey: fmt.Sprintf("milestone:%s:%d", creatorID, m.ThresholdCents), CreatedAt: now, UpdatedAt: now}
				if _, err := s.d.Repo.InsertLine(ctx, line); err != nil {
					return err
				}
				if err := s.d.Repo.SetAwardLine(ctx, a.ID, line.ID); err != nil {
					return err
				}
				a.LedgerEntryID = &line.ID
			}
			if m.FeaturesCreator && c.FeaturedAt == nil {
				if err := s.d.Repo.UpdateCreator(ctx, creatorID, map[string]any{"featured_at": now}); err != nil {
					return err
				}
				c.FeaturedAt = &now
			}
			awarded = append(awarded, a)
		}
		return nil
	})
	if err != nil || len(awarded) == 0 {
		return err
	}
	for _, a := range awarded {
		s.record(ctx, "creator.milestone_awarded", creatorID, map[string]any{"threshold_cents": a.ThresholdCents, "bonus_cents": a.BonusCents,
			"features_creator": a.FeaturesCreator})
		s.announceMilestone(ctx, creator, a)
	}
	s.publishUpdated(ctx, creator.UserID, "ledger")
	return nil
}
