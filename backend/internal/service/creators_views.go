package service

import (
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

// JSON shapes of the creator program (docs/creator-program.md §4 and §5). The
// field names are the contract; do not rename them.

// CreatorSetRef names a milestone set with its thresholds.
type CreatorSetRef struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	ThresholdsCents []int64   `json:"thresholds_cents"`
}

// CreatorTermsView is one version of a creator's deal.
type CreatorTermsView struct {
	Version       int           `json:"version"`
	CommissionBps int           `json:"commission_bps"`
	WindowDays    int           `json:"window_days"`
	CreditMinutes int           `json:"credit_minutes"`
	MilestoneSet  CreatorSetRef `json:"milestone_set"`
	ValidFrom     time.Time     `json:"valid_from"`
	Reason        string        `json:"reason"`
	CreatedBy     *UserRef      `json:"created_by,omitempty"`
}

// CommissionTotals are a creator's commission by state (approved = approved and unpaid).
type CommissionTotals struct {
	Pending  int64 `json:"pending"`
	Approved int64 `json:"approved"`
	Paid     int64 `json:"paid"`
}

// NextMilestoneView is the next threshold a creator works towards.
type NextMilestoneView struct {
	ThresholdCents  int64 `json:"threshold_cents"`
	BonusCents      int64 `json:"bonus_cents"`
	RemainingCents  int64 `json:"remaining_cents"`
	FeaturesCreator bool  `json:"features_creator"`
}

// AdminCreatorRow is a line of the admin list.
type AdminCreatorRow struct {
	ID              uuid.UUID                `json:"id"`
	DisplayName     string                   `json:"display_name"`
	Slug            string                   `json:"slug"`
	Email           string                   `json:"email"`
	Platforms       []domain.CreatorPlatform `json:"platforms"`
	Status          domain.CreatorStatus     `json:"status"`
	Founding        bool                     `json:"founding"`
	Featured        bool                     `json:"featured"`
	Flagged         bool                     `json:"flagged"`
	Clicks          int64                    `json:"clicks"`
	Signups         int64                    `json:"signups"`
	PayingCustomers int64                    `json:"paying_customers"`
	NetSalesCents   int64                    `json:"net_sales_cents"`
	Commission      CommissionTotals         `json:"commission"`
	NextMilestone   *NextMilestoneView       `json:"next_milestone"`
	MilestonesDone  bool                     `json:"milestones_done"`
	LastAwardAt     *time.Time               `json:"last_award_at,omitempty"`
	TaxStatus       domain.CreatorTaxStatus  `json:"tax_status"`
	TaxKind         string                   `json:"tax_kind"`
	InvitedAt       time.Time                `json:"invited_at"`
	CreatedAt       time.Time                `json:"created_at"`
}

// CreatorSummary is the admin KPI cards.
type CreatorSummary struct {
	Active           int64            `json:"active"`
	Invited          int64            `json:"invited"`
	Paused           int64            `json:"paused"`
	Ended            int64            `json:"ended"`
	FoundingUsed     int64            `json:"founding_used"`
	FoundingSpots    int              `json:"founding_spots"`
	Clicks30d        int64            `json:"clicks_30d"`
	BotClicks30d     int64            `json:"bot_clicks_30d"`
	NetSales30dCents int64            `json:"net_sales_30d_cents"`
	PayingCustomers  int64            `json:"paying_customers_30d"`
	Owed             CommissionTotals `json:"owed"`
	OpenFlags        int64            `json:"open_flags"`
	HeldCreators     []UserRef        `json:"held_creators"`
}

// CreatorCodeAvailability answers GET /admin/creators/code-check.
type CreatorCodeAvailability struct {
	Code       string `json:"code"`
	Available  bool   `json:"available"`
	Suggestion string `json:"suggestion,omitempty"`
}

// CreatorSuggestion answers GET /admin/creators/suggest.
type CreatorSuggestion struct {
	Code string `json:"code"`
	Slug string `json:"slug"`
}

// CreatorLinkRef is a creator's main link.
type CreatorLinkRef struct {
	ID       uuid.UUID `json:"id"`
	URL      string    `json:"url"`
	ShortURL string    `json:"short_url"`
	Code     string    `json:"code"`
}

