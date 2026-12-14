package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// The creator program's settings (site_settings key creator_program, migration
// 0046, docs/creator-program.md §3). They travel in the cached site snapshot
// like the other settings; CreatorService reads them through
// SiteService.CreatorProgram and the admin console edits them through the
// endpoints of CreatorService, which add the numbers the page shows.

// CreatorTier are the defaults of a new creator of a kind (founding or
// standard). Changing them never rewrites an existing creator's terms.
type CreatorTier struct {
	CommissionBps  int       `json:"commission_bps"`
	WindowDays     int       `json:"window_days"`
	CreditMinutes  int       `json:"credit_minutes"`
	MilestoneSetID uuid.UUID `json:"milestone_set_id"`
	Badge          bool      `json:"badge"`
}

// CreatorBookingRules are the partner reading booking rules (phase 2 uses them).
type CreatorBookingRules struct {
	DaysAhead      int    `json:"days_ahead"`
	MinNoticeHours int    `json:"min_notice_hours"`
	FirstSlot      string `json:"first_slot"`
	LastSlot       string `json:"last_slot"`
	StepMinutes    int    `json:"step_minutes"`
}

// CreatorFraudRules are the fraud checks' thresholds.
type CreatorFraudRules struct {
	SelfReferral        bool     `json:"self_referral"`
	FarmingSignupsPerIP int      `json:"farming_signups_per_ip"`
	RefundSpikePercent  int      `json:"refund_spike_percent"`
	RefundSpikeMinPays  int      `json:"refund_spike_min_payments"`
	CodeLeak            bool     `json:"code_leak"`
	CouponHosts         []string `json:"coupon_hosts"`
}

// CreatorEmailSwitches turn the program's e-mails on or off.
type CreatorEmailSwitches struct {
	Welcome       bool `json:"welcome"`
	MonthlyReport bool `json:"monthly_report"`
	Milestone     bool `json:"milestone"`
	PayoutSent    bool `json:"payout_sent"`
	TaxReminder   bool `json:"tax_reminder"`
}

// Payout providers of the settings.
const (
	PayoutProviderMercury = "mercury"
	PayoutProviderManual  = "manual"
)

// CreatorProgram is the program's setting document.
type CreatorProgram struct {
	Founding                       CreatorTier          `json:"founding"`
	Standard                       CreatorTier          `json:"standard"`
	FoundingSpots                  int                  `json:"founding_spots"`
	ApprovalDelayDays              int                  `json:"approval_delay_days"`
	MinPayoutUSCents               int64                `json:"min_payout_us_cents"`
	MinPayoutIntlCents             int64                `json:"min_payout_intl_cents"`
	PayoutDay                      int                  `json:"payout_day"`
	PayoutProvider                 string               `json:"payout_provider"`
	RequireTaxForm                 bool                 `json:"require_tax_form"`
	CookieDays                     int                  `json:"cookie_days"`
	CodesOverrideCookie            bool                 `json:"codes_override_cookie"`
	BindExistingByCode             bool                 `json:"bind_existing_by_code"`
	AudienceBonusMinutes           int                  `json:"audience_bonus_minutes"`
	PartnerAdvisorIDs              []uuid.UUID          `json:"partner_advisor_ids"`
	PartnerMinAdvisorCommissionPct int                  `json:"partner_min_advisor_commission_percent"`
	Booking                        CreatorBookingRules  `json:"booking"`
	Fraud                          CreatorFraudRules    `json:"fraud"`
	Emails                         CreatorEmailSwitches `json:"emails"`
	ContactEmail                   string               `json:"contact_email"`
}

// Tier returns the defaults of a founding or a standard creator.
func (p CreatorProgram) Tier(founding bool) CreatorTier {
	if founding {
		return p.Founding
	}
	return p.Standard
}

