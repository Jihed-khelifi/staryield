package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/payout"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// The payout engine (docs/creator-program.md §4, §8, §9). One owner per piece
// of state: a payout row is created together with the link of its ledger
// lines (one transaction), the provider is called afterwards (never inside a
// transaction), and every status change goes through finishPayout, which
// locks the row.

// CreatorPayoutsJob is the worker job name of CreatorService.RunPayouts.
const CreatorPayoutsJob = "creator-payouts"

const (
	// payoutPage is how many creators one page of the run takes (one set-based
	// statement per page for balances, creators, accounts, flags and payouts).
	payoutPage = 500
	// payoutCatchUpDays is how many days after the payout day a missed run is
	// still made (downtime): later, balances simply roll into the next month.
	payoutCatchUpDays = 2
	// payoutRunStale is when an unfinished run is taken over by another instance.
	payoutRunStale = 30 * time.Minute
	// payoutResubmitAfter leaves a just-created payout to the request that made it.
	payoutResubmitAfter = 5 * time.Minute
	// payoutRefreshBatch bounds the polling of one tick.
	payoutRefreshBatch = 200
	payoutMemoPrefix   = "Staryield creator commission "
)

// CreatorPayoutView is a payout as the admin sees it.
type CreatorPayoutView struct {
	ID             uuid.UUID  `json:"id"`
	Kind           string     `json:"kind"`
	Period         string     `json:"period"`
	AmountCents    int64      `json:"amount_cents"`
	Currency       string     `json:"currency"`
	TargetCurrency string     `json:"target_currency"`
	Method         string     `json:"method"`
	Provider       string     `json:"provider"`
	Status         string     `json:"status"`
	ProviderRef    string     `json:"provider_ref,omitempty"`
	FailureReason  string     `json:"failure_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	SubmittedAt    *time.Time `json:"submitted_at,omitempty"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

// CreatorPayoutWithCreator is a line of the global list.
type CreatorPayoutWithCreator struct {
	CreatorPayoutView
	Creator CreatorFlagCreator `json:"creator"`
}

// AdminPayoutPage is GET /admin/creators/:id/payouts: a page plus, on the
// first page, what the next payout would be.
type AdminPayoutPage struct {
	Items      []CreatorPayoutView `json:"items"`
	NextCursor string              `json:"next_cursor,omitempty"`
	Next       *PayoutPreview      `json:"next,omitempty"`
}

// PortalPayout is a payout as the creator sees it (never a failure's detail).
type PortalPayout struct {
	ID             uuid.UUID  `json:"id"`
	Period         string     `json:"period"`
	Date           string     `json:"date"`
	AmountCents    int64      `json:"amount_cents"`
	TargetCurrency string     `json:"target_currency"`
	Method         string     `json:"method"`
	Status         string     `json:"status"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

// PortalPayouts is GET /me/creator/payouts.
type PortalPayouts struct {
	Next  PortalNextPayout `json:"next"`
	Items []PortalPayout   `json:"items"`
}

func payoutView(p domain.CreatorPayout) CreatorPayoutView {
	return CreatorPayoutView{ID: p.ID, Kind: p.Kind, Period: p.Period, AmountCents: p.AmountCents, Currency: p.Currency, TargetCurrency: p.TargetCurrency,
		Method: p.Method, Provider: p.Provider, Status: p.Status, ProviderRef: p.ProviderRef, FailureReason: p.FailureReason, CreatedAt: p.CreatedAt,
		SubmittedAt: p.SubmittedAt, PaidAt: p.PaidAt}
}

// portalPayout maps a payout for the creator: pending and submitted both read
// "submitted" (it is on its way), cancelled ones are not shown.
func portalPayout(p domain.CreatorPayout) (PortalPayout, bool) {
	status := p.Status
	switch status {
	case domain.PayoutCancelled:
		return PortalPayout{}, false
	case domain.PayoutPending:
		status = domain.PayoutSubmitted
	}
	at := p.CreatedAt
	if p.PaidAt != nil {
		at = *p.PaidAt
	} else if p.SubmittedAt != nil {
		at = *p.SubmittedAt
	}
	return PortalPayout{ID: p.ID, Period: p.Period, Date: at.In(italyZone).Format("2006-01-02"), AmountCents: p.AmountCents, TargetCurrency: p.TargetCurrency,
		Method: p.Method, Status: status, PaidAt: p.PaidAt}, true
}

// payoutPeriod is the period (Italy month, "2026-12") a payout made at t belongs to.
func payoutPeriod(t time.Time) string { return t.In(italyZone).Format("2006-01") }

// payoutRunDue reports whether the monthly run may happen at now: from the
// payout day on, for payoutCatchUpDays more days (a day that does not exist
// in the month counts as its last day).
func payoutRunDue(now time.Time, payoutDay int) bool {
	n := now.In(italyZone)
	last := time.Date(n.Year(), n.Month()+1, 0, 0, 0, 0, 0, italyZone).Day()
	day := min(payoutDay, last)
	return n.Day() >= day && n.Day() <= day+payoutCatchUpDays
}

// payoutMethod is the payout row's method: manual for the manual provider.
func payoutMethod(provider string, account *domain.CreatorPayoutAccount) string {
	if provider == PayoutProviderManual {
		return payout.MethodManual
	}
	return account.Method
}

// providerPayoutID is the id a provider sees: the payout's id, or, after a
// failed attempt that the provider recorded, an id derived from the failed
// reference (so a retry is a new transfer, and a repeated retry is not).
func providerPayoutID(p domain.CreatorPayout) uuid.UUID {
	if p.ProviderRef == "" {
		return p.ID
	}
	return uuid.NewSHA1(p.ID, []byte(p.ProviderRef))
}

func (s *CreatorService) provider(name string) (payout.Provider, bool) {
	if s.d.Payouts == nil {
		return nil, false
	}
	return s.d.Payouts.Get(name)
}

// ---------------------------------------------------------------------------
// Creating payouts
// ---------------------------------------------------------------------------

// payoutPlan is what the run (or Pay now) decided for one creator.
type payoutPlan struct {
	creator *domain.Creator
	account *domain.CreatorPayoutAccount
}

// newPayout builds the row of a plan.
func (s *CreatorService) newPayout(pl payoutPlan, amount int64, kind, period, key string, by *uuid.UUID, p CreatorProgram, now time.Time) domain.CreatorPayout {
	return domain.CreatorPayout{ID: domain.NewID(), CreatorID: pl.creator.ID, Kind: kind, Period: period, AmountCents: amount, Currency: s.currency(),
		TargetCurrency: pl.account.Currency, Method: payoutMethod(p.PayoutProvider, pl.account), Provider: p.PayoutProvider, Status: domain.PayoutPending,
		IdempotencyKey: key, InitiatedBy: by, CreatedAt: now, UpdatedAt: now}
}

// linkPayouts links the locked lines of each payout's creator to the payout.
func linkPayouts(lines []repository.PayableLine, payouts []domain.CreatorPayout) map[uuid.UUID]uuid.UUID {
	byCreator := make(map[uuid.UUID]uuid.UUID, len(payouts))
	for _, p := range payouts {
		byCreator[p.CreatorID] = p.ID
	}
	links := make(map[uuid.UUID]uuid.UUID, len(lines))
	for _, l := range lines {
		if id, ok := byCreator[l.CreatorID]; ok {
			links[l.ID] = id
		}
	}
	return links
}

// sumLines totals the locked lines per creator.
func sumLines(lines []repository.PayableLine) map[uuid.UUID]int64 {
	out := map[uuid.UUID]int64{}
	for _, l := range lines {
		out[l.CreatorID] += l.AmountCents
	}
	return out
}

// minimumFor is the program's minimum for an account's country.
func minimumFor(p CreatorProgram, account *domain.CreatorPayoutAccount) int64 {
	if account != nil && account.Country != "US" {
		return p.MinPayoutIntlCents
	}
	return p.MinPayoutUSCents
}

// PayNow answers POST /admin/creators/:id/payouts: an off-cycle payout with
// the same checks as the monthly run, idempotent on the key.
func (s *CreatorService) PayNow(ctx context.Context, creatorID uuid.UUID, key string) (*CreatorPayoutView, error) {
	if !ValidIdempotencyKey(key) {
		return nil, apperror.Validation(map[string]string{"idempotency_key": "Send a unique key of up to 64 characters."})
	}
	if existing, err := s.d.Repo.PayoutByKey(ctx, creatorID, key); err == nil {
		v := payoutView(*existing)
		return &v, nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	program := s.program(ctx)
	if !s.providerAvailable(program.PayoutProvider) {
		return nil, apperror.PayoutProviderUnavailable()
	}
	now := s.d.Clock.Now()
	var created domain.CreatorPayout
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, creatorID)
		if err != nil {
			return err
		}
		account, err := s.d.Repo.PayoutAccountOf(ctx, creatorID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		flags, err := s.d.Repo.OpenFlagCreators(ctx, []uuid.UUID{creatorID})
		if err != nil {
			return err
		}
		lines, err := s.d.Repo.LockPayableLines(ctx, []uuid.UUID{creatorID})
		if err != nil {
			return err
		}
		balance := sumLines(lines)[creatorID]
		pv := s.preview(ctx, c, account, balance, flags[creatorID])
		if len(pv.Blockers) > 0 {
			blockers := make([]string, len(pv.Blockers))
			for i, b := range pv.Blockers {
				blockers[i] = string(b)
			}
			return apperror.PayoutBlocked(blockers)
		}
		created = s.newPayout(payoutPlan{c, account}, balance, domain.PayoutManual, payoutPeriod(now), key, actor(ctx), program, now)
		if err := s.d.Repo.InsertPayouts(ctx, []domain.CreatorPayout{created}); err != nil {
			return err
		}
		return s.d.Repo.LinkLines(ctx, linkPayouts(lines, []domain.CreatorPayout{created}))
	})
	if errors.Is(err, repository.ErrPayoutKeyReplay) {
		if existing, gerr := s.d.Repo.PayoutByKey(ctx, creatorID, key); gerr == nil {
			v := payoutView(*existing)
			return &v, nil
		}
	}
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.payout_created", creatorID, map[string]any{"payout_id": created.ID, "amount_cents": created.AmountCents, "kind": created.Kind,
		"provider": created.Provider})
	s.submitPayout(ctx, created, payoutKnown{})
	return s.payoutViewOf(ctx, created.ID)
}

func (s *CreatorService) payoutViewOf(ctx context.Context, id uuid.UUID) (*CreatorPayoutView, error) {
	p, err := s.d.Repo.PayoutByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "Payout")
	}
	v := payoutView(*p)
	return &v, nil
}

// ---------------------------------------------------------------------------
// Submitting and settling
// ---------------------------------------------------------------------------

// destination decrypts the payout account into what the provider needs.
func (s *CreatorService) destination(a *domain.CreatorPayoutAccount) (payout.Destination, error) {
	d, err := s.openDetails(a)
	if err != nil {
		return payout.Destination{}, err
	}
	return payout.Destination{Method: a.Method, Country: d.Country, Currency: d.Currency, AccountHolder: d.AccountHolder, RoutingNumber: d.RoutingNumber,
		AccountNumber: d.AccountNumber, AccountType: d.AccountType, RecipientID: a.ProviderRecipientID, RecipientKey: recipientKey(a),
		Address: payout.Address{Line1: d.Address.Line1, Line2: d.Address.Line2, City: d.Address.City, Region: d.Address.Region,
			PostalCode: d.Address.PostalCode, Country: d.Address.Country}}, nil
}

// payeeEmail is the creator's e-mail address, which the provider needs when it
// creates the payee (once per bank account); it is read only then, and the
// monthly run passes the creator it already holds.
func (s *CreatorService) payeeEmail(ctx context.Context, creatorID uuid.UUID, known *domain.Creator) (string, error) {
	if known != nil {
		return known.Email, nil
	}
	c, err := s.d.Repo.CreatorByID(ctx, creatorID)
	if err != nil {
		return "", err
	}
	return c.Email, nil
}

// recipientKey names the provider recipient of an account: the creator and the
// moment these bank details were entered (a replacement account has a new one).
func recipientKey(a *domain.CreatorPayoutAccount) string {
	since := a.CreatedAt
	if a.DetailsChangedAt != nil {
		since = *a.DetailsChangedAt
	}
	return fmt.Sprintf("%s-%d", a.CreatorID, since.Unix())
}

// payoutKnown carries what a caller already loaded, so the monthly run does
// not read it again for every payout (nil fields are loaded when needed).
type payoutKnown struct {
	account *domain.CreatorPayoutAccount
	creator *domain.Creator
}

// submitPayoutByID loads a payout and submits it.
func (s *CreatorService) submitPayoutByID(ctx context.Context, id uuid.UUID) {
	p, err := s.d.Repo.PayoutByID(ctx, id)
	if err != nil {
		warnErr(ctx, "creators: load the payout to submit", err)
		return
	}
	s.submitPayout(ctx, *p, payoutKnown{})
}

// accountOf is the creator's payout account: the one the caller already has,
// or a read.
func (s *CreatorService) accountOf(ctx context.Context, creatorID uuid.UUID, known *domain.CreatorPayoutAccount) (*domain.CreatorPayoutAccount, error) {
	if known != nil {
		return known, nil
	}
	return s.d.Repo.PayoutAccountOf(ctx, creatorID)
}

// markAttempt records, under the payout's row lock, that the provider is about
// to be called. It reports false (and the caller sends nothing) when the
// payout is no longer pending: Cancel and Mark paid take the same lock, so a
// payout is either settled by an administrator before the attempt, or
// attempted and then left to the provider (payoutOnItsOwn).
func (s *CreatorService) markAttempt(ctx context.Context, id uuid.UUID) (bool, error) {
	now := s.d.Clock.Now()
	var pending bool
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		pending = false
		p, err := s.d.Repo.PayoutForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if p.Status != domain.PayoutPending {
			return nil
		}
		pending = true
		return s.d.Repo.UpdatePayout(ctx, id, map[string]any{"submit_attempted_at": now})
	})
	return pending, err
}

// submitPayout sends a pending payout to its provider and records the answer.
// A transient error leaves it pending for the next tick (the provider treats
// the payout id as the idempotency key, so a repeat never pays twice); the
// attempt stays marked, so the payout is not cancellable meanwhile. While the
// payout account's cooldown runs, nothing is sent.
func (s *CreatorService) submitPayout(ctx context.Context, p domain.CreatorPayout, k payoutKnown) {
	if p.Status != domain.PayoutPending {
		return
	}
	prov, ok := s.provider(p.Provider)
	if !ok || !prov.Available() {
		return
	}
	account, err := s.accountOf(ctx, p.CreatorID, k.account)
	var dest payout.Destination
	if err == nil {
		dest, err = s.destination(account)
	}
	if err != nil {
		s.failPayout(ctx, p, "The bank details could not be read.", k)
		warnErr(ctx, "creators: read the payout destination", err)
		return
	}
	if accountRecentlyChanged(account, s.d.Clock.Now()) {
		return // the next tick after the cooldown sends it, to the verified account
	}
	if dest.RecipientID == "" && dest.Method == payout.MethodACH {
		if dest.Email, err = s.payeeEmail(ctx, p.CreatorID, k.creator); err != nil {
			warnErr(ctx, "creators: read the creator's e-mail for the payee (will be retried)", err)
			return
		}
	}
	if ok, err := s.markAttempt(ctx, p.ID); err != nil {
		warnErr(ctx, "creators: mark the payout attempt (will be retried)", err)
		return
	} else if !ok {
		return // cancelled, marked paid or settled meanwhile
	}
	sub, err := prov.Submit(ctx, payout.Payout{ID: providerPayoutID(p), AmountCents: p.AmountCents, Currency: p.Currency, Memo: payoutMemoPrefix + p.Period}, dest)
	if sub.RecipientID != "" && sub.RecipientID != dest.RecipientID {
		warnErr(ctx, "creators: keep the provider recipient", s.d.Repo.SetProviderRecipient(ctx, p.CreatorID, sub.RecipientID))
	}
	if rej, isRej := payout.IsRejected(err); isRej {
		s.failPayout(ctx, p, rej.Reason, k)
		return
	}
	if err != nil {
		warnErr(ctx, "creators: submit the payout (will be retried)", err)
		return
	}
	s.applyStatus(ctx, p.ID, payout.Status{State: sub.State, ProviderStatus: sub.ProviderStatus, Ref: sub.Ref}, "submit", k.creator)
}

// failPayout records a permanent failure (the lines stay linked until the
// admin retries or cancels).
func (s *CreatorService) failPayout(ctx context.Context, p domain.CreatorPayout, reason string, k payoutKnown) {
	s.applyStatus(ctx, p.ID, payout.Status{State: payout.StateFailed, Reason: reason}, "submit", k.creator)
}

// applyStatus is the one place a provider's answer changes a payout.
func (s *CreatorService) applyStatus(ctx context.Context, id uuid.UUID, st payout.Status, source string, creator *domain.Creator) {
	now := s.d.Clock.Now()
	var after domain.CreatorPayout
	var changed bool
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		changed = false
		p, err := s.d.Repo.PayoutForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if p.Status != domain.PayoutPending && p.Status != domain.PayoutSubmitted {
			return nil // settled, cancelled or failed meanwhile
		}
		fields := map[string]any{"provider_status": truncateString(st.ProviderStatus, 60)}
		if st.Ref != "" {
			fields["provider_ref"] = truncateString(st.Ref, 120)
		}
		switch st.State {
		case payout.StatePaid:
			if err := s.settlePaid(ctx, p, fields, now); err != nil {
				return err
			}
		case payout.StateFailed:
			fields["status"], fields["failure_reason"] = domain.PayoutFailed, truncateString(CleanLine(st.Reason), 300)
			if fields["failure_reason"] == "" {
				fields["failure_reason"] = "The provider could not complete the transfer."
			}
		case payout.StateSubmitted:
			fields["status"] = domain.PayoutSubmitted
			if p.SubmittedAt == nil {
				fields["submitted_at"] = now
			}
		}
		if err := s.d.Repo.UpdatePayout(ctx, id, fields); err != nil {
			return err
		}
		after = *p
		if v, ok := fields["provider_ref"].(string); ok {
			after.ProviderRef = v
		}
		if v, ok := fields["failure_reason"].(string); ok {
			after.FailureReason = v
		}
		if v, ok := fields["status"].(string); ok && v != p.Status {
			after.Status, changed = v, true
		}
		return nil
	})
	if err != nil {
		warnErr(ctx, "creators: record the payout status", err, zap.String("source", source))
		return
	}
	if !changed {
		return
	}
	s.afterChange(ctx, after, creator)
}

// settlePaid marks the payout and its lines paid (inside the caller's transaction).
func (s *CreatorService) settlePaid(ctx context.Context, p *domain.CreatorPayout, fields map[string]any, now time.Time) error {
	fields["status"], fields["paid_at"], fields["failure_reason"] = domain.PayoutPaid, now, ""
	if p.SubmittedAt == nil {
		fields["submitted_at"] = now
	}
	return s.d.Repo.MarkLinesPaid(ctx, p.ID, now)
}

// afterPayoutChange reloads the payout (an admin write changed it) and
// reports the change.
func (s *CreatorService) afterPayoutChange(ctx context.Context, p domain.CreatorPayout) {
	fresh, err := s.d.Repo.PayoutByID(ctx, p.ID)
	if err != nil {
		warnErr(ctx, "creators: reload a payout", err)
		return
	}
	s.afterChange(ctx, *fresh, nil)
}

// afterChange audits, notifies and publishes after a status change; p is the
// payout as it is now, c its creator when the caller has it.
func (s *CreatorService) afterChange(ctx context.Context, p domain.CreatorPayout, c *domain.Creator) {
	if c == nil {
		var err error
		if c, err = s.d.Repo.CreatorByID(ctx, p.CreatorID); err != nil {
			warnErr(ctx, "creators: load the creator of a payout", err)
			return
		}
	}
	fresh := &p
	switch fresh.Status {
	case domain.PayoutSubmitted:
		s.record(ctx, "creator.payout_submitted", c.ID, map[string]any{"payout_id": fresh.ID, "provider": fresh.Provider})
	case domain.PayoutPaid:
		s.record(ctx, "creator.payout_paid", c.ID, map[string]any{"payout_id": fresh.ID, "amount_cents": fresh.AmountCents})
		s.announcePayout(ctx, c, fresh)
	case domain.PayoutFailed:
		s.record(ctx, "creator.payout_failed", c.ID, map[string]any{"payout_id": fresh.ID, "reason": fresh.FailureReason})
	}
	s.publishUpdated(ctx, c.UserID, "payout")
}

// announcePayout tells the creator a payout was sent (the program's switch).
func (s *CreatorService) announcePayout(ctx context.Context, c *domain.Creator, p *domain.CreatorPayout) {
	if c.UserID == nil || !s.program(ctx).Emails.PayoutSent {
		return
	}
	s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorPayoutSent, Link: creatorPortalLink, Data: map[string]any{
		"amount": formatWholeMoney(p.AmountCents, p.Currency), "amount_cents": p.AmountCents, "period": p.Period, "method": p.Method,
		"target_currency": p.TargetCurrency}}, *c.UserID)
}

// ---------------------------------------------------------------------------
// Admin writes: mark paid, cancel, retry
// ---------------------------------------------------------------------------

// MarkPaidInput is POST /admin/creator-payouts/:id/mark-paid.
type MarkPaidInput struct {
	Reference string `json:"reference"`
	Note      string `json:"note"`
}

// MarkPayoutPaid records a transfer made outside the API: a manual payout, a
// payout the provider refused (failed) and the administrator paid another way,
// or a payout never sent to the provider. One the provider may be processing
// is refused (payout_in_flight): its status updates by itself.
func (s *CreatorService) MarkPayoutPaid(ctx context.Context, id uuid.UUID, in MarkPaidInput) (*CreatorPayoutView, error) {
	ref := CleanLine(in.Reference)
	note := CleanLine(in.Note)
	fields := map[string]string{}
	if n := len([]rune(ref)); n < 1 || n > 120 {
		fields["reference"] = "Enter the transfer reference (1 to 120 characters)."
	}
	if len([]rune(note)) > 300 {
		fields["note"] = "Use up to 300 characters."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	now := s.d.Clock.Now()
	var after domain.CreatorPayout
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		p, err := s.d.Repo.PayoutForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if err := payoutMarkPaidError(*p); err != nil {
			return err
		}
		// The administrator's reference is always audited; it becomes the
		// payout's reference only when the provider gave none (a reference the
		// provider returned is what polling and support rely on).
		upd := map[string]any{"provider_status": "marked_paid"}
		if p.ProviderRef == "" {
			upd["provider_ref"] = ref
		}
		if err := s.settlePaid(ctx, p, upd, now); err != nil {
			return err
		}
		after = *p
		return s.d.Repo.UpdatePayout(ctx, id, upd)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Payout")
	}
	s.record(ctx, "creator.payout_marked_paid", after.CreatorID, map[string]any{"payout_id": id, "reference": ref, "note": note})
	s.afterPayoutChange(ctx, after)
	return s.payoutViewOf(ctx, id)
}

// CancelPayout cancels a failed payout, a manual pending one, or a pending one
// that was never sent to its provider; its lines go back to approved. A payout
// the provider may be processing answers payout_in_flight.
func (s *CreatorService) CancelPayout(ctx context.Context, id uuid.UUID, reason string) (*CreatorPayoutView, error) {
	reason, err := validReason(reason, creatorAdjustReasonMax)
	if err != nil {
		return nil, err
	}
	var creatorID uuid.UUID
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		p, err := s.d.Repo.PayoutForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if err := payoutCancelError(*p); err != nil {
			return err
		}
		creatorID = p.CreatorID
		if err := s.d.Repo.ReleaseLines(ctx, id); err != nil {
			return err
		}
		upd := map[string]any{"status": domain.PayoutCancelled, "failure_reason": truncateString(reason, 300)}
		if p.Kind == domain.PayoutScheduled {
			upd["idempotency_key"] = "" // the cancelled row no longer holds the period's key: the run may make a new payout
		}
		return s.d.Repo.UpdatePayout(ctx, id, upd)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Payout")
	}
	s.record(ctx, "creator.payout_cancelled", creatorID, map[string]any{"payout_id": id, "reason": reason})
	if c, err := s.d.Repo.CreatorByID(ctx, creatorID); err == nil {
		s.publishUpdated(ctx, c.UserID, "payout")
	}
	return s.payoutViewOf(ctx, id)
}

// RetryPayout puts a failed payout back to pending and sends it again.
func (s *CreatorService) RetryPayout(ctx context.Context, id uuid.UUID) (*CreatorPayoutView, error) {
	if !s.providerAvailable(s.program(ctx).PayoutProvider) {
		return nil, apperror.PayoutProviderUnavailable()
	}
	var creatorID uuid.UUID
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		p, err := s.d.Repo.PayoutForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if p.Status != domain.PayoutFailed {
			return apperror.InvalidState("Only a failed payout can be retried.")
		}
		creatorID = p.CreatorID
		return s.d.Repo.UpdatePayout(ctx, id, map[string]any{"status": domain.PayoutPending, "failure_reason": "", "provider_status": "",
			"submit_attempted_at": nil}) // the retry is a new transfer id: the earlier attempt no longer matters
	})
	if err != nil {
		return nil, mapRepoErr(err, "Payout")
	}
	s.record(ctx, "creator.payout_retried", creatorID, map[string]any{"payout_id": id})
	s.submitPayoutByID(ctx, id)
	return s.payoutViewOf(ctx, id)
}

// ---------------------------------------------------------------------------
// Reads
// ---------------------------------------------------------------------------

// CreatorPayouts answers GET /admin/creators/:id/payouts.
func (s *CreatorService) CreatorPayouts(ctx context.Context, id uuid.UUID, cursor string) (*AdminPayoutPage, error) {
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	cur, err := decodeCursor(cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.d.Repo.ListPayouts(ctx, repository.PayoutFilter{CreatorID: &id, Cursor: cur, Limit: 51})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	page := &AdminPayoutPage{Items: []CreatorPayoutView{}}
	if len(rows) > 50 {
		last := rows[49]
		page.NextCursor = repository.EncodeCursor(last.CreatedAt, last.ID.String())
		rows = rows[:50]
	}
	for _, p := range rows {
		page.Items = append(page.Items, payoutView(p))
	}
	if cursor == "" {
		pv, err := s.previewOf(ctx, c)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		page.Next = &pv
	}
	return page, nil
}

// previewOf builds a creator's next payout preview (three reads).
func (s *CreatorService) previewOf(ctx context.Context, c *domain.Creator) (PayoutPreview, error) {
	account, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return PayoutPreview{}, err
	}
	earn, err := s.d.Repo.Earnings(ctx, c.ID)
	if err != nil {
		return PayoutPreview{}, err
	}
	flags, err := s.d.Repo.OpenFlagCreators(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return PayoutPreview{}, err
	}
	return s.preview(ctx, c, account, earn.ApprovedCents, flags[c.ID]), nil
}

// AllPayouts answers GET /admin/creator-payouts (Money, Withdrawals, creator payouts).
func (s *CreatorService) AllPayouts(ctx context.Context, status, cursor string) (Page[CreatorPayoutWithCreator], error) {
	empty := Page[CreatorPayoutWithCreator]{Items: []CreatorPayoutWithCreator{}}
	switch status {
	case "", domain.PayoutPending, domain.PayoutSubmitted, domain.PayoutPaid, domain.PayoutFailed, domain.PayoutCancelled:
	default:
		return empty, apperror.Validation(map[string]string{"status": "Choose pending, submitted, paid, failed or cancelled."})
	}
	cur, err := decodeCursor(cursor)
	if err != nil {
		return empty, err
	}
	rows, err := s.d.Repo.ListPayouts(ctx, repository.PayoutFilter{Status: status, Cursor: cur, Limit: 51})
	if err != nil {
		return empty, apperror.Internal(err)
	}
	if len(rows) > 50 {
		last := rows[49]
		empty.NextCursor = repository.EncodeCursor(last.CreatedAt, last.ID.String())
		rows = rows[:50]
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, p := range rows {
		ids = append(ids, p.CreatorID)
	}
	creators, err := s.d.Repo.CreatorsByIDs(ctx, ids)
	if err != nil {
		return empty, apperror.Internal(err)
	}
	for _, p := range rows {
		c := creators[p.CreatorID]
		empty.Items = append(empty.Items, CreatorPayoutWithCreator{CreatorPayoutView: payoutView(p),
			Creator: CreatorFlagCreator{ID: c.ID, Name: c.DisplayName, Slug: c.Slug}})
	}
	return empty, nil
}

// MyPayouts answers GET /me/creator/payouts.
func (s *CreatorService) MyPayouts(ctx context.Context, userID uuid.UUID) (*PortalPayouts, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	pv, err := s.previewOf(ctx, c)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	rows, err := s.d.Repo.ListPayouts(ctx, repository.PayoutFilter{CreatorID: &c.ID, Limit: 100})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := &PortalPayouts{Next: portalNextPayout(pv), Items: []PortalPayout{}}
	for _, p := range rows {
		if v, ok := portalPayout(p); ok {
			out.Items = append(out.Items, v)
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// The monthly run and the polling (job creator-payouts, hourly)
// ---------------------------------------------------------------------------

// payoutRunResult counts what a run did.
type payoutRunResult struct {
	payouts, held int
	totalCents    int64
	// outcome tells the report e-mail what happened to a creator's balance.
	outcome map[uuid.UUID]string
}

// Outcomes of a creator's balance in a run.
const (
	outcomeSent         = "sent"
	outcomeHeld         = "held"
	outcomeBelowMinimum = "below_minimum"
)

// RunPayouts is the hourly job: on the payout day (Italy time) it builds the
// month's payouts once (the run row and an advisory lock make that true across
// instances), sends the monthly reports, and every tick it sends payouts that
// were never submitted and polls the ones the provider owes an answer for.
func (s *CreatorService) RunPayouts(ctx context.Context) error {
	var errs []error
	now := s.d.Clock.Now()
	program := s.program(ctx)
	if payoutRunDue(now, program.PayoutDay) && s.providerAvailable(program.PayoutProvider) {
		if err := s.runMonth(ctx, now, program); err != nil {
			errs = append(errs, fmt.Errorf("run: %w", err))
		}
	}
	if err := s.resubmitPending(ctx); err != nil {
		errs = append(errs, fmt.Errorf("resubmit: %w", err))
	}
	if err := s.refreshSubmitted(ctx); err != nil {
		errs = append(errs, fmt.Errorf("refresh: %w", err))
	}
	return joinErrors(errs)
}

// runMonth claims the period and runs it when this instance owns it.
func (s *CreatorService) runMonth(ctx context.Context, now time.Time, program CreatorProgram) error {
	period := payoutPeriod(now)
	var owned bool
	if err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		owned, err = s.d.Repo.ClaimPayoutRun(ctx, period, now, payoutRunStale)
		return err
	}); err != nil || !owned {
		return err
	}
	res, err := s.buildPayouts(ctx, period, now, program)
	if err != nil {
		return err
	}
	if err := s.d.Repo.FinishPayoutRun(ctx, period, s.d.Clock.Now(), res.payouts, res.held, res.totalCents); err != nil {
		return err
	}
	recordAudit(ctx, s.d.Audit, s.d.Clock, s.d.Cfg.IPHashSecret, "creator.payout_run", "creator_payout_run", period,
		map[string]any{"period": period, "payouts": res.payouts, "held": res.held, "total_cents": res.totalCents})
	return s.sendMonthlyReports(ctx, now, period, res.outcome, program)
}

// buildPayouts creates and submits the payouts of a period: per page of
// creators one statement each for the balances, creators, accounts, flags and
// existing payouts, one transaction that locks the lines and writes the
// payouts and their links, then one provider call per payout.
func (s *CreatorService) buildPayouts(ctx context.Context, period string, now time.Time, program CreatorProgram) (payoutRunResult, error) {
	res := payoutRunResult{outcome: map[uuid.UUID]string{}}
	after := uuid.Nil
	for {
		balances, err := s.d.Repo.PayableBalances(ctx, after, payoutPage)
		if err != nil {
			return res, err
		}
		if len(balances) == 0 {
			return res, nil
		}
		after = balances[len(balances)-1].CreatorID
		ids := make([]uuid.UUID, len(balances))
		for i, b := range balances {
			ids[i] = b.CreatorID
		}
		creators, err := s.d.Repo.CreatorsByIDs(ctx, ids)
		if err != nil {
			return res, err
		}
		accounts, err := s.d.Repo.PayoutAccountsOf(ctx, ids)
		if err != nil {
			return res, err
		}
		flags, err := s.d.Repo.OpenFlagCreators(ctx, ids)
		if err != nil {
			return res, err
		}
		existing, err := s.d.Repo.PayoutsOfPeriod(ctx, period, ids)
		if err != nil {
			return res, err
		}
		plans := map[uuid.UUID]payoutPlan{}
		var eligible []uuid.UUID
		for _, b := range balances {
			if _, done := existing[b.CreatorID]; done {
				res.outcome[b.CreatorID] = outcomeSent
				continue // made by an earlier attempt of this run; resubmitPending sends it
			}
			c, ok := creators[b.CreatorID]
			if !ok {
				continue
			}
			var account *domain.CreatorPayoutAccount
			if a, ok := accounts[b.CreatorID]; ok {
				account = &a
			}
			pv := s.preview(ctx, &c, account, b.Cents, flags[b.CreatorID])
			switch {
			case len(pv.Blockers) == 0:
				plans[b.CreatorID] = payoutPlan{creator: &c, account: account}
				eligible = append(eligible, b.CreatorID)
			case len(pv.Blockers) == 1 && pv.Blockers[0] == BlockerBelowMinimum:
				res.outcome[b.CreatorID] = outcomeBelowMinimum // rolls over
			default:
				res.held++
				res.outcome[b.CreatorID] = outcomeHeld
			}
		}
		created, err := s.createScheduled(ctx, plans, eligible, period, now, program, &res)
		if err != nil {
			return res, err
		}
		for _, p := range created {
			s.record(ctx, "creator.payout_created", p.CreatorID, map[string]any{"payout_id": p.ID, "amount_cents": p.AmountCents, "kind": p.Kind, "period": period})
			pl := plans[p.CreatorID]
			s.submitPayout(ctx, p, payoutKnown{account: pl.account, creator: pl.creator})
		}
		if len(balances) < payoutPage {
			return res, nil
		}
	}
}

// createScheduled writes one page's payouts with their line links in one
// transaction. The amount is the sum of the locked lines (authoritative: lines
// may have moved since the page was read); a creator who fell below the
// minimum meanwhile simply rolls over.
func (s *CreatorService) createScheduled(ctx context.Context, plans map[uuid.UUID]payoutPlan, eligible []uuid.UUID, period string, now time.Time,
	program CreatorProgram, res *payoutRunResult) ([]domain.CreatorPayout, error) {
	if len(eligible) == 0 {
		return nil, nil
	}
	var created []domain.CreatorPayout
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		created = created[:0]
		lines, err := s.d.Repo.LockPayableLines(ctx, eligible)
		if err != nil {
			return err
		}
		sums := sumLines(lines)
		for _, id := range eligible {
			pl := plans[id]
			if sums[id] < minimumFor(program, pl.account) {
				continue
			}
			created = append(created, s.newPayout(pl, sums[id], domain.PayoutScheduled, period, "scheduled:"+period+":"+id.String(), nil, program, now))
		}
		if err := s.d.Repo.InsertPayouts(ctx, created); err != nil {
			return err
		}
		return s.d.Repo.LinkLines(ctx, linkPayouts(lines, created))
	})
	if err != nil {
		return nil, err
	}
	for _, p := range created {
		res.payouts++
		res.totalCents += p.AmountCents
		res.outcome[p.CreatorID] = outcomeSent
	}
	for _, id := range eligible {
		if _, ok := res.outcome[id]; !ok {
			res.outcome[id] = outcomeBelowMinimum
		}
	}
	return created, nil
}

// resubmitPending sends payouts of the program's provider that were created
// but never accepted (the provider was down, a crash). Manual payouts wait for
// an administrator and are left alone.
func (s *CreatorService) resubmitPending(ctx context.Context) error {
	provider := s.program(ctx).PayoutProvider
	if provider == PayoutProviderManual || !s.providerAvailable(provider) {
		return nil
	}
	ps, err := s.d.Repo.OpenPayouts(ctx, provider, []string{domain.PayoutPending}, s.d.Clock.Now().Add(-payoutResubmitAfter), payoutRefreshBatch)
	if err != nil {
		return err
	}
	for _, p := range ps {
		s.submitPayout(ctx, p, payoutKnown{})
	}
	return nil
}

// refreshSubmitted polls the provider for payouts it owes an answer for.
func (s *CreatorService) refreshSubmitted(ctx context.Context) error {
	prov, ok := s.provider(PayoutProviderMercury)
	if !ok || !prov.Available() {
		return nil
	}
	ps, err := s.d.Repo.OpenPayouts(ctx, PayoutProviderMercury, []string{domain.PayoutSubmitted}, s.d.Clock.Now().Add(-payoutResubmitAfter), payoutRefreshBatch)
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range ps {
		st, err := prov.Refresh(ctx, p.ProviderRef)
		if err != nil {
			errs = append(errs, fmt.Errorf("payout %s: %w", p.ID, err))
			continue
		}
		s.applyStatus(ctx, p.ID, st, "refresh", nil)
	}
	return joinErrors(errs)
}

// ---------------------------------------------------------------------------
// Monthly reports
// ---------------------------------------------------------------------------

// sendMonthlyReports e-mails each active creator last month's numbers and what
// happened to their balance in this run.
func (s *CreatorService) sendMonthlyReports(ctx context.Context, now time.Time, period string, outcome map[uuid.UUID]string, program CreatorProgram) error {
	if !program.Emails.MonthlyReport {
		return nil
	}
	n := now.In(italyZone)
	to := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, italyZone)
	from := to.AddDate(0, -1, 0)
	cur := s.currency()
	after := uuid.Nil
	for {
		creators, err := s.d.Repo.ReportCreators(ctx, after, payoutPage)
		if err != nil {
			return err
		}
		if len(creators) == 0 {
			return nil
		}
		after = creators[len(creators)-1].ID
		ids := make([]uuid.UUID, len(creators))
		for i, c := range creators {
			ids[i] = c.ID
		}
		rows, err := s.d.Repo.ReportRows(ctx, ids, from, to)
		if err != nil {
			return err
		}
		paid, err := s.d.Repo.PayoutsOfPeriod(ctx, period, ids)
		if err != nil {
			return err
		}
		for _, c := range creators {
			row := rows[c.ID]
			status := outcome[c.ID]
			if row == (repository.ReportRow{}) && status == "" {
				continue
			}
			data := map[string]any{"year": from.Year(), "month": int(from.Month()), "clicks": row.Clicks, "signups": row.Signups, "paying": row.Paying,
				"earned": formatWholeMoney(row.EarnedCents, cur), "earned_cents": row.EarnedCents, "payout_status": status}
			if p, ok := paid[c.ID]; ok {
				data["payout_amount"] = formatWholeMoney(p.AmountCents, p.Currency)
			}
			s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorMonthlyReport, Data: data, Link: creatorPortalLink}, *c.UserID)
		}
		if len(creators) < payoutPage {
			return nil
		}
	}
}
