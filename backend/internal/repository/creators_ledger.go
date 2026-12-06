package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// RelatedSums are the net and commission amounts of every line that refers to a
// commission line (clawbacks are negative, restores positive).
type RelatedSums struct {
	GrossCents  int64
	NetCents    int64
	AmountCents int64
}

// CreatorLedgerRepository covers the ledger, milestone awards and flags.
type CreatorLedgerRepository interface {
	// InsertLine appends a line; false when its idempotency key exists (a replay).
	InsertLine(ctx context.Context, e *domain.CreatorLedgerEntry) (bool, error)
	LineByKey(ctx context.Context, key string) (*domain.CreatorLedgerEntry, error)
	// LineForUpdate locks a line.
	LineForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorLedgerEntry, error)
	// RelatedSums sums the lines referring to a commission line.
	RelatedSums(ctx context.Context, lineID uuid.UUID) (RelatedSums, error)
	// MoveRelated changes the status of a commission line and the pending or
	// reversed lines that refer to it (reverse: pending -> reversed; restore:
	// reversed -> pending).
	MoveRelated(ctx context.Context, lineID uuid.UUID, from, to domain.CreatorLedgerStatus, at time.Time) error
	// ClaimDue locks up to limit pending lines whose approval is due
	// (FOR UPDATE SKIP LOCKED); the caller approves them in the same transaction.
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]domain.CreatorLedgerEntry, error)
	// ApproveLines marks lines approved.
	ApproveLines(ctx context.Context, ids []uuid.UUID, at time.Time) error
	// ApprovedNetSales is the creator's approved and paid net sales.
	ApprovedNetSales(ctx context.Context, creatorID uuid.UUID) (int64, error)
	// LedgerActiveCreators lists creators that got a new line since a time.
	LedgerActiveCreators(ctx context.Context, since time.Time) ([]uuid.UUID, error)

	// Awards of a creator, oldest first.
	AwardsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorMilestoneAward, error)
	// InsertAward records a threshold; false when it was awarded already.
	InsertAward(ctx context.Context, a *domain.CreatorMilestoneAward) (bool, error)
	SetAwardLine(ctx context.Context, awardID, lineID uuid.UUID) error

	// InsertFlag opens a flag; false when its dedupe key exists.
	InsertFlag(ctx context.Context, f *domain.CreatorFlag) (bool, error)
	FlagForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorFlag, error)
	SaveFlag(ctx context.Context, f *domain.CreatorFlag) error
	FlagsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorFlag, error)
	// ListFlags lists flags (all creators), newest first; status "" is every status.
	ListFlags(ctx context.Context, status string, limit int) ([]domain.CreatorFlag, error)
	// OpenFlagCreators returns which of the creators have an open flag.
	OpenFlagCreators(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}

// InsertLine implements CreatorLedgerRepository (creator_ledger_idempotency_key).
func (r *GormCreatorRepository) InsertLine(ctx context.Context, e *domain.CreatorLedgerEntry) (bool, error) {
	res := r.conn(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "idempotency_key"}}, DoNothing: true}).Create(e)
	return res.RowsAffected == 1, res.Error
}

// LineByKey implements CreatorLedgerRepository.
func (r *GormCreatorRepository) LineByKey(ctx context.Context, key string) (*domain.CreatorLedgerEntry, error) {
	var e domain.CreatorLedgerEntry
	if err := r.conn(ctx).First(&e, "idempotency_key = ?", key).Error; err != nil {
		return nil, notFound(err)
	}
	return &e, nil
}

// LineForUpdate implements CreatorLedgerRepository.
func (r *GormCreatorRepository) LineForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorLedgerEntry, error) {
	var e domain.CreatorLedgerEntry
	if err := r.conn(ctx).Clauses(forUpdate).First(&e, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &e, nil
}

// RelatedSums implements CreatorLedgerRepository (creator_ledger_related_idx).
func (r *GormCreatorRepository) RelatedSums(ctx context.Context, lineID uuid.UUID) (RelatedSums, error) {
	var s RelatedSums
	err := r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).
		Select("COALESCE(SUM(gross_cents), 0) AS gross_cents, COALESCE(SUM(net_cents), 0) AS net_cents, COALESCE(SUM(amount_cents), 0) AS amount_cents").
		Where("related_entry_id = ?", lineID).Scan(&s).Error
	return s, err
}

// MoveRelated implements CreatorLedgerRepository.
func (r *GormCreatorRepository) MoveRelated(ctx context.Context, lineID uuid.UUID, from, to domain.CreatorLedgerStatus, at time.Time) error {
	fields := map[string]any{"status": to}
	if to == domain.LineReversed {
		fields["reversed_at"] = at
	} else {
		fields["reversed_at"] = nil
	}
	return r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).
		Where("(id = ? OR related_entry_id = ?) AND status = ?", lineID, lineID, from).Updates(fields).Error
}

