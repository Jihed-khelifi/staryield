package service

import (
	"context"
	"crypto/hmac"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/realtime"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// Attribution: who a customer belongs to (docs/creator-program.md §1 "Binding").
// The route /r/<slug>[/<post>] records the click through GrowthService and
// sets the signed sy_cr cookie; the sign-up hook and POST /me/creator-code
// bind the customer once, immutably.

// CreatorCookieVersion prefixes the sy_cr value.
const creatorCookieVersion = "v1"

// CreatorCookie is what the sy_cr cookie carries.
type CreatorCookie struct {
	CreatorID uuid.UUID
	LinkID    uuid.UUID
	IssuedAt  time.Time
}

func (s *CreatorService) cookieMAC(payload string) string {
	return security.Keyed(s.d.Cfg.CookieSecret, "sy_cr|"+payload, 32)
}

// SignCookie returns the cookie value `v1.<creator>.<link>.<unix>.<hmac>`.
func (s *CreatorService) SignCookie(c CreatorCookie) string {
	payload := fmt.Sprintf("%s.%s.%s.%d", creatorCookieVersion, c.CreatorID, c.LinkID, c.IssuedAt.Unix())
	return payload + "." + s.cookieMAC(payload)
}

// ParseCookie verifies a cookie value: the signature, the shape and its age
// (at most maxAge, never from the future). ok is false for anything else.
func (s *CreatorService) ParseCookie(v string, now time.Time, maxAge time.Duration) (CreatorCookie, bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 5 || parts[0] != creatorCookieVersion {
		return CreatorCookie{}, false
	}
	payload := strings.Join(parts[:4], ".")
	if !hmac.Equal([]byte(parts[4]), []byte(s.cookieMAC(payload))) {
		return CreatorCookie{}, false
	}
	creatorID, err1 := uuid.Parse(parts[1])
	linkID, err2 := uuid.Parse(parts[2])
	unix, err3 := strconv.ParseInt(parts[3], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return CreatorCookie{}, false
	}
	at := time.Unix(unix, 0).UTC()
	if at.After(now.Add(time.Minute)) || now.Sub(at) > maxAge {
		return CreatorCookie{}, false
	}
	return CreatorCookie{CreatorID: creatorID, LinkID: linkID, IssuedAt: at}, true
}

// ---------------------------------------------------------------------------
// The /r route
// ---------------------------------------------------------------------------

// CreatorClick is the outcome of a visit of /r/<slug>[/<post>].
type CreatorClick struct {
	// URL is where to redirect (the home page for an unknown or inactive link).
	URL string
	// Cookie is the sy_cr value to set; empty when none must be set.
	Cookie string
	// CookieMaxAge is the cookie's lifetime.
	CookieMaxAge time.Duration
}

// Click records a visit of a creator link and returns the redirect. A human
// click of an active creator also sets the attribution cookie (last click wins)
// unless the visitor refused attribution (allowCookie false: Global Privacy
// Control or sy_consent m=0); the click is recorded and the redirect happens anyway.
func (s *CreatorService) Click(ctx context.Context, slug, post, ip, userAgent, referrer string, allowCookie bool) CreatorClick {
	home := CreatorClick{URL: s.d.Growth.Settings().FrontendURL + "/"}
	if !domain.ValidCreatorSlug(slug, creatorSlugMax) || (post != "" && !domain.ValidCreatorSlug(post, creatorPostSlugMax)) {
		return home
	}
	link, creator, err := s.d.Repo.ResolveLink(ctx, slug, post)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			warnErr(ctx, "creators: resolve link", err)
		}
		return home
	}
	res := s.d.Growth.ClickLink(ctx, link, ip, userAgent, referrer)
	out := CreatorClick{URL: res.URL}
	if !allowCookie || res.Click == nil || res.Click.IsBot || !creator.BindsNew() {
		return out
	}
	days := s.program(ctx).CookieDays
	out.Cookie = s.SignCookie(CreatorCookie{CreatorID: creator.ID, LinkID: link.ID, IssuedAt: s.d.Clock.Now()})
	out.CookieMaxAge = time.Duration(days) * 24 * time.Hour
	return out
}

