package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Jihed-khelifi/staryield/backend/internal/analytics"
	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/clock"
	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/payout"
	"github.com/Jihed-khelifi/staryield/backend/internal/realtime"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"github.com/Jihed-khelifi/staryield/backend/internal/storage"
)

// The creator partner program (docs/creator-program.md). CreatorService is
// split by concern, one file each:
//
//	creators.go              wiring, shared helpers, invitations and the admin's writes
//	creators_attribution.go  the /r route, the sy_cr cookie, binding customers
//	creators_ledger.go       commission lines, reversals and the observers
//	creators_milestones.go   approval and milestone awards (the maintenance job)
//	creators_admin.go        admin reads: list, summary, detail, ledger, customers, flags, sets
//	creators_portal.go       the creator's own API
//	creators_notify.go       e-mails, notifications and realtime events
//	creators_account.go      payout accounts (portal and admin) and the provider recipient link
//	creators_tax.go          tax forms, tax status, reminders and retention
//	creators_payouts.go      the payout engine: preview, monthly run, Pay now, mark-paid, cancel, retry, refresh
//	creators_fraud.go        fraud checks of the maintenance job
//	creators_bookings.go     partner readings: options, bookings, start, expiry

// CreatorSettings configure the creator service.
type CreatorSettings struct {
	// FrontendURL is the site's public base URL (portal and /r links).
	FrontendURL string
	// CookieSecret signs the sy_cr cookie (the CSRF secret).
	CookieSecret string
	IPHashSecret string
	// InviteTTL is how long an invitation link works (default 14 days).
	InviteTTL time.Duration
}

// CreatorDeps are the creator service's collaborators.
type CreatorDeps struct {
	Tx    database.TxManager
	Repo  repository.CreatorStore
	Users repository.UserRepository
	Audit repository.AuditRepository
	// Growth owns campaigns, links and the click pipeline.
	Growth *GrowthService
	// Site owns the program's settings document.
	Site *SiteService
	// Wallet grants the audience bonus minutes.
	Wallet *WalletService
	// SignupFreeMinutes is the free minutes every new account gets (shown on the portal).
	SignupFreeMinutes func(ctx context.Context) int
	// Program reads the program setting (SiteService.CreatorProgram).
	Program  func(ctx context.Context) CreatorProgram
	Mail     EmailQueue
	Notifier Notifier
	Events   EventPublisher
	Tracker  analytics.Tracker
	Clock    clock.Clock
	Signals  AttributionSignals
	Cfg      CreatorSettings
	// ProviderAvailable reports whether a payout provider can send money; nil
	// means only the manual provider can (phase 2 wires the adapters).
	ProviderAvailable func(provider string) bool
	// Payouts holds the payout providers (nil: no provider can send money).
	Payouts *payout.Registry
	// Hasher re-checks the password before bank details change.
	Hasher *security.PasswordHasher
	// Sealer seals bank details and tax files (AD: creator id / storage key).
	Sealer *security.Sealer
	// Files is the private bucket of tax forms.
	Files storage.ObjectStore
	// Psychics reads the designated advisors of partner readings.
	Psychics repository.PsychicRepository
	// Chat requests the live chat of a booked partner reading.
	Chat PartnerChat
}

// PartnerChat is the live chat as the creator program uses it.
type PartnerChat interface {
	RequestPartnerSession(ctx context.Context, clientID, psychicID, bookingID uuid.UUID, requestKey string) (*SessionView, error)
}

// CreatorService owns the creator program's rules.
type CreatorService struct {
	d     CreatorDeps
	steps []CreatorMaintenanceStep
}

// Creator program limits.
const (
	creatorInviteTTL        = 14 * 24 * time.Hour
	creatorNameMax          = 80
	creatorHandleMax        = 60
	creatorSlugMax          = 40
	creatorPostSlugMax      = 60
	creatorPostLinksPerDay  = 50
	creatorAdjustmentMax    = 100_000_000
	creatorNoteMin          = 3
	creatorReasonMax        = 200
	creatorAdjustReasonMax  = 300
	creatorTokenBytes       = 32
	creatorCodeSuggestTries = 40
)

