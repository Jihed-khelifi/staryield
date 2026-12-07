package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// The creator partner program (migration 0046, docs/creator-program.md).

// CreatorAgreementVersion is the version of the program agreement a creator
// accepts (frontend CREATOR_AGREEMENT_VERSION says the same).
const CreatorAgreementVersion = "2026-12-06"

// SiteSettingCreatorProgram is the program's settings document.
const SiteSettingCreatorProgram = "creator_program"

// CreatorStatus is where a creator stands in the program.
type CreatorStatus string

// Creator statuses.
const (
	CreatorInvited CreatorStatus = "invited"
	CreatorActive  CreatorStatus = "active"
	CreatorPaused  CreatorStatus = "paused"
	CreatorEnded   CreatorStatus = "ended"
)

// Valid reports whether s is a known status.
func (s CreatorStatus) Valid() bool {
	switch s {
	case CreatorInvited, CreatorActive, CreatorPaused, CreatorEnded:
		return true
	}
	return false
}

// CreatorTaxStatus is the state of a creator's tax form.
type CreatorTaxStatus string

// Tax statuses.
const (
	TaxMissing   CreatorTaxStatus = "missing"
	TaxSubmitted CreatorTaxStatus = "submitted"
	TaxApproved  CreatorTaxStatus = "approved"
	TaxRejected  CreatorTaxStatus = "rejected"
	TaxExternal  CreatorTaxStatus = "external"
)

// CreatorPlatforms are the social platforms a creator can list.
var CreatorPlatforms = []string{"instagram", "tiktok", "youtube", "x", "threads", "pinterest", "facebook"}

// ValidCreatorPlatform reports whether p is a supported platform.
func ValidCreatorPlatform(p string) bool {
	for _, v := range CreatorPlatforms {
		if v == p {
			return true
		}
	}
	return false
}

// CreatorPlatform is one account of a creator on a platform.
type CreatorPlatform struct {
	Platform string `json:"platform"`
	Handle   string `json:"handle"`
}

// CreatorPlatformList is a JSONB-encoded list of platforms.
type CreatorPlatformList []CreatorPlatform

// Value implements driver.Valuer.
func (l CreatorPlatformList) Value() (driver.Value, error) {
	if l == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]CreatorPlatform(l))
	return string(b), err
}

// Scan implements sql.Scanner.
func (l *CreatorPlatformList) Scan(src any) error {
	var b []byte
	switch v := src.(type) {
	case nil:
		*l = CreatorPlatformList{}
		return nil
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return errors.New("domain: CreatorPlatformList: unsupported source")
	}
	var out []CreatorPlatform
	if err := json.Unmarshal(b, &out); err != nil {
		return err
	}
	*l = out
	return nil
}