// ---------------------------------------------------------------------------
// Binding rules
// ---------------------------------------------------------------------------

// publicMailDomains are shared mail providers: a customer on one is never
// "from the creator's domain".
var publicMailDomains = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "yahoo.com": true, "yahoo.fr": true, "yahoo.es": true, "outlook.com": true,
	"hotmail.com": true, "hotmail.fr": true, "live.com": true, "msn.com": true, "icloud.com": true, "me.com": true, "mac.com": true,
	"aol.com": true, "proton.me": true, "protonmail.com": true, "gmx.com": true, "gmx.net": true, "mail.com": true,
	"yandex.com": true, "zoho.com": true, "fastmail.com": true, "orange.fr": true, "free.fr": true, "laposte.net": true,
	"wanadoo.fr": true, "sfr.fr": true, "web.de": true, "t-online.de": true, "libero.it": true, "outlook.fr": true, "outlook.es": true,
}

// splitMail returns the lowercase local part and domain of an address.
func splitMail(email string) (local, host string) {
	email = strings.ToLower(strings.TrimSpace(email))
	i := strings.LastIndexByte(email, '@')
	if i < 0 {
		return email, ""
	}
	return email[:i], email[i+1:]
}

// NormalizeMailbox folds an address to the mailbox it delivers to: lowercase,
// without "+tag", and for Gmail without dots (googlemail.com is gmail.com).
func NormalizeMailbox(email string) string {
	local, host := splitMail(email)
	if i := strings.IndexByte(local, '+'); i >= 0 {
		local = local[:i]
	}
	if host == "googlemail.com" {
		host = "gmail.com"
	}
	if host == "gmail.com" {
		local = strings.ReplaceAll(local, ".", "")
	}
	return local + "@" + host
}

// SameMailOwner reports whether two addresses are the same mailbox, or share a
// non-public domain (a creator's own company, family or team account).
func SameMailOwner(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if NormalizeMailbox(a) == NormalizeMailbox(b) {
		return true
	}
	_, ha := splitMail(a)
	_, hb := splitMail(b)
	return ha != "" && ha == hb && !publicMailDomains[ha]
}

// blockReason says why a customer cannot be bound to a creator ("" when they can).
func (s *CreatorService) blockReason(ctx context.Context, c *domain.Creator, customerID uuid.UUID, anonymousID string) string {
	if c.UserID != nil && *c.UserID == customerID {
		return "own_account"
	}
	partner := uuid.Nil
	if c.UserID != nil {
		partner = *c.UserID
	}
	sig := s.d.Signals.Check(ctx, customerID, partner, anonymousID, s.d.Clock.Now())
	switch {
	case sig.Self:
		return "creator_browser"
	case sig.SameNetwork:
		return "creator_network"
	}
	if email, err := s.d.Repo.UserEmail(ctx, customerID); err == nil && SameMailOwner(email, c.Email) {
		return "creator_mail"
	}
	return ""
}

// flagBlocked opens a self-referral flag (one per creator and customer).
func (s *CreatorService) flagBlocked(ctx context.Context, creatorID, customerID uuid.UUID, reason string) {
	if !s.program(ctx).Fraud.SelfReferral {
		return
	}
	now := s.d.Clock.Now()
	s.openFlag(ctx, &domain.CreatorFlag{ID: domain.NewID(), CreatorID: creatorID, Kind: domain.FlagSelfReferral, Status: domain.FlagOpen,
		Details: domain.JSONMap{"reason": reason, "stage": "binding"}, DedupeKey: fmt.Sprintf("self_referral:bind:%s:%s", creatorID, customerID),
		CreatedAt: now, UpdatedAt: now})
}