// defaultCreatorProgram mirrors the row seeded by migration 0046; it is what
// an unreadable setting resolves to (the milestone set is resolved lazily).
func defaultCreatorProgram() CreatorProgram {
	return CreatorProgram{
		Founding:      CreatorTier{CommissionBps: 2000, WindowDays: 365, CreditMinutes: 60, Badge: true},
		Standard:      CreatorTier{CommissionBps: 2000, WindowDays: 90, CreditMinutes: 60},
		FoundingSpots: 10, ApprovalDelayDays: 30, MinPayoutUSCents: 2000, MinPayoutIntlCents: 5000, PayoutDay: 1,
		PayoutProvider: PayoutProviderMercury, RequireTaxForm: true, CookieDays: 30, CodesOverrideCookie: true,
		BindExistingByCode: true, AudienceBonusMinutes: 5, PartnerAdvisorIDs: []uuid.UUID{}, PartnerMinAdvisorCommissionPct: 20,
		Booking: CreatorBookingRules{DaysAhead: 14, MinNoticeHours: 12, FirstSlot: "10:00", LastSlot: "21:30", StepMinutes: 30},
		Fraud: CreatorFraudRules{SelfReferral: true, FarmingSignupsPerIP: 5, RefundSpikePercent: 20, RefundSpikeMinPays: 3, CodeLeak: true,
			CouponHosts: []string{"retailmenot.com", "coupons.com", "honey.com", "couponbirds.com", "slickdeals.net", "dealspotr.com"}},
		Emails:       CreatorEmailSwitches{Welcome: true, MonthlyReport: true, Milestone: true, PayoutSent: true, TaxReminder: true},
		ContactEmail: "partners@staryield.net",
	}
}

// creatorProgramSnapshot is the program with its version, as cached.
type creatorProgramSnapshot struct {
	CreatorProgram
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

// creatorProgramFrom reads the stored document over the defaults.
func creatorProgramFrom(st domain.SiteSetting) creatorProgramSnapshot {
	p := defaultCreatorProgram()
	if raw, err := json.Marshal(st.Value); err == nil {
		_ = json.Unmarshal(raw, &p) // a malformed document keeps the defaults for what it cannot say
	}
	if p.PartnerAdvisorIDs == nil {
		p.PartnerAdvisorIDs = []uuid.UUID{}
	}
	if p.Fraud.CouponHosts == nil {
		p.Fraud.CouponHosts = []string{}
	}
	return creatorProgramSnapshot{CreatorProgram: p, Version: st.Version, UpdatedAt: st.UpdatedAt}
}

func (p CreatorProgram) toMap() (domain.JSONMap, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	var m domain.JSONMap
	return m, json.Unmarshal(raw, &m)
}

// CreatorProgram returns the program setting (at most 10 s stale); the
// defaults when it cannot be read.
func (s *SiteService) CreatorProgram(ctx context.Context) CreatorProgram {
	snap := s.snapshot(ctx)
	if snap.Creator != nil {
		return snap.Creator.CreatorProgram
	}
	if snap.Defaults {
		return defaultCreatorProgram()
	}
	st, err := s.d.Repo.Setting(ctx, domain.SiteSettingCreatorProgram)
	if err != nil {
		warnErr(ctx, "site: read the creator program", err)
		return defaultCreatorProgram()
	}
	return creatorProgramFrom(*st).CreatorProgram
}

// CreatorProgramSetting is the setting as the admin console shows it.
type CreatorProgramSetting struct {
	CreatorProgram
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy *UserRef  `json:"updated_by,omitempty"`
}

// CreatorProgramInput is PUT /admin/creators/settings: the whole setting plus
// the version the admin read (a stale one is a 409).
type CreatorProgramInput struct {
	CreatorProgram
	Version *int `json:"version"`
}

// MilestoneSetLookup tells which milestone sets exist.
type MilestoneSetLookup interface {
	MilestoneSetsByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]repository.MilestoneSetRow, error)
}

// StoredCreatorProgram returns the stored setting (database, never the cache).
func (s *SiteService) StoredCreatorProgram(ctx context.Context) (*CreatorProgramSetting, error) {
	st, err := s.d.Repo.Setting(ctx, domain.SiteSettingCreatorProgram)
	if err != nil {
		return nil, mapRepoErr(err, "Setting")
	}
	snap := creatorProgramFrom(*st)
	out := &CreatorProgramSetting{CreatorProgram: snap.CreatorProgram, Version: snap.Version, UpdatedAt: snap.UpdatedAt}
	if st.UpdatedBy != nil {
		if name, ok := s.names(ctx, st.UpdatedBy)[*st.UpdatedBy]; ok {
			out.UpdatedBy = &UserRef{ID: *st.UpdatedBy, Name: name}
		}
	}
	return out, nil
}

