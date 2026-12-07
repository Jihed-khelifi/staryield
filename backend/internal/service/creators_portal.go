package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// The creator's own API (docs/creator-program.md §5). Every method takes the
// caller's user id and reads only that account's creator record.

// Portal views (contract §5).

// PortalTerms are the deal as the creator reads it.
type PortalTerms struct {
	CommissionPercent float64 `json:"commission_percent"`
	WindowDays        int     `json:"window_days"`
	WindowMonths      *int    `json:"window_months,omitempty"`
	CreditMinutes     int     `json:"credit_minutes"`
	MilestonesCents   []int64 `json:"milestones_cents"`
	ApprovalDelayDays int     `json:"approval_delay_days"`
}

// PortalTax is the creator's tax form state.
type PortalTax struct {
	Status        domain.CreatorTaxStatus `json:"status"`
	Kind          string                  `json:"kind"`
	RequiredKind  string                  `json:"required_kind"`
	RejectReason  string                  `json:"reject_reason,omitempty"`
	SubmittedAt   *time.Time              `json:"submitted_at,omitempty"`
	ReminderDates []string                `json:"reminder_dates"`
}

// CreatorInviteInfo answers GET /me/creator/invite.
type CreatorInviteInfo struct {
	DisplayName      string      `json:"display_name"`
	EmailHint        string      `json:"email_hint"`
	Founding         bool        `json:"founding"`
	Terms            PortalTerms `json:"terms"`
	AgreementVersion string      `json:"agreement_version"`
	Status           string      `json:"status"`
}

// Invite statuses.
const (
	InviteValid          = "valid"
	InviteExpired        = "expired"
	InviteUsed           = "used"
	InviteEmailMismatch  = "email_mismatch"
	InviteSignInRequired = "sign_in_required"
)

// CreatorMe is the creator part of GET /me.
type CreatorMe struct {
	Status   domain.CreatorStatus `json:"status"`
	Founding bool                 `json:"founding"`
}

type portalCreator struct {
	DisplayName string                   `json:"display_name"`
	FirstName   string                   `json:"first_name"`
	Status      domain.CreatorStatus     `json:"status"`
	Founding    bool                     `json:"founding"`
	Platforms   []domain.CreatorPlatform `json:"platforms"`
}

type portalLink struct {
	URL              string `json:"url"`
	Display          string `json:"display"`
	Code             string `json:"code"`
	CodeBonusMinutes int    `json:"code_bonus_minutes"`
	FreeMinutesBase  int    `json:"free_minutes_base"`
}

type portalFunnel struct {
	Clicks          int64   `json:"clicks"`
	Signups         int64   `json:"signups"`
	PayingCustomers int64   `json:"paying_customers"`
	RepeatCustomers int64   `json:"repeat_customers"`
	SignupRate      float64 `json:"signup_rate"`
	PayingRate      float64 `json:"paying_rate"`
	RepeatRate      float64 `json:"repeat_rate"`
	ConversionRate  float64 `json:"conversion_rate"`
}

type portalEarnings struct {
	PendingCents         int64      `json:"pending_cents"`
	FirstPendingApproves *time.Time `json:"first_pending_approves_at,omitempty"`
	ApprovedCents        int64      `json:"approved_cents"`
	ApprovedBonusCents   int64      `json:"approved_bonus_cents"`
	PaidCents            int64      `json:"paid_cents"`
	LifetimeCents        int64      `json:"lifetime_cents"`
}

type portalMilestone struct {
	ThresholdCents  int64      `json:"threshold_cents"`
	BonusCents      int64      `json:"bonus_cents"`
	FeaturesCreator bool       `json:"features_creator"`
	AwardedAt       *time.Time `json:"awarded_at,omitempty"`
}

type portalPrevious struct {
	ThresholdCents int64     `json:"threshold_cents"`
	BonusCents     int64     `json:"bonus_cents"`
	AwardedAt      time.Time `json:"awarded_at"`
}