// NewCreatorService wires the creator service.
func NewCreatorService(d CreatorDeps) *CreatorService {
	if d.Notifier == nil {
		d.Notifier = NoopNotifier{}
	}
	if d.Events == nil {
		d.Events = NoopPublisher{}
	}
	if d.Tracker == nil {
		d.Tracker = analytics.Noop{}
	}
	if d.Cfg.InviteTTL <= 0 {
		d.Cfg.InviteTTL = creatorInviteTTL
	}
	return &CreatorService{d: d}
}

func (s *CreatorService) record(ctx context.Context, action string, creatorID uuid.UUID, meta map[string]any) {
	recordAudit(ctx, s.d.Audit, s.d.Clock, s.d.Cfg.IPHashSecret, action, "creator", creatorID.String(), meta)
}

// recordStrict writes the audit row first and returns 503 when it cannot be
// written: reads of personal data (bank details, tax forms) fail closed.
func (s *CreatorService) recordStrict(ctx context.Context, action string, creatorID uuid.UUID, meta map[string]any) error {
	if err := recordAuditStrict(ctx, s.d.Audit, s.d.Clock, s.d.Cfg.IPHashSecret, action, "creator", creatorID.String(), meta); err != nil {
		warnErr(ctx, "creators: the audit row of a personal data view could not be written", err, zap.String("action", action))
		return apperror.Unavailable(err)
	}
	return nil
}

// program returns the program setting.
func (s *CreatorService) program(ctx context.Context) CreatorProgram { return s.d.Program(ctx) }

// currency is the program currency (the payments currency).
func (s *CreatorService) currency() string { return s.d.Growth.Settings().Currency }

// creatorURL is the public link of a creator ("" post is the main link).
func (s *CreatorService) creatorURL(slug, post string) string {
	u := strings.TrimRight(s.d.Cfg.FrontendURL, "/") + "/r/" + slug
	if post != "" {
		u += "/" + post
	}
	return u
}

// portalURL is where a creator's portal lives (a locale-less path; the web app adds the locale).
func (s *CreatorService) portalURL() string {
	return strings.TrimRight(s.d.Cfg.FrontendURL, "/") + "/partners"
}

// inviteURL is the invitation link of a token.
func (s *CreatorService) inviteURL(locale, token string) string {
	return strings.TrimRight(s.d.Cfg.FrontendURL, "/") + "/" + locale + "/partners/join?token=" + token
}

// initials turns a name into "m. r." (first letters of the first two words).
func initials(name string) string {
	var out []string
	for _, w := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(w)
		if r == utf8.RuneError {
			continue
		}
		out = append(out, strings.ToLower(string(r))+".")
		if len(out) == 2 {
			break
		}
	}
	return strings.Join(out, " ")
}

func (s *CreatorService) creator(ctx context.Context, id uuid.UUID) (*domain.Creator, error) {
	c, err := s.d.Repo.CreatorByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	return c, nil
}

// ---------------------------------------------------------------------------
// Invitations
// ---------------------------------------------------------------------------

// CreatorInvite is POST /admin/creators.
type CreatorInvite struct {
	DisplayName    string                   `json:"display_name"`
	Email          string                   `json:"email"`
	Platforms      []domain.CreatorPlatform `json:"platforms"`
	Founding       bool                     `json:"founding"`
	CommissionBps  int                      `json:"commission_bps"`
	WindowDays     int                      `json:"window_days"`
	CreditMinutes  int                      `json:"credit_minutes"`
	MilestoneSetID uuid.UUID                `json:"milestone_set_id"`
	Code           string                   `json:"code"`
	Slug           string                   `json:"slug"`
}

// cleanPlatforms validates the platform list, keyed by JSON path.
func cleanPlatforms(in []domain.CreatorPlatform, fields map[string]string) []domain.CreatorPlatform {
	out := make([]domain.CreatorPlatform, 0, len(in))
	if len(in) > len(domain.CreatorPlatforms) {
		fields["platforms"] = "Add each platform once."
		return out
	}
	seen := map[string]bool{}
	for i, p := range in {
		path := fmt.Sprintf("platforms.%d", i)
		handle := strings.TrimPrefix(CleanLine(p.Handle), "@")
		switch {
		case !domain.ValidCreatorPlatform(p.Platform):
			fields[path+".platform"] = "Choose a supported platform."
		case seen[p.Platform]:
			fields[path+".platform"] = "Add each platform once."
		case handle == "" || utf8.RuneCountInString(handle) > creatorHandleMax || strings.ContainsAny(handle, " /\\"):
			fields[path+".handle"] = "Enter the handle without spaces (up to 60 characters)."
		default:
			seen[p.Platform] = true
			out = append(out, domain.CreatorPlatform{Platform: p.Platform, Handle: handle})
		}
	}
	return out
}