// openFlag stores a flag (idempotent on its dedupe key) and audits it.
func (s *CreatorService) openFlag(ctx context.Context, f *domain.CreatorFlag) {
	created, err := s.d.Repo.InsertFlag(ctx, f)
	if err != nil {
		warnErr(ctx, "creators: open a flag", err)
		return
	}
	if created {
		s.record(ctx, "creator.flag_opened", f.CreatorID, map[string]any{"kind": f.Kind, "flag_id": f.ID})
	}
}

// bindInput describes a binding to make.
type bindInput struct {
	customerID  uuid.UUID
	creator     *domain.Creator
	source      string
	link        *uuid.UUID
	code        *domain.CreatorCode
	clickID     *uuid.UUID
	anonymousID string
}

// bind inserts the immutable attribution (and grants the audience bonus for a
// code) in one transaction. bound is false when the customer already had one.
func (s *CreatorService) bind(ctx context.Context, b bindInput) (bound bool, bonus int, err error) {
	now := s.d.Clock.Now()
	terms, err := s.d.Repo.TermsAt(ctx, b.creator.ID, now)
	if err != nil {
		return false, 0, err
	}
	a := &domain.CreatorAttribution{CustomerID: b.customerID, CreatorID: b.creator.ID, Source: b.source, LinkID: b.link, ClickID: b.clickID,
		AttributedAt: now, WindowEndsAt: domain.CreatorWindowEnd(now, terms.WindowDays), SignupIPHash: s.d.Signals.IPHash(ctx),
		AnonymousID: b.anonymousID, CreatedAt: now}
	if b.code != nil {
		a.CodeID = &b.code.ID
	}
	err = s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		bound, bonus = false, 0
		if b.code != nil {
			a.BonusMinutes = b.code.BonusMinutes
		}
		ok, err := s.d.Repo.InsertAttribution(ctx, a)
		if err != nil || !ok {
			return err
		}
		bound = true
		if a.BonusMinutes <= 0 {
			return nil
		}
		// The wallet exists from registration; a failure rolls the binding back
		// with the grant, so the bonus is never recorded without being given.
		w, err := s.d.Wallet.GrantFreeMinutes(ctx, b.customerID, a.BonusMinutes)
		if err != nil {
			return err
		}
		bonus = a.BonusMinutes
		database.AfterCommit(ctx, func(ctx context.Context) {
			warnErr(ctx, "creators: publish wallet", s.d.Events.Publish(ctx, realtime.EventWalletUpdated, walletView(w), b.customerID))
		})
		return nil
	})
	if err != nil || !bound {
		return false, 0, err
	}
	s.record(ctx, "creator.customer_bound", b.creator.ID, map[string]any{"source": b.source, "bonus_minutes": bonus})
	s.d.Tracker.Track(ctx, "creator.customer_bound", map[string]any{"creator_id": b.creator.ID, "source": b.source})
	return true, bonus, nil
}

