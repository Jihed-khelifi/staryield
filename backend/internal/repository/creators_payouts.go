package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// Phase 2 of the creator program: payout accounts, tax forms, payouts and the
// monthly run, fraud checks, tax reminders and reports. Every query that runs
// for many creators is set-based (one statement per page of creators).

// Duplicate errors of payouts.
var (
	// ErrPayoutKeyReplay: the idempotency key already made a payout.
	ErrPayoutKeyReplay = fmt.Errorf("%w: payout idempotency key", ErrDuplicate)
	// ErrPayoutPeriodTaken: the creator already has the scheduled payout of the period.
	ErrPayoutPeriodTaken = fmt.Errorf("%w: scheduled payout of the period", ErrDuplicate)
)

// PayableBalance is a creator's approved, unpaid balance.
type PayableBalance struct {
	CreatorID uuid.UUID
	Cents     int64
}

// PayableLine is one approved, unpaid ledger line.
type PayableLine struct {
	ID          uuid.UUID
	CreatorID   uuid.UUID
	AmountCents int64
}

// PayoutFilter selects payouts for a list.
type PayoutFilter struct {
	CreatorID *uuid.UUID
	Status    string
	Cursor    *Cursor
	Limit     int
}

// ReportRow is one creator's month for the monthly report e-mail.
type ReportRow struct {
	Clicks, Signups, Paying, EarnedCents int64
}

// FarmingRow is one sign-up of a group that looks like free-minute farming.
type FarmingRow struct {
	CreatorID  uuid.UUID
	Kind       string // ip | browser
	Key        string
	CustomerID uuid.UUID
}

// CodeLeakRow is a sign-up through a code that came from a coupon site.
type CodeLeakRow struct {
	CreatorID  uuid.UUID
	CodeID     uuid.UUID
	Code       string
	Host       string
	CustomerID uuid.UUID
}

// SpikeRow is a creator's month of attributed payments and what was taken back.
type SpikeRow struct {
	CreatorID     uuid.UUID
	GrossCents    int64
	ReversedCents int64
	Reversed      int64
	Payments      int64
}

// ReminderTarget is a creator a tax reminder was claimed for.
type ReminderTarget struct {
	ID     uuid.UUID
	UserID uuid.UUID
}

// ExpiredBooking is a booking the expiry job marked missed.
type ExpiredBooking struct {
	ID        uuid.UUID
	CreatorID uuid.UUID
}