// Invite creates a creator in one transaction (creator, terms v1, campaign,
// main link, code, invite token) and then sends the invitation e-mail.
func (s *CreatorService) Invite(ctx context.Context, in CreatorInvite) (*AdminCreator, error) {
	fields := map[string]string{}
	name := CleanLine(in.DisplayName)
	if name == "" || utf8.RuneCountInString(name) > creatorNameMax {
		fields["display_name"] = "Use between 1 and 80 characters."
	}
	email, ok := NormalizeEmail(in.Email)
	if !ok {
		fields["email"] = "Enter a valid email address."
	}
	platforms := cleanPlatforms(in.Platforms, fields)
	if in.CommissionBps < 0 || in.CommissionBps > 10000 {
		fields["commission_bps"] = "Use a whole number between 0 and 10000."
	}
	if in.WindowDays < 1 || in.WindowDays > 1095 {
		fields["window_days"] = "Use a whole number between 1 and 1095."
	}
	if in.CreditMinutes < 0 || in.CreditMinutes > 600 {
		fields["credit_minutes"] = "Use a whole number between 0 and 600."
	}
	code, codeOK := domain.NormalizeCreatorCode(in.Code)
	if !codeOK {
		fields["code"] = "Use 3 to 20 letters or digits."
	}
	slug := strings.TrimSpace(in.Slug)
	if slug != "" && !domain.ValidCreatorSlug(slug, creatorSlugMax) {
		fields["slug"] = "Use lowercase letters, digits and single hyphens (up to 40 characters)."
	}
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, []uuid.UUID{in.MilestoneSetID})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if row, found := sets[in.MilestoneSetID]; !found || row.Set.ArchivedAt != nil {
		fields["milestone_set_id"] = "Choose an existing milestone set."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	program := s.program(ctx)
	now := s.d.Clock.Now()
	token, err := security.RandomToken(creatorTokenBytes)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	existing, uerr := s.d.Users.GetByEmail(ctx, email)
	hasAccount := uerr == nil
	locale := "en"
	if hasAccount {
		locale = normalizeLocale(existing.Locale)
	}
	creator := &domain.Creator{ID: domain.NewID(), DisplayName: name, Email: email, Platforms: domain.CreatorPlatformList(platforms),
		Status: domain.CreatorInvited, Founding: in.Founding, InviteTokenHash: security.HashToken(token),
		InviteExpiresAt: ptr(now.Add(s.d.Cfg.InviteTTL)), InvitedAt: now, TaxStatus: domain.TaxMissing, CreatedAt: now, UpdatedAt: now}
	if a := actor(ctx); a != nil {
		creator.InvitedBy = a
	}
	var link *domain.ShortLink
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if in.Founding {
			used, err := s.d.Repo.CountFoundingUsed(ctx, true)
			if err != nil {
				return err
			}
			if used >= int64(program.FoundingSpots) {
				return apperror.FoundingSpotsFull()
			}
		}
		if taken, err := s.d.Repo.CodeTaken(ctx, code, nil); err != nil {
			return err
		} else if taken {
			return apperror.CodeIsTaken()
		}
		var err error
		if creator.Slug, err = s.freeSlug(ctx, slug, name, platforms); err != nil {
			return err
		}
		campaign, err := s.d.Growth.CreateCampaign(ctx, CampaignInput{Name: ptr("Creator · " + name), Slug: ptr("creator-" + creator.Slug),
			Channel: ptr("creator"), Status: ptr("active")})
		if err != nil {
			return err
		}
		creator.CampaignID = &campaign.ID
		if err := s.d.Repo.InsertCreator(ctx, creator); err != nil {
			return mapCreatorInsert(err)
		}
		terms := &domain.CreatorTerms{ID: domain.NewID(), CreatorID: creator.ID, Version: 1, CommissionBps: in.CommissionBps,
			WindowDays: in.WindowDays, MilestoneSetID: in.MilestoneSetID, CreditMinutes: in.CreditMinutes, ValidFrom: now,
			Reason: "Invitation", CreatedBy: actor(ctx), CreatedAt: now}
		if err := s.d.Repo.InsertTerms(ctx, terms); err != nil {
			return err
		}
		if err := s.d.Repo.InsertCode(ctx, &domain.CreatorCode{ID: domain.NewID(), CreatorID: creator.ID, Code: code,
			BonusMinutes: program.AudienceBonusMinutes, Active: true, CreatedAt: now, UpdatedAt: now}); err != nil {
			return mapCreatorInsert(err)
		}
		link, err = s.d.Growth.CreateCreatorLink(ctx, CreatorLinkSpec{CreatorID: creator.ID, CampaignID: creator.CampaignID, Destination: "/",
			UTMSource: "creator", UTMMedium: "social", UTMCampaign: "creator-" + creator.Slug, Label: name + " · main link", CreatedBy: actor(ctx)})
		return err
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.invited", creator.ID, map[string]any{"founding": in.Founding, "commission_bps": in.CommissionBps,
		"window_days": in.WindowDays, "credit_minutes": in.CreditMinutes, "slug": creator.Slug, "existing_account": hasAccount})
	s.sendInvite(ctx, creator, locale, token, hasAccount, program)
	s.d.Tracker.Track(ctx, "creator.invited", map[string]any{"founding": in.Founding})
	_ = link
	return s.Detail(ctx, creator.ID)
}

