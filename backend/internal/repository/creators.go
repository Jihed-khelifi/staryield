package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// The creator partner program (migration 0046, docs/creator-program.md). The
// GORM implementation is split by concern: this file (creators, terms, codes,
// attributions, links), creators_ledger.go (ledger, milestones, flags),
// creators_admin.go (admin list and summary) and creators_portal.go
// (dashboard aggregates). Every list is keyset-paged and every aggregate for a
// page of creators is ONE query (no per-row lookups).

// Duplicate errors of creator inserts (each wraps ErrDuplicate).
var (
	ErrCreatorSlugTaken  = fmt.Errorf("%w: creator slug", ErrDuplicate)
	ErrCreatorEmailTaken = fmt.Errorf("%w: creator email", ErrDuplicate)
	ErrCreatorCodeTaken  = fmt.Errorf("%w: creator code", ErrDuplicate)
	ErrCreatorUserTaken  = fmt.Errorf("%w: creator user", ErrDuplicate)
)

// CreatorStore is everything the creator program persists.
type CreatorStore interface {
	CreatorRepository
	CreatorLedgerRepository
	CreatorAdminRepository
	CreatorPortalRepository
	CreatorPayoutRepository
}

// CreatorRepository covers creators, terms, codes, attributions and links.
type CreatorRepository interface {
	AttributionSignalRepository

	InsertCreator(ctx context.Context, c *domain.Creator) error
	CreatorByID(ctx context.Context, id uuid.UUID) (*domain.Creator, error)
	CreatorByIDForUpdate(ctx context.Context, id uuid.UUID) (*domain.Creator, error)
	CreatorByUser(ctx context.Context, userID uuid.UUID) (*domain.Creator, error)
	CreatorBySlug(ctx context.Context, slug string) (*domain.Creator, error)
	CreatorByInviteHash(ctx context.Context, hash string) (*domain.Creator, error)
	// UpdateCreator writes the given columns (and touches updated_at via trigger).
	UpdateCreator(ctx context.Context, id uuid.UUID, fields map[string]any) error
	// CountFoundingUsed counts founding creators that are not ended, after
	// taking the advisory lock that serializes invitations.
	CountFoundingUsed(ctx context.Context, lock bool) (int64, error)
	// CreatorUserIDs returns the user ids behind the given creators (batch).
	CreatorUserIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)
	// CreatorSlugTaken reports whether a slug is used.
	SlugTaken(ctx context.Context, slug string) (bool, error)
	// CreatorEmailKnown reports whether a live creator record uses the address.
	CreatorEmailKnown(ctx context.Context, email string) (bool, error)

	InsertTerms(ctx context.Context, t *domain.CreatorTerms) error
	// TermsAt returns the terms in force at a time (the newest valid_from <= at).
	TermsAt(ctx context.Context, creatorID uuid.UUID, at time.Time) (*domain.CreatorTerms, error)
	// TermsHistory returns every version, newest first.
	TermsHistory(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTerms, error)
	// CurrentTerms returns the newest version of each creator (one query).
	CurrentTerms(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]domain.CreatorTerms, error)

	InsertCode(ctx context.Context, c *domain.CreatorCode) error
	// ActiveCodeByCode finds an active code, case-insensitively.
	ActiveCodeByCode(ctx context.Context, code string) (*domain.CreatorCode, error)
	// CodeTaken reports whether a code exists (active or not), optionally ignoring one creator's.
	CodeTaken(ctx context.Context, code string, exceptCreator *uuid.UUID) (bool, error)
	CodeByID(ctx context.Context, id uuid.UUID) (*domain.CreatorCode, error)
	CodesOf(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID][]domain.CreatorCode, error)
	DeactivateCode(ctx context.Context, id uuid.UUID, reason string, at time.Time) error
	// DeactivateCodesOf deactivates the creator's active codes.
	DeactivateCodesOf(ctx context.Context, creatorID uuid.UUID, reason string, at time.Time) error

	// InsertAttribution binds a customer; false when they already are bound.
	InsertAttribution(ctx context.Context, a *domain.CreatorAttribution) (bool, error)
	AttributionOf(ctx context.Context, customerID uuid.UUID) (*domain.CreatorAttribution, error)
	// HasSucceededPurchase reports whether the user ever paid.
	HasSucceededPurchase(ctx context.Context, userID uuid.UUID) (bool, error)
	// UserEmail returns an account's e-mail address.
	UserEmail(ctx context.Context, userID uuid.UUID) (string, error)

	// ResolveLink finds a creator's link by slug and post ("" is the main link).
	ResolveLink(ctx context.Context, slug, post string) (*domain.ShortLink, *domain.Creator, error)
	LinksOf(ctx context.Context, creatorID uuid.UUID) ([]domain.ShortLink, error)
	LinkByPost(ctx context.Context, creatorID uuid.UUID, post string) (*domain.ShortLink, error)
	CountLinksSince(ctx context.Context, creatorID uuid.UUID, since time.Time) (int64, error)
	CountPostLinks(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]int64, error)

	// PayoutAccountOf returns a creator's payout account (ErrNotFound when none).
	PayoutAccountOf(ctx context.Context, creatorID uuid.UUID) (*domain.CreatorPayoutAccount, error)
	// TaxFormsOf lists a creator's tax forms, newest first.
	TaxFormsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTaxForm, error)
	// DeletePayoutAccount removes a creator's bank details (account erasure).
	DeletePayoutAccount(ctx context.Context, creatorID uuid.UUID) error
	// PurgeCustomer removes a customer's attribution and unlinks them from the
	// ledger lines (account erasure; the lines keep their amounts).
	PurgeCustomer(ctx context.Context, userID uuid.UUID) (int64, error)

	// PackName returns the name of a credit pack.
	PackName(ctx context.Context, packID uuid.UUID) (string, error)
	// OwnCardUsed reports whether the card of the purchase matches one of the
	// creator account's own cards (brand, last 4 and country).
	OwnCardUsed(ctx context.Context, creatorUserID, purchaseID uuid.UUID) (bool, error)
}