type portalMilestones struct {
	ApprovedNetSalesCents int64              `json:"approved_net_sales_cents"`
	Next                  *NextMilestoneView `json:"next"`
	Previous              *portalPrevious    `json:"previous,omitempty"`
	All                   []portalMilestone  `json:"all"`
}

type portalCredits struct {
	Granted     int                 `json:"granted"`
	Used        int                 `json:"used"`
	Left        int                 `json:"left"`
	NextBooking *CreatorBookingView `json:"next_booking,omitempty"`
}

type portalHelp struct {
	AgreementVersion string `json:"agreement_version"`
	ContactEmail     string `json:"contact_email"`
}

// CreatorDashboard is the whole portal home in one answer.
type CreatorDashboard struct {
	Creator            portalCreator    `json:"creator"`
	Terms              PortalTerms      `json:"terms"`
	Link               portalLink       `json:"link"`
	Range              string           `json:"range"`
	Funnel             portalFunnel     `json:"funnel"`
	Earnings           portalEarnings   `json:"earnings"`
	NextPayout         PortalNextPayout `json:"next_payout"`
	Milestone          portalMilestones `json:"milestone"`
	Credits            portalCredits    `json:"credits"`
	Tax                PortalTax        `json:"tax"`
	PayoutAccountSaved bool             `json:"payout_account_saved"`
	Help               portalHelp       `json:"help"`
}

// CreatorLinkRow is one trackable link (or the code) with its numbers.
type CreatorLinkRow struct {
	ID            *uuid.UUID `json:"id,omitempty"`
	Kind          string     `json:"kind"`
	Label         string     `json:"label"`
	Platform      string     `json:"platform"`
	URL           string     `json:"url"`
	Display       string     `json:"display"`
	UTMSource     string     `json:"utm_source,omitempty"`
	UTMContent    string     `json:"utm_content,omitempty"`
	Clicks        *int64     `json:"clicks"`
	Signups       int64      `json:"signups"`
	Paying        int64      `json:"paying"`
	NetSalesCents int64      `json:"net_sales_cents"`
	CreatedAt     *time.Time `json:"created_at,omitempty"`
}

// CreatorLinks answers GET /me/creator/links.
type CreatorLinks struct {
	Main  CreatorLinkRow   `json:"main"`
	Code  CreatorLinkRow   `json:"code"`
	Posts []CreatorLinkRow `json:"posts"`
}

// PortalLedgerLine is a ledger line without any customer identity.
type PortalLedgerLine struct {
	ID                 uuid.UUID                  `json:"id"`
	Date               time.Time                  `json:"date"`
	Type               domain.CreatorLedgerType   `json:"type"`
	Status             domain.CreatorLedgerStatus `json:"status"`
	ApproveAfter       *time.Time                 `json:"approve_after,omitempty"`
	Product            string                     `json:"product,omitempty"`
	PaidByCustomerCent *int64                     `json:"paid_by_customer_cents,omitempty"`
	AmountCents        int64                      `json:"amount_cents"`
}

// CreatorPostInput creates a post link.
type CreatorPostInput struct {
	Platform string `json:"platform"`
	PostName string `json:"post_name"`
}

// ---------------------------------------------------------------------------
// Lookups
// ---------------------------------------------------------------------------

// own returns the caller's creator record (404 not_a_creator).
func (s *CreatorService) own(ctx context.Context, userID uuid.UUID) (*domain.Creator, error) {
	c, err := s.d.Repo.CreatorByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotACreator()
		}
		return nil, apperror.Internal(err)
	}
	return c, nil
}

// CreatorOf is GET /me's creator block (nil when the account is no creator).
func (s *CreatorService) CreatorOf(ctx context.Context, userID uuid.UUID) *CreatorMe {
	if s == nil {
		return nil
	}
	c, err := s.d.Repo.CreatorByUser(ctx, userID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			warnErr(ctx, "creators: read the creator of a user", err)
		}
		return nil
	}
	return &CreatorMe{Status: c.Status, Founding: c.Founding}
}