// CreatorPayoutRepository covers the second phase of the creator program.
type CreatorPayoutRepository interface {
	UpsertPayoutAccount(ctx context.Context, a *domain.CreatorPayoutAccount) error
	SetProviderRecipient(ctx context.Context, creatorID uuid.UUID, recipientID string) error
	// CreatorsByIDs returns creators keyed by id (one query).
	CreatorsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.Creator, error)
	// PayoutAccountsOf returns the payout accounts of creators keyed by creator id (one query).
	PayoutAccountsOf(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.CreatorPayoutAccount, error)
	// HasPaidPayout reports whether any payout of the creator was paid.
	HasPaidPayout(ctx context.Context, creatorID uuid.UUID) (bool, error)

	InsertTaxForm(ctx context.Context, f *domain.CreatorTaxForm) error
	TaxFormByID(ctx context.Context, id uuid.UUID) (*domain.CreatorTaxForm, error)
	TaxFormForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorTaxForm, error)
	UpdateTaxForm(ctx context.Context, id uuid.UUID, fields map[string]any) error
	CountTaxFormsSince(ctx context.Context, creatorID uuid.UUID, since time.Time) (int64, error)
	// TaxFormsOfCreator lists every form (retention and erasure).
	AllTaxFormsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTaxForm, error)
	// ExpiredTaxForms lists forms of creators that left the program before cutoff.
	ExpiredTaxForms(ctx context.Context, cutoff time.Time, limit int) ([]domain.CreatorTaxForm, error)
	DeleteTaxForm(ctx context.Context, id uuid.UUID) error

	PayoutByID(ctx context.Context, id uuid.UUID) (*domain.CreatorPayout, error)
	PayoutForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorPayout, error)
	PayoutByKey(ctx context.Context, creatorID uuid.UUID, key string) (*domain.CreatorPayout, error)
	InsertPayouts(ctx context.Context, ps []domain.CreatorPayout) error
	UpdatePayout(ctx context.Context, id uuid.UUID, fields map[string]any) error
	ListPayouts(ctx context.Context, f PayoutFilter) ([]domain.CreatorPayout, error)
	// PayoutsByID returns payouts keyed by id (one query).
	PayoutsByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.CreatorPayout, error)
	// PayoutsOfPeriod returns the creators' scheduled payouts of a period.
	PayoutsOfPeriod(ctx context.Context, period string, creatorIDs []uuid.UUID) (map[uuid.UUID]domain.CreatorPayout, error)
	// OpenPayouts lists payouts the provider still owes an answer for (or that
	// were never sent), least recently touched first.
	OpenPayouts(ctx context.Context, provider string, statuses []string, olderThan time.Time, limit int) ([]domain.CreatorPayout, error)

	// PayableBalances lists creators with an approved, unpaid positive
	// balance after afterID (keyset on the creator id).
	PayableBalances(ctx context.Context, afterID uuid.UUID, limit int) ([]PayableBalance, error)
	// LockPayableLines locks the approved, unpaid lines of the creators.
	LockPayableLines(ctx context.Context, creatorIDs []uuid.UUID) ([]PayableLine, error)
	// LinkLines points lines at payouts (line id -> payout id), in one statement per chunk.
	LinkLines(ctx context.Context, links map[uuid.UUID]uuid.UUID) error
	ReleaseLines(ctx context.Context, payoutID uuid.UUID) error
	MarkLinesPaid(ctx context.Context, payoutID uuid.UUID, at time.Time) error
	// PayoutOfLines returns the payouts the lines belong to (batch).
	LinePayouts(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)

	// ClaimPayoutRun inserts the run of a period (under an advisory lock) and
	// reports whether the caller owns it now: a new run, or one that never
	// finished and was left for longer than staleAfter.
	ClaimPayoutRun(ctx context.Context, period string, now time.Time, staleAfter time.Duration) (bool, error)
	FinishPayoutRun(ctx context.Context, period string, finishedAt time.Time, payouts, held int, totalCents int64) error
	PayoutRun(ctx context.Context, period string) (*domain.CreatorPayoutRun, error)

	// ReportCreators lists active and paused creators with an account after afterID.
	ReportCreators(ctx context.Context, afterID uuid.UUID, limit int) ([]domain.Creator, error)
	// ReportRows computes the clicks, sign-ups, paying customers and earnings of
	// each creator for [from, to) in four grouped queries.
	ReportRows(ctx context.Context, creatorIDs []uuid.UUID, from, to time.Time) (map[uuid.UUID]ReportRow, error)

	// ClaimTaxReminders marks up to limit creators reminded (active, positive
	// approved balance, no approved/external/submitted tax form, not reminded
	// since dayStart) and returns them.
	ClaimTaxReminders(ctx context.Context, dayStart, now time.Time, limit int) ([]ReminderTarget, error)
	// MarkReminded sets tax_reminded_at (manual reminder).
	MarkReminded(ctx context.Context, creatorID uuid.UUID, at time.Time) error

	FarmingRows(ctx context.Context, since time.Time, threshold int) ([]FarmingRow, error)
	MarkSuspect(ctx context.Context, customerIDs []uuid.UUID) error
	CodeLeakRows(ctx context.Context, since time.Time, hosts []string) ([]CodeLeakRow, error)
	// RefundActiveCreators lists creators with a reversal or adjustment line since a time.
	RefundActiveCreators(ctx context.Context, since time.Time) ([]uuid.UUID, error)
	// RefundSpikeRows computes a month's attributed gross and what was taken back, per creator.
	RefundSpikeRows(ctx context.Context, creatorIDs []uuid.UUID, from, to time.Time) ([]SpikeRow, error)
	FlagByKey(ctx context.Context, key string) (*domain.CreatorFlag, error)

	// Bookings.
	InsertBooking(ctx context.Context, b *domain.CreatorBooking) error
	BookingByID(ctx context.Context, id uuid.UUID) (*domain.CreatorBooking, error)
	BookingForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorBooking, error)
	BookingByKey(ctx context.Context, creatorID uuid.UUID, key string) (*domain.CreatorBooking, error)
	UpdateBooking(ctx context.Context, id uuid.UUID, fields map[string]any) error
	BookingsOfCreator(ctx context.Context, creatorID uuid.UUID, limit int) ([]domain.CreatorBooking, error)
	// BookedBetween lists the booked bookings of the advisors starting in [from, to).
	BookedBetween(ctx context.Context, creatorID uuid.UUID, psychicIDs []uuid.UUID, from, to time.Time) ([]domain.CreatorBooking, error)
	// BookingOverlaps reports whether the advisor or the creator has a booked
	// reading overlapping [start, end), after taking the advisor's booking lock.
	BookingOverlaps(ctx context.Context, psychicID, creatorID uuid.UUID, start, end time.Time) (advisor, creator bool, err error)
	// ReservedMinutes is the duration of the creator's booked readings that are still to come or running.
	ReservedMinutes(ctx context.Context, creatorID uuid.UUID) (int, error)
	// NextBooking returns the creator's next booked reading.
	NextBooking(ctx context.Context, creatorID uuid.UUID, after time.Time) (*domain.CreatorBooking, error)
	ExpireBookings(ctx context.Context, cutoff time.Time, limit int) ([]ExpiredBooking, error)
	// BookingAttempts lists the chat sessions requested for a booking (id,
	// status and minutes only), oldest first.
	BookingAttempts(ctx context.Context, bookingID uuid.UUID) ([]domain.Session, error)
	// SpendPartnerMinute counts one started minute (false when none is left).
	SpendPartnerMinute(ctx context.Context, creatorID uuid.UUID) (bool, error)
	// SessionByID returns a chat session.
	SessionByID(ctx context.Context, id uuid.UUID) (*domain.Session, error)
}