var (
	slotPattern    = regexp.MustCompile(`^([01][0-9]|2[0-3]):([0-5][0-9])$`)
	couponHostRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	validStepsMins = map[int]bool{5: true, 10: true, 15: true, 20: true, 30: true, 60: true}
)

func rangeMessage(lo, hi int64) string {
	return fmt.Sprintf("Use a whole number between %d and %d.", lo, hi)
}

// slotMinutes parses "HH:MM" into minutes of the day (-1 when malformed).
func slotMinutes(v string) int {
	m := slotPattern.FindStringSubmatch(v)
	if m == nil {
		return -1
	}
	var h, mi int
	_, _ = fmt.Sscanf(m[1]+" "+m[2], "%d %d", &h, &mi)
	return h*60 + mi
}

// validateCreatorProgram checks every field and returns the failures keyed by
// JSON path. sets reports which milestone sets exist.
func validateCreatorProgram(p CreatorProgram, sets map[uuid.UUID]repository.MilestoneSetRow) map[string]string {
	f := map[string]string{}
	num := func(path string, v, lo, hi int64) {
		if v < lo || v > hi {
			f[path] = rangeMessage(lo, hi)
		}
	}
	tier := func(prefix string, t CreatorTier) {
		num(prefix+".commission_bps", int64(t.CommissionBps), 0, 10000)
		num(prefix+".window_days", int64(t.WindowDays), 1, 1095)
		num(prefix+".credit_minutes", int64(t.CreditMinutes), 0, 600)
		if sets == nil {
			return // no lookup wired: existence is not checked
		}
		if row, ok := sets[t.MilestoneSetID]; !ok || row.Set.ArchivedAt != nil {
			f[prefix+".milestone_set_id"] = "Choose an existing milestone set."
		}
	}
	tier("founding", p.Founding)
	tier("standard", p.Standard)
	num("founding_spots", int64(p.FoundingSpots), 0, 1000)
	num("approval_delay_days", int64(p.ApprovalDelayDays), 0, 120)
	num("min_payout_us_cents", p.MinPayoutUSCents, 0, 100_000_000)
	num("min_payout_intl_cents", p.MinPayoutIntlCents, 0, 100_000_000)
	num("payout_day", int64(p.PayoutDay), 1, 28)
	if p.PayoutProvider != PayoutProviderMercury && p.PayoutProvider != PayoutProviderManual {
		f["payout_provider"] = "Choose mercury or manual."
	}
	num("cookie_days", int64(p.CookieDays), 1, 365)
	num("audience_bonus_minutes", int64(p.AudienceBonusMinutes), 0, 60)
	num("partner_min_advisor_commission_percent", int64(p.PartnerMinAdvisorCommissionPct), 0, 100)
	if len(p.PartnerAdvisorIDs) > 50 {
		f["partner_advisor_ids"] = "Choose at most 50 advisors."
	}
	seen := map[uuid.UUID]bool{}
	for i, id := range p.PartnerAdvisorIDs {
		if id == uuid.Nil || seen[id] {
			f[fmt.Sprintf("partner_advisor_ids.%d", i)] = "Each advisor can be listed once."
		}
		seen[id] = true
	}
	b := p.Booking
	num("booking.days_ahead", int64(b.DaysAhead), 1, 60)
	num("booking.min_notice_hours", int64(b.MinNoticeHours), 0, 168)
	if !validStepsMins[b.StepMinutes] {
		f["booking.step_minutes"] = "Choose 5, 10, 15, 20, 30 or 60."
	}
	first, last := slotMinutes(b.FirstSlot), slotMinutes(b.LastSlot)
	if first < 0 {
		f["booking.first_slot"] = "Use a time such as 10:00."
	}
	if last < 0 {
		f["booking.last_slot"] = "Use a time such as 21:30."
	}
	if first >= 0 && last >= 0 && last < first {
		f["booking.last_slot"] = "The last slot must not be before the first slot."
	}
	fr := p.Fraud
	num("fraud.farming_signups_per_ip", int64(fr.FarmingSignupsPerIP), 1, 100)
	num("fraud.refund_spike_percent", int64(fr.RefundSpikePercent), 1, 100)
	num("fraud.refund_spike_min_payments", int64(fr.RefundSpikeMinPays), 1, 100)
	if len(fr.CouponHosts) > 50 {
		f["fraud.coupon_hosts"] = "List at most 50 domains."
	}
	for i, h := range fr.CouponHosts {
		if len(h) > 100 || !couponHostRe.MatchString(h) {
			f[fmt.Sprintf("fraud.coupon_hosts.%d", i)] = "Use a lowercase domain such as example.com."
		}
	}
	if addr, err := mail.ParseAddress(strings.TrimSpace(p.ContactEmail)); err != nil || addr.Address != strings.TrimSpace(p.ContactEmail) || len(p.ContactEmail) > 254 {
		f["contact_email"] = "Enter a valid email address."
	}
	return f
}