// IsActivePartner reports whether the account is an active creator (the
// advisor's client view shows a partner badge).
func (s *CreatorService) IsActivePartner(ctx context.Context, userID uuid.UUID) bool {
	if s == nil {
		return false
	}
	me := s.CreatorOf(ctx, userID)
	return me != nil && me.Status == domain.CreatorActive
}

func portalTerms(t domain.CreatorTerms, set []domain.CreatorMilestone, delay int) PortalTerms {
	out := PortalTerms{CommissionPercent: float64(t.CommissionBps) / 100, WindowDays: t.WindowDays, CreditMinutes: t.CreditMinutes,
		MilestonesCents: make([]int64, 0, len(set)), ApprovalDelayDays: delay}
	if t.WindowDays >= 360 && t.WindowDays%30 == 0 {
		m := t.WindowDays / 30
		out.WindowMonths = &m
	}
	for _, m := range set {
		out.MilestonesCents = append(out.MilestonesCents, m.ThresholdCents)
	}
	return out
}

func (s *CreatorService) termsOf(ctx context.Context, creatorID uuid.UUID) (domain.CreatorTerms, []domain.CreatorMilestone, error) {
	cur, err := s.d.Repo.CurrentTerms(ctx, []uuid.UUID{creatorID})
	if err != nil {
		return domain.CreatorTerms{}, nil, err
	}
	t, ok := cur[creatorID]
	if !ok {
		return domain.CreatorTerms{}, nil, errors.New("creators: no terms for " + creatorID.String())
	}
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, []uuid.UUID{t.MilestoneSetID})
	if err != nil {
		return domain.CreatorTerms{}, nil, err
	}
	return t, sets[t.MilestoneSetID].Milestones, nil
}

// ---------------------------------------------------------------------------
// Invitation
// ---------------------------------------------------------------------------

func emailHint(email string) string {
	local, host := splitMail(email)
	if local == "" || host == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(local)
	return string(r) + "***@" + host
}

// InviteInfo answers GET /me/creator/invite: what the landing page shows
// (works signed out; userID is nil then).
func (s *CreatorService) InviteInfo(ctx context.Context, token string, userID *uuid.UUID) (*CreatorInviteInfo, error) {
	c, err := s.d.Repo.CreatorByInviteHash(ctx, security.HashToken(token))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("Invitation")
		}
		return nil, apperror.Internal(err)
	}
	t, set, err := s.termsOf(ctx, c.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := &CreatorInviteInfo{DisplayName: c.DisplayName, EmailHint: emailHint(c.Email), Founding: c.Founding,
		Terms: portalTerms(t, set, s.program(ctx).ApprovalDelayDays), AgreementVersion: domain.CreatorAgreementVersion}
	switch {
	case c.Status != domain.CreatorInvited:
		out.Status = InviteUsed
	case c.InviteExpiresAt == nil || !c.InviteExpiresAt.After(s.d.Clock.Now()):
		out.Status = InviteExpired
	case userID == nil:
		out.Status = InviteSignInRequired
	default:
		u, err := s.d.Users.GetByID(ctx, *userID)
		if err != nil {
			return nil, mapRepoErr(err, "User")
		}
		if u.EmailVerifiedAt == nil || NormalizeMailbox(u.Email) != NormalizeMailbox(c.Email) {
			out.Status = InviteEmailMismatch
		} else {
			out.Status = InviteValid
		}
	}
	return out, nil
}