// mapCreatorInsert turns the repository's duplicate errors into the API's.
func mapCreatorInsert(err error) error {
	switch {
	case errors.Is(err, repository.ErrCreatorSlugTaken):
		return apperror.SlugIsTaken()
	case errors.Is(err, repository.ErrCreatorEmailTaken):
		return apperror.EmailIsTaken()
	case errors.Is(err, repository.ErrCreatorCodeTaken):
		return apperror.CodeIsTaken()
	}
	return err
}

// freeSlug returns the slug to use: the requested one (409 slug_taken when
// used) or a free one derived from the name or a handle.
func (s *CreatorService) freeSlug(ctx context.Context, requested, name string, platforms []domain.CreatorPlatform) (string, error) {
	if requested != "" {
		taken, err := s.d.Repo.SlugTaken(ctx, requested)
		if err != nil {
			return "", err
		}
		if taken {
			return "", apperror.SlugIsTaken()
		}
		return requested, nil
	}
	return s.suggestSlug(ctx, name, platformHandle(platforms))
}

func platformHandle(platforms []domain.CreatorPlatform) string {
	if len(platforms) > 0 {
		return platforms[0].Handle
	}
	return ""
}

// suggestSlug derives a free slug from a handle or a name.
func (s *CreatorService) suggestSlug(ctx context.Context, name, handle string) (string, error) {
	base := domain.CreatorSlugify(handle, creatorSlugMax)
	if base == "" {
		base = domain.CreatorSlugify(name, creatorSlugMax)
	}
	if base == "" {
		base = "creator"
	}
	for i := 1; i <= creatorCodeSuggestTries; i++ {
		cand := base
		if i > 1 {
			suffix := fmt.Sprintf("-%d", i)
			cand = strings.TrimRight(base[:min(len(base), creatorSlugMax-len(suffix))], "-") + suffix
		}
		taken, err := s.d.Repo.SlugTaken(ctx, cand)
		if err != nil {
			return "", err
		}
		if !taken {
			return cand, nil
		}
	}
	return "", apperror.SlugIsTaken()
}

