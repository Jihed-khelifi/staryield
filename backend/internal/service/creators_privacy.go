package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Data protection of the creator program (docs/creator-program.md §11).

// PurgeForUser implements UserDataPurger (account erasure). A customer's
// attribution is deleted and their ledger lines keep only amounts. A creator's
// own erasure ends the record and clears what identifies them (e-mail,
// platforms, bank details); the ledger stays for accounting.
func (s *CreatorService) PurgeForUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	n, err := s.d.Repo.PurgeCustomer(ctx, userID)
	if err != nil {
		return 0, err
	}
	c, err := s.d.Repo.CreatorByUser(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return n, nil
	}
	if err != nil {
		return n, err
	}
	if err := s.d.Repo.DeletePayoutAccount(ctx, c.ID); err != nil {
		return n, err
	}
	if err := s.eraseTaxForms(ctx, c.ID); err != nil {
		return n, err
	}
	now := s.d.Clock.Now()
	fields := map[string]any{"status": domain.CreatorEnded, "ended_at": now, "email": "", "platforms": domain.CreatorPlatformList{},
		"invite_token_hash": "", "invite_expires_at": nil, "agreement_ip_hash": ""}
	if c.Status == domain.CreatorEnded {
		delete(fields, "ended_at")
		delete(fields, "status")
	}
	if err := s.d.Repo.UpdateCreator(ctx, c.ID, fields); err != nil {
		return n, err
	}
	if err := s.d.Repo.DeactivateCodesOf(ctx, c.ID, "account erased", now); err != nil {
		return n, err
	}
	return n + 1, nil
}

var _ UserDataPurger = (*CreatorService)(nil)

// collectCreator adds creator.json (the creator's own terms, earnings and
// ledger, never their customers) and, for a customer, whether they joined
// through a creator.
func (s *ExportService) collectCreator(ctx context.Context, b *ExportBundle, userID uuid.UUID, rows exportRows) error {
	var creators []domain.Creator
	if err := rows(&creators, "user_id"); err != nil {
		return err
	}
	if len(creators) > 0 {
		c := creators[0]
		var terms []domain.CreatorTerms
		if err := s.d.Data.Rows(ctx, &terms, "creator_id", c.ID, s.cfg.RowLimit); err != nil {
			return err
		}
		var ledger []domain.CreatorLedgerEntry
		if err := s.d.Data.Rows(ctx, &ledger, "creator_id", c.ID, s.cfg.RowLimit); err != nil {
			return err
		}
		doc := map[string]any{"display_name": c.DisplayName, "slug": c.Slug, "status": c.Status, "founding": c.Founding,
			"platforms": c.Platforms, "invited_at": c.InvitedAt, "accepted_at": c.AcceptedAt, "agreement_version": c.AgreementVersion,
			"agreement_accepted_at": c.AgreementAcceptedAt, "reading_minutes_granted": c.ReadingMinutesGranted,
			"reading_minutes_used": c.ReadingMinutesUsed}
		tv := make([]map[string]any, 0, len(terms))
		for _, t := range terms {
			tv = append(tv, map[string]any{"version": t.Version, "commission_bps": t.CommissionBps, "window_days": t.WindowDays,
				"credit_minutes": t.CreditMinutes, "valid_from": t.ValidFrom, "reason": t.Reason})
		}
		doc["terms"] = tv
		doc["tax_status"] = c.TaxStatus
		var payouts []domain.CreatorPayout
		if err := s.d.Data.Rows(ctx, &payouts, "creator_id", c.ID, s.cfg.RowLimit); err != nil {
			return err
		}
		pv := make([]map[string]any, 0, len(payouts))
		for _, p := range payouts {
			pv = append(pv, map[string]any{"period": p.Period, "kind": p.Kind, "amount_cents": p.AmountCents, "currency": p.Currency,
				"target_currency": p.TargetCurrency, "method": p.Method, "status": p.Status, "created_at": p.CreatedAt, "paid_at": p.PaidAt})
		}
		doc["payouts"] = pv
		var accounts []domain.CreatorPayoutAccount
		if err := s.d.Data.Rows(ctx, &accounts, "creator_id", c.ID, 1); err != nil {
			return err
		}
		if len(accounts) > 0 { // the hint only: bank details are sealed and never exported
			doc["payout_account"] = map[string]any{"country": accounts[0].Country, "currency": accounts[0].Currency, "method": accounts[0].Method,
				"hint": accounts[0].Hint}
		}
		lines := make([]map[string]any, 0, len(ledger))
		for _, e := range ledger {
			lines = append(lines, map[string]any{"date": e.CreatedAt, "type": e.Type, "status": e.Status, "product": e.Product,
				"gross_cents": e.GrossCents, "net_cents": e.NetCents, "rate_bps": e.RateBps, "amount_cents": e.AmountCents, "reason": e.Reason})
		}
		doc["ledger"] = lines
		b.Documents = append(b.Documents, ExportDocument{Path: "creator.json", Data: doc})
	}
	var attributions []domain.CreatorAttribution
	if err := rows(&attributions, "customer_id"); err != nil {
		return err
	}
	if len(attributions) > 0 {
		b.Documents = append(b.Documents, ExportDocument{Path: "creator_attribution.json", Data: map[string]any{
			"joined_through_a_creator": true, "joined_at": attributions[0].AttributedAt, "source": attributions[0].Source}})
	}
	return nil
}