// Accept activates the creator behind the token for the signed-in account:
// the verified e-mail must be the invited one, the agreement version the
// current one. The reading minutes are tracked on the creator, not in the wallet.
func (s *CreatorService) Accept(ctx context.Context, userID uuid.UUID, token, agreementVersion, rng string) (*CreatorDashboard, error) {
	if agreementVersion != domain.CreatorAgreementVersion {
		return nil, apperror.AgreementOutdated()
	}
	hash := security.HashToken(token)
	now := s.d.Clock.Now()
	var creator *domain.Creator
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		found, err := s.d.Repo.CreatorByInviteHash(ctx, hash)
		if err != nil {
			return err
		}
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, found.ID)
		if err != nil {
			return err
		}
		if c.Status != domain.CreatorInvited || c.InviteTokenHash != hash {
			return apperror.InviteUsed()
		}
		if c.InviteExpiresAt == nil || !c.InviteExpiresAt.After(now) {
			return apperror.InviteExpired()
		}
		u, err := s.d.Users.GetByID(ctx, userID)
		if err != nil {
			return err
		}
		if u.EmailVerifiedAt == nil || NormalizeMailbox(u.Email) != NormalizeMailbox(c.Email) {
			return apperror.EmailMismatch()
		}
		t, _, err := s.termsOf(ctx, c.ID)
		if err != nil {
			return err
		}
		// The token hash stays: the status already refuses a second accept, and the link can say it was used
		// (GET /me/creator/invite). Ending or erasing the creator clears it.
		fields := map[string]any{"user_id": userID, "status": domain.CreatorActive, "accepted_at": now,
			"invite_expires_at": nil, "agreement_version": agreementVersion, "agreement_accepted_at": now,
			"agreement_ip_hash": s.d.Signals.IPHash(ctx), "reading_minutes_granted": t.CreditMinutes}
		if err := s.d.Repo.UpdateCreator(ctx, c.ID, fields); err != nil {
			return err
		}
		creator = c
		return nil
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.NotFound("Invitation")
		}
		var ae *apperror.Error
		if errors.As(err, &ae) {
			return nil, err
		}
		if errors.Is(err, repository.ErrCreatorUserTaken) {
			return nil, apperror.Conflict(apperror.CodeConflict, "This account is already a creator.")
		}
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.accepted", creator.ID, map[string]any{"agreement_version": agreementVersion})
	return s.Dashboard(ctx, userID, rng)
}

// ---------------------------------------------------------------------------
// Dashboard
// ---------------------------------------------------------------------------

// Dashboard ranges.
const (
	Range7d  = "7d"
	Range30d = "30d"
	Range90d = "90d"
	RangeAll = "all"
)

func (s *CreatorService) portalRange(raw string) (string, time.Time, time.Time, error) {
	now := s.d.Clock.Now()
	to := now.Add(time.Second)
	switch raw {
	case "", Range30d:
		return Range30d, now.AddDate(0, 0, -30), to, nil
	case Range7d:
		return Range7d, now.AddDate(0, 0, -7), to, nil
	case Range90d:
		return Range90d, now.AddDate(0, 0, -90), to, nil
	case RangeAll:
		return RangeAll, time.Unix(0, 0).UTC(), to, nil
	}
	return "", time.Time{}, time.Time{}, apperror.Validation(map[string]string{"range": "Choose 7d, 30d, 90d or all."})
}

func share(n, d int64) float64 {
	if d <= 0 {
		return 0
	}
	return min(float64(n)/float64(d), 1)
}

func displayURL(u string) string {
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	return strings.TrimRight(u, "/")
}