// suggestCode derives a free code from a handle or a name.
func (s *CreatorService) suggestCode(ctx context.Context, name, handle string, except *uuid.UUID) (string, error) {
	clean := func(v string) string {
		var b strings.Builder
		for _, r := range strings.ToUpper(v) {
			if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	base := clean(handle)
	if base == "" {
		base = clean(strings.Fields(name + " ")[0])
	}
	if len(base) < 3 {
		base += "STAR"
	}
	if len(base) > 14 {
		base = base[:14]
	}
	for i := 0; i < creatorCodeSuggestTries; i++ {
		cand := base
		if i > 0 {
			cand = fmt.Sprintf("%s%d", base, 5+i*5)
		}
		taken, err := s.d.Repo.CodeTaken(ctx, cand, except)
		if err != nil {
			return "", err
		}
		if !taken {
			return cand, nil
		}
	}
	return "", apperror.CodeIsTaken()
}

// Suggest answers GET /admin/creators/suggest: a free code and slug.
func (s *CreatorService) Suggest(ctx context.Context, name, handle string) (*CreatorSuggestion, error) {
	name, handle = CleanLine(name), strings.TrimPrefix(CleanLine(handle), "@")
	if name == "" && handle == "" {
		return nil, apperror.Validation(map[string]string{"name": "Enter a name or a handle."})
	}
	code, err := s.suggestCode(ctx, name, handle, nil)
	if err != nil {
		return nil, mapRepoErr(err, "Code")
	}
	slug, err := s.suggestSlug(ctx, name, handle)
	if err != nil {
		return nil, mapRepoErr(err, "Slug")
	}
	return &CreatorSuggestion{Code: code, Slug: slug}, nil
}

// CheckCode answers GET /admin/creators/code-check.
func (s *CreatorService) CheckCode(ctx context.Context, raw string, except *uuid.UUID) (*CreatorCodeAvailability, error) {
	code, ok := domain.NormalizeCreatorCode(raw)
	out := &CreatorCodeAvailability{Code: strings.TrimSpace(raw)}
	if !ok {
		return nil, apperror.Validation(map[string]string{"code": "Use 3 to 20 letters or digits."})
	}
	out.Code = code
	taken, err := s.d.Repo.CodeTaken(ctx, code, except)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out.Available = !taken
	if taken {
		if out.Suggestion, err = s.suggestCode(ctx, "", code, except); err != nil {
			return nil, mapRepoErr(err, "Code")
		}
	}
	return out, nil
}

// ResendInvite issues a new token (invited creators only) and e-mails it.
func (s *CreatorService) ResendInvite(ctx context.Context, id uuid.UUID) (*AdminCreator, error) {
	token, err := security.RandomToken(creatorTokenBytes)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := s.d.Clock.Now()
	var c *domain.Creator
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if c, err = s.d.Repo.CreatorByIDForUpdate(ctx, id); err != nil {
			return err
		}
		if c.Status != domain.CreatorInvited {
			return apperror.InvalidState("Only an invitation that was not accepted yet can be sent again.")
		}
		c.InviteTokenHash, c.InviteExpiresAt, c.InvitedAt = security.HashToken(token), ptr(now.Add(s.d.Cfg.InviteTTL)), now
		return s.d.Repo.UpdateCreator(ctx, id, map[string]any{"invite_token_hash": c.InviteTokenHash,
			"invite_expires_at": c.InviteExpiresAt, "invited_at": now})
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	locale, hasAccount := "en", false
	if u, uerr := s.d.Users.GetByEmail(ctx, c.Email); uerr == nil {
		locale, hasAccount = normalizeLocale(u.Locale), true
	}
	s.record(ctx, "creator.invite_resent", id, nil)
	s.sendInvite(ctx, c, locale, token, hasAccount, s.program(ctx))
	return s.Detail(ctx, id)
}

// ---------------------------------------------------------------------------
// Status changes
// ---------------------------------------------------------------------------

func validReason(reason string, max int) (string, error) {
	r := CleanLine(reason)
	if utf8.RuneCountInString(r) < creatorNoteMin || utf8.RuneCountInString(r) > max {
		return "", apperror.Validation(map[string]string{"reason": fmt.Sprintf("Give a reason of %d to %d characters.", creatorNoteMin, max)})
	}
	return r, nil
}

// Pause stops new bindings; the creator's existing windows keep earning.
func (s *CreatorService) Pause(ctx context.Context, id uuid.UUID, reason string) (*AdminCreator, error) {
	return s.transition(ctx, id, reason, "creator.paused", func(ctx context.Context, c *domain.Creator, now time.Time) (map[string]any, error) {
		if c.Status != domain.CreatorActive {
			return nil, apperror.InvalidState("Only an active creator can be paused.")
		}
		return map[string]any{"status": domain.CreatorPaused, "paused_at": now}, nil
	})
}

// Resume reactivates a paused creator.
func (s *CreatorService) Resume(ctx context.Context, id uuid.UUID, reason string) (*AdminCreator, error) {
	return s.transition(ctx, id, reason, "creator.resumed", func(_ context.Context, c *domain.Creator, _ time.Time) (map[string]any, error) {
		if c.Status != domain.CreatorPaused {
			return nil, apperror.InvalidState("Only a paused creator can be resumed.")
		}
		return map[string]any{"status": domain.CreatorActive, "paused_at": nil}, nil
	})
}

// End closes the program record: nothing new is earned or bound, codes stop working.
func (s *CreatorService) End(ctx context.Context, id uuid.UUID, reason, confirm string) (*AdminCreator, error) {
	return s.transition(ctx, id, reason, "creator.ended", func(ctx context.Context, c *domain.Creator, now time.Time) (map[string]any, error) {
		if c.Status == domain.CreatorEnded {
			return nil, apperror.InvalidState("This creator already left the program.")
		}
		if strings.TrimSpace(confirm) != c.Slug {
			return nil, apperror.Validation(map[string]string{"confirm": "Type the creator's link name to confirm."})
		}
		if err := s.d.Repo.DeactivateCodesOf(ctx, c.ID, "creator ended", now); err != nil {
			return nil, err
		}
		return map[string]any{"status": domain.CreatorEnded, "ended_at": now, "invite_token_hash": "", "invite_expires_at": nil}, nil
	})
}

func (s *CreatorService) transition(ctx context.Context, id uuid.UUID, reason, action string,
	change func(ctx context.Context, c *domain.Creator, now time.Time) (map[string]any, error)) (*AdminCreator, error) {
	reason, err := validReason(reason, creatorReasonMax)
	if err != nil {
		return nil, err
	}
	now := s.d.Clock.Now()
	var before domain.CreatorStatus
	var userID *uuid.UUID
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		before, userID = c.Status, c.UserID
		fields, err := change(ctx, c, now)
		if err != nil {
			return err
		}
		return s.d.Repo.UpdateCreator(ctx, id, fields)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, action, id, map[string]any{"reason": reason, "from": before})
	s.publishUpdated(ctx, userID, "terms")
	return s.Detail(ctx, id)
}

// ---------------------------------------------------------------------------
// Terms
// ---------------------------------------------------------------------------

// CreatorTermsInput is POST /admin/creators/:id/terms.
type CreatorTermsInput struct {
	CommissionBps  int       `json:"commission_bps"`
	WindowDays     int       `json:"window_days"`
	MilestoneSetID uuid.UUID `json:"milestone_set_id"`
	CreditMinutes  int       `json:"credit_minutes"`
	Reason         string    `json:"reason"`
}

// ChangeTerms adds a terms version (valid from now). Extra reading minutes
// above what was granted are granted at once to an active creator.
func (s *CreatorService) ChangeTerms(ctx context.Context, id uuid.UUID, in CreatorTermsInput) (*AdminCreator, error) {
	fields := map[string]string{}
	if in.CommissionBps < 0 || in.CommissionBps > 10000 {
		fields["commission_bps"] = "Use a whole number between 0 and 10000."
	}
	if in.WindowDays < 1 || in.WindowDays > 1095 {
		fields["window_days"] = "Use a whole number between 1 and 1095."
	}
	if in.CreditMinutes < 0 || in.CreditMinutes > 600 {
		fields["credit_minutes"] = "Use a whole number between 0 and 600."
	}
	reason := CleanLine(in.Reason)
	if utf8.RuneCountInString(reason) < creatorNoteMin || utf8.RuneCountInString(reason) > creatorReasonMax {
		fields["reason"] = fmt.Sprintf("Give a reason of %d to %d characters.", creatorNoteMin, creatorReasonMax)
	}
	sets, err := s.d.Repo.MilestoneSetsByID(ctx, []uuid.UUID{in.MilestoneSetID})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if row, ok := sets[in.MilestoneSetID]; !ok || row.Set.ArchivedAt != nil {
		fields["milestone_set_id"] = "Choose an existing milestone set."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	now := s.d.Clock.Now()
	var before, after *domain.CreatorTerms
	var granted int
	var userID *uuid.UUID
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if c.Status == domain.CreatorEnded {
			return apperror.InvalidState("This creator already left the program.")
		}
		userID = c.UserID
		hist, err := s.d.Repo.TermsHistory(ctx, id)
		if err != nil {
			return err
		}
		if len(hist) == 0 {
			return repository.ErrNotFound
		}
		before = &hist[0]
		after = &domain.CreatorTerms{ID: domain.NewID(), CreatorID: id, Version: hist[0].Version + 1, CommissionBps: in.CommissionBps,
			WindowDays: in.WindowDays, MilestoneSetID: in.MilestoneSetID, CreditMinutes: in.CreditMinutes, ValidFrom: now,
			Reason: reason, CreatedBy: actor(ctx), CreatedAt: now}
		if err := s.d.Repo.InsertTerms(ctx, after); err != nil {
			return err
		}
		if c.Status == domain.CreatorActive && in.CreditMinutes > c.ReadingMinutesGranted {
			granted = in.CreditMinutes - c.ReadingMinutesGranted
			return s.d.Repo.UpdateCreator(ctx, id, map[string]any{"reading_minutes_granted": in.CreditMinutes})
		}
		return nil
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.terms_changed", id, map[string]any{"reason": reason, "version": after.Version,
		"before": termsAudit(before), "after": termsAudit(after)})
	if granted > 0 {
		s.record(ctx, "creator.reading_minutes_granted", id, map[string]any{"minutes": granted})
	}
	s.publishUpdated(ctx, userID, "terms")
	return s.Detail(ctx, id)
}