// UpsertPayoutAccount implements CreatorPayoutRepository.
func (r *GormCreatorRepository) UpsertPayoutAccount(ctx context.Context, a *domain.CreatorPayoutAccount) error {
	return r.conn(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "creator_id"}}, DoUpdates: clause.AssignmentColumns([]string{
		"country", "currency", "method", "details_enc", "hint", "provider_recipient_id", "verified_at", "details_changed_at"})}).Create(a).Error
}

// SetProviderRecipient implements CreatorPayoutRepository.
func (r *GormCreatorRepository) SetProviderRecipient(ctx context.Context, creatorID uuid.UUID, recipientID string) error {
	res := r.conn(ctx).Model(&domain.CreatorPayoutAccount{}).Where("creator_id = ?", creatorID).Update("provider_recipient_id", recipientID)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}
	return res.Error
}

// CreatorsByIDs implements CreatorPayoutRepository.
func (r *GormCreatorRepository) CreatorsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.Creator, error) {
	out := map[uuid.UUID]domain.Creator{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.Creator
	if err := r.conn(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, c := range rows {
		out[c.ID] = c
	}
	return out, nil
}

// PayoutAccountsOf implements CreatorPayoutRepository.
func (r *GormCreatorRepository) PayoutAccountsOf(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.CreatorPayoutAccount, error) {
	out := map[uuid.UUID]domain.CreatorPayoutAccount{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.CreatorPayoutAccount
	if err := r.conn(ctx).Where("creator_id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, a := range rows {
		out[a.CreatorID] = a
	}
	return out, nil
}

// HasPaidPayout implements CreatorPayoutRepository (creator_payouts_creator_idx).
func (r *GormCreatorRepository) HasPaidPayout(ctx context.Context, creatorID uuid.UUID) (bool, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.CreatorPayout{}).Where("creator_id = ? AND status = 'paid'", creatorID).Limit(1).Count(&n).Error
	return n > 0, err
}

// InsertTaxForm implements CreatorPayoutRepository.
func (r *GormCreatorRepository) InsertTaxForm(ctx context.Context, f *domain.CreatorTaxForm) error {
	return r.conn(ctx).Create(f).Error
}

// TaxFormByID implements CreatorPayoutRepository.
func (r *GormCreatorRepository) TaxFormByID(ctx context.Context, id uuid.UUID) (*domain.CreatorTaxForm, error) {
	var f domain.CreatorTaxForm
	if err := r.conn(ctx).First(&f, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &f, nil
}

// TaxFormForUpdate implements CreatorPayoutRepository.
func (r *GormCreatorRepository) TaxFormForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorTaxForm, error) {
	var f domain.CreatorTaxForm
	if err := r.conn(ctx).Clauses(forUpdate).First(&f, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &f, nil
}

// UpdateTaxForm implements CreatorPayoutRepository.
func (r *GormCreatorRepository) UpdateTaxForm(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	return r.conn(ctx).Model(&domain.CreatorTaxForm{}).Where("id = ?", id).Updates(fields).Error
}

// CountTaxFormsSince implements CreatorPayoutRepository (creator_tax_forms_creator_idx).
func (r *GormCreatorRepository) CountTaxFormsSince(ctx context.Context, creatorID uuid.UUID, since time.Time) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.CreatorTaxForm{}).Where("creator_id = ? AND created_at >= ?", creatorID, since).Count(&n).Error
	return n, err
}

// AllTaxFormsOf implements CreatorPayoutRepository.
func (r *GormCreatorRepository) AllTaxFormsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTaxForm, error) {
	var out []domain.CreatorTaxForm
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("created_at DESC").Find(&out).Error
	return out, err
}

// ExpiredTaxForms implements CreatorPayoutRepository: forms of creators whose
// program ended before cutoff (7-year retention).
func (r *GormCreatorRepository) ExpiredTaxForms(ctx context.Context, cutoff time.Time, limit int) ([]domain.CreatorTaxForm, error) {
	var out []domain.CreatorTaxForm
	err := r.conn(ctx).Raw(`SELECT f.* FROM creator_tax_forms f JOIN creators c ON c.id = f.creator_id
		WHERE c.status = 'ended' AND c.ended_at < ? ORDER BY f.created_at LIMIT ?`, cutoff, clampLimit(limit, 100, 500)).Scan(&out).Error
	return out, err
}

// DeleteTaxForm implements CreatorPayoutRepository.
func (r *GormCreatorRepository) DeleteTaxForm(ctx context.Context, id uuid.UUID) error {
	return r.conn(ctx).Delete(&domain.CreatorTaxForm{}, "id = ?", id).Error
}