// Creator is a partner of the program.
type Creator struct {
	ID                    uuid.UUID           `gorm:"type:uuid;primaryKey"`
	UserID                *uuid.UUID          `gorm:"type:uuid"`
	DisplayName           string              `gorm:"not null"`
	Email                 string              `gorm:"not null"`
	Slug                  string              `gorm:"not null"`
	Platforms             CreatorPlatformList `gorm:"type:jsonb;not null"`
	Status                CreatorStatus       `gorm:"not null"`
	Founding              bool                `gorm:"not null"`
	FeaturedAt            *time.Time
	CampaignID            *uuid.UUID `gorm:"type:uuid"`
	InviteTokenHash       string     `gorm:"not null"`
	InviteExpiresAt       *time.Time
	InvitedBy             *uuid.UUID `gorm:"type:uuid"`
	InvitedAt             time.Time  `gorm:"not null"`
	AcceptedAt            *time.Time
	AgreementVersion      string `gorm:"not null"`
	AgreementAcceptedAt   *time.Time
	AgreementIPHash       string           `gorm:"column:agreement_ip_hash;not null"`
	ReadingMinutesGranted int              `gorm:"not null"`
	ReadingMinutesUsed    int              `gorm:"not null"`
	TaxStatus             CreatorTaxStatus `gorm:"not null"`
	TaxKind               string           `gorm:"not null"`
	TaxRemindedAt         *time.Time
	PausedAt              *time.Time
	EndedAt               *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (Creator) TableName() string { return "creators" }

// EarnsNew reports whether the creator's customers still earn commission on
// new payments: an ended creator earns nothing new, a paused creator's
// existing windows keep earning, an invited one has no customers yet.
func (c *Creator) EarnsNew() bool { return c.Status == CreatorActive || c.Status == CreatorPaused }

// BindsNew reports whether the creator can bind new customers.
func (c *Creator) BindsNew() bool { return c.Status == CreatorActive }

// CreatorTerms is one version of a creator's deal (append-only).
type CreatorTerms struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID      uuid.UUID  `gorm:"type:uuid;not null"`
	Version        int        `gorm:"not null"`
	CommissionBps  int        `gorm:"not null"`
	WindowDays     int        `gorm:"not null"`
	MilestoneSetID uuid.UUID  `gorm:"type:uuid;not null"`
	CreditMinutes  int        `gorm:"not null"`
	ValidFrom      time.Time  `gorm:"not null"`
	Reason         string     `gorm:"not null"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid"`
	CreatedAt      time.Time
}

func (CreatorTerms) TableName() string { return "creator_terms" }

// CreatorCode is a code a customer types at sign-up or before a first purchase.
type CreatorCode struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatorID         uuid.UUID `gorm:"type:uuid;not null"`
	Code              string    `gorm:"not null"`
	BonusMinutes      int       `gorm:"not null"`
	Active            bool      `gorm:"not null"`
	DeactivatedAt     *time.Time
	DeactivatedReason string `gorm:"not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (CreatorCode) TableName() string { return "creator_codes" }

// Creator attribution sources.
const (
	CreatorSourceLink = "link"
	CreatorSourceCode = "code"
)

// CreatorAttribution binds a customer to a creator, once (customer_id is the key).
type CreatorAttribution struct {
	CustomerID   uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID    uuid.UUID  `gorm:"type:uuid;not null"`
	Source       string     `gorm:"not null"`
	LinkID       *uuid.UUID `gorm:"type:uuid"`
	CodeID       *uuid.UUID `gorm:"type:uuid"`
	ClickID      *uuid.UUID `gorm:"type:uuid"`
	AttributedAt time.Time  `gorm:"not null"`
	WindowEndsAt time.Time  `gorm:"not null"`
	SignupIPHash string     `gorm:"column:signup_ip_hash;not null"`
	AnonymousID  string     `gorm:"not null"`
	Suspect      bool       `gorm:"not null"`
	BonusMinutes int        `gorm:"not null"`
	CreatedAt    time.Time
}

func (CreatorAttribution) TableName() string { return "creator_attributions" }

// Ledger line types and statuses.
type (
	// CreatorLedgerType is what a line records.
	CreatorLedgerType string
	// CreatorLedgerStatus is where a line is on its way to a payout.
	CreatorLedgerStatus string
)

// Ledger types.
const (
	LedgerCommission CreatorLedgerType = "commission"
	LedgerBonus      CreatorLedgerType = "bonus"
	LedgerAdjustment CreatorLedgerType = "adjustment"
	LedgerReversal   CreatorLedgerType = "reversal"
)

// Valid reports whether t is a known type.
func (t CreatorLedgerType) Valid() bool {
	switch t {
	case LedgerCommission, LedgerBonus, LedgerAdjustment, LedgerReversal:
		return true
	}
	return false
}

// Ledger statuses.
const (
	LinePending  CreatorLedgerStatus = "pending"
	LineApproved CreatorLedgerStatus = "approved"
	LinePaid     CreatorLedgerStatus = "paid"
	LineReversed CreatorLedgerStatus = "reversed"
)

// Valid reports whether s is a known status.
func (s CreatorLedgerStatus) Valid() bool {
	switch s {
	case LinePending, LineApproved, LinePaid, LineReversed:
		return true
	}
	return false
}

// CreatorLedgerEntry is one line of what a creator earns. Amounts never
// change after insert; only the status columns move (database trigger).
type CreatorLedgerEntry struct {
	ID             uuid.UUID           `gorm:"type:uuid;primaryKey"`
	CreatorID      uuid.UUID           `gorm:"type:uuid;not null"`
	Type           CreatorLedgerType   `gorm:"not null"`
	Status         CreatorLedgerStatus `gorm:"not null"`
	PurchaseID     *uuid.UUID          `gorm:"type:uuid"`
	TransactionID  *uuid.UUID          `gorm:"type:uuid"`
	CustomerID     *uuid.UUID          `gorm:"type:uuid"`
	RelatedEntryID *uuid.UUID          `gorm:"type:uuid"`
	AwardID        *uuid.UUID          `gorm:"type:uuid"`
	Product        string              `gorm:"not null"`
	GrossCents     int64               `gorm:"not null"`
	NetCents       int64               `gorm:"not null"`
	RateBps        int                 `gorm:"not null"`
	AmountCents    int64               `gorm:"not null"`
	ApproveAfter   *time.Time
	ApprovedAt     *time.Time
	PayoutID       *uuid.UUID `gorm:"type:uuid"`
	PaidAt         *time.Time
	ReversedAt     *time.Time
	Reason         string     `gorm:"not null"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid"`
	IdempotencyKey string     `gorm:"not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (CreatorLedgerEntry) TableName() string { return "creator_ledger" }

// Manual reports whether an administrator made the line.
func (e *CreatorLedgerEntry) Manual() bool {
	return e.CreatedBy != nil && e.Type == LedgerAdjustment && e.PurchaseID == nil
}

// CreatorMilestoneSet is a named list of sales milestones.
type CreatorMilestoneSet struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name       string    `gorm:"not null"`
	IsDefault  bool      `gorm:"not null"`
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (CreatorMilestoneSet) TableName() string { return "creator_milestone_sets" }

// CreatorMilestone is one threshold of a set.
type CreatorMilestone struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	SetID           uuid.UUID `gorm:"type:uuid;not null"`
	ThresholdCents  int64     `gorm:"not null"`
	BonusCents      int64     `gorm:"not null"`
	FeaturesCreator bool      `gorm:"not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (CreatorMilestone) TableName() string { return "creator_milestones" }

