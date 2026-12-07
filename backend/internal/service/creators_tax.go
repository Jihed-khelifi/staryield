package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"github.com/Jihed-khelifi/staryield/backend/internal/storage"
)

// Tax forms (docs/creator-program.md §5, §11). The bytes are sealed with the
// Sealer before they reach the private bucket (AD = the storage key), the
// bucket holds `creator-tax-forms/<creator>/<random>`, and creators.tax_status
// is written by writeTax only: every change to a form goes through it.

const (
	// TaxFormMaxBytes is the largest tax form file.
	TaxFormMaxBytes = 10 << 20
	// taxFormsPerDay bounds uploads per creator (a rejected form is replaced, not spammed).
	taxFormsPerDay = 5
	// taxRetentionYears keeps tax forms after the program ends.
	taxRetentionYears = 7
	taxRemindBatch    = 200
	taxReminderCool   = 24 * time.Hour
)

// taxReminderDays are the days of the month (Italy time) reminders are sent.
var taxReminderDays = []int{20, 28}

// Tax form kinds.
const (
	TaxKindW9    = "w9"
	TaxKindW8BEN = "w8ben"
)

// Tax form review outcomes.
const (
	TaxReviewApproved = "approved"
	TaxReviewRejected = "rejected"
)

var taxFileTypes = map[string]bool{"application/pdf": true, "image/jpeg": true, "image/png": true}

// requiredTaxKind is the form a creator owes: W-9 for the US (or before bank
// details are known), W-8BEN otherwise.
func requiredTaxKind(a *domain.CreatorPayoutAccount) string {
	if a != nil && a.Country != "US" {
		return TaxKindW8BEN
	}
	return TaxKindW9
}

// writeTax is the one writer of creators.tax_status and tax_kind.
func (s *CreatorService) writeTax(ctx context.Context, id uuid.UUID, status domain.CreatorTaxStatus, kind string) error {
	return s.d.Repo.UpdateCreator(ctx, id, map[string]any{"tax_status": status, "tax_kind": kind})
}

// taxStateOf derives the status from the forms (newest first): an approved
// newest form is approved, a pending one submitted; an external status stays
// unless a form replaces it.
func taxStateOf(forms []domain.CreatorTaxForm, current domain.CreatorTaxStatus) (domain.CreatorTaxStatus, string) {
	if len(forms) == 0 {
		return current, ""
	}
	f := forms[0]
	switch f.Status {
	case domain.TaxFormApproved:
		return domain.TaxApproved, f.Kind
	case domain.TaxFormSubmitted:
		return domain.TaxSubmitted, f.Kind
	}
	if current == domain.TaxExternal {
		return domain.TaxExternal, ""
	}
	return domain.TaxRejected, f.Kind
}

// checkTaxFormCap refuses an upload past taxFormsPerDay in the last 24 hours.
func (s *CreatorService) checkTaxFormCap(ctx context.Context, creatorID uuid.UUID, now time.Time) error {
	n, err := s.d.Repo.CountTaxFormsSince(ctx, creatorID, now.Add(-24*time.Hour))
	if err != nil {
		return apperror.Internal(err)
	}
	if n >= taxFormsPerDay {
		return apperror.RateLimited(time.Hour)
	}
	return nil
}