// UpdateCreatorProgram replaces the whole setting. A stale version is a 409
// version_conflict; an unchanged document is not a new version.
func (s *SiteService) UpdateCreatorProgram(ctx context.Context, in CreatorProgramInput) (*CreatorProgramSetting, error) {
	p := in.CreatorProgram
	p.ContactEmail = strings.TrimSpace(p.ContactEmail)
	if p.PartnerAdvisorIDs == nil {
		p.PartnerAdvisorIDs = []uuid.UUID{}
	}
	if p.Fraud.CouponHosts == nil {
		p.Fraud.CouponHosts = []string{}
	}
	for i, h := range p.Fraud.CouponHosts {
		p.Fraud.CouponHosts[i] = strings.ToLower(strings.TrimSpace(h))
	}
	var sets map[uuid.UUID]repository.MilestoneSetRow
	if s.d.MilestoneSets != nil {
		var err error
		sets, err = s.d.MilestoneSets.MilestoneSetsByID(ctx, []uuid.UUID{p.Founding.MilestoneSetID, p.Standard.MilestoneSetID})
		if err != nil {
			return nil, apperror.Internal(err)
		}
	}
	fields := validateCreatorProgram(p, sets)
	if in.Version != nil && *in.Version < 1 {
		fields["version"] = msgSiteWrongType
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	if len(p.PartnerAdvisorIDs) > 0 {
		eligible, err := s.d.PartnerAdvisors.PartnerEligible(ctx, p.PartnerAdvisorIDs, p.PartnerMinAdvisorCommissionPct)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if len(eligible) != len(p.PartnerAdvisorIDs) {
			return nil, apperror.Validation(map[string]string{"partner_advisor_ids": "Remove unavailable or inactive advisors and those below the minimum commission."})
		}
	}
	next, err := p.toMap()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	var before, after domain.JSONMap
	changed := false
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		changed = false
		st, err := s.d.Repo.SettingForUpdate(ctx, domain.SiteSettingCreatorProgram)
		if err != nil {
			return err
		}
		if in.Version != nil && *in.Version != st.Version {
			return apperror.VersionConflict(st.Version)
		}
		cur, err := creatorProgramFrom(*st).CreatorProgram.toMap()
		if err != nil {
			return err
		}
		before, after = cur, next
		if jsonEqual(before, after) {
			return nil
		}
		changed = true
		return s.d.Repo.SaveSetting(ctx, domain.SiteSettingCreatorProgram, next, st.Version+1, actor(ctx), s.d.Clock.Now())
	})
	if err != nil {
		return nil, mapRepoErr(err, "Setting")
	}
	if changed {
		s.changed(ctx)
		s.record(ctx, "creator_program.updated", "site_setting", domain.SiteSettingCreatorProgram, map[string]any{"before": before, "after": after})
	}
	return s.StoredCreatorProgram(ctx)
}

func jsonEqual(a, b domain.JSONMap) bool {
	x, _ := json.Marshal(a) // maps marshal with sorted keys
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