// Attribute is the sign-up hook: it binds a new account to the creator behind
// the typed code (which beats the cookie unless the program says otherwise) or
// the sy_cr cookie (pass "" when the sign-up request refused attribution, see
// AttributionAllowed; a typed code is an explicit action and always works).
// Failures never block the sign-up.
func (s *CreatorService) Attribute(ctx context.Context, userID uuid.UUID, in *AttributionInput, cookie string) {
	if s == nil {
		return
	}
	program := s.program(ctx)
	now := s.d.Clock.Now()
	var typed string
	anonymous := ""
	if in != nil {
		typed = strings.TrimSpace(in.CreatorCode)
		if ValidAnonymousID(in.AnonymousID) {
			anonymous = in.AnonymousID
		}
	}
	var fromCode *domain.CreatorCode
	if typed != "" {
		if code, ok := domain.NormalizeCreatorCode(typed); ok {
			c, err := s.d.Repo.ActiveCodeByCode(ctx, code)
			if err == nil {
				fromCode = c
			} else if !errors.Is(err, repository.ErrNotFound) {
				warnErr(ctx, "creators: look up the code", err)
			}
		}
	}
	var fromCookie *CreatorCookie
	if cookie != "" {
		if ck, ok := s.ParseCookie(cookie, now, time.Duration(program.CookieDays)*24*time.Hour); ok {
			fromCookie = &ck
		}
	}
	useCode := fromCode != nil && (program.CodesOverrideCookie || fromCookie == nil)
	var b bindInput
	switch {
	case useCode:
		b = bindInput{source: domain.CreatorSourceCode, code: fromCode}
		b.creator = s.activeCreator(ctx, fromCode.CreatorID)
	case fromCookie != nil:
		b = bindInput{source: domain.CreatorSourceLink, link: &fromCookie.LinkID}
		b.creator = s.activeCreator(ctx, fromCookie.CreatorID)
	default:
		return
	}
	if b.creator == nil || !b.creator.BindsNew() {
		return
	}
	b.customerID, b.anonymousID = userID, anonymous
	if in != nil && fromCookie != nil && b.source == domain.CreatorSourceLink {
		if click := s.d.Growth.RecentClick(ctx, in.ClickID); click != nil && click.LinkID == fromCookie.LinkID {
			b.clickID = &click.ID
		}
	}
	if reason := s.blockReason(ctx, b.creator, userID, anonymous); reason != "" {
		s.flagBlocked(ctx, b.creator.ID, userID, reason)
		return
	}
	if _, _, err := s.bind(ctx, b); err != nil {
		warnErr(ctx, "creators: bind the customer", err)
	}
}

func (s *CreatorService) activeCreator(ctx context.Context, id uuid.UUID) *domain.Creator {
	c, err := s.d.Repo.CreatorByID(ctx, id)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			warnErr(ctx, "creators: load the creator", err)
		}
		return nil
	}
	return c
}

// CreatorCodeBinding answers POST /me/creator-code.
type CreatorCodeBinding struct {
	Bound        bool `json:"bound"`
	BonusMinutes int  `json:"bonus_minutes"`
}

// ApplyCode binds an existing customer by code: only when the program allows
// it and the customer never paid, was never bound and is not the creator.
func (s *CreatorService) ApplyCode(ctx context.Context, userID uuid.UUID, raw string) (*CreatorCodeBinding, error) {
	code, ok := domain.NormalizeCreatorCode(raw)
	if !ok {
		return nil, apperror.Validation(map[string]string{"code": "Use 3 to 20 letters or digits."})
	}
	if !s.program(ctx).BindExistingByCode {
		return nil, apperror.CreatorCodeNotEligible()
	}
	cc, err := s.d.Repo.ActiveCodeByCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.CreatorCodeUnknown()
		}
		return nil, apperror.Internal(err)
	}
	creator := s.activeCreator(ctx, cc.CreatorID)
	if creator == nil || !creator.BindsNew() {
		return nil, apperror.CreatorCodeUnknown()
	}
	if _, err := s.d.Repo.AttributionOf(ctx, userID); err == nil {
		return nil, apperror.CreatorCodeNotEligible()
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	if paid, err := s.d.Repo.HasSucceededPurchase(ctx, userID); err != nil {
		return nil, apperror.Internal(err)
	} else if paid {
		return nil, apperror.CreatorCodeNotEligible()
	}
	if reason := s.blockReason(ctx, creator, userID, ""); reason != "" {
		s.flagBlocked(ctx, creator.ID, userID, reason)
		return nil, apperror.CreatorCodeNotEligible()
	}
	bound, bonus, err := s.bind(ctx, bindInput{customerID: userID, creator: creator, source: domain.CreatorSourceCode, code: cc})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !bound {
		return nil, apperror.CreatorCodeNotEligible()
	}
	return &CreatorCodeBinding{Bound: true, BonusMinutes: bonus}, nil
}