// CreatorMilestoneAward records a threshold a creator reached (once).
type CreatorMilestoneAward struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID       uuid.UUID  `gorm:"type:uuid;not null"`
	MilestoneID     *uuid.UUID `gorm:"type:uuid"`
	ThresholdCents  int64      `gorm:"not null"`
	BonusCents      int64      `gorm:"not null"`
	FeaturesCreator bool       `gorm:"not null"`
	LedgerEntryID   *uuid.UUID `gorm:"type:uuid"`
	AwardedAt       time.Time  `gorm:"not null"`
	CreatedAt       time.Time
}

func (CreatorMilestoneAward) TableName() string { return "creator_milestone_awards" }

// Creator flag kinds and statuses.
const (
	FlagSelfReferral = "self_referral"
	FlagFarming      = "free_minute_farming"
	FlagRefundSpike  = "refund_spike"
	FlagCodeLeak     = "code_leak"
	FlagManual       = "manual"

	FlagOpen      = "open"
	FlagCleared   = "cleared"
	FlagConfirmed = "confirmed"
)

// CreatorFlag is a fraud warning; an open one holds the creator's payouts.
type CreatorFlag struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID      uuid.UUID  `gorm:"type:uuid;not null"`
	Kind           string     `gorm:"not null"`
	Status         string     `gorm:"not null"`
	Details        JSONMap    `gorm:"type:jsonb;not null"`
	DedupeKey      string     `gorm:"not null"`
	ResolvedBy     *uuid.UUID `gorm:"type:uuid"`
	ResolvedAt     *time.Time
	ResolutionNote string `gorm:"not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (CreatorFlag) TableName() string { return "creator_flags" }

// ---------------------------------------------------------------------------
// Pure rules
// ---------------------------------------------------------------------------

// CreatorNet is what a payment counts for as net sales: the gross amount minus
// tax. Taxes are not collected today (invoices.tax_cents is always 0); when a
// tax column exists it is subtracted here and nowhere else.
func CreatorNet(grossCents int64) int64 { return grossCents }

// CommissionCents is the commission on net cents at bps basis points, rounded
// half away from zero (negative net, a clawback, mirrors a positive one).
func CommissionCents(netCents int64, bps int) int64 {
	if netCents < 0 {
		return -CommissionCents(-netCents, bps)
	}
	return (netCents*int64(bps) + 5000) / 10000
}

// ProportionalCents returns part of amount in proportion part/whole, rounded
// half up, and never more than amount. whole <= 0 gives 0.
func ProportionalCents(amount, part, whole int64) int64 {
	if whole <= 0 || part <= 0 || amount <= 0 {
		return 0
	}
	if part >= whole {
		return amount
	}
	return (amount*part + whole/2) / whole
}

// CreatorWindowEnd is when a customer bound at time at stops earning
// commission for days of window.
func CreatorWindowEnd(at time.Time, days int) time.Time { return at.AddDate(0, 0, days) }

// Patterns of the program's identifiers.
var (
	creatorCodePattern = regexp.MustCompile(`^[A-Za-z0-9]{3,20}$`)
	creatorSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// NormalizeCreatorCode trims a code typed or pasted by a person; ok is false
// when it cannot be a code. Codes are matched case-insensitively.
func NormalizeCreatorCode(in string) (string, bool) {
	code := strings.TrimSpace(in)
	return code, creatorCodePattern.MatchString(code)
}

// ValidCreatorSlug reports whether s is a well-formed /r/<slug> (at most max bytes).
func ValidCreatorSlug(s string, max int) bool {
	return len(s) > 0 && len(s) <= max && creatorSlugPattern.MatchString(s)
}

// CreatorSlugify turns a name (or handle) into a slug of at most max bytes:
// lowercase ASCII letters and digits separated by single hyphens; "" when
// nothing usable remains.
func CreatorSlugify(name string, max int) string {
	var b strings.Builder
	dash := true // no leading hyphen
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	s := strings.TrimRight(b.String(), "-")
	if len(s) > max {
		s = strings.TrimRight(s[:max], "-")
	}
	return s
}

// CreatorPayoutAccount is where a creator is paid (bank details sealed; the
// portal only ever sees the hint).
type CreatorPayoutAccount struct {
	CreatorID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Country             string    `gorm:"not null"`
	Currency            string    `gorm:"not null"`
	Method              string    `gorm:"not null"`
	DetailsEnc          string    `gorm:"not null"`
	Hint                string    `gorm:"not null"`
	ProviderRecipientID string    `gorm:"not null"`
	VerifiedAt          *time.Time
	// DetailsChangedAt is when different details replaced earlier ones (nil:
	// never); payouts are held for a while after it.
	DetailsChangedAt *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (CreatorPayoutAccount) TableName() string { return "creator_payout_accounts" }

// CreatorTaxForm is a submitted W-9 or W-8BEN (the file is sealed in storage).
type CreatorTaxForm struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatorID    uuid.UUID  `gorm:"type:uuid;not null"`
	Kind         string     `gorm:"not null"`
	StorageKey   string     `gorm:"not null"`
	ContentType  string     `gorm:"not null"`
	Bytes        int        `gorm:"not null"`
	SHA256       string     `gorm:"column:sha256;not null"`
	Status       string     `gorm:"not null"`
	ReviewedBy   *uuid.UUID `gorm:"type:uuid"`
	ReviewedAt   *time.Time
	RejectReason string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (CreatorTaxForm) TableName() string { return "creator_tax_forms" }