func (s *CreatorService) portalTax(c *domain.Creator, account *domain.CreatorPayoutAccount, forms []domain.CreatorTaxForm, pv PayoutPreview) PortalTax {
	required := "w9"
	if account != nil && account.Country != "US" {
		required = "w8ben"
	}
	t := PortalTax{Status: c.TaxStatus, Kind: c.TaxKind, RequiredKind: required, ReminderDates: []string{}}
	if len(forms) > 0 {
		t.SubmittedAt = &forms[0].CreatedAt
		if forms[0].Status == "rejected" {
			t.RejectReason = forms[0].RejectReason
		}
	}
	if c.TaxStatus != domain.TaxApproved && c.TaxStatus != domain.TaxExternal {
		if due, err := time.Parse("2006-01-02", pv.Date); err == nil {
			prev := due.AddDate(0, -1, 0)
			for _, day := range []int{20, 28} {
				t.ReminderDates = append(t.ReminderDates, time.Date(prev.Year(), prev.Month(), day, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
			}
		}
	}
	return t
}

// Dashboard answers GET /me/creator (one request for the whole home).
func (s *CreatorService) Dashboard(ctx context.Context, userID uuid.UUID, rangeRaw string) (*CreatorDashboard, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	rng, from, to, err := s.portalRange(rangeRaw)
	if err != nil {
		return nil, err
	}
	d, err := s.dashboard(ctx, c, rng, from, to)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return d, nil
}

func (s *CreatorService) dashboard(ctx context.Context, c *domain.Creator, rng string, from, to time.Time) (*CreatorDashboard, error) {
	program := s.program(ctx)
	terms, set, err := s.termsOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	funnel, err := s.d.Repo.Funnel(ctx, c.ID, from, to)
	if err != nil {
		return nil, err
	}
	earn, err := s.d.Repo.Earnings(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	awards, err := s.d.Repo.AwardsOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	approvedNet, err := s.d.Repo.ApprovedNetSales(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	codes, err := s.d.Repo.CodesOf(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	account, err := s.d.Repo.PayoutAccountOf(ctx, c.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	forms, err := s.d.Repo.TaxFormsOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	flags, err := s.d.Repo.OpenFlagCreators(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	pv := s.preview(ctx, c, account, earn.ApprovedCents, flags[c.ID])

	d := &CreatorDashboard{Range: rng, Terms: portalTerms(terms, set, program.ApprovalDelayDays),
		Creator: portalCreator{DisplayName: c.DisplayName, FirstName: firstWord(c.DisplayName), Status: c.Status, Founding: c.Founding, Platforms: platformsOf(c)},
		Funnel: portalFunnel{Clicks: funnel.Clicks, Signups: funnel.Signups, PayingCustomers: funnel.Paying, RepeatCustomers: funnel.Repeat,
			SignupRate: share(funnel.Signups, funnel.Clicks), PayingRate: share(funnel.Paying, funnel.Signups), RepeatRate: share(funnel.Repeat, funnel.Paying),
			ConversionRate: share(funnel.Paying, funnel.Clicks)},
		Earnings: portalEarnings{PendingCents: earn.PendingCents, FirstPendingApproves: earn.FirstPendingApproves, ApprovedCents: earn.ApprovedCents,
			ApprovedBonusCents: earn.ApprovedBonusCents, PaidCents: earn.PaidCents, LifetimeCents: earn.LifetimeCents},
		NextPayout: portalNextPayout(pv), Tax: s.portalTax(c, account, forms, pv), PayoutAccountSaved: account != nil,
		Credits: portalCredits{Granted: c.ReadingMinutesGranted, Used: c.ReadingMinutesUsed, Left: max(c.ReadingMinutesGranted-c.ReadingMinutesUsed, 0)},
		Help:    portalHelp{AgreementVersion: domain.CreatorAgreementVersion, ContactEmail: program.ContactEmail}}
	url := s.creatorURL(c.Slug, "")
	d.Link = portalLink{URL: url, Display: displayURL(url), CodeBonusMinutes: program.AudienceBonusMinutes, FreeMinutesBase: s.d.SignupFreeMinutes(ctx)}
	for _, k := range codes[c.ID] {
		if k.Active {
			d.Link.Code, d.Link.CodeBonusMinutes = k.Code, k.BonusMinutes
		}
	}
	d.Milestone = portalMilestoneState(set, awards, approvedNet)
	if d.Credits.NextBooking, err = s.nextBookingView(ctx, c); err != nil {
		return nil, err
	}
	return d, nil
}

func portalMilestoneState(set []domain.CreatorMilestone, awards []domain.CreatorMilestoneAward, approvedNet int64) portalMilestones {
	done := map[int64]time.Time{}
	var prev *domain.CreatorMilestoneAward
	for i := range awards {
		done[awards[i].ThresholdCents] = awards[i].AwardedAt
		if prev == nil || awards[i].AwardedAt.After(prev.AwardedAt) {
			prev = &awards[i]
		}
	}
	marks := map[int64]bool{}
	out := portalMilestones{ApprovedNetSalesCents: approvedNet, All: make([]portalMilestone, 0, len(set))}
	for _, m := range set {
		pm := portalMilestone{ThresholdCents: m.ThresholdCents, BonusCents: m.BonusCents, FeaturesCreator: m.FeaturesCreator}
		if at, ok := done[m.ThresholdCents]; ok {
			t := at
			pm.AwardedAt = &t
			marks[m.ThresholdCents] = true
		}
		out.All = append(out.All, pm)
	}
	out.Next = nextMilestone(set, marks, approvedNet)
	if prev != nil {
		out.Previous = &portalPrevious{ThresholdCents: prev.ThresholdCents, BonusCents: prev.BonusCents, AwardedAt: prev.AwardedAt}
	}
	return out
}

// ---------------------------------------------------------------------------
// Links
// ---------------------------------------------------------------------------

func (s *CreatorService) linkRow(c *domain.Creator, l domain.ShortLink, st repository.CreatorLinkStats) CreatorLinkRow {
	kind, label := "post", l.Label
	platform := ""
	if domain.ValidCreatorPlatform(l.UTMSource) {
		platform = l.UTMSource
	}
	if l.PostSlug == "" {
		kind, label = "main", "Main link"
	}
	url := s.creatorURL(c.Slug, l.PostSlug)
	id, created, clicks := l.ID, l.CreatedAt, st.Clicks
	return CreatorLinkRow{ID: &id, Kind: kind, Label: label, Platform: platform, URL: url, Display: displayURL(url), UTMSource: l.UTMSource,
		UTMContent: l.UTMContent, Clicks: &clicks, Signups: st.Signups, Paying: st.Paying, NetSalesCents: st.NetSalesCents, CreatedAt: &created}
}

func (s *CreatorService) links(ctx context.Context, c *domain.Creator, from, to time.Time) (*CreatorLinks, error) {
	ls, err := s.d.Repo.LinksOf(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	stats, err := s.d.Repo.LinkStats(ctx, c.ID, from, to)
	if err != nil {
		return nil, err
	}
	byLink := map[uuid.UUID]repository.CreatorLinkStats{}
	var code repository.CreatorLinkStats
	for _, st := range stats {
		if st.LinkID != nil {
			byLink[*st.LinkID] = st
		} else if st.Source == domain.CreatorSourceCode {
			code = st
		}
	}
	out := &CreatorLinks{Posts: []CreatorLinkRow{}}
	for _, l := range ls {
		row := s.linkRow(c, l, byLink[l.ID])
		if l.PostSlug == "" {
			out.Main = row
		} else {
			out.Posts = append(out.Posts, row)
		}
	}
	codes, err := s.d.Repo.CodesOf(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return nil, err
	}
	codeText := ""
	for _, k := range codes[c.ID] {
		if k.Active {
			codeText = k.Code
		}
	}
	out.Code = CreatorLinkRow{Kind: "code", Label: "Your code", Platform: "", Display: codeText, Clicks: nil, Signups: code.Signups, Paying: code.Paying,
		NetSalesCents: code.NetSalesCents}
	return out, nil
}

// Links answers GET /me/creator/links.
func (s *CreatorService) Links(ctx context.Context, userID uuid.UUID, rangeRaw string) (*CreatorLinks, error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, err
	}
	_, from, to, err := s.portalRange(rangeRaw)
	if err != nil {
		return nil, err
	}
	out, err := s.links(ctx, c, from, to)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return out, nil
}

// CreatePostLink adds a post link (created true) or returns the existing one
// of the same platform and slug.
func (s *CreatorService) CreatePostLink(ctx context.Context, userID uuid.UUID, in CreatorPostInput) (row *CreatorLinkRow, created bool, err error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	fields := map[string]string{}
	if !domain.ValidCreatorPlatform(in.Platform) {
		fields["platform"] = "Choose a platform."
	}
	name := CleanLine(in.PostName)
	slug := domain.CreatorSlugify(name, creatorPostSlugMax)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 || slug == "" {
		fields["post_name"] = "Give the post a name of 1 to 80 characters."
	}
	if len(fields) > 0 {
		return nil, false, apperror.Validation(fields)
	}
	if c.Status == domain.CreatorInvited {
		return nil, false, apperror.NotACreator()
	}
	existing, err := s.d.Repo.LinkByPost(ctx, c.ID, slug)
	switch {
	case err == nil && existing.UTMSource == in.Platform:
		return s.postRow(c, *existing), false, nil
	case err == nil: // the slug exists on another platform: the platform joins it
		suffix := "-" + in.Platform
		slug = strings.TrimRight(slug[:min(len(slug), creatorPostSlugMax-len(suffix))], "-") + suffix
		if existing, err = s.d.Repo.LinkByPost(ctx, c.ID, slug); err == nil {
			return s.postRow(c, *existing), false, nil
		}
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, false, apperror.Internal(err)
	}
	n, err := s.d.Repo.CountLinksSince(ctx, c.ID, s.d.Clock.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, false, apperror.Internal(err)
	}
	if n >= creatorPostLinksPerDay {
		return nil, false, apperror.RateLimited(time.Hour)
	}
	l, err := s.d.Growth.CreateCreatorLink(ctx, CreatorLinkSpec{CreatorID: c.ID, PostSlug: slug, CampaignID: c.CampaignID, Destination: "/",
		UTMSource: in.Platform, UTMMedium: "social", UTMCampaign: "creator-" + c.Slug, UTMContent: slug, Label: name, CreatedBy: &userID})
	if err != nil {
		// A parallel request may have made the same link.
		if again, gerr := s.d.Repo.LinkByPost(ctx, c.ID, slug); gerr == nil {
			return s.postRow(c, *again), false, nil
		}
		return nil, false, mapRepoErr(err, "Link")
	}
	return s.postRow(c, *l), true, nil
}

func (s *CreatorService) postRow(c *domain.Creator, l domain.ShortLink) *CreatorLinkRow {
	r := s.linkRow(c, l, repository.CreatorLinkStats{})
	return &r
}

// ---------------------------------------------------------------------------
// Ledger
// ---------------------------------------------------------------------------

// Ledger answers GET /me/creator/ledger.
func (s *CreatorService) PortalLedger(ctx context.Context, userID uuid.UUID, typ, cursor string, limit int) (Page[PortalLedgerLine], error) {
	c, err := s.own(ctx, userID)
	if err != nil {
		return Page[PortalLedgerLine]{}, err
	}
	cur, err := decodeCursor(cursor)
	if err != nil {
		return Page[PortalLedgerLine]{}, err
	}
	f := repository.CreatorLedgerFilter{CreatorID: c.ID, Cursor: cur, Limit: clampPage(limit, 50, 50)}
	if typ != "" {
		t := domain.CreatorLedgerType(typ)
		if !t.Valid() {
			return Page[PortalLedgerLine]{}, apperror.Validation(map[string]string{"type": "Choose commission, bonus, reversal or adjustment."})
		}
		f.Types = []domain.CreatorLedgerType{t}
	}
	es, err := s.d.Repo.LedgerPage(ctx, f)
	if err != nil {
		return Page[PortalLedgerLine]{}, apperror.Internal(err)
	}
	page := Page[PortalLedgerLine]{Items: make([]PortalLedgerLine, 0, len(es))}
	for _, e := range es {
		l := PortalLedgerLine{ID: e.ID, Date: e.CreatedAt, Type: e.Type, Status: e.Status, ApproveAfter: e.ApproveAfter, Product: e.Product, AmountCents: e.AmountCents}
		if e.Status == domain.LineReversed {
			l.Product = "refunded"
		}
		if e.Type == domain.LedgerCommission {
			g := e.GrossCents
			l.PaidByCustomerCent = &g
		}
		page.Items = append(page.Items, l)
	}
	if len(es) == f.Limit {
		last := es[len(es)-1]
		page.NextCursor = repository.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return page, nil
}
