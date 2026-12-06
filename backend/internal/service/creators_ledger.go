package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// The ledger (docs/creator-program.md §1 "Lifecycle of a commission line").
//
// One commission line per succeeded purchase of a bound customer
// (idempotency key commission:<purchase>), pending until approval_delay_days
// have passed. A refund or chargeback adds a negative line that refers to it
// (key reversal:<event>): a `reversal` while the commission is pending (and the
// commission with its reversals becomes `reversed` once everything is taken
// back), an approved `adjustment` after approval. A failed refund or a won
// chargeback adds a positive `adjustment` (key restore:<event>) that gives back
// what that event took. Amounts never change; replays are no-ops.

func commissionKey(purchaseID uuid.UUID) string { return "commission:" + purchaseID.String() }

// OnPurchaseSettled is the CreditService observer: a succeeded purchase of a
// bound customer earns its creator a pending commission line.
func (s *CreatorService) OnPurchaseSettled(ctx context.Context, p *domain.CreditPurchase) {
	if p == nil || p.Status != domain.PurchaseSucceeded {
		return
	}
	if err := s.recordCommission(ctx, p); err != nil {
		warnErr(ctx, "creators: record the commission", err)
	}
}

func (s *CreatorService) recordCommission(ctx context.Context, p *domain.CreditPurchase) error {
	if p.PriceCents <= 0 || !strings.EqualFold(p.Currency, s.currency()) {
		return nil // free packs and other currencies never earn commission
	}
	att, err := s.d.Repo.AttributionOf(ctx, p.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	at := s.d.Clock.Now()
	if p.CompletedAt != nil {
		at = *p.CompletedAt
	}
	if !at.Before(att.WindowEndsAt) {
		return nil // the attribution window is over
	}
	creator, err := s.d.Repo.CreatorByID(ctx, att.CreatorID)
	if err != nil {
		return err
	}
	if !creator.EarnsNew() {
		return nil
	}
	if creator.UserID != nil {
		used, err := s.d.Repo.OwnCardUsed(ctx, *creator.UserID, p.ID)
		if err != nil {
			return err
		}
		if used {
			now := s.d.Clock.Now()
			s.openFlag(ctx, &domain.CreatorFlag{ID: domain.NewID(), CreatorID: creator.ID, Kind: domain.FlagSelfReferral, Status: domain.FlagOpen,
				Details:   domain.JSONMap{"reason": "own_card", "stage": "payment", "purchase_id": p.ID.String()},
				DedupeKey: "self_referral:card:" + p.ID.String(), CreatedAt: now, UpdatedAt: now})
			return nil
		}
	}
	terms, err := s.d.Repo.TermsAt(ctx, creator.ID, at)
	if err != nil {
		return err
	}
	product, err := s.d.Repo.PackName(ctx, p.PackID)
	if err != nil {
		return err
	}
	net := domain.CreatorNet(p.PriceCents)
	now := s.d.Clock.Now()
	line := &domain.CreatorLedgerEntry{ID: domain.NewID(), CreatorID: creator.ID, Type: domain.LedgerCommission, Status: domain.LinePending,
		PurchaseID: &p.ID, CustomerID: &p.UserID, Product: truncateString(product, 60), GrossCents: p.PriceCents, NetCents: net,
		RateBps: terms.CommissionBps, AmountCents: domain.CommissionCents(net, terms.CommissionBps),
		ApproveAfter: ptr(at.AddDate(0, 0, s.program(ctx).ApprovalDelayDays)), IdempotencyKey: commissionKey(p.ID), CreatedAt: now, UpdatedAt: now}
	inserted, err := s.d.Repo.InsertLine(ctx, line)
	if err != nil {
		return err
	}
	if inserted {
		s.publishUpdated(ctx, creator.UserID, "ledger")
		s.d.Tracker.Track(ctx, "creator.commission_recorded", map[string]any{"creator_id": creator.ID, "amount_cents": line.AmountCents})
	}
	return nil
}

// OnPaymentReversal is the BillingService observer of refunds and chargebacks.
func (s *CreatorService) OnPaymentReversal(ctx context.Context, ev PaymentReversal) {
	var err error
	switch ev.Kind {
	case ReversalRefund, ReversalDispute:
		err = s.clawBack(ctx, ev)
	case ReversalRefundFailed, ReversalDisputeWon:
		err = s.restore(ctx, ev)
	}
	if err != nil {
		warnErr(ctx, "creators: apply a payment reversal", err)
	}
}

// clawBack takes the commission of a refunded or charged-back amount back.
func (s *CreatorService) clawBack(ctx context.Context, ev PaymentReversal) error {
	base, err := s.d.Repo.LineByKey(ctx, commissionKey(ev.PurchaseID))
	if errors.Is(err, repository.ErrNotFound) {
		return nil // the buyer was not bound, or the commission was never earned
	}
	if err != nil {
		return err
	}
	now := s.d.Clock.Now()
	var creatorID uuid.UUID
	changed := false
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		changed = false
		line, err := s.d.Repo.LineForUpdate(ctx, base.ID) // events of one purchase serialise here
		if err != nil {
			return err
		}
		creatorID = line.CreatorID
		key := "reversal:" + ev.EventID
		if _, err := s.d.Repo.LineByKey(ctx, key); err == nil {
			return nil // replay
		} else if !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		rel, err := s.d.Repo.RelatedSums(ctx, line.ID)
		if err != nil {
			return err
		}
		c := clawbackOf(line, rel, ev.AmountCents)
		if c.net <= 0 {
			return nil
		}
		entry := &domain.CreatorLedgerEntry{ID: domain.NewID(), CreatorID: line.CreatorID, Type: domain.LedgerReversal, Status: domain.LinePending,
			PurchaseID: line.PurchaseID, CustomerID: line.CustomerID, RelatedEntryID: &line.ID, Product: line.Product, GrossCents: -c.gross,
			NetCents: -c.net, RateBps: line.RateBps, AmountCents: -c.amount, ApproveAfter: line.ApproveAfter, Reason: reversalReason(ev.Kind),
			IdempotencyKey: key, CreatedAt: now, UpdatedAt: now}
		if ev.TransactionID != uuid.Nil {
			entry.TransactionID = &ev.TransactionID
		}
		if line.Status != domain.LinePending { // approved or paid: counted against the next payout
			entry.Type, entry.Status, entry.ApproveAfter, entry.ApprovedAt = domain.LedgerAdjustment, domain.LineApproved, nil, &now
		}
		if _, err := s.d.Repo.InsertLine(ctx, entry); err != nil {
			return err
		}
		changed = true
		if line.Status == domain.LinePending && c.exhausted {
			return s.d.Repo.MoveRelated(ctx, line.ID, domain.LinePending, domain.LineReversed, now)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if changed {
		s.notifyLedgerChanged(ctx, creatorID)
	}
	return nil
}

// clawback is how much of a commission line an event takes back.
type clawback struct {
	gross, net, amount int64
	// exhausted: nothing of the line is left after this clawback.
	exhausted bool
}

// clawbackOf computes the clawback of an event of amountCents on a commission
// line that earlier events already refer to (rel, negative for clawbacks). It
// takes net in proportion to the event's amount, never more than what is left,
// and the exact remainder when it exhausts the line (no rounding drift).
func clawbackOf(line *domain.CreatorLedgerEntry, rel repository.RelatedSums, amountCents int64) clawback {
	remNet, remGross, remAmount := line.NetCents+rel.NetCents, line.GrossCents+rel.GrossCents, line.AmountCents+rel.AmountCents
	if remNet <= 0 || amountCents <= 0 {
		return clawback{}
	}
	net := min(domain.CreatorNet(amountCents), remNet)
	if net >= remNet {
		return clawback{gross: remGross, net: remNet, amount: max(remAmount, 0), exhausted: true}
	}
	return clawback{gross: min(amountCents, remGross), net: net, amount: min(domain.CommissionCents(net, line.RateBps), max(remAmount, 0))}
}

func reversalReason(k PaymentReversalKind) string {
	if k == ReversalDispute {
		return "Chargeback"
	}
	return "Refund"
}

// restore gives back what a refund that failed, or a chargeback that was won,
// had taken (the clawback of that event, if one was made).
func (s *CreatorService) restore(ctx context.Context, ev PaymentReversal) error {
	base, err := s.d.Repo.LineByKey(ctx, commissionKey(ev.PurchaseID))
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	now := s.d.Clock.Now()
	var creatorID uuid.UUID
	changed := false
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		changed = false
		line, err := s.d.Repo.LineForUpdate(ctx, base.ID)
		if err != nil {
			return err
		}
		creatorID = line.CreatorID
		claw, err := s.d.Repo.LineByKey(ctx, "reversal:"+ev.EventID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil // that event took nothing
		}
		if err != nil {
			return err
		}
		restoreKey := "restore:" + ev.EventID
		if _, err := s.d.Repo.LineByKey(ctx, restoreKey); err == nil {
			return nil // replay
		} else if !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		status := line.Status
		if status == domain.LineReversed {
			// Everything was taken back and now part of it is given back: the
			// commission and its lines count again, still waiting for approval.
			if err := s.d.Repo.MoveRelated(ctx, line.ID, domain.LineReversed, domain.LinePending, now); err != nil {
				return err
			}
			status = domain.LinePending
		}
		entry := &domain.CreatorLedgerEntry{ID: domain.NewID(), CreatorID: line.CreatorID, Type: domain.LedgerAdjustment, Status: domain.LinePending,
			PurchaseID: line.PurchaseID, CustomerID: line.CustomerID, RelatedEntryID: &line.ID, Product: line.Product, GrossCents: -claw.GrossCents,
			NetCents: -claw.NetCents, RateBps: line.RateBps, AmountCents: -claw.AmountCents, Reason: restoreReason(ev.Kind),
			IdempotencyKey: restoreKey, CreatedAt: now, UpdatedAt: now}
		if ev.TransactionID != uuid.Nil {
			entry.TransactionID = &ev.TransactionID
		}
		if status == domain.LinePending {
			entry.ApproveAfter = ptr(laterOf(derefTime(line.ApproveAfter), now))
		} else {
			entry.Status, entry.ApprovedAt = domain.LineApproved, &now
		}
		if _, err := s.d.Repo.InsertLine(ctx, entry); err != nil {
			return err
		}
		changed = true
		return nil
	})
	if err != nil {
		return err
	}
	if changed {
		s.notifyLedgerChanged(ctx, creatorID)
	}
	return nil
}