// UploadTaxForm answers POST /me/creator/tax-form.
func (s *CreatorService) UploadTaxForm(ctx context.Context, userID uuid.UUID, kind string, data []byte) (*PortalTax, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	if c.Status != domain.CreatorActive && c.Status != domain.CreatorPaused {
		return nil, apperror.InvalidState("Your partner account is not active.")
	}
	account, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	required := requiredTaxKind(account)
	if kind == "" {
		kind = required
	}
	if kind != required {
		return nil, apperror.Validation(map[string]string{"kind": "Upload the form that matches your bank's country: W-9 for the United States, W-8BEN elsewhere."})
	}
	if len(data) == 0 {
		return nil, apperror.Validation(map[string]string{"file": "Choose a file to upload."})
	}
	if len(data) > TaxFormMaxBytes {
		return nil, apperror.PayloadTooLarge("Choose a file smaller than 10 MB.")
	}
	contentType := http.DetectContentType(data)
	if !taxFileTypes[contentType] {
		return nil, apperror.UnsupportedMedia("Upload a PDF, JPEG or PNG file.")
	}
	now := s.d.Clock.Now()
	// A cheap early refusal, before the file is sealed and stored; the
	// authoritative check is the one inside the transaction below.
	if err := s.checkTaxFormCap(ctx, c.ID, now); err != nil {
		return nil, err
	}
	if s.d.Sealer == nil || s.d.Files == nil {
		return nil, apperror.Unavailable(errors.New("creators: tax form storage is not configured"))
	}
	random, err := security.RandomToken(16)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	key := "creator-tax-forms/" + c.ID.String() + "/" + random
	sealed, err := s.d.Sealer.Seal(string(data), key)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if _, err := s.d.Files.Put(ctx, key, "application/octet-stream", []byte(sealed), "private, no-store"); err != nil {
		if errors.Is(err, storage.ErrDisabled) {
			return nil, apperror.Unavailable(err)
		}
		return nil, apperror.Internal(err)
	}
	sum := sha256.Sum256(data)
	form := &domain.CreatorTaxForm{ID: domain.NewID(), CreatorID: c.ID, Kind: kind, StorageKey: key, ContentType: contentType, Bytes: len(data),
		SHA256: hex.EncodeToString(sum[:]), Status: domain.TaxFormSubmitted, CreatedAt: now, UpdatedAt: now}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		// The creator's row is locked, so concurrent uploads cannot all pass the count.
		if _, err := s.d.Repo.CreatorByIDForUpdate(ctx, c.ID); err != nil {
			return err
		}
		if err := s.checkTaxFormCap(ctx, c.ID, now); err != nil {
			return err
		}
		if err := s.d.Repo.InsertTaxForm(ctx, form); err != nil {
			return err
		}
		return s.writeTax(ctx, c.ID, domain.TaxSubmitted, kind)
	})
	if err != nil {
		// The blob was stored before the row: do not leave it orphaned (best effort).
		if derr := s.d.Files.Delete(context.WithoutCancel(ctx), key); derr != nil && !errors.Is(derr, storage.ErrNotFound) {
			warnErr(ctx, "creators: delete the tax form blob of a failed upload", derr)
		}
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.tax_form_submitted", c.ID, map[string]any{"kind": kind, "form_id": form.ID, "bytes": form.Bytes})
	s.publishUpdated(ctx, c.UserID, "tax")
	forms, err := s.d.Repo.TaxFormsOf(ctx, c.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	c.TaxStatus, c.TaxKind = domain.TaxSubmitted, kind
	pv := s.preview(ctx, c, account, 0, false)
	t := s.portalTax(c, account, forms, pv)
	return &t, nil
}

// TaxFormFile is a decrypted tax form for the admin.
type TaxFormFile struct {
	Data        []byte
	ContentType string
	Filename    string
}

// TaxFormFileForAdmin answers GET /admin/creators/:id/tax-forms/:formId/file:
// with a reason; every view is audited.
func (s *CreatorService) TaxFormFileForAdmin(ctx context.Context, creatorID, formID uuid.UUID, reason string) (*TaxFormFile, error) {
	reason, err := validReason(reason, creatorAdjustReasonMax)
	if err != nil {
		return nil, err
	}
	f, err := s.d.Repo.TaxFormByID(ctx, formID)
	if err != nil || f.CreatorID != creatorID {
		return nil, apperror.NotFound("Tax form")
	}
	if s.d.Sealer == nil || s.d.Files == nil {
		return nil, apperror.Unavailable(errors.New("creators: tax form storage is not configured"))
	}
	// The view is audited first: when the audit row cannot be written nothing is read, decrypted or returned.
	if err := s.recordStrict(ctx, "creator.tax_form_viewed", creatorID, map[string]any{"form_id": formID, "reason": reason}); err != nil {
		return nil, err
	}
	body, _, err := s.d.Files.Get(ctx, f.StorageKey, int64(f.Bytes)*2+4096)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, apperror.NotFound("Tax form file")
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	plain, err := s.d.Sealer.Open(string(body), f.StorageKey)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ext := map[string]string{"application/pdf": ".pdf", "image/jpeg": ".jpg", "image/png": ".png"}[f.ContentType]
	return &TaxFormFile{Data: []byte(plain), ContentType: f.ContentType, Filename: f.Kind + "-" + f.ID.String()[:8] + ext}, nil
}

// TaxReview is the body of POST /admin/creators/:id/tax-forms/:formId/review.
type TaxReview struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// ReviewTaxForm approves or rejects a submitted form (a rejection needs a
// reason the creator reads in the e-mail).
func (s *CreatorService) ReviewTaxForm(ctx context.Context, creatorID, formID uuid.UUID, in TaxReview) (*AdminCreator, error) {
	if in.Status != TaxReviewApproved && in.Status != TaxReviewRejected {
		return nil, apperror.Validation(map[string]string{"status": "Choose approved or rejected."})
	}
	reason := CleanLine(in.Reason)
	if in.Status == TaxReviewRejected {
		var err error
		if reason, err = validReason(in.Reason, creatorReasonMax+100); err != nil {
			return nil, err
		}
	}
	now := s.d.Clock.Now()
	var c *domain.Creator
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if c, err = s.d.Repo.CreatorByIDForUpdate(ctx, creatorID); err != nil {
			return err
		}
		f, err := s.d.Repo.TaxFormForUpdate(ctx, formID)
		if err != nil || f.CreatorID != creatorID {
			return repository.ErrNotFound
		}
		if f.Status != domain.TaxFormSubmitted {
			return apperror.InvalidState("This form was already reviewed.")
		}
		fields := map[string]any{"status": in.Status, "reviewed_by": actor(ctx), "reviewed_at": now, "reject_reason": ""}
		if in.Status == TaxReviewRejected {
			fields["reject_reason"] = reason
		}
		if err := s.d.Repo.UpdateTaxForm(ctx, formID, fields); err != nil {
			return err
		}
		forms, err := s.d.Repo.TaxFormsOf(ctx, creatorID)
		if err != nil {
			return err
		}
		for i := range forms {
			if forms[i].ID == formID {
				forms[i].Status = in.Status
			}
		}
		status, kind := taxStateOf(forms, c.TaxStatus)
		return s.writeTax(ctx, creatorID, status, kind)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Tax form")
	}
	s.record(ctx, "creator.tax_form_reviewed", creatorID, map[string]any{"form_id": formID, "status": in.Status, "reason": reason})
	s.publishUpdated(ctx, c.UserID, "tax")
	if in.Status == TaxReviewRejected && c.UserID != nil {
		s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorTaxRejected, Data: map[string]any{"reason": reason}, Link: creatorPortalLink}, *c.UserID)
	}
	return s.Detail(ctx, creatorID)
}