func termsAudit(t *domain.CreatorTerms) map[string]any {
	return map[string]any{"version": t.Version, "commission_bps": t.CommissionBps, "window_days": t.WindowDays,
		"credit_minutes": t.CreditMinutes, "milestone_set_id": t.MilestoneSetID}
}

// ---------------------------------------------------------------------------
// Codes
// ---------------------------------------------------------------------------

// RegenerateCode deactivates the creator's codes and issues a new one.
func (s *CreatorService) RegenerateCode(ctx context.Context, id uuid.UUID, requested string) (*AdminCreator, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		if _, ok := domain.NormalizeCreatorCode(requested); !ok {
			return nil, apperror.Validation(map[string]string{"code": "Use 3 to 20 letters or digits."})
		}
	}
	program := s.program(ctx)
	now := s.d.Clock.Now()
	var newCode string
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.d.Repo.CreatorByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if c.Status == domain.CreatorEnded {
			return apperror.InvalidState("This creator already left the program.")
		}
		if requested != "" {
			newCode = requested
			if taken, err := s.d.Repo.CodeTaken(ctx, newCode, nil); err != nil {
				return err
			} else if taken {
				return apperror.CodeIsTaken()
			}
		} else if newCode, err = s.suggestCode(ctx, c.DisplayName, platformHandle(c.Platforms), nil); err != nil {
			return err
		}
		if err := s.d.Repo.DeactivateCodesOf(ctx, id, "regenerated", now); err != nil {
			return err
		}
		return mapCreatorInsert(s.d.Repo.InsertCode(ctx, &domain.CreatorCode{ID: domain.NewID(), CreatorID: id, Code: newCode,
			BonusMinutes: program.AudienceBonusMinutes, Active: true, CreatedAt: now, UpdatedAt: now}))
	})
	if err != nil {
		return nil, mapRepoErr(err, "Creator")
	}
	s.record(ctx, "creator.code_regenerated", id, map[string]any{"code": newCode})
	return s.Detail(ctx, id)
}