// CreatorCodeView is one of a creator's codes.
type CreatorCodeView struct {
	ID            uuid.UUID  `json:"id"`
	Code          string     `json:"code"`
	Active        bool       `json:"active"`
	BonusMinutes  int        `json:"bonus_minutes"`
	CreatedAt     time.Time  `json:"created_at"`
	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
}

// CreatorCampaignRef is the creator's growth campaign.
type CreatorCampaignRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

// ReadingMinutes are the creator's partner reading minutes.
type ReadingMinutes struct {
	Granted int `json:"granted"`
	Used    int `json:"used"`
}

// PayoutAccountSummary is what the admin sees of a payout account without a step-up.
type PayoutAccountSummary struct {
	Country                 string    `json:"country"`
	Currency                string    `json:"currency"`
	Method                  string    `json:"method"`
	Hint                    string    `json:"hint"`
	ProviderRecipientLinked bool      `json:"provider_recipient_linked"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// TaxFormSummary is a tax form without its file.
type TaxFormSummary struct {
	ID           uuid.UUID `json:"id"`
	Kind         string    `json:"kind"`
	Status       string    `json:"status"`
	RejectReason string    `json:"reject_reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// PayoutBlocker is a reason a payout would not be sent.
type PayoutBlocker string

// Payout blockers (contract §4).
const (
	BlockerBelowMinimum     PayoutBlocker = "below_minimum"
	BlockerTaxFormMissing   PayoutBlocker = "tax_form_missing"
	BlockerTaxFormInReview  PayoutBlocker = "tax_form_in_review"
	BlockerBankMissing      PayoutBlocker = "bank_details_missing"
	BlockerRecipientMissing PayoutBlocker = "provider_recipient_missing"
	BlockerOpenFlags        PayoutBlocker = "open_flags"
	BlockerInvited          PayoutBlocker = "invited"
	BlockerProviderDown     PayoutBlocker = "provider_unavailable"
	// BlockerAccountRecentlyChanged holds payouts for payoutAccountCooldown after
	// different bank details replaced earlier ones.
	BlockerAccountRecentlyChanged PayoutBlocker = "account_recently_changed"
)

// PayoutCheck is one pre-flight check of a payout.
type PayoutCheck struct {
	Key PayoutBlocker `json:"key"`
	OK  bool          `json:"ok"`
}

// PayoutPreview is what the next payout would be, and what holds it.
type PayoutPreview struct {
	Date           string          `json:"date"`
	AmountCents    int64           `json:"amount_cents"`
	Currency       string          `json:"currency"`
	TargetCurrency string          `json:"target_currency"`
	Method         string          `json:"method"`
	Provider       string          `json:"provider"`
	MinimumCents   int64           `json:"minimum_cents"`
	Blockers       []PayoutBlocker `json:"blockers"`
	Checks         []PayoutCheck   `json:"checks"`
}

// CreatorMilestoneView is a threshold with the creator's progress.
type CreatorMilestoneView struct {
	ThresholdCents  int64      `json:"threshold_cents"`
	BonusCents      int64      `json:"bonus_cents"`
	FeaturesCreator bool       `json:"features_creator"`
	AwardedAt       *time.Time `json:"awarded_at,omitempty"`
	Progress        float64    `json:"progress"`
}

// CreatorAgreementView is the agreement a creator accepted.
type CreatorAgreementView struct {
	Version    string    `json:"version"`
	AcceptedAt time.Time `json:"accepted_at"`
}

// CreatorInviteState is the invitation's validity for the admin.
type CreatorInviteState struct {
	ExpiresAt time.Time `json:"expires_at"`
	SentAt    time.Time `json:"sent_at"`
}

// AdminCreatorUser is the account behind an accepted invitation.
type AdminCreatorUser struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

// AdminCreator is the detail page.
type AdminCreator struct {
	AdminCreatorRow
	User             *AdminCreatorUser      `json:"user,omitempty"`
	Terms            CreatorTermsView       `json:"terms"`
	TermsHistory     []CreatorTermsView     `json:"terms_history"`
	Link             CreatorLinkRef         `json:"link"`
	Codes            []CreatorCodeView      `json:"codes"`
	Campaign         CreatorCampaignRef     `json:"campaign"`
	PostLinks        int64                  `json:"post_links"`
	ReadingMinutes   ReadingMinutes         `json:"reading_minutes"`
	PayoutAccount    *PayoutAccountSummary  `json:"payout_account,omitempty"`
	TaxForms         []TaxFormSummary       `json:"tax_forms"`
	TaxRemindedAt    *time.Time             `json:"tax_reminded_at,omitempty"`
	NextPayout       PayoutPreview          `json:"next_payout"`
	Milestones       []CreatorMilestoneView `json:"milestones"`
	ApprovedNetSales int64                  `json:"approved_net_sales_cents"`
	Agreement        *CreatorAgreementView  `json:"agreement,omitempty"`
	Invite           *CreatorInviteState    `json:"invite,omitempty"`
	PortalURL        string                 `json:"portal_url"`
}

// CreatorLedgerPayoutRef is the payout a line was paid in (phase 2).
type CreatorLedgerPayoutRef struct {
	ID     uuid.UUID `json:"id"`
	Period string    `json:"period"`
	Status string    `json:"status"`
}

// CreatorLedgerLine is a ledger line as the admin sees it.
type CreatorLedgerLine struct {
	ID           uuid.UUID                  `json:"id"`
	Type         domain.CreatorLedgerType   `json:"type"`
	Status       domain.CreatorLedgerStatus `json:"status"`
	CreatedAt    time.Time                  `json:"created_at"`
	ApproveAfter *time.Time                 `json:"approve_after,omitempty"`
	ApprovedAt   *time.Time                 `json:"approved_at,omitempty"`
	PaymentRef   string                     `json:"payment_ref,omitempty"`
	Customer     string                     `json:"customer,omitempty"`
	Product      string                     `json:"product,omitempty"`
	GrossCents   int64                      `json:"gross_cents"`
	NetCents     int64                      `json:"net_cents"`
	RateBps      int                        `json:"rate_bps"`
	AmountCents  int64                      `json:"amount_cents"`
	Reason       string                     `json:"reason,omitempty"`
	Manual       bool                       `json:"manual"`
	Payout       *CreatorLedgerPayoutRef    `json:"payout,omitempty"`
}

// CreatorCustomer is a bound customer, by initials only.
type CreatorCustomer struct {
	Initials          string    `json:"initials"`
	Source            string    `json:"source"`
	LinkLabel         string    `json:"link_label,omitempty"`
	Platform          string    `json:"platform,omitempty"`
	SignedUpAt        time.Time `json:"signed_up_at"`
	WindowEndsAt      time.Time `json:"window_ends_at"`
	Purchases         int64     `json:"purchases"`
	RefundedPurchases int64     `json:"refunded_purchases"`
	TotalSpentCents   int64     `json:"total_spent_cents"`
	Suspect           bool      `json:"suspect"`
}

// CreatorContentRow is a link with what it produced.
type CreatorContentRow struct {
	LinkID        uuid.UUID `json:"link_id"`
	Label         string    `json:"label"`
	PostSlug      string    `json:"post_slug"`
	Platform      string    `json:"platform"`
	URL           string    `json:"url"`
	Clicks        int64     `json:"clicks"`
	Signups       int64     `json:"signups"`
	Paying        int64     `json:"paying"`
	NetSalesCents int64     `json:"net_sales_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreatorFlagView is a fraud flag.
type CreatorFlagView struct {
	ID             uuid.UUID      `json:"id"`
	Kind           string         `json:"kind"`
	Status         string         `json:"status"`
	Details        map[string]any `json:"details"`
	CreatedAt      time.Time      `json:"created_at"`
	ResolvedAt     *time.Time     `json:"resolved_at,omitempty"`
	ResolvedBy     *UserRef       `json:"resolved_by,omitempty"`
	ResolutionNote string         `json:"resolution_note,omitempty"`
}

// CreatorFlagWithCreator is a flag of the global warnings page.
type CreatorFlagWithCreator struct {
	CreatorFlagView
	Creator CreatorFlagCreator `json:"creator"`
}

// CreatorFlagCreator names the creator of a flag.
type CreatorFlagCreator struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

// MilestoneView is one threshold of a set.
type MilestoneView struct {
	ID              uuid.UUID `json:"id"`
	ThresholdCents  int64     `json:"threshold_cents"`
	BonusCents      int64     `json:"bonus_cents"`
	FeaturesCreator bool      `json:"features_creator"`
}

// MilestoneSetView is a set with the creators using it.
type MilestoneSetView struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	IsDefault  bool            `json:"is_default"`
	Creators   int64           `json:"creators"`
	Milestones []MilestoneView `json:"milestones"`
}