// TaxStatusInput is PUT /admin/creators/:id/tax-status.
type TaxStatusInput struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// SetTaxStatus marks the tax form as collected outside the portal (external,
// for example a W-9 through Mercury) or resets it (missing).
func (s *CreatorService) SetTaxStatus(ctx context.Context, id uuid.UUID, in TaxStatusInput) (*AdminCreator, error) {
	note, err := validReason(in.Note, creatorAdjustReasonMax)
	if err != nil {
		return nil, apperror.Validation(map[string]string{"note": "Give a note of 3 to 300 characters."})
	}
	var status domain.CreatorTaxStatus
	switch in.Status {
	case "external":
		status = domain.TaxExternal
	case "missing":
		status = domain.TaxMissing
	default:
		return nil, apperror.Validation(map[string]string{"status": "Choose external or missing."})
	}
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.writeTax(ctx, id, status, ""); err != nil {
		return nil, apperror.Internal(err)
	}
	s.record(ctx, "creator.tax_status_set", id, map[string]any{"status": in.Status, "note": note, "before": c.TaxStatus})
	s.publishUpdated(ctx, c.UserID, "tax")
	return s.Detail(ctx, id)
}

// taxReminderToday reports whether now (Italy time) is a reminder day and
// returns the start of that day.
func taxReminderToday(now time.Time) (time.Time, bool) {
	n := now.In(italyZone)
	for _, d := range taxReminderDays {
		if n.Day() == d {
			return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, italyZone), true
		}
	}
	return time.Time{}, false
}