// DeactivateCode switches one code off (the one-click answer to a code-leak flag).
func (s *CreatorService) DeactivateCode(ctx context.Context, codeID uuid.UUID, reason string) (*AdminCreator, error) {
	reason, err := validReason(reason, creatorReasonMax)
	if err != nil {
		return nil, err
	}
	code, err := s.d.Repo.CodeByID(ctx, codeID)
	if err != nil {
		return nil, mapRepoErr(err, "Code")
	}
	if err := s.d.Repo.DeactivateCode(ctx, codeID, reason, s.d.Clock.Now()); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.InvalidState("This code is already inactive.")
		}
		return nil, apperror.Internal(err)
	}
	s.record(ctx, "creator.code_deactivated", code.CreatorID, map[string]any{"code": code.Code, "reason": reason})
	return s.Detail(ctx, code.CreatorID)
}

// ---------------------------------------------------------------------------
// Realtime
// ---------------------------------------------------------------------------

// publishUpdated tells a creator's portal that something it shows changed.
func (s *CreatorService) publishUpdated(ctx context.Context, userID *uuid.UUID, reason string) {
	if userID == nil {
		return
	}
	warnErr(ctx, "creators: publish update", s.d.Events.Publish(ctx, realtime.EventCreatorUpdated, map[string]string{"reason": reason}, *userID))
}