// ClaimDue implements CreatorLedgerRepository (creator_ledger_due_idx).
func (r *GormCreatorRepository) ClaimDue(ctx context.Context, now time.Time, limit int) ([]domain.CreatorLedgerEntry, error) {
	var out []domain.CreatorLedgerEntry
	err := r.conn(ctx).Clauses(forUpdateSkipLocked).
		Where("status = ? AND approve_after <= ?", domain.LinePending, now).Order("approve_after, id").Limit(limit).Find(&out).Error
	return out, err
}

// ApproveLines implements CreatorLedgerRepository.
func (r *GormCreatorRepository) ApproveLines(ctx context.Context, ids []uuid.UUID, at time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	return r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Where("id IN ? AND status = ?", ids, domain.LinePending).
		Updates(map[string]any{"status": domain.LineApproved, "approved_at": at}).Error
}

// ApprovedNetSales implements CreatorLedgerRepository (creator_ledger_creator_idx).
func (r *GormCreatorRepository) ApprovedNetSales(ctx context.Context, creatorID uuid.UUID) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Select("COALESCE(SUM(net_cents), 0)").
		Where("creator_id = ? AND status IN ?", creatorID, []domain.CreatorLedgerStatus{domain.LineApproved, domain.LinePaid}).Scan(&n).Error
	return n, err
}

// LedgerActiveCreators implements CreatorLedgerRepository (creator_ledger_created_idx).
func (r *GormCreatorRepository) LedgerActiveCreators(ctx context.Context, since time.Time) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.conn(ctx).Model(&domain.CreatorLedgerEntry{}).Where("created_at >= ?", since).Distinct().Pluck("creator_id", &ids).Error
	return ids, err
}

// AwardsOf implements CreatorLedgerRepository.
func (r *GormCreatorRepository) AwardsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorMilestoneAward, error) {
	var out []domain.CreatorMilestoneAward
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("threshold_cents").Find(&out).Error
	return out, err
}

// InsertAward implements CreatorLedgerRepository (creator_milestone_awards_key).
func (r *GormCreatorRepository) InsertAward(ctx context.Context, a *domain.CreatorMilestoneAward) (bool, error) {
	res := r.conn(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(a)
	return res.RowsAffected == 1, res.Error
}

// SetAwardLine implements CreatorLedgerRepository.
func (r *GormCreatorRepository) SetAwardLine(ctx context.Context, awardID, lineID uuid.UUID) error {
	return r.conn(ctx).Model(&domain.CreatorMilestoneAward{}).Where("id = ?", awardID).Update("ledger_entry_id", lineID).Error
}

// InsertFlag implements CreatorLedgerRepository (creator_flags_dedupe_key).
func (r *GormCreatorRepository) InsertFlag(ctx context.Context, f *domain.CreatorFlag) (bool, error) {
	res := r.conn(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "dedupe_key"}}, DoNothing: true}).Create(f)
	return res.RowsAffected == 1, res.Error
}

// FlagForUpdate implements CreatorLedgerRepository.
func (r *GormCreatorRepository) FlagForUpdate(ctx context.Context, id uuid.UUID) (*domain.CreatorFlag, error) {
	var f domain.CreatorFlag
	if err := r.conn(ctx).Clauses(forUpdate).First(&f, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &f, nil
}

// SaveFlag implements CreatorLedgerRepository.
func (r *GormCreatorRepository) SaveFlag(ctx context.Context, f *domain.CreatorFlag) error {
	return r.conn(ctx).Model(&domain.CreatorFlag{}).Where("id = ?", f.ID).Updates(map[string]any{
		"status": f.Status, "resolved_by": f.ResolvedBy, "resolved_at": f.ResolvedAt, "resolution_note": f.ResolutionNote}).Error
}

// FlagsOf implements CreatorLedgerRepository (creator_flags_creator_idx).
func (r *GormCreatorRepository) FlagsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorFlag, error) {
	var out []domain.CreatorFlag
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("created_at DESC, id DESC").Limit(200).Find(&out).Error
	return out, err
}

// ListFlags implements CreatorLedgerRepository (creator_flags_open_idx for status open).
func (r *GormCreatorRepository) ListFlags(ctx context.Context, status string, limit int) ([]domain.CreatorFlag, error) {
	q := r.conn(ctx).Model(&domain.CreatorFlag{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var out []domain.CreatorFlag
	err := q.Order("created_at DESC, id DESC").Limit(clampLimit(limit, 100, 200)).Find(&out).Error
	return out, err
}

// OpenFlagCreators implements CreatorLedgerRepository (creator_flags_open_creator_idx).
func (r *GormCreatorRepository) OpenFlagCreators(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	if len(creatorIDs) == 0 {
		return out, nil
	}
	var ids []uuid.UUID
	err := r.conn(ctx).Model(&domain.CreatorFlag{}).Where("status = 'open' AND creator_id IN ?", creatorIDs).Distinct().Pluck("creator_id", &ids).Error
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}