func restoreReason(k PaymentReversalKind) string {
	if k == ReversalDisputeWon {
		return "Chargeback won"
	}
	return "Refund failed"
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// notifyLedgerChanged tells the creator's portal the ledger moved.
func (s *CreatorService) notifyLedgerChanged(ctx context.Context, creatorID uuid.UUID) {
	ids, err := s.d.Repo.CreatorUserIDs(ctx, []uuid.UUID{creatorID})
	if err != nil {
		warnErr(ctx, "creators: find the creator's account", err)
		return
	}
	if uid, ok := ids[creatorID]; ok {
		s.publishUpdated(ctx, &uid, "ledger")
	}
}

// ---------------------------------------------------------------------------
// Manual adjustments
// ---------------------------------------------------------------------------

// CreatorAdjustmentInput is POST /admin/creators/:id/adjustments.
type CreatorAdjustmentInput struct {
	AmountCents    int64  `json:"amount_cents"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Adjust adds a manual line (approved at once; negative ones count against the
// next payout). The idempotency key makes a retry return the first line.
func (s *CreatorService) Adjust(ctx context.Context, creatorID uuid.UUID, in CreatorAdjustmentInput) (*CreatorLedgerLine, error) {
	fields := map[string]string{}
	if in.AmountCents == 0 || in.AmountCents < -creatorAdjustmentMax || in.AmountCents > creatorAdjustmentMax {
		fields["amount_cents"] = "Use a non-zero amount between -1,000,000.00 and 1,000,000.00."
	}
	reason := CleanLine(in.Reason)
	if n := len([]rune(reason)); n < creatorNoteMin || n > creatorAdjustReasonMax {
		fields["reason"] = fmt.Sprintf("Give a reason of %d to %d characters.", creatorNoteMin, creatorAdjustReasonMax)
	}
	idem := strings.TrimSpace(in.IdempotencyKey)
	if idem == "" || len(idem) > 64 {
		fields["idempotency_key"] = "Send a unique key of up to 64 characters."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	if _, err := s.creator(ctx, creatorID); err != nil {
		return nil, err
	}
	now := s.d.Clock.Now()
	key := "adjustment:" + creatorID.String() + ":" + idem
	entry := &domain.CreatorLedgerEntry{ID: domain.NewID(), CreatorID: creatorID, Type: domain.LedgerAdjustment, Status: domain.LineApproved,
		Product: "manual adjustment", AmountCents: in.AmountCents, ApprovedAt: &now, Reason: reason, CreatedBy: actor(ctx), IdempotencyKey: key,
		CreatedAt: now, UpdatedAt: now}
	inserted, err := s.d.Repo.InsertLine(ctx, entry)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !inserted {
		if entry, err = s.d.Repo.LineByKey(ctx, key); err != nil {
			return nil, apperror.Internal(err)
		}
	} else {
		s.record(ctx, "creator.adjusted", creatorID, map[string]any{"amount_cents": in.AmountCents, "reason": reason, "line_id": entry.ID})
		s.notifyLedgerChanged(ctx, creatorID)
	}
	lines, err := s.adminLines(ctx, []domain.CreatorLedgerEntry{*entry})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &lines[0], nil
}