// PayoutByID implements CreatorPayoutRepository.
func (r *GormCreatorRepository) PayoutByID(ctx context.Context, id uuid.UUID) (*domain.CreatorPayout, error) {
	var p domain.CreatorPayout
	if err := r.conn(ctx).First(&p, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &p, nil
}

// PayoutForUpdate implements CreatorPayoutRepository.
func (r *GormCreatorRepository) PayoutForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorPayout, error) {
	var p domain.CreatorPayout
	if err := r.conn(ctx).Clauses(forUpdate).First(&p, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &p, nil
}

// PayoutByKey implements CreatorPayoutRepository (creator_payouts_idempotency_key).
func (r *GormCreatorRepository) PayoutByKey(ctx context.Context, creatorID uuid.UUID, key string) (*domain.CreatorPayout, error) {
	var p domain.CreatorPayout
	if err := r.conn(ctx).First(&p, "creator_id = ? AND idempotency_key = ?", creatorID, key).Error; err != nil {
		return nil, notFound(err)
	}
	return &p, nil
}

// InsertPayouts implements CreatorPayoutRepository.
func (r *GormCreatorRepository) InsertPayouts(ctx context.Context, ps []domain.CreatorPayout) error {
	if len(ps) == 0 {
		return nil
	}
	err := r.conn(ctx).CreateInBatches(&ps, 200).Error
	switch {
	case err == nil:
		return nil
	case isUnique(err, "creator_payouts_idempotency_key"):
		return ErrPayoutKeyReplay
	case isUnique(err, "creator_payouts_period_key"):
		return ErrPayoutPeriodTaken
	}
	return err
}

// UpdatePayout implements CreatorPayoutRepository.
func (r *GormCreatorRepository) UpdatePayout(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	return r.conn(ctx).Model(&domain.CreatorPayout{}).Where("id = ?", id).Updates(fields).Error
}

// ListPayouts implements CreatorPayoutRepository (creator_payouts_creator_idx, creator_payouts_status_idx).
func (r *GormCreatorRepository) ListPayouts(ctx context.Context, f PayoutFilter) ([]domain.CreatorPayout, error) {
	q := r.conn(ctx).Model(&domain.CreatorPayout{})
	if f.CreatorID != nil {
		q = q.Where("creator_id = ?", *f.CreatorID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	q = applyCursor(q, f.Cursor, "created_at", "id")
	var out []domain.CreatorPayout
	err := q.Order("created_at DESC, id DESC").Limit(clampLimit(f.Limit, 50, 100)).Find(&out).Error
	return out, err
}

// PayoutsByID implements CreatorPayoutRepository.
func (r *GormCreatorRepository) PayoutsByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.CreatorPayout, error) {
	out := map[uuid.UUID]domain.CreatorPayout{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.CreatorPayout
	if err := r.conn(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, p := range rows {
		out[p.ID] = p
	}
	return out, nil
}

// PayoutsOfPeriod implements CreatorPayoutRepository (creator_payouts_period_key).
func (r *GormCreatorRepository) PayoutsOfPeriod(ctx context.Context, period string, creatorIDs []uuid.UUID) (map[uuid.UUID]domain.CreatorPayout, error) {
	out := map[uuid.UUID]domain.CreatorPayout{}
	if len(creatorIDs) == 0 {
		return out, nil
	}
	var rows []domain.CreatorPayout
	if err := r.conn(ctx).Where("creator_id IN ? AND period = ? AND kind = 'scheduled' AND status <> 'cancelled'", creatorIDs, period).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, p := range rows {
		out[p.CreatorID] = p
	}
	return out, nil
}

// OpenPayouts implements CreatorPayoutRepository (creator_payouts_open_idx).
func (r *GormCreatorRepository) OpenPayouts(ctx context.Context, provider string, statuses []string, olderThan time.Time, limit int) ([]domain.CreatorPayout, error) {
	var out []domain.CreatorPayout
	err := r.conn(ctx).Where("status IN ? AND provider = ? AND updated_at < ?", statuses, provider, olderThan).
		Order("updated_at, id").Limit(clampLimit(limit, 100, 500)).Find(&out).Error
	return out, err
}

// PayableBalances implements CreatorPayoutRepository (creator_ledger_payable_idx).
func (r *GormCreatorRepository) PayableBalances(ctx context.Context, afterID uuid.UUID, limit int) ([]PayableBalance, error) {
	var out []PayableBalance
	err := r.conn(ctx).Raw(`SELECT creator_id, SUM(amount_cents) AS cents FROM creator_ledger
		WHERE status = 'approved' AND payout_id IS NULL AND creator_id > ?
		GROUP BY creator_id HAVING SUM(amount_cents) > 0 ORDER BY creator_id LIMIT ?`, afterID, clampLimit(limit, 200, 1000)).Scan(&out).Error
	return out, err
}

// LockPayableLines implements CreatorPayoutRepository.
func (r *GormCreatorRepository) LockPayableLines(ctx context.Context, creatorIDs []uuid.UUID) ([]PayableLine, error) {
	if len(creatorIDs) == 0 {
		return nil, nil
	}
	var out []PayableLine
	err := r.conn(ctx).Raw(`SELECT id, creator_id, amount_cents FROM creator_ledger
		WHERE creator_id IN ? AND status = 'approved' AND payout_id IS NULL ORDER BY id FOR UPDATE`, creatorIDs).Scan(&out).Error
	return out, err
}

// linkChunk bounds the rows of one LinkLines statement (two parameters each).
const linkChunk = 10000 // 20 000 parameters, below the protocol limit of 65 535

// LinkLines implements CreatorPayoutRepository.
func (r *GormCreatorRepository) LinkLines(ctx context.Context, links map[uuid.UUID]uuid.UUID) error {
	type pair struct{ line, payout uuid.UUID }
	pairs := make([]pair, 0, len(links))
	for line, payout := range links {
		pairs = append(pairs, pair{line, payout})
	}
	for start := 0; start < len(pairs); start += linkChunk {
		chunk := pairs[start:min(start+linkChunk, len(pairs))]
		args := make([]any, 0, len(chunk)*2)
		for _, p := range chunk {
			args = append(args, p.line, p.payout)
		}
		values := strings.TrimSuffix(strings.Repeat("(?::uuid, ?::uuid),", len(chunk)), ",")
		if err := r.conn(ctx).Exec(`UPDATE creator_ledger l SET payout_id = v.pid FROM (VALUES `+values+`) AS v(id, pid)
			WHERE l.id = v.id AND l.status = 'approved' AND l.payout_id IS NULL`, args...).Error; err != nil {
			return err
		}
	}
	return nil
}

// ReleaseLines implements CreatorPayoutRepository (creator_ledger_payout_idx).
func (r *GormCreatorRepository) ReleaseLines(ctx context.Context, payoutID uuid.UUID) error {
	return r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Where("payout_id = ? AND status = 'approved'", payoutID).Update("payout_id", nil).Error
}

// MarkLinesPaid implements CreatorPayoutRepository.
func (r *GormCreatorRepository) MarkLinesPaid(ctx context.Context, payoutID uuid.UUID, at time.Time) error {
	return r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Where("payout_id = ? AND status = 'approved'", payoutID).
		Updates(map[string]any{"status": domain.LinePaid, "paid_at": at}).Error
}

// LinePayouts implements CreatorPayoutRepository.
func (r *GormCreatorRepository) LinePayouts(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	out := map[uuid.UUID]uuid.UUID{}
	if len(lineIDs) == 0 {
		return out, nil
	}
	var rows []struct{ ID, PayoutID uuid.UUID }
	if err := r.conn(ctx).Raw(`SELECT id, payout_id FROM creator_ledger WHERE id IN ? AND payout_id IS NOT NULL`, lineIDs).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = row.PayoutID
	}
	return out, nil
}

// payoutRunLock is the advisory lock key serializing the claim of a run.
const payoutRunLock = 7_204_219_001

// ClaimPayoutRun implements CreatorPayoutRepository. The caller must be in a transaction.
func (r *GormCreatorRepository) ClaimPayoutRun(ctx context.Context, period string, now time.Time, staleAfter time.Duration) (bool, error) {
	db := r.conn(ctx)
	var locked bool
	if err := db.Raw(`SELECT pg_try_advisory_xact_lock(?)`, payoutRunLock).Scan(&locked).Error; err != nil || !locked {
		return false, err
	}
	res := db.Exec(`INSERT INTO creator_payout_runs (period, started_at) VALUES (?, ?) ON CONFLICT (period) DO UPDATE SET started_at = EXCLUDED.started_at
		WHERE creator_payout_runs.finished_at IS NULL AND creator_payout_runs.started_at < ?`, period, now, now.Add(-staleAfter))
	return res.RowsAffected == 1, res.Error
}

// FinishPayoutRun implements CreatorPayoutRepository.
func (r *GormCreatorRepository) FinishPayoutRun(ctx context.Context, period string, finishedAt time.Time, payouts, held int, totalCents int64) error {
	return r.conn(ctx).Model(&domain.CreatorPayoutRun{}).Where("period = ?", period).
		Updates(map[string]any{"finished_at": finishedAt, "payouts": payouts, "held": held, "total_cents": totalCents}).Error
}

// PayoutRun implements CreatorPayoutRepository.
func (r *GormCreatorRepository) PayoutRun(ctx context.Context, period string) (*domain.CreatorPayoutRun, error) {
	var run domain.CreatorPayoutRun
	if err := r.conn(ctx).First(&run, "period = ?", period).Error; err != nil {
		return nil, notFound(err)
	}
	return &run, nil
}

// ReportCreators implements CreatorPayoutRepository (creators primary key).
func (r *GormCreatorRepository) ReportCreators(ctx context.Context, afterID uuid.UUID, limit int) ([]domain.Creator, error) {
	var out []domain.Creator
	err := r.conn(ctx).Where("id > ? AND status IN ? AND user_id IS NOT NULL", afterID, []domain.CreatorStatus{domain.CreatorActive, domain.CreatorPaused}).
		Order("id").Limit(clampLimit(limit, 200, 1000)).Find(&out).Error
	return out, err
}

// ReportRows implements CreatorPayoutRepository.
func (r *GormCreatorRepository) ReportRows(ctx context.Context, ids []uuid.UUID, from, to time.Time) (map[uuid.UUID]ReportRow, error) {
	out := map[uuid.UUID]ReportRow{}
	if len(ids) == 0 {
		return out, nil
	}
	db := r.conn(ctx)
	type kv struct {
		CreatorID uuid.UUID
		N         int64
	}
	add := func(sql string, set func(*ReportRow, int64), args ...any) error {
		var rows []kv
		if err := db.Raw(sql, args...).Scan(&rows).Error; err != nil {
			return err
		}
		for _, k := range rows {
			row := out[k.CreatorID]
			set(&row, k.N)
			out[k.CreatorID] = row
		}
		return nil
	}
	if err := add(`SELECT s.creator_id, COUNT(*) AS n FROM link_clicks c JOIN short_links s ON s.id = c.link_id
		WHERE s.creator_id IN ? AND NOT c.is_bot AND c.created_at >= ? AND c.created_at < ? GROUP BY s.creator_id`,
		func(r *ReportRow, n int64) { r.Clicks = n }, ids, from, to); err != nil {
		return nil, err
	}
	if err := add(`SELECT creator_id, COUNT(*) AS n FROM creator_attributions WHERE creator_id IN ? AND NOT suspect AND attributed_at >= ? AND attributed_at < ?
		GROUP BY creator_id`, func(r *ReportRow, n int64) { r.Signups = n }, ids, from, to); err != nil {
		return nil, err
	}
	if err := add(`SELECT creator_id, COUNT(DISTINCT customer_id) AS n FROM creator_ledger WHERE creator_id IN ? AND type = 'commission' AND status <> 'reversed'
		AND customer_id IS NOT NULL AND created_at >= ? AND created_at < ? GROUP BY creator_id`,
		func(r *ReportRow, n int64) { r.Paying = n }, ids, from, to); err != nil {
		return nil, err
	}
	if err := add(`SELECT creator_id, COALESCE(SUM(amount_cents), 0) AS n FROM creator_ledger WHERE creator_id IN ? AND status <> 'reversed'
		AND created_at >= ? AND created_at < ? GROUP BY creator_id`, func(r *ReportRow, n int64) { r.EarnedCents = n }, ids, from, to); err != nil {
		return nil, err
	}
	return out, nil
}

// ClaimTaxReminders implements CreatorPayoutRepository.
func (r *GormCreatorRepository) ClaimTaxReminders(ctx context.Context, dayStart, now time.Time, limit int) ([]ReminderTarget, error) {
	var out []ReminderTarget
	err := r.conn(ctx).Raw(`UPDATE creators SET tax_reminded_at = ? WHERE id IN (
			SELECT c.id FROM creators c
			WHERE c.status = 'active' AND c.user_id IS NOT NULL AND c.tax_status IN ('missing', 'rejected')
			  AND (c.tax_reminded_at IS NULL OR c.tax_reminded_at < ?)
			  AND (SELECT COALESCE(SUM(l.amount_cents), 0) FROM creator_ledger l WHERE l.creator_id = c.id AND l.status = 'approved' AND l.payout_id IS NULL) > 0
			ORDER BY c.id LIMIT ? FOR UPDATE SKIP LOCKED)
		RETURNING id, user_id`, now, dayStart, clampLimit(limit, 200, 1000)).Scan(&out).Error
	return out, err
}

// MarkReminded implements CreatorPayoutRepository.
func (r *GormCreatorRepository) MarkReminded(ctx context.Context, creatorID uuid.UUID, at time.Time) error {
	return r.conn(ctx).Model(&domain.Creator{}).Where("id = ?", creatorID).Update("tax_reminded_at", at).Error
}

// FarmingRows implements CreatorPayoutRepository: sign-ups of the last day that
// used free minutes and never paid, in groups of at least threshold per creator
// and IP hash (or browser).
func (r *GormCreatorRepository) FarmingRows(ctx context.Context, since time.Time, threshold int) ([]FarmingRow, error) {
	var out []FarmingRow
	err := r.conn(ctx).Raw(`WITH cand AS (
			SELECT a.creator_id, a.customer_id, a.signup_ip_hash AS ip, a.anonymous_id AS anon FROM creator_attributions a
			WHERE a.attributed_at >= ?
			  AND EXISTS (SELECT 1 FROM chat_sessions s WHERE s.client_id = a.customer_id AND s.free_minutes_used > 0)
			  AND NOT EXISTS (SELECT 1 FROM credit_purchases p WHERE p.user_id = a.customer_id AND p.status = 'succeeded')),
		g AS (
			SELECT creator_id, 'ip' AS kind, ip AS key FROM cand WHERE ip <> '' GROUP BY creator_id, ip HAVING COUNT(*) >= ?
			UNION ALL
			SELECT creator_id, 'browser' AS kind, anon AS key FROM cand WHERE anon <> '' GROUP BY creator_id, anon HAVING COUNT(*) >= ?)
		SELECT g.creator_id, g.kind, g.key, c.customer_id FROM g
		JOIN cand c ON c.creator_id = g.creator_id AND ((g.kind = 'ip' AND c.ip = g.key) OR (g.kind = 'browser' AND c.anon = g.key))
		ORDER BY g.creator_id, g.kind, g.key`, since, threshold, threshold).Scan(&out).Error
	return out, err
}

// MarkSuspect implements CreatorPayoutRepository (the only column an attribution may change).
func (r *GormCreatorRepository) MarkSuspect(ctx context.Context, customerIDs []uuid.UUID) error {
	if len(customerIDs) == 0 {
		return nil
	}
	return r.conn(ctx).Model(&domain.CreatorAttribution{}).Where("customer_id IN ? AND NOT suspect", customerIDs).Update("suspect", true).Error
}

// CodeLeakRows implements CreatorPayoutRepository.
func (r *GormCreatorRepository) CodeLeakRows(ctx context.Context, since time.Time, hosts []string) ([]CodeLeakRow, error) {
	if len(hosts) == 0 {
		return nil, nil
	}
	var out []CodeLeakRow
	err := r.conn(ctx).Raw(`SELECT a.creator_id, a.code_id, k.code, lower(v.referrer_host) AS host, a.customer_id
		FROM creator_attributions a
		JOIN web_visitors v ON v.anonymous_id = a.anonymous_id
		JOIN creator_codes k ON k.id = a.code_id
		WHERE a.source = 'code' AND a.attributed_at >= ? AND lower(v.referrer_host) IN ?
		ORDER BY a.creator_id, a.code_id, a.customer_id`, since, hosts).Scan(&out).Error
	return out, err
}

// RefundActiveCreators implements CreatorPayoutRepository (creator_ledger_created_idx).
func (r *GormCreatorRepository) RefundActiveCreators(ctx context.Context, since time.Time) ([]uuid.UUID, error) {
	var out []uuid.UUID
	err := r.conn(ctx).Raw(`SELECT DISTINCT creator_id FROM creator_ledger WHERE created_at >= ? AND type IN ('reversal', 'adjustment') AND related_entry_id IS NOT NULL`,
		since).Scan(&out).Error
	return out, err
}

// RefundSpikeRows implements CreatorPayoutRepository: for each creator, the
// gross of the month's commission lines and the gross taken back from them.
func (r *GormCreatorRepository) RefundSpikeRows(ctx context.Context, ids []uuid.UUID, from, to time.Time) ([]SpikeRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var out []SpikeRow
	err := r.conn(ctx).Raw(`WITH c AS (
			SELECT id, creator_id, gross_cents FROM creator_ledger
			WHERE creator_id IN ? AND type = 'commission' AND created_at >= ? AND created_at < ?),
		r AS (
			SELECT l.related_entry_id AS id, -SUM(l.gross_cents) AS taken FROM creator_ledger l
			WHERE l.related_entry_id IN (SELECT id FROM c) AND l.type IN ('reversal', 'adjustment') GROUP BY l.related_entry_id)
		SELECT c.creator_id, COALESCE(SUM(c.gross_cents), 0) AS gross_cents,
		       COALESCE(SUM(LEAST(GREATEST(COALESCE(r.taken, 0), 0), c.gross_cents)), 0) AS reversed_cents,
		       COUNT(*) FILTER (WHERE COALESCE(r.taken, 0) > 0) AS reversed, COUNT(*) AS payments
		FROM c LEFT JOIN r ON r.id = c.id GROUP BY c.creator_id`, ids, from, to).Scan(&out).Error
	return out, err
}

// FlagByKey implements CreatorPayoutRepository.
func (r *GormCreatorRepository) FlagByKey(ctx context.Context, key string) (*domain.CreatorFlag, error) {
	var f domain.CreatorFlag
	if err := r.conn(ctx).First(&f, "dedupe_key = ?", key).Error; err != nil {
		return nil, notFound(err)
	}
	return &f, nil
}

// InsertBooking implements CreatorPayoutRepository.
func (r *GormCreatorRepository) InsertBooking(ctx context.Context, b *domain.CreatorBooking) error {
	err := r.conn(ctx).Create(b).Error
	switch {
	case err == nil:
		return nil
	case isUnique(err, "creator_bookings_slot_key"):
		return ErrSlotTaken
	case isUnique(err, "creator_bookings_idempotency_key"):
		return ErrBookingKeyReplay
	}
	return err
}

// Booking errors.
var (
	ErrSlotTaken        = fmt.Errorf("%w: booking slot", ErrDuplicate)
	ErrBookingKeyReplay = fmt.Errorf("%w: booking idempotency key", ErrDuplicate)
)

// BookingByID implements CreatorPayoutRepository.
func (r *GormCreatorRepository) BookingByID(ctx context.Context, id uuid.UUID) (*domain.CreatorBooking, error) {
	var b domain.CreatorBooking
	if err := r.conn(ctx).First(&b, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

// BookingForUpdate implements CreatorPayoutRepository.
func (r *GormCreatorRepository) BookingForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorBooking, error) {
	var b domain.CreatorBooking
	if err := r.conn(ctx).Clauses(forUpdate).First(&b, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

// BookingByKey implements CreatorPayoutRepository.
func (r *GormCreatorRepository) BookingByKey(ctx context.Context, creatorID uuid.UUID, key string) (*domain.CreatorBooking, error) {
	var b domain.CreatorBooking
	if err := r.conn(ctx).First(&b, "creator_id = ? AND idempotency_key = ?", creatorID, key).Error; err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

// UpdateBooking implements CreatorPayoutRepository.
func (r *GormCreatorRepository) UpdateBooking(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	return r.conn(ctx).Model(&domain.CreatorBooking{}).Where("id = ?", id).Updates(fields).Error
}

// BookingsOfCreator implements CreatorPayoutRepository (creator_bookings_creator_idx).
func (r *GormCreatorRepository) BookingsOfCreator(ctx context.Context, creatorID uuid.UUID, limit int) ([]domain.CreatorBooking, error) {
	var out []domain.CreatorBooking
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("starts_at DESC").Limit(clampLimit(limit, 100, 200)).Find(&out).Error
	return out, err
}

// BookedBetween implements CreatorPayoutRepository (creator_bookings_slot_key).
func (r *GormCreatorRepository) BookedBetween(ctx context.Context, creatorID uuid.UUID, psychicIDs []uuid.UUID, from, to time.Time) ([]domain.CreatorBooking, error) {
	if len(psychicIDs) == 0 {
		return nil, nil
	}
	var out []domain.CreatorBooking
	err := r.conn(ctx).Select("creator_id", "psychic_id", "starts_at", "duration_minutes").
		Where("(creator_id = ? OR psychic_id IN ?) AND status = 'booked' AND starts_at >= ? AND starts_at < ?", creatorID, psychicIDs, from, to).
		Order("starts_at ASC").Find(&out).Error
	return out, err
}

// BookingOverlaps implements CreatorPayoutRepository.
func (r *GormCreatorRepository) BookingOverlaps(ctx context.Context, psychicID, creatorID uuid.UUID, start, end time.Time) (advisor, creator bool, err error) {
	db := r.conn(ctx)
	// Bookings of one advisor are created one at a time, so the overlap check cannot race.
	if err = db.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, "creator_booking:"+psychicID.String()).Error; err != nil {
		return
	}
	var row struct{ Advisor, Creator bool }
	err = db.Raw(`SELECT
		EXISTS (SELECT 1 FROM creator_bookings WHERE psychic_id = ? AND status = 'booked' AND starts_at < ? AND starts_at + make_interval(mins => duration_minutes) > ?) AS advisor,
		EXISTS (SELECT 1 FROM creator_bookings WHERE creator_id = ? AND status = 'booked' AND starts_at < ? AND starts_at + make_interval(mins => duration_minutes) > ?) AS creator`,
		psychicID, end, start, creatorID, end, start).Scan(&row).Error
	return row.Advisor, row.Creator, err
}

// ReservedMinutes implements CreatorPayoutRepository.
func (r *GormCreatorRepository) ReservedMinutes(ctx context.Context, creatorID uuid.UUID) (int, error) {
	var n int
	err := r.conn(ctx).Raw(`SELECT COALESCE(SUM(duration_minutes), 0) FROM creator_bookings WHERE creator_id = ? AND status = 'booked'`, creatorID).Scan(&n).Error
	return n, err
}

// NextBooking implements CreatorPayoutRepository.
func (r *GormCreatorRepository) NextBooking(ctx context.Context, creatorID uuid.UUID, after time.Time) (*domain.CreatorBooking, error) {
	var b domain.CreatorBooking
	if err := r.conn(ctx).Where("creator_id = ? AND status = 'booked' AND starts_at >= ?", creatorID, after).Order("starts_at").First(&b).Error; err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

// ExpireBookings implements CreatorPayoutRepository (creator_bookings_due_idx).
func (r *GormCreatorRepository) ExpireBookings(ctx context.Context, cutoff time.Time, limit int) ([]ExpiredBooking, error) {
	var out []ExpiredBooking
	err := r.conn(ctx).Raw(`UPDATE creator_bookings SET status = 'missed' WHERE id IN (
			SELECT b.id FROM creator_bookings b WHERE b.status = 'booked' AND b.starts_at < ?
			  AND NOT EXISTS (SELECT 1 FROM chat_sessions s WHERE s.creator_booking_id = b.id AND s.status NOT IN ('declined', 'expired', 'cancelled'))
			ORDER BY b.starts_at LIMIT ? FOR UPDATE SKIP LOCKED)
		RETURNING id, creator_id`, cutoff, clampLimit(limit, 200, 1000)).Scan(&out).Error
	return out, err
}

// BookingAttempts implements CreatorPayoutRepository (chat_sessions_creator_booking_idx).
func (r *GormCreatorRepository) BookingAttempts(ctx context.Context, bookingID uuid.UUID) ([]domain.Session, error) {
	var out []domain.Session
	err := r.conn(ctx).Select("id", "status", "billed_minutes", "sponsored_minutes").Where("creator_booking_id = ?", bookingID).
		Order("requested_at, id").Find(&out).Error
	return out, err
}

// SpendPartnerMinute implements CreatorPayoutRepository: one atomic, conditional increment.
func (r *GormCreatorRepository) SpendPartnerMinute(ctx context.Context, creatorID uuid.UUID) (bool, error) {
	res := r.conn(ctx).Exec(`UPDATE creators SET reading_minutes_used = reading_minutes_used + 1
		WHERE id = ? AND reading_minutes_used < reading_minutes_granted`, creatorID)
	return res.RowsAffected == 1, res.Error
}

// SessionByID implements CreatorPayoutRepository.
func (r *GormCreatorRepository) SessionByID(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	var s domain.Session
	if err := r.conn(ctx).First(&s, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &s, nil
}