// GormCreatorRepository implements CreatorStore.
type GormCreatorRepository struct {
	SignalRepository
	db *gorm.DB
}

// NewCreatorRepository returns the GORM creator store.
func NewCreatorRepository(db *gorm.DB) *GormCreatorRepository {
	return &GormCreatorRepository{SignalRepository: NewSignalRepository(db), db: db}
}

var _ CreatorStore = (*GormCreatorRepository)(nil)

func (r *GormCreatorRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

// ---------------------------------------------------------------------------
// Creators
// ---------------------------------------------------------------------------

// InsertCreator implements CreatorRepository.
func (r *GormCreatorRepository) InsertCreator(ctx context.Context, c *domain.Creator) error {
	err := r.conn(ctx).Create(c).Error
	switch {
	case err == nil:
		return nil
	case isUnique(err, "creators_slug_key"):
		return ErrCreatorSlugTaken
	case isUnique(err, "creators_email_live_key"):
		return ErrCreatorEmailTaken
	case isUnique(err, "creators_user_key"):
		return ErrCreatorUserTaken
	}
	return err
}

func (r *GormCreatorRepository) one(ctx context.Context, where string, arg any, lock bool) (*domain.Creator, error) {
	var c domain.Creator
	q := r.conn(ctx)
	if lock {
		q = q.Clauses(forUpdate)
	}
	if err := q.First(&c, where, arg).Error; err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

// CreatorByID implements CreatorRepository.
func (r *GormCreatorRepository) CreatorByID(ctx context.Context, id uuid.UUID) (*domain.Creator, error) {
	return r.one(ctx, "id = ?", id, false)
}

// CreatorByIDForUpdate implements CreatorRepository.
func (r *GormCreatorRepository) CreatorByIDForUpdate(ctx context.Context, id uuid.UUID) (*domain.Creator, error) {
	return r.one(ctx, "id = ?", id, true)
}

// CreatorByUser implements CreatorRepository (creators_user_key).
func (r *GormCreatorRepository) CreatorByUser(ctx context.Context, userID uuid.UUID) (*domain.Creator, error) {
	return r.one(ctx, "user_id = ?", userID, false)
}

// CreatorBySlug implements CreatorRepository (creators_slug_key).
func (r *GormCreatorRepository) CreatorBySlug(ctx context.Context, slug string) (*domain.Creator, error) {
	return r.one(ctx, "slug = ?", slug, false)
}

// CreatorByInviteHash implements CreatorRepository (creators_invite_token_key).
func (r *GormCreatorRepository) CreatorByInviteHash(ctx context.Context, hash string) (*domain.Creator, error) {
	if hash == "" {
		return nil, ErrNotFound
	}
	return r.one(ctx, "invite_token_hash = ?", hash, false)
}

// UpdateCreator implements CreatorRepository.
func (r *GormCreatorRepository) UpdateCreator(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	res := r.conn(ctx).Model(&domain.Creator{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		if isUnique(res.Error, "creators_email_live_key") {
			return ErrCreatorEmailTaken
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// creatorFoundingLock is the advisory lock key that serializes invitations.
const creatorFoundingLock int64 = 0x5a7c0de1

// CountFoundingUsed implements CreatorRepository.
func (r *GormCreatorRepository) CountFoundingUsed(ctx context.Context, lock bool) (int64, error) {
	db := r.conn(ctx)
	if lock {
		if err := db.Exec("SELECT pg_advisory_xact_lock(?)", creatorFoundingLock).Error; err != nil {
			return 0, err
		}
	}
	var n int64
	err := db.Model(&domain.Creator{}).Where("founding AND status <> ?", domain.CreatorEnded).Count(&n).Error
	return n, err
}

// CreatorUserIDs implements CreatorRepository.
func (r *GormCreatorRepository) CreatorUserIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	out := map[uuid.UUID]uuid.UUID{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []domain.Creator
	if err := r.conn(ctx).Select("id, user_id").Where("id IN ? AND user_id IS NOT NULL", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, c := range rows {
		out[c.ID] = *c.UserID
	}
	return out, nil
}

// SlugTaken implements CreatorRepository.
func (r *GormCreatorRepository) SlugTaken(ctx context.Context, slug string) (bool, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.Creator{}).Where("slug = ?", slug).Limit(1).Count(&n).Error
	return n > 0, err
}

// CreatorEmailKnown implements CreatorRepository.
func (r *GormCreatorRepository) CreatorEmailKnown(ctx context.Context, email string) (bool, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.Creator{}).Where("email = ? AND status <> ?", email, domain.CreatorEnded).Limit(1).Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------------------
// Terms
// ---------------------------------------------------------------------------

// InsertTerms implements CreatorRepository.
func (r *GormCreatorRepository) InsertTerms(ctx context.Context, t *domain.CreatorTerms) error {
	return r.conn(ctx).Create(t).Error
}

// TermsAt implements CreatorRepository (creator_terms_version_key).
func (r *GormCreatorRepository) TermsAt(ctx context.Context, creatorID uuid.UUID, at time.Time) (*domain.CreatorTerms, error) {
	var t domain.CreatorTerms
	err := r.conn(ctx).Where("creator_id = ? AND valid_from <= ?", creatorID, at).Order("version DESC").Limit(1).First(&t).Error
	if err != nil {
		return nil, notFound(err)
	}
	return &t, nil
}

// TermsHistory implements CreatorRepository.
func (r *GormCreatorRepository) TermsHistory(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTerms, error) {
	var out []domain.CreatorTerms
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("version DESC").Find(&out).Error
	return out, err
}

// CurrentTerms implements CreatorRepository (DISTINCT ON over creator_terms_version_key).
func (r *GormCreatorRepository) CurrentTerms(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]domain.CreatorTerms, error) {
	out := map[uuid.UUID]domain.CreatorTerms{}
	if len(creatorIDs) == 0 {
		return out, nil
	}
	var rows []domain.CreatorTerms
	err := r.conn(ctx).Raw(`SELECT DISTINCT ON (creator_id) * FROM creator_terms WHERE creator_id IN ? ORDER BY creator_id, version DESC`, creatorIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, t := range rows {
		out[t.CreatorID] = t
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Codes
// ---------------------------------------------------------------------------

// InsertCode implements CreatorRepository.
func (r *GormCreatorRepository) InsertCode(ctx context.Context, c *domain.CreatorCode) error {
	if err := r.conn(ctx).Create(c).Error; err != nil {
		if isUnique(err, "creator_codes_code_key") {
			return ErrCreatorCodeTaken
		}
		return err
	}
	return nil
}

// ActiveCodeByCode implements CreatorRepository (creator_codes_code_key).
func (r *GormCreatorRepository) ActiveCodeByCode(ctx context.Context, code string) (*domain.CreatorCode, error) {
	var c domain.CreatorCode
	if err := r.conn(ctx).Where("lower(code) = lower(?) AND active", code).First(&c).Error; err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

// CodeTaken implements CreatorRepository.
func (r *GormCreatorRepository) CodeTaken(ctx context.Context, code string, exceptCreator *uuid.UUID) (bool, error) {
	q := r.conn(ctx).Model(&domain.CreatorCode{}).Where("lower(code) = lower(?)", code)
	if exceptCreator != nil {
		q = q.Where("creator_id <> ?", *exceptCreator)
	}
	var n int64
	err := q.Limit(1).Count(&n).Error
	return n > 0, err
}

// CodeByID implements CreatorRepository.
func (r *GormCreatorRepository) CodeByID(ctx context.Context, id uuid.UUID) (*domain.CreatorCode, error) {
	var c domain.CreatorCode
	if err := r.conn(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

// CodesOf implements CreatorRepository (creator_codes_creator_idx).
func (r *GormCreatorRepository) CodesOf(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID][]domain.CreatorCode, error) {
	out := map[uuid.UUID][]domain.CreatorCode{}
	if len(creatorIDs) == 0 {
		return out, nil
	}
	var rows []domain.CreatorCode
	if err := r.conn(ctx).Where("creator_id IN ?", creatorIDs).Order("created_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, c := range rows {
		out[c.CreatorID] = append(out[c.CreatorID], c)
	}
	return out, nil
}

// DeactivateCode implements CreatorRepository.
func (r *GormCreatorRepository) DeactivateCode(ctx context.Context, id uuid.UUID, reason string, at time.Time) error {
	res := r.conn(ctx).Model(&domain.CreatorCode{}).Where("id = ? AND active", id).
		Updates(map[string]any{"active": false, "deactivated_at": at, "deactivated_reason": reason})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeactivateCodesOf implements CreatorRepository.
func (r *GormCreatorRepository) DeactivateCodesOf(ctx context.Context, creatorID uuid.UUID, reason string, at time.Time) error {
	return r.conn(ctx).Model(&domain.CreatorCode{}).Where("creator_id = ? AND active", creatorID).
		Updates(map[string]any{"active": false, "deactivated_at": at, "deactivated_reason": reason}).Error
}

// ---------------------------------------------------------------------------
// Attributions
// ---------------------------------------------------------------------------

// InsertAttribution implements CreatorRepository (customer_id is the key).
func (r *GormCreatorRepository) InsertAttribution(ctx context.Context, a *domain.CreatorAttribution) (bool, error) {
	res := r.conn(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(a)
	return res.RowsAffected == 1, res.Error
}

// AttributionOf implements CreatorRepository.
func (r *GormCreatorRepository) AttributionOf(ctx context.Context, customerID uuid.UUID) (*domain.CreatorAttribution, error) {
	var a domain.CreatorAttribution
	if err := r.conn(ctx).First(&a, "customer_id = ?", customerID).Error; err != nil {
		return nil, notFound(err)
	}
	return &a, nil
}

// HasSucceededPurchase implements CreatorRepository.
func (r *GormCreatorRepository) HasSucceededPurchase(ctx context.Context, userID uuid.UUID) (bool, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.CreditPurchase{}).Where("user_id = ? AND status = ?", userID, domain.PurchaseSucceeded).Limit(1).Count(&n).Error
	return n > 0, err
}

// UserEmail implements CreatorRepository.
func (r *GormCreatorRepository) UserEmail(ctx context.Context, userID uuid.UUID) (string, error) {
	var emails []string
	err := r.conn(ctx).Model(&domain.User{}).Where("id = ?", userID).Limit(1).Pluck("email", &emails).Error
	if err != nil {
		return "", err
	}
	if len(emails) == 0 {
		return "", ErrNotFound
	}
	return emails[0], nil
}

// ---------------------------------------------------------------------------
// Links
// ---------------------------------------------------------------------------

// ResolveLink implements CreatorRepository (creators_slug_key, short_links_creator_post_key).
func (r *GormCreatorRepository) ResolveLink(ctx context.Context, slug, post string) (*domain.ShortLink, *domain.Creator, error) {
	c, err := r.CreatorBySlug(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	l, err := r.LinkByPost(ctx, c.ID, post)
	if err != nil {
		return nil, nil, err
	}
	return l, c, nil
}

// LinksOf implements CreatorRepository.
func (r *GormCreatorRepository) LinksOf(ctx context.Context, creatorID uuid.UUID) ([]domain.ShortLink, error) {
	var out []domain.ShortLink
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("post_slug <> '' , created_at, id").Find(&out).Error
	return out, err
}

// LinkByPost implements CreatorRepository.
func (r *GormCreatorRepository) LinkByPost(ctx context.Context, creatorID uuid.UUID, post string) (*domain.ShortLink, error) {
	var l domain.ShortLink
	if err := r.conn(ctx).First(&l, "creator_id = ? AND post_slug = ?", creatorID, post).Error; err != nil {
		return nil, notFound(err)
	}
	return &l, nil
}

// CountLinksSince implements CreatorRepository.
func (r *GormCreatorRepository) CountLinksSince(ctx context.Context, creatorID uuid.UUID, since time.Time) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&domain.ShortLink{}).Where("creator_id = ? AND post_slug <> '' AND created_at >= ?", creatorID, since).Count(&n).Error
	return n, err
}

// CountPostLinks implements CreatorRepository.
func (r *GormCreatorRepository) CountPostLinks(ctx context.Context, creatorIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	out := map[uuid.UUID]int64{}
	if len(creatorIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		CreatorID uuid.UUID
		N         int64
	}
	err := r.conn(ctx).Model(&domain.ShortLink{}).Select("creator_id, COUNT(*) AS n").
		Where("creator_id IN ? AND post_slug <> ''", creatorIDs).Group("creator_id").Scan(&rows).Error
	for _, v := range rows {
		out[v.CreatorID] = v.N
	}
	return out, err
}

// PayoutAccountOf implements CreatorRepository.
func (r *GormCreatorRepository) PayoutAccountOf(ctx context.Context, creatorID uuid.UUID) (*domain.CreatorPayoutAccount, error) {
	var a domain.CreatorPayoutAccount
	if err := r.conn(ctx).First(&a, "creator_id = ?", creatorID).Error; err != nil {
		return nil, notFound(err)
	}
	return &a, nil
}

// TaxFormsOf implements CreatorRepository (creator_tax_forms_creator_idx).
func (r *GormCreatorRepository) TaxFormsOf(ctx context.Context, creatorID uuid.UUID) ([]domain.CreatorTaxForm, error) {
	var out []domain.CreatorTaxForm
	err := r.conn(ctx).Where("creator_id = ?", creatorID).Order("created_at DESC, id DESC").Limit(50).Find(&out).Error
	return out, err
}

// DeletePayoutAccount implements CreatorRepository.
func (r *GormCreatorRepository) DeletePayoutAccount(ctx context.Context, creatorID uuid.UUID) error {
	return r.conn(ctx).Delete(&domain.CreatorPayoutAccount{}, "creator_id = ?", creatorID).Error
}

// PurgeCustomer implements CreatorRepository (creator_attributions primary key, creator_ledger_customer_idx).
func (r *GormCreatorRepository) PurgeCustomer(ctx context.Context, userID uuid.UUID) (int64, error) {
	db := r.conn(ctx)
	res := db.Delete(&domain.CreatorAttribution{}, "customer_id = ?", userID)
	if res.Error != nil {
		return 0, res.Error
	}
	unlinked := db.Model(&domain.CreatorLedgerEntry{}).Where("customer_id = ?", userID).Update("customer_id", nil)
	return res.RowsAffected + unlinked.RowsAffected, unlinked.Error
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

// PackName implements CreatorRepository.
func (r *GormCreatorRepository) PackName(ctx context.Context, packID uuid.UUID) (string, error) {
	var names []string
	err := r.conn(ctx).Model(&domain.CreditPack{}).Where("id = ?", packID).Limit(1).Pluck("name", &names).Error
	if err != nil || len(names) == 0 {
		return "", err
	}
	return names[0], nil
}

// OwnCardUsed implements CreatorRepository: the purchase's charge card against
// the creator account's saved cards and its own earlier charges.
func (r *GormCreatorRepository) OwnCardUsed(ctx context.Context, creatorUserID, purchaseID uuid.UUID) (bool, error) {
	var n int64
	err := r.conn(ctx).Raw(`
SELECT COUNT(*) FROM payment_transactions t
WHERE t.credit_purchase_id = ? AND t.card_last4 <> '' AND (
  EXISTS (SELECT 1 FROM payment_methods m WHERE m.user_id = ? AND m.brand = t.card_brand AND m.last4 = t.card_last4 AND m.country = t.card_country)
  OR EXISTS (SELECT 1 FROM payment_transactions o WHERE o.user_id = ? AND o.status IN ('succeeded', 'partially_refunded') AND o.card_brand = t.card_brand AND o.card_last4 = t.card_last4 AND o.card_country = t.card_country))`,
		purchaseID, creatorUserID, creatorUserID).Scan(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------------------
// helpers shared by the creator repository files
// ---------------------------------------------------------------------------

// likeAny builds a case-insensitive contains pattern.
func likeAny(q string) string { return "%" + escapeLike(strings.ToLower(q)) + "%" }