// SendTaxReminders is a maintenance step: on the 20th and 28th (Italy time)
// e-mail the active creators with an approved balance and no usable tax form,
// once per creator per day (the claim marks them in the same statement).
func (s *CreatorService) SendTaxReminders(ctx context.Context) error {
	now := s.d.Clock.Now()
	dayStart, ok := taxReminderToday(now)
	if !ok || !s.program(ctx).Emails.TaxReminder {
		return nil
	}
	for batch := 0; batch < creatorMaxBatches; batch++ {
		targets, err := s.d.Repo.ClaimTaxReminders(ctx, dayStart, now, taxRemindBatch)
		if err != nil {
			return err
		}
		for _, t := range targets {
			s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorTaxReminder, Data: map[string]any{}, Link: creatorPortalLink}, t.UserID)
			s.publishUpdated(ctx, &t.UserID, "tax")
		}
		if len(targets) < taxRemindBatch {
			break
		}
	}
	return nil
}

// RemindTax answers POST /admin/creators/:id/tax-reminder (429 within 24 h).
func (s *CreatorService) RemindTax(ctx context.Context, id uuid.UUID) (*AdminCreator, error) {
	c, err := s.creator(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.UserID == nil || c.Status == domain.CreatorEnded || c.TaxStatus == domain.TaxApproved || c.TaxStatus == domain.TaxExternal {
		return nil, apperror.InvalidState("This creator does not need a tax reminder.")
	}
	now := s.d.Clock.Now()
	if c.TaxRemindedAt != nil && now.Sub(*c.TaxRemindedAt) < taxReminderCool {
		return nil, apperror.RateLimited(c.TaxRemindedAt.Add(taxReminderCool).Sub(now))
	}
	if err := s.d.Repo.MarkReminded(ctx, id, now); err != nil {
		return nil, apperror.Internal(err)
	}
	s.d.Notifier.Notify(ctx, NotificationSpec{Kind: NotifyCreatorTaxReminder, Data: map[string]any{}, Link: creatorPortalLink}, *c.UserID)
	s.record(ctx, "creator.tax_reminder_sent", id, map[string]any{"manual": true})
	return s.Detail(ctx, id)
}

// PurgeExpiredTaxForms is a maintenance step: tax forms are kept 7 years
// after the program ended (US 1099 / W-8BEN retention), then deleted.
func (s *CreatorService) PurgeExpiredTaxForms(ctx context.Context) error {
	cutoff := s.d.Clock.Now().AddDate(-taxRetentionYears, 0, 0)
	forms, err := s.d.Repo.ExpiredTaxForms(ctx, cutoff, 200)
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range forms {
		if err := s.deleteTaxForm(ctx, f); err != nil {
			errs = append(errs, err)
		}
	}
	return joinErrors(errs)
}

// deleteTaxForm removes the file, then the row.
func (s *CreatorService) deleteTaxForm(ctx context.Context, f domain.CreatorTaxForm) error {
	if s.d.Files != nil {
		if err := s.d.Files.Delete(ctx, f.StorageKey); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return err
		}
	}
	return s.d.Repo.DeleteTaxForm(ctx, f.ID)
}

// eraseTaxForms deletes a creator's tax forms at account erasure unless the
// creator was ever paid: those forms are accounting records kept until the
// retention period ends (PurgeExpiredTaxForms).
func (s *CreatorService) eraseTaxForms(ctx context.Context, creatorID uuid.UUID) error {
	paid, err := s.d.Repo.HasPaidPayout(ctx, creatorID)
	if err != nil || paid {
		return err
	}
	forms, err := s.d.Repo.AllTaxFormsOf(ctx, creatorID)
	if err != nil {
		return err
	}
	for _, f := range forms {
		if err := s.deleteTaxForm(ctx, f); err != nil {
			return err
		}
	}
	return nil
}
