// Package api assembles the HTTP server: middleware ordering, route table
// and role-based access per route group.
package api

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"

	"github.com/Jihed-khelifi/staryield/backend/internal/api/handler"
	mw "github.com/Jihed-khelifi/staryield/backend/internal/api/middleware"
	"github.com/Jihed-khelifi/staryield/backend/internal/config"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/ratelimit"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"github.com/Jihed-khelifi/staryield/backend/internal/storage"
)

// Deps are the router's collaborators.
type Deps struct {
	Config    *config.Config
	Log       *zap.Logger
	Handler   *handler.Handler
	Auth      mw.Authenticator
	AdminAuth AdminAuth
	CSRF      *security.CSRF
	Limiter   ratelimit.Limiter
	Cookies   mw.CookieNames
	// DevObjects serves public in-memory buckets in development (memory
	// storage driver only; never set in production, never the chat bucket).
	DevObjects map[string]storage.ObjectStore
}

// AdminAuth authenticates admin console sessions and enforces step-up.
type AdminAuth interface {
	mw.AdminAuthenticator
	RequireStepUp(ctx context.Context) error
}

// uploadRoutes accept multipart bodies larger than the JSON body limit;
// their handlers enforce per-route limits.
var uploadRoutes = map[string]bool{
	"/api/v1/me/avatar":                     true,
	"/api/v1/admin/psychics/:id/image":      true,
	"/api/v1/chat/sessions/:id/attachments": true,
	// revisions 3.3: conversation-scoped chat images.
	"/api/v1/chat/conversations/:id/attachments": true,
	"/api/v1/psychic/photo":                      true, // advisor settings
	"/api/v1/me/creator/tax-form":                true, // creator program: W-9 / W-8BEN
}

// CookieNamesFor returns cookie names, using the __Host-/__Secure- prefixes
// whenever cookies are Secure (they then cannot be set by sub-domains or
// over plain HTTP).
func CookieNamesFor(cfg config.SecurityConfig) mw.CookieNames {
	if cfg.CookieSecure {
		access := "__Secure-sy_at"
		if cfg.CookieDomain == "" {
			access = "__Host-sy_at"
		}
		return mw.CookieNames{Access: access, Refresh: "__Secure-sy_rt", CSRF: "__Secure-sy_csrf", Admin: "__Host-sy_adm"}
	}
	return mw.CookieNames{Access: "sy_at", Refresh: "sy_rt", CSRF: "sy_csrf", Admin: "sy_adm"}
}

func rule(name string, r config.Rule, scale float64) ratelimit.Rule {
	return ratelimit.Rule{Name: name, Rate: r.Rate, Period: r.Period, Burst: r.Burst}.Scaled(scale)
}

// statelessAstrologyPOST lists the calculator POSTs exempt from CSRF.
var statelessAstrologyPOST = map[string]bool{
	"/api/v1/astrology/natal":      true,
	"/api/v1/astrology/numerology": true,
	"/api/v1/astrology/sun-sign":   true,
	"/api/v1/astrology/chart":      true,
}

// isChatUpload reports the chat image routes. They get the upload timeout
// (slow mobile connections) instead of the short request timeout.
func isChatUpload(c echo.Context) bool {
	p := c.Path()
	return p == "/api/v1/chat/sessions/:id/attachments" || p == "/api/v1/chat/conversations/:id/attachments"
}

func isStreaming(c echo.Context) bool {
	p := c.Path()
	return p == "/api/v1/realtime/ws" || p == "/api/v1/realtime/stream" ||
		p == "/api/v1/credits/purchases/:id/stream" // revisions 6.0 (§26.5): the purchase stream
}

// NewRouter builds the Echo instance.
func NewRouter(d Deps) *echo.Echo {
	cfg := d.Config
	e := echo.New()
	e.HideBanner, e.HidePort = true, true
	e.HTTPErrorHandler = ErrorHandler
	e.IPExtractor = ipExtractor(cfg.HTTP)

	allowed := map[string]bool{}
	adminOrigins := map[string]bool{}
	corsOrigins := append([]string{}, cfg.Security.AllowedOrigins...)
	for _, o := range cfg.Security.AllowedOrigins {
		allowed[strings.ToLower(o)] = true
	}
	for _, o := range cfg.Security.AdminOrigins {
		allowed[strings.ToLower(o)] = true
		adminOrigins[strings.ToLower(o)] = true
		corsOrigins = append(corsOrigins, o)
	}
	var adminNets []*net.IPNet
	for _, cidr := range cfg.Security.AdminIPAllowlist {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			adminNets = append(adminNets, n)
		}
	}
	bodyLimit := parseSize(cfg.HTTP.BodyLimit, 64<<10)
	h := d.Handler
	scale := cfg.RateLimit.Scale
	limiter := d.Limiter
	if !cfg.RateLimit.Enabled {
		limiter = nil
	}

	// Order matters: correlation first, then logging (which renders errors),
	// panic recovery, headers, CORS, then request shaping and protections.
	e.Use(mw.RequestID())
	e.Use(mw.RequestContext(d.Log, cfg.Analytics.IPHashSecret))
	e.Use(mw.AccessLog(nil))
	e.Use(mw.Recover())
	e.Use(mw.SecurityHeaders(cfg.Security.HSTS))
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", mw.CSRFHeader, mw.HeaderRequestID, "Idempotency-Key", "Authorization", "Last-Event-ID", "X-Locale", "X-Support-Token"}, // revisions 3.0: support desk (private link)
		ExposeHeaders:    []string{mw.HeaderRequestID, "Retry-After", mw.CSRFHeader, "RateLimit-Remaining"},
		AllowCredentials: true,
		MaxAge:           600,
	}))
	e.Use(mw.BodyLimit(bodyLimit, func(c echo.Context) bool { return uploadRoutes[c.Path()] }))
	uploadTimeout := cfg.HTTP.UploadTimeout
	if uploadTimeout <= 0 {
		uploadTimeout = cfg.HTTP.RequestTimeout
	}
	e.Use(mw.Timeout(cfg.HTTP.RequestTimeout, func(c echo.Context) bool { return isStreaming(c) || isChatUpload(c) }))
	// revisions 3.3: chat image uploads have their own deadline, and the
	// connection's read deadline is extended to match.
	e.Use(mw.ExtendReadDeadline(uploadTimeout, isChatUpload))
	e.Use(mw.Timeout(uploadTimeout, func(c echo.Context) bool { return !isChatUpload(c) }))
	e.Use(mw.RateLimit(limiter, rule("global", cfg.RateLimit.Global, scale), mw.ByIP, cfg.RateLimit.FailOpen))
	e.Use(mw.CSRF(d.CSRF, d.Cookies, allowed, func(c echo.Context) bool {
		// astrology: /aztro accepts POST only for parity with the aztro API;
		// it is stateless, reads no cookies and returns public data.
		// revisions 3.3: the calculator POSTs are stateless too (no principal,
		// no state written, birth data in the body only, answered no-store),
		// so a missing CSRF token must not block them.
		return strings.HasPrefix(c.Path(), "/api/v1/webhooks/") || c.Path() == "/api/v1/aztro" || statelessAstrologyPOST[c.Path()]
	}))

	e.GET("/healthz", h.Healthz)
	e.GET("/readyz", h.Readyz)
	if len(d.DevObjects) > 0 && !cfg.IsProduction() {
		e.GET("/_dev/storage/:bucket/*", devObject(d.DevObjects))
	}
	// Marketing short links (recorded, then redirected to the landing page).
	e.GET("/l/:code", h.ShortLink, mw.RateLimit(limiter, rule("links", cfg.RateLimit.Ingest, scale), mw.ByIP, true))
	// --- creator program: public creator links (click, sy_cr cookie, redirect) ---
	creatorLinkRL := mw.RateLimit(limiter, rule("links", cfg.RateLimit.Ingest, scale), mw.ByIP, true)
	e.GET("/r/:slug", h.CreatorLink, creatorLinkRL)
	e.GET("/r/:slug/:post", h.CreatorLink, creatorLinkRL)
	// --- end creator program: public creator links ---

	v1 := e.Group("/api/v1")
	optional := mw.Authenticate(d.Auth, d.Cookies, false)
	authed := mw.Authenticate(d.Auth, d.Cookies, true)
	authRL := mw.RateLimit(limiter, rule("auth", cfg.RateLimit.Auth, scale), mw.ByIP, false)
	writeRL := mw.RateLimit(limiter, rule("writes", cfg.RateLimit.Writes, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	ingestRL := mw.RateLimit(limiter, rule("ingest", cfg.RateLimit.Ingest, scale), mw.ByIP, true)
	uploadRL := mw.RateLimit(limiter, rule("upload", cfg.RateLimit.Upload, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	// revisions 3.3: chat images have their own per-user budget.
	chatImageRL := mw.RateLimit(limiter, rule("chat_image", cfg.RateLimit.ChatImage, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	// revisions 4.0: likes (per user) and private client nicknames (per advisor).
	likeRL := mw.RateLimit(limiter, rule("like", cfg.RateLimit.Like, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	aliasRL := mw.RateLimit(limiter, rule("alias", cfg.RateLimit.Alias, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	client := mw.RequireRole(domain.RoleClient)
	psychic := mw.RequireRole(domain.RolePsychic)
	// revisions 5.0: 18+ age gate (§24.6). Clients without an adult date of
	// birth get 403 birth_date_required / age_restricted; every other role
	// passes. It reads the status loaded with the principal (no query).
	// Routes that skip it are listed with a reason in
	// tests/e2e/age_gate_routes_test.go, which fails for a new client route
	// that is neither gated nor listed.
	ageGate := mw.AgeGate()

	v1.GET("/time", h.ServerTime)

	// Authentication (FR-02).
	a := v1.Group("/auth")
	a.GET("/csrf", h.CSRFToken)
	a.POST("/register", h.Register, authRL)
	a.POST("/login", h.Login, authRL)
	// revisions 3.3: refresh has its own bucket (keyed by the refresh cookie,
	// fail-open); sharing the per-IP, fail-closed login bucket signed users out.
	refreshRL := mw.RateLimit(limiter, rule("refresh", cfg.RateLimit.Refresh, scale), mw.ByCookieHash(d.Cookies.Refresh), true)
	a.POST("/refresh", h.Refresh, refreshRL)
	a.POST("/logout", h.Logout)
	a.POST("/logout-all", h.LogoutAll, authed)
	a.POST("/password/forgot", h.ForgotPassword, authRL)
	a.POST("/password/reset", h.ResetPassword, authRL)
	a.POST("/password/change", h.ChangePassword, authed, authRL)
	// revisions 4.0: Sign in with Google (server-side OIDC, §23.1). The
	// callback is a browser GET from Google: it carries no CSRF header and is
	// protected by state + the sy_oa cookie; it always answers a 303.
	a.POST("/google/start", h.GoogleStart, optional, authRL)
	a.GET("/google/callback", h.GoogleCallback, h.GoogleCallbackGuard, authRL)
	a.GET("/google/pending", h.GooglePending, authRL)
	a.POST("/google/complete", h.GoogleComplete, authRL)

	// Public catalogue and calculators (FR-01, FR-06).
	v1.GET("/psychics", h.Psychics)
	featuredRL := mw.RateLimit(limiter, rule("featured", config.Rule{Rate: 120, Period: time.Minute, Burst: 60}, scale), mw.ByIP, true)
	v1.GET("/psychics/featured", h.FeaturedPsychics, featuredRL)
	v1.GET("/psychics/:slug", h.Psychic)
	v1.GET("/psychics/:slug/reviews", h.PsychicReviews)
	// Waiting lists: told once when the advisor is online (clients only).
	waitlistRL := mw.RateLimit(limiter, rule("waitlist", config.Rule{Rate: 30, Period: time.Hour, Burst: 10}, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	v1.POST("/psychics/:slug/waitlist", h.JoinWaitlist, authed, client, ageGate, waitlistRL) // revisions 5.0: ageGate
	v1.DELETE("/psychics/:slug/waitlist", h.LeaveWaitlist, authed, waitlistRL)
	v1.GET("/credit-packs", h.CreditPacks)
	// astrology: stateless calculators (birth data in POST bodies only,
	// answered no-store), the gazetteer and the public horoscope. The
	// buckets are code constants; when Redis is unavailable they fall back
	// to per-instance limits rather than failing open or closed.
	astroLimiter := limiter
	if limiter != nil {
		astroLimiter = ratelimit.WithFallback(limiter, ratelimit.NewMemoryLimiter(nil))
	}
	astroRL := mw.RateLimit(astroLimiter, ratelimit.Rule{Name: "astro", Rate: 30, Period: time.Minute, Burst: 10}.Scaled(scale), mw.ByIP, false)
	placesRL := mw.RateLimit(astroLimiter, ratelimit.Rule{Name: "places", Rate: 120, Period: time.Minute, Burst: 40}.Scaled(scale), mw.ByIP, false)
	aztroRL := mw.RateLimit(astroLimiter, ratelimit.Rule{Name: "aztro", Rate: 60, Period: time.Minute, Burst: 20}.Scaled(scale), mw.ByIP, false)
	v1.GET("/astrology/places", h.Places, placesRL)
	v1.GET("/astrology/places/:id", h.Place, placesRL)
	v1.POST("/astrology/natal", h.Natal, astroRL)
	v1.POST("/astrology/numerology", h.Numerology, astroRL)
	v1.POST("/astrology/sun-sign", h.SunSign, astroRL)
	v1.POST("/astrology/chart", h.PublicChart, astroRL)
	v1.GET("/astrology/horoscope/:sign", h.SignHoroscope, aztroRL)
	v1.GET("/astrology/events", h.CosmicEvents, aztroRL)
	v1.GET("/aztro", h.Aztro, aztroRL)
	v1.POST("/aztro", h.Aztro, aztroRL)
	// revisions 6.0 (§26.4): the calculators' e-mail report. The config answers
	// per country (never cached); the report is limited to 5 per hour per IP
	// (fails closed: it sends e-mail) and, in the service, 3 per day per
	// address. Unsubscribing is idempotent and limited per IP.
	reportEmailRL := mw.RateLimit(limiter, rule("report_email", config.Rule{Rate: 5, Period: time.Hour, Burst: 5}, scale), mw.ByIP, false)
	unsubscribeRL := mw.RateLimit(limiter, rule("marketing_unsubscribe", config.Rule{Rate: 30, Period: time.Hour, Burst: 10}, scale), mw.ByIP, false)
	siteConfigRL := mw.RateLimit(limiter, rule("report_email_config", config.Rule{Rate: 3000, Period: time.Minute, Burst: 600}, scale), mw.ByIP, true)
	v1.GET("/calculators/report-email/config", h.CalculatorReportConfig, siteConfigRL)
	v1.POST("/calculators/report-email", h.RequestReportEmail, optional, reportEmailRL)
	v1.POST("/marketing/unsubscribe", h.MarketingUnsubscribe, unsubscribeRL)
	// end revisions 6.0 (§26.4)
	v1.POST("/analytics/events", h.IngestEvents, optional, ingestRL)
	v1.POST("/client-logs", h.ClientLog, optional, ingestRL)
	// Contact form: public (optionally signed in), 5 per hour per IP and per user.
	supportIPRL := mw.RateLimit(limiter, rule("support_ip", config.Rule{Rate: 5, Period: time.Hour, Burst: 5}, scale), mw.ByIP, cfg.RateLimit.FailOpen)
	supportUserRL := mw.RateLimit(limiter, rule("support_user", config.Rule{Rate: 5, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	v1.POST("/support/tickets", h.CreateSupportTicket, optional, supportIPRL, supportUserRL)
	// revisions 3.0: support desk. Requesters read and answer their tickets
	// signed in (/me/support/tickets…, matched on user_id only) or through the
	// private link e-mailed to them (X-Support-Token; the same 404 for every
	// failure). Replies are limited per user (or per IP), link lookups per IP.
	supportReplyRL := mw.RateLimit(limiter, rule("support_reply", config.Rule{Rate: 20, Period: time.Hour, Burst: 20}, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	supportLinkRL := mw.RateLimit(limiter, rule("support_link", config.Rule{Rate: 30, Period: time.Minute, Burst: 30}, scale), mw.ByIP, false)
	v1.GET("/support/tickets/:reference", h.SupportTicketByLink, supportLinkRL)
	v1.POST("/support/tickets/:reference/messages", h.ReplySupportTicketByLink, supportLinkRL, supportReplyRL)
	// end revisions 3.0: support desk
	v1.POST("/webhooks/payments", h.PaymentWebhook)
	// revisions 3.0: site settings. Public configuration (promo banners,
	// sign-up offer, free mode): cacheable, per IP, fails open so the site
	// never breaks because of the limiter. The bucket is generous because the
	// web app's server renders reach it from a few shared edge addresses (it
	// also caches the answer per isolate); the reply comes from memory.
	siteRL := mw.RateLimit(limiter, rule("site", config.Rule{Rate: 3000, Period: time.Minute, Burst: 600}, scale), mw.ByIP, true)
	v1.GET("/site/config", h.SiteConfig, siteRL)
	v1.GET("/articles", h.PublishedArticles, siteRL)
	v1.GET("/articles/:slug", h.PublishedArticle, siteRL)
	// revisions 5.0: pricing catalog (§24.1), public, cacheable, same bucket as the site configuration.
	v1.GET("/pricing", h.Pricing, siteRL)
	// --- end site settings ---

	// Signed-in user.
	me := v1.Group("/me", authed)
	me.GET("", h.Me)
	me.PATCH("/profile", h.UpdateProfile, writeRL)
	me.POST("/avatar", h.UploadAvatar, uploadRL)
	me.DELETE("/avatar", h.DeleteAvatar)
	// astrology
	me.GET("/chart", h.MyChart)
	me.GET("/horoscope", h.MyHoroscope)
	me.GET("/waitlist", h.MyWaitlist)
	me.GET("/numerology", h.MyNumerology)
	// revisions 3.0: support desk
	me.GET("/support/tickets", h.MySupportTickets)
	me.GET("/support/tickets/:reference", h.MySupportTicket)
	me.POST("/support/tickets/:reference/messages", h.ReplyMySupportTicket, supportReplyRL)
	// end revisions 3.0: support desk
	// revisions 3.1: conversation reports (clients only, checked in the service)
	supportReportRL := mw.RateLimit(limiter, rule("support_report", config.Rule{Rate: 10, Period: time.Hour, Burst: 10}, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	me.POST("/support/chat-reports", h.CreateChatReport, supportReportRL)
	me.GET("/support/chat-reports", h.MyOpenChatReport)
	// end revisions 3.1: conversation reports
	me.GET("/notifications", h.Notifications)
	me.GET("/notifications/unread-count", h.UnreadNotifications)
	me.POST("/notifications/read", h.MarkNotificationsRead, writeRL)

	// --- growth: e-mail verification ---
	// The link may be opened on another device, signed out: public, by IP, fail closed.
	a.POST("/email/verify", h.VerifyEmail, authRL)
	// Resending has its own small hourly budget per user (it sends e-mail): fail closed.
	verifyResendRL := mw.RateLimit(limiter, rule("email_verification", config.Rule{Rate: 5, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, false)
	me.POST("/email/verification", h.ResendEmailVerification, verifyResendRL)
	// --- end growth: e-mail verification ---

	// --- creator program: portal (docs/creator-program.md §5) ---
	// Not behind ageGate (the partner portal is business data, no live chat);
	// the invitation landing works signed out.
	v1.GET("/me/creator/invite", h.CreatorInviteInfo, optional)
	me.POST("/creator/accept", h.AcceptCreatorInvite, client, writeRL)
	me.GET("/creator", h.MyCreator, client)
	me.GET("/creator/links", h.MyCreatorLinks, client)
	me.POST("/creator/links", h.CreateMyCreatorLink, client, writeRL)
	me.GET("/creator/ledger", h.MyCreatorLedger, client)
	// Phase 2: payouts, bank details, tax form. Bank details and the tax form
	// have their own small budgets (they are sensitive and the upload is large).
	taxUploadRL := mw.RateLimit(limiter, rule("creator_tax_form", config.Rule{Rate: 10, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, false)
	me.GET("/creator/payouts", h.MyCreatorPayouts, client)
	me.GET("/creator/payout-account", h.MyPayoutAccount, client)
	// Saving bank details re-checks the password: a small hourly budget that fails closed.
	payoutAccountRL := mw.RateLimit(limiter, rule("payout_account", config.Rule{Rate: 10, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, false)
	me.PUT("/creator/payout-account", h.SaveMyPayoutAccount, client, payoutAccountRL)
	me.POST("/creator/tax-form", h.UploadMyTaxForm, client, taxUploadRL)
	// A booked reading is a live chat: every booking route is age gated.
	me.GET("/creator/booking-options", h.MyBookingOptions, client, ageGate)
	me.GET("/creator/bookings", h.MyBookings, client, ageGate)
	me.POST("/creator/bookings", h.CreateMyBooking, client, ageGate, writeRL)
	me.POST("/creator/bookings/:id/cancel", h.CancelMyBooking, client, ageGate, writeRL)
	me.POST("/creator/bookings/:id/start", h.StartMyBooking, client, ageGate, writeRL)
	// A typed creator code grants chat minutes: age gated like other client writes.
	me.POST("/creator-code", h.ApplyCreatorCode, client, ageGate, writeRL)
	// --- end creator program: portal ---

	// --- growth: referrals ---
	// The invite link and counters of a client. Not behind ageGate: it reads
	// the caller's own code and counters (no money, no advisor contact) and the
	// overview card must load for a client still completing their birth date;
	// the rewards need a settled reading, which is gated.
	me.GET("/referrals", h.MyReferrals, client)
	// --- end growth: referrals ---

	// --- growth: lifecycle and onboarding ---
	// The onboarding checklist is the client's own data (never age gated: it
	// holds no client action); writes are limited like other profile writes.
	me.GET("/onboarding", h.MyOnboarding, client)
	me.POST("/onboarding/dismiss", h.DismissOnboarding, client, writeRL)
	me.DELETE("/onboarding/dismiss", h.RestoreOnboarding, client, writeRL)
	// --- end growth: lifecycle and onboarding ---

	// --- Web Push (M0 delivery channels) ---
	// Public VAPID key for browsers; per-user browser subscriptions.
	pushRL := mw.RateLimit(limiter, rule("push", cfg.RateLimit.Push, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	v1.GET("/push/config", h.PushConfig)
	me.POST("/push-subscriptions", h.SubscribePush, pushRL)
	me.DELETE("/push-subscriptions", h.UnsubscribePush, pushRL)
	// --- end Web Push ---

	// --- identity: settings, devices, e-mail change, consents, exports,
	// deactivation and closure. Re-authenticated, abuse-prone actions share
	// a small hourly budget that fails closed.
	sensitiveRL := mw.RateLimit(limiter, rule("sensitive", config.Rule{Rate: 5, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, false)
	v1.GET("/consent-policy", h.ConsentPolicy)
	me.GET("/settings", h.Settings)
	me.PATCH("/settings", h.UpdateSettings, writeRL)
	for _, base := range []string{"/sessions", "/devices"} {
		me.GET(base, h.Devices)
		me.DELETE(base, h.RevokeDevices, writeRL)
		me.DELETE(base+"/:id", h.RevokeDevice, writeRL)
	}
	// revisions 4.0: sign-in methods (Google).
	me.GET("/sign-in-methods", h.SignInMethods)
	me.DELETE("/sign-in-methods/google", h.DisconnectGoogle, sensitiveRL)
	me.POST("/email-change", h.RequestEmailChange, sensitiveRL)
	a.POST("/email-change/confirm", h.ConfirmEmailChange, authRL)
	a.POST("/email-change/cancel", h.CancelEmailChange, authRL)
	me.GET("/consents", h.Consents)
	me.PUT("/consents", h.UpdateConsents, writeRL)
	me.POST("/exports", h.RequestExport, sensitiveRL)
	me.GET("/exports", h.Exports)
	me.GET("/exports/:id", h.Export)
	me.POST("/exports/:id/download-token", h.ExportDownloadToken, sensitiveRL)
	me.GET("/exports/:id/download", h.DownloadExport, writeRL)
	me.POST("/deactivate", h.Deactivate, sensitiveRL)
	me.POST("/close", h.CloseAccount, sensitiveRL)
	a.POST("/reactivate", h.Reactivate, authRL)
	a.POST("/closure/cancel", h.CancelClosure, authRL)
	// --- end identity ---

	v1.GET("/wallet", h.Wallet, authed)
	v1.GET("/wallet/ledger", h.Ledger, authed)
	// revisions 5.0: the credits client group is age-gated (§24.6). New
	// routes that start a purchase or read the top-up catalogue
	// (GET /credits/catalog) belong on cc; purchase history stays outside it
	// (receipts and refunds remain available to everyone).
	cc := v1.Group("/credits", authed, client, ageGate)
	cc.POST("/purchases", h.Purchase, writeRL)
	cc.GET("/catalog", h.CreditCatalog) // revisions 5.0: top-up catalog (§24.1), adults only (§24.6)
	v1.GET("/credits/purchases", h.Purchases, authed, client)
	// revisions 6.0 (§26.5): purchase stream. Owner only (404 otherwise), never
	// age-gated (the buyer of a payment already started must see its outcome);
	// 30 per minute per user, fails closed like the other money routes.
	purchaseStreamRL := mw.RateLimit(limiter, rule("purchase_stream", config.Rule{Rate: 30, Period: time.Minute, Burst: 30}, scale), mw.ByUserOrIP, false)
	v1.GET("/credits/purchases/:id/stream", h.PurchaseStream, authed, client, purchaseStreamRL)

	// billing: Premium Membership, saved cards and payment history. Card
	// data never reaches these routes (provider tokens only); attaching
	// cards and subscribing are tightly rate limited (card testing).
	billingRL := mw.RateLimit(limiter, rule("billing", cfg.Payments.RateLimit, scale), mw.ByUserOrIP, false)
	v1.GET("/billing/plans", h.BillingPlans)
	v1.POST("/webhooks/payments/:provider", h.ProviderWebhook)
	bl := v1.Group("/billing", authed, client)
	bl.GET("/client-config", h.BillingClientConfig)
	bl.GET("/payment-methods", h.PaymentMethods)
	bl.POST("/payment-methods", h.AttachPaymentMethod, ageGate, billingRL) // revisions 5.0: ageGate
	bl.DELETE("/payment-methods/:id", h.DeletePaymentMethod, writeRL)
	bl.POST("/payment-methods/:id/default", h.SetDefaultPaymentMethod, writeRL)
	bl.GET("/subscription", h.Subscription)
	bl.POST("/subscriptions", h.Subscribe, ageGate, billingRL)          // revisions 5.0: ageGate
	bl.PATCH("/subscription", h.UpdateSubscription, ageGate, billingRL) // revisions 5.0: ageGate
	bl.POST("/subscription/cancel", h.CancelSubscription, writeRL)
	bl.POST("/subscription/resume", h.ResumeSubscription, ageGate, writeRL) // revisions 5.0: ageGate
	bl.GET("/transactions", h.Transactions)
	// revisions 6.0 (§26.6): invoices and credit notes (owner only). Never
	// age-gated: receipts stay available to everyone.
	bl.GET("/invoices/:id", h.Invoice)
	bl.GET("/invoices/:id/pdf", h.InvoicePDF, writeRL)
	// revisions 5.0: refund requests (§24.4). Never age-gated: asking for money
	// back must stay possible for everyone (tests/e2e/age_gate_routes_test.go).
	// Fails closed when the limiter is down, like the other money routes.
	refundRL := mw.RateLimit(limiter, rule("refund_request", cfg.RateLimit.RefundRequest, scale), mw.ByUserOrIP, false)
	bl.GET("/refund-quote", h.RefundQuote)
	bl.POST("/refund-requests", h.CreateRefundRequest, refundRL)
	bl.GET("/refund-requests", h.MyRefundRequests)
	bl.POST("/refund-requests/:id/withdraw", h.WithdrawRefundRequest, writeRL)
	// end revisions 5.0: refund requests

	// Realtime (WebSocket primary, SSE fallback).
	v1.POST("/realtime/ticket", h.RealtimeTicket, authed)
	v1.GET("/realtime/ws", h.RealtimeWS)
	v1.GET("/realtime/stream", h.RealtimeStream, authed)
	v1.POST("/realtime/presence", h.RealtimePresence, authed, ageGate) // revisions 5.0: ageGate

	// Live chat (FR-09–FR-12).
	// revisions 5.0: every /chat route is age-gated (§24.6) except the unread
	// counter, which the app shell polls for every signed-in user.
	v1.GET("/chat/unread-count", h.ChatUnreadCount, authed) // revisions 3.0: chat unread
	ch := v1.Group("/chat", authed, ageGate)
	ch.GET("/conversations", h.Conversations)
	ch.GET("/conversations/:id/messages", h.Messages)
	ch.GET("/conversations/:id/messages/since", h.MessagesSince)
	ch.GET("/conversations/:id/client", h.ClientProfile, psychic)
	ch.POST("/conversations/:id/read", h.MarkRead)
	ch.GET("/psychics/:slug", h.Thread, client)
	ch.POST("/sessions", h.StartSession, client, writeRL)
	ch.GET("/sessions", h.Sessions)
	ch.GET("/sessions/:id", h.Session)
	ch.GET("/sessions/:id/summary", h.SessionSummary)
	ch.POST("/sessions/:id/accept", h.AcceptSession, psychic)
	ch.POST("/sessions/:id/decline", h.DeclineSession, psychic)
	ch.POST("/sessions/:id/cancel", h.CancelSession, client)
	ch.POST("/sessions/:id/end", h.EndSession)
	ch.POST("/sessions/:id/messages", h.SendMessage)
	ch.POST("/sessions/:id/typing", h.Typing)
	ch.POST("/sessions/:id/attachments", h.SendImage, chatImageRL)
	// revisions 3.3: messages outside a live chat (§22.3) are conversation-scoped.
	ch.POST("/conversations/:id/messages", h.SendConversationMessage)
	ch.POST("/conversations/:id/attachments", h.SendConversationImage, chatImageRL)
	ch.GET("/conversations/:id/allowance", h.OffSessionAllowance)
	ch.POST("/sessions/:id/review", h.SubmitReview, client, writeRL)
	// revisions 6.0 (§26.1): free-trial hold. Continuing and revealing charge credits.
	ch.GET("/holds/:id", h.GetHold)
	ch.POST("/sessions/:id/hold/continue", h.ContinueHold, client, writeRL)
	ch.POST("/holds/:id/reveal", h.RevealHold, client, writeRL)
	ch.GET("/attachments/:id", h.Attachment)
	ch.GET("/saved", h.SavedMessages)
	ch.PUT("/saved/:messageId", h.SaveMessage)
	ch.DELETE("/saved/:messageId", h.UnsaveMessage)

	// revisions 4.0: likes (§23.3) and private client nicknames (§23.4).
	ch.PUT("/messages/:id/like", h.LikeMessage, likeRL)
	ch.DELETE("/messages/:id/like", h.UnlikeMessage, likeRL)
	ch.PUT("/conversations/:id/alias", h.SetClientAlias, psychic, aliasRL)
	ch.DELETE("/conversations/:id/alias", h.ClearClientAlias, psychic, aliasRL)
	ch.GET("/aliases", h.ClientAliases, psychic)

	// Client notes: advisors only; writes have their own hourly bucket.
	noteRL := mw.RateLimit(limiter, rule("notes", config.Rule{Rate: 30, Period: time.Hour, Burst: 10}, scale), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	ch.GET("/conversations/:id/notes", h.ConversationNotes, psychic)
	ch.POST("/conversations/:id/notes", h.CreateConversationNote, psychic, noteRL)
	ch.GET("/conversations/:id/notes/shared", h.SharedConversationNotes, psychic)
	ch.PATCH("/notes/:id", h.UpdateNote, psychic, noteRL)
	ch.DELETE("/notes/:id", h.DeleteNote, psychic, noteRL)

	// Custom requests (FR-07, §5.1).
	// revisions 5.0: only ordering is age-gated (§24.6): reading the list (the
	// profile overview does) and cancelling for a refund stay available.
	cr := v1.Group("/custom-requests", authed)
	cr.GET("", h.ListRequests)
	cr.POST("", h.OrderRequest, client, ageGate, writeRL)
	cr.GET("/:id", h.GetRequest)
	cr.POST("/:id/cancel", h.CancelRequest, client)
	cr.POST("/:id/dispute", h.DisputeRequest, client)
	cr.POST("/:id/accept", h.AcceptRequest, psychic)
	cr.POST("/:id/decline", h.DeclineRequest, psychic)
	cr.POST("/:id/deliver", h.DeliverRequest, psychic)

	// Psychic tools.
	ps := v1.Group("/psychic", authed, psychic)
	ps.PATCH("/availability", h.SetAvailability)
	ps.PATCH("/profile", h.UpdatePsychicProfile)
	ps.GET("/earnings", h.Earnings)
	ps.GET("/analytics", h.MyAnalytics)
	ps.GET("/stats/overview", h.MyStatsOverview)
	ps.GET("/reviews", h.MyReviews)
	ps.GET("/balance", h.MyBalance)
	ps.GET("/withdrawals", h.MyWithdrawals)
	ps.POST("/withdrawals", h.RequestWithdrawal, writeRL)
	ps.POST("/withdrawals/:id/cancel", h.CancelWithdrawal, writeRL)

	// --- advisor settings (M4): contact details and profile text, the
	// photo submitted for review (private until approved) and the advisor's
	// own custom offering. Photo uploads have their own small budget that
	// fails closed (the service also caps uploads per day in the database).
	photoRL := mw.RateLimit(limiter, rule("advisor_photo", config.Rule{Rate: 6, Period: time.Hour, Burst: 3}, scale), mw.ByUserOrIP, false)
	ps.GET("/settings", h.PsychicSettings)
	ps.PATCH("/settings", h.UpdatePsychicSettings, writeRL)
	ps.GET("/photo", h.PsychicPhoto)
	ps.POST("/photo", h.SubmitPsychicPhoto, photoRL)
	ps.DELETE("/photo", h.WithdrawPsychicPhoto, writeRL)
	ps.GET("/photo/image", h.PsychicPhotoImage)
	ps.GET("/service", h.PsychicCustomService)
	ps.PUT("/service", h.PutPsychicCustomService, writeRL)
	ps.DELETE("/service", h.DeletePsychicCustomService, writeRL)
	// --- end advisor settings ---

	// Administration (FR-13, FR-14). Admin routes are only reachable from
	// the admin console origin (and allow-listed IPs), with a dedicated
	// password + TOTP session; sensitive actions require a fresh TOTP code.
	adm := v1.Group("/admin", mw.AdminOrigin(adminOrigins), mw.IPAllowlist(adminNets))
	adm.POST("/auth/login", h.AdminLogin, authRL)
	adm.POST("/auth/enroll", h.AdminEnroll, authRL)
	adm.POST("/auth/enroll/confirm", h.AdminEnrollConfirm, authRL)
	adm.POST("/auth/verify", h.AdminVerify, authRL)
	adm.POST("/auth/passkey/verify", h.AdminVerifyPasskey, authRL)
	adm.POST("/auth/enroll/passkey/options", h.AdminEnrollPasskeyOptions, authRL)
	adm.POST("/auth/enroll/passkey", h.AdminEnrollPasskey, authRL)
	adm.POST("/auth/logout", h.AdminLogout)

	ad := adm.Group("", mw.AdminSession(d.AdminAuth, d.Cookies.Admin))
	stepUp := mw.StepUp(d.AdminAuth.RequireStepUp)
	adminRL := mw.RateLimit(limiter, rule("admin", cfg.RateLimit.Writes, scale*4), mw.ByUserOrIP, cfg.RateLimit.FailOpen)
	ad.GET("/auth/session", h.AdminSessionInfo)
	ad.POST("/auth/step-up", h.AdminStepUp, authRL)
	ad.POST("/auth/step-up/passkey/options", h.AdminStepUpPasskeyOptions, authRL)
	ad.GET("/auth/sessions", h.AdminAuthSessions)
	ad.DELETE("/auth/sessions/:id", h.AdminRevokeAuthSession)
	ad.POST("/auth/recovery-codes", h.AdminRecoveryCodes, stepUp)

	// Second-factor management: passkeys and the sign-in method. Adding or
	// removing a passkey and switching the method need a fresh step-up.
	ad.GET("/me/passkeys", h.AdminPasskeys)
	ad.POST("/me/passkeys/options", h.AdminPasskeyOptions, stepUp, authRL)
	ad.POST("/me/passkeys", h.AdminAddPasskey, stepUp, authRL)
	ad.PATCH("/me/passkeys/:id", h.AdminRenamePasskey, adminRL)
	ad.DELETE("/me/passkeys/:id", h.AdminDeletePasskey, stepUp, adminRL)
	ad.POST("/me/totp", h.AdminTOTPSetup, stepUp, authRL)
	ad.PUT("/me/mfa-method", h.AdminSetMFAMethod, stepUp, authRL)

	ad.GET("/users", h.AdminUsers)
	ad.POST("/users", h.AdminCreateUser, adminRL)
	ad.GET("/users/:id", h.AdminUser)
	ad.PATCH("/users/:id", h.AdminUpdateUser, adminRL)
	ad.DELETE("/users/:id", h.AdminDeleteUser, stepUp, adminRL)
	ad.POST("/users/:id/credits", h.AdminAdjustCredits, stepUp, adminRL)
	ad.POST("/users/:id/logout-all", h.AdminLogoutUser, adminRL)
	ad.POST("/users/:id/age-review", h.AdminAgeReview, stepUp, adminRL) // revisions 5.0: 18+ age gate (§24.6)
	// growth: e-mail verification (resend the link; audited)
	ad.POST("/users/:id/email-verification", h.AdminResendEmailVerification, adminRL)
	ad.GET("/psychics/options", h.AdminAdvisorOptions)
	ad.GET("/psychics", h.AdminPsychics)
	ad.POST("/psychics", h.AdminCreatePsychic, adminRL)
	ad.GET("/psychics/:id", h.AdminPsychic)
	ad.PATCH("/psychics/:id", h.AdminUpdatePsychic, adminRL)
	ad.DELETE("/psychics/:id", h.AdminDeletePsychic, stepUp, adminRL)
	ad.POST("/psychics/:id/image", h.AdminUploadPsychicImage, uploadRL)
	ad.DELETE("/psychics/:id/image", h.AdminDeletePsychicImage, adminRL)
	ad.GET("/psychics/:id/earnings", h.AdminPsychicEarnings)
	ad.GET("/psychics/:id/analytics", h.AdminPsychicAnalytics)
	ad.POST("/psychics/:id/services", h.AdminCreateService, adminRL)
	ad.PATCH("/services/:id", h.AdminUpdateService, adminRL)
	ad.DELETE("/services/:id", h.AdminDeleteService, adminRL)
	ad.GET("/credit-packs", h.AdminPacks)
	// revisions 5.0: pack writes need step-up (§24.1); the order route is registered before :id.
	ad.POST("/credit-packs", h.AdminCreatePack, stepUp, adminRL)
	ad.PUT("/credit-packs/order", h.AdminReorderPacks, stepUp, adminRL)
	ad.PATCH("/credit-packs/:id", h.AdminUpdatePack, stepUp, adminRL)
	ad.DELETE("/credit-packs/:id", h.AdminDeletePack, stepUp, adminRL)
	ad.GET("/pricing/settings", h.AdminPricingSettings)
	ad.PUT("/pricing/settings", h.AdminUpdatePricingSettings, stepUp, adminRL)
	ad.GET("/custom-requests", h.AdminRequests)
	ad.POST("/custom-requests/:id/resolve", h.AdminResolveRequest, adminRL)
	ad.GET("/chat/sessions", h.AdminSessions)
	ad.GET("/chat/sessions/:id", h.AdminSession)
	ad.GET("/chat/sessions/:id/transcript", h.AdminTranscript, stepUp)
	// The advisor's private nickname for the client: step-up, reason, audited.
	ad.GET("/chat/sessions/:id/client-alias", h.AdminClientAlias, stepUp)
	// Client notes: oversight and access requests (always audited with a reason).
	ad.GET("/client-notes", h.AdminClientNotes, stepUp)
	ad.DELETE("/client-notes/:id", h.AdminRemoveClientNote, stepUp, adminRL)
	ad.POST("/chat/sessions/:id/terminate", h.AdminTerminateSession, adminRL)
	ad.GET("/reviews", h.AdminReviews)
	ad.PATCH("/reviews/:id", h.AdminModerateReview, adminRL)
	ad.GET("/withdrawals", h.AdminWithdrawals)
	ad.GET("/withdrawals/:id/destination", h.AdminWithdrawalDestination, stepUp)
	ad.POST("/withdrawals/:id/approve", h.AdminApproveWithdrawal, stepUp, adminRL)
	ad.POST("/withdrawals/:id/pay", h.AdminPayWithdrawal, stepUp, adminRL)
	ad.POST("/withdrawals/:id/reject", h.AdminRejectWithdrawal, adminRL)
	ad.GET("/presence", h.AdminPresence)
	ad.GET("/broadcasts", h.AdminBroadcasts)
	ad.POST("/broadcasts", h.AdminBroadcast, adminRL)
	ad.GET("/broadcasts/:id", h.AdminBroadcastDetail)
	ad.GET("/campaigns", h.AdminCampaigns)
	ad.POST("/campaigns", h.AdminCreateCampaign, adminRL)
	ad.GET("/campaigns/:id", h.AdminCampaign)
	ad.PATCH("/campaigns/:id", h.AdminUpdateCampaign, adminRL)
	ad.DELETE("/campaigns/:id", h.AdminDeleteCampaign, adminRL)
	ad.GET("/campaigns/:id/report", h.AdminCampaignReport)
	ad.GET("/links", h.AdminLinks)
	ad.GET("/links/settings", h.AdminLinkSettings)
	ad.POST("/links", h.AdminCreateLink, adminRL)
	ad.GET("/links/:id", h.AdminLink)
	ad.PATCH("/links/:id", h.AdminUpdateLink, adminRL)
	ad.DELETE("/links/:id", h.AdminDeleteLink, adminRL)
	ad.POST("/links/:id/page-links", h.AdminEnsurePageLinks, adminRL)
	ad.GET("/links/:id/report", h.AdminLinkReport)
	ad.GET("/acquisition/overview", h.AdminAcquisition)
	ad.GET("/insights/audience", h.AdminAudience)
	ad.GET("/insights/engagement", h.AdminEngagement)
	ad.GET("/insights/retention", h.AdminRetention)
	ad.GET("/insights/top-users", h.AdminTopUsers)
	ad.GET("/insights/users/:id", h.AdminUserInsights)
	ad.GET("/reports/overview", h.AdminOverview)
	ad.GET("/reports/daily", h.AdminDaily)
	ad.GET("/analytics/timeseries", h.AdminTimeseries)
	ad.GET("/analytics/funnel", h.AdminFunnel)
	ad.GET("/analytics/quiz", h.AdminQuiz)
	ad.GET("/analytics/top", h.AdminTopEvents)
	ad.GET("/analytics/events", h.AdminEvents)
	// revisions 3.0: calculator analytics
	ad.GET("/analytics/calculators", h.AdminCalculators)
	ad.GET("/analytics/calculators/conversions", h.AdminCalculatorConversions)
	ad.GET("/audit-logs", h.AdminAudit)

	// revisions 3.0: support desk. The queue and the counters are metadata;
	// reading a ticket and answering it need a fresh step-up (they decrypt).
	ad.GET("/support/tickets", h.AdminSupportTickets)
	ad.GET("/support/summary", h.AdminSupportSummary)
	ad.GET("/support/tickets/:id", h.AdminSupportTicket, stepUp)
	ad.POST("/support/tickets/:id/messages", h.AdminSupportReply, stepUp, adminRL)
	ad.PATCH("/support/tickets/:id", h.AdminSupportUpdate, adminRL)
	// end revisions 3.0: support desk

	// --- advisor settings: photo review (step-up; previews and decisions
	// are audited). Unreviewed photos are only ever streamed from here.
	ad.GET("/photo-submissions", h.AdminPhotoSubmissions, stepUp)
	ad.GET("/photo-submissions/:id/image", h.AdminPhotoSubmissionImage, stepUp)
	ad.POST("/photo-submissions/:id/approve", h.AdminApprovePhoto, stepUp, adminRL)
	ad.POST("/photo-submissions/:id/reject", h.AdminRejectPhoto, stepUp, adminRL)
	// --- end advisor settings ---

	// revisions 3.0: site settings. Reads are open to every admin; each write
	// needs a fresh TOTP step-up and is audited by the service.
	ad.GET("/site/article-index/:group", h.AdminArticleIndex)
	ad.GET("/site/articles", h.AdminArticles)
	ad.GET("/site/articles/:id", h.AdminArticle)
	ad.POST("/site/articles", h.AdminSaveArticle, stepUp, adminRL)
	ad.PUT("/site/articles/:id", h.AdminSaveArticle, stepUp, adminRL)
	ad.DELETE("/site/articles/:id", h.AdminDeleteArticle, stepUp, adminRL)
	ad.GET("/site/banners", h.AdminSiteBanners)
	ad.POST("/site/banners", h.AdminCreateSiteBanner, stepUp, adminRL)
	ad.PUT("/site/banners/order", h.AdminReorderSiteBanners, stepUp, adminRL)
	ad.PATCH("/site/banners/settings", h.AdminUpdateBannerSettings, stepUp, adminRL)
	ad.PATCH("/site/banners/:id", h.AdminUpdateSiteBanner, stepUp, adminRL)
	ad.DELETE("/site/banners/:id", h.AdminDeleteSiteBanner, stepUp, adminRL)
	ad.GET("/site/signup-offer", h.AdminSignupOffer)
	ad.PUT("/site/signup-offer", h.AdminUpdateSignupOffer, stepUp, adminRL)
	ad.GET("/site/off-session-messages", h.AdminOffSessionMessages)                        // revisions 3.3
	ad.PUT("/site/off-session-messages", h.AdminUpdateOffSessionMessages, stepUp, adminRL) // revisions 3.3
	// revisions 6.0 (§26.1): free-trial hold
	ad.GET("/site/trial-hold", h.AdminTrialHold)
	ad.PUT("/site/trial-hold", h.AdminUpdateTrialHold, stepUp, adminRL)
	// revisions 6.0 (§26.4): e-mail report setting, leads (list, CSV export, erasure).
	ad.GET("/site/calculator-report", h.AdminCalculatorReport)
	ad.PUT("/site/calculator-report", h.AdminUpdateCalculatorReport, stepUp, adminRL)
	ad.GET("/marketing/leads", h.AdminMarketingLeads)
	ad.GET("/marketing/leads/export.csv", h.AdminExportMarketingLeads, stepUp, adminRL)
	ad.DELETE("/marketing/leads/:id", h.AdminDeleteMarketingLead, stepUp, adminRL)
	// end revisions 6.0 (§26.4)
	ad.GET("/site/free-mode", h.AdminFreeMode)
	ad.PUT("/site/free-mode", h.AdminUpdateFreeMode, stepUp, adminRL)
	// --- end site settings ---

	// billing: plans (immutable versions), routing, memberships, payments.
	ad.GET("/billing/plans", h.AdminBillingPlans)
	ad.POST("/billing/plans", h.AdminCreateBillingPlan, stepUp, adminRL)
	ad.PATCH("/billing/plans/:id", h.AdminUpdateBillingPlan, stepUp, adminRL)
	ad.DELETE("/billing/plans/:id", h.AdminDeleteBillingPlan, stepUp, adminRL)
	ad.POST("/billing/plans/:id/versions", h.AdminCreateBillingPlanVersion, stepUp, adminRL)
	ad.GET("/billing/routing-rules", h.AdminRoutingRules)
	ad.POST("/billing/routing-rules", h.AdminCreateRoutingRule, stepUp, adminRL)
	ad.POST("/billing/routing-rules/simulate", h.AdminSimulateRoute)
	ad.PATCH("/billing/routing-rules/:id", h.AdminUpdateRoutingRule, stepUp, adminRL)
	ad.DELETE("/billing/routing-rules/:id", h.AdminDeleteRoutingRule, stepUp, adminRL)
	ad.GET("/billing/providers", h.AdminPaymentProviders)
	ad.GET("/billing/subscriptions", h.AdminBillingSubscriptions)
	ad.POST("/billing/subscriptions/:id/cancel", h.AdminCancelBillingSubscription, stepUp, adminRL)
	ad.GET("/billing/transactions", h.AdminBillingTransactions)
	ad.POST("/billing/transactions/:id/refund", h.AdminRefundTransaction, stepUp, adminRL)
	// revisions 6.0 (§26.6): invoices and credit notes; the accounting export needs step-up.
	ad.GET("/billing/invoices", h.AdminInvoices)
	ad.GET("/billing/invoices/export.csv", h.AdminExportInvoices, stepUp, adminRL)
	ad.GET("/billing/invoices/:id", h.AdminInvoice)
	ad.GET("/billing/invoices/:id/pdf", h.AdminInvoicePDF)
	// revisions 5.0: refund requests (§24.4) and the revenue report (§24.5)
	ad.GET("/billing/refund-requests", h.AdminRefundRequests)
	ad.POST("/billing/refund-requests", h.AdminCreateRefundRequest, stepUp, adminRL)
	ad.GET("/billing/refund-requests/:id", h.AdminRefundRequest)
	ad.POST("/billing/refund-requests/:id/approve", h.AdminApproveRefundRequest, stepUp, adminRL)
	ad.POST("/billing/refund-requests/:id/deny", h.AdminDenyRefundRequest, stepUp, adminRL)
	ad.POST("/billing/refund-requests/:id/credit", h.AdminCreditRefundRequest, stepUp, adminRL)
	// revisions 6.0 (§26.5): card-payment operations. Reads are open to every
	// admin session, writes need step-up and are audited.
	ad.GET("/billing/stripe/status", h.AdminProviderStatus)
	ad.GET("/billing/webhook-events", h.AdminWebhookEvents)
	ad.POST("/billing/webhook-events/:id/replay", h.AdminReplayWebhook, stepUp, adminRL)
	ad.GET("/billing/disputes", h.AdminDisputes)
	ad.GET("/billing/disputes/:id", h.AdminDispute)
	ad.POST("/billing/disputes/:id/evidence", h.AdminDisputeEvidence, stepUp, adminRL)
	ad.POST("/billing/disputes/:id/accept", h.AdminDisputeAccept, stepUp, adminRL)
	ad.GET("/billing/fraud-warnings", h.AdminFraudWarnings)
	ad.POST("/billing/fraud-warnings/:id/refund", h.AdminFraudWarningRefund, stepUp, adminRL)
	ad.POST("/billing/fraud-warnings/:id/dismiss", h.AdminFraudWarningDismiss, stepUp, adminRL)
	ad.GET("/billing/policies", h.AdminPaymentPolicies)
	ad.PUT("/billing/policies", h.AdminUpdatePaymentPolicies, stepUp, adminRL)
	ad.GET("/reports/revenue", h.AdminRevenue)
	// end revisions 5.0: refund requests

	// --- growth admin: e-mail delivery ---
	// The delivery view is metadata only (no recipients or bodies); the test
	// send reaches a real inbox, so it needs a fresh step-up and has its own
	// small budget.
	mailTestRL := mw.RateLimit(limiter, rule("admin_mail_test", config.Rule{Rate: 10, Period: time.Hour, Burst: 5}, scale), mw.ByUserOrIP, false)
	ad.GET("/mail/health", h.AdminMailHealth)
	ad.POST("/mail/test", h.AdminMailTest, stepUp, mailTestRL)
	// --- end growth admin: e-mail delivery ---

	// --- growth admin: e-mail verification ---
	// --- end growth admin: e-mail verification ---

	// --- creator program admin (docs/creator-program.md §4) ---
	ad.GET("/creators", h.AdminCreators)
	ad.GET("/creators/summary", h.AdminCreatorSummary)
	ad.GET("/creators/code-check", h.AdminCreatorCodeCheck)
	ad.GET("/creators/suggest", h.AdminCreatorSuggest)
	ad.GET("/creators/settings", h.AdminCreatorSettings)
	ad.PUT("/creators/settings", h.AdminUpdateCreatorSettings, stepUp, adminRL)
	ad.POST("/creators", h.AdminInviteCreator, adminRL)
	ad.GET("/creators/:id", h.AdminCreator)
	ad.GET("/creators/:id/report", h.AdminCreatorReport)
	ad.GET("/creators/:id/ledger", h.AdminCreatorLedger)
	ad.POST("/creators/:id/adjustments", h.AdminAdjustCreator, stepUp, adminRL)
	ad.POST("/creators/:id/terms", h.AdminCreatorTerms, stepUp, adminRL)
	ad.GET("/creators/:id/customers", h.AdminCreatorCustomers)
	ad.GET("/creators/:id/content", h.AdminCreatorContent)
	ad.POST("/creators/:id/pause", h.AdminPauseCreator, stepUp, adminRL)
	ad.POST("/creators/:id/resume", h.AdminResumeCreator, stepUp, adminRL)
	ad.POST("/creators/:id/end", h.AdminEndCreator, stepUp, adminRL)
	ad.POST("/creators/:id/regenerate-code", h.AdminRegenerateCreatorCode, stepUp, adminRL)
	ad.POST("/creator-codes/:id/deactivate", h.AdminDeactivateCreatorCode, stepUp, adminRL)
	ad.POST("/creators/:id/resend-invite", h.AdminResendCreatorInvite, adminRL)
	ad.GET("/creators/:id/flags", h.AdminCreatorFlags)
	ad.POST("/creators/:id/flags", h.AdminOpenCreatorFlag, stepUp, adminRL)
	ad.GET("/creators/:id/payouts", h.AdminCreatorPayouts)
	ad.POST("/creators/:id/payouts", h.AdminPayCreatorNow, stepUp, adminRL)
	ad.GET("/creator-payouts", h.AdminCreatorPayoutsAll)
	ad.POST("/creator-payouts/:id/mark-paid", h.AdminMarkCreatorPayoutPaid, stepUp, adminRL)
	ad.POST("/creator-payouts/:id/cancel", h.AdminCancelCreatorPayout, stepUp, adminRL)
	ad.POST("/creator-payouts/:id/retry", h.AdminRetryCreatorPayout, stepUp, adminRL)
	ad.POST("/creators/:id/tax-reminder", h.AdminCreatorTaxReminder, adminRL)
	ad.GET("/creators/:id/tax-forms/:formId/file", h.AdminCreatorTaxFormFile, stepUp, adminRL)
	ad.POST("/creators/:id/tax-forms/:formId/review", h.AdminReviewCreatorTaxForm, stepUp, adminRL)
	ad.PUT("/creators/:id/tax-status", h.AdminSetCreatorTaxStatus, stepUp, adminRL)
	ad.GET("/creators/:id/payout-account", h.AdminCreatorPayoutAccount, stepUp, adminRL)
	ad.PUT("/creators/:id/payout-account/provider", h.AdminLinkCreatorRecipient, stepUp, adminRL)
	ad.GET("/creator-flags", h.AdminCreatorFlagsAll)
	ad.POST("/creator-flags/:id/resolve", h.AdminResolveCreatorFlag, stepUp, adminRL)
	ad.GET("/creator-milestone-sets", h.AdminCreatorMilestoneSets)
	ad.POST("/creator-milestone-sets", h.AdminCreateCreatorMilestoneSet, stepUp, adminRL)
	ad.PUT("/creator-milestone-sets/:id", h.AdminUpdateCreatorMilestoneSet, stepUp, adminRL)
	ad.DELETE("/creator-milestone-sets/:id", h.AdminDeleteCreatorMilestoneSet, stepUp, adminRL)
	// --- end creator program admin ---

	// --- growth admin: referrals ---
	// Reads are open to every admin; decisions and settings need a
	// fresh step-up and are audited by the service.
	ad.GET("/referrals", h.AdminReferrals)
	ad.GET("/referrals/summary", h.AdminReferralSummary)
	ad.POST("/referrals/:id/approve", h.AdminApproveReferral, stepUp, adminRL)
	ad.POST("/referrals/:id/reject", h.AdminRejectReferral, stepUp, adminRL)
	ad.GET("/site/referral-program", h.AdminReferralProgram)
	ad.PUT("/site/referral-program", h.AdminUpdateReferralProgram, stepUp, adminRL)
	// --- end growth admin: referrals ---

	// --- growth admin: lifecycle and onboarding ---
	// Lifecycle messaging: the journeys' setting (versioned; writes need a
	// fresh step-up and are audited), their statistics and the activation funnel.
	ad.GET("/lifecycle", h.AdminLifecycle)
	ad.PUT("/lifecycle", h.AdminUpdateLifecycle, stepUp, adminRL)
	ad.GET("/lifecycle/funnel", h.AdminLifecycleFunnel)
	// --- end growth admin: lifecycle and onboarding ---

	// --- follow-ups admin: auto-away ---
	// The advisors' auto-away setting (versioned; writes need a fresh step-up
	// and are audited).
	ad.GET("/advisors/auto-away", h.AdminAutoAway)
	ad.PUT("/advisors/auto-away", h.AdminUpdateAutoAway, stepUp, adminRL)
	// --- end follow-ups admin: auto-away ---

	return e
}

// devObject serves objects of public in-memory buckets so uploaded images
// display during local development.
func devObject(stores map[string]storage.ObjectStore) echo.HandlerFunc {
	return func(c echo.Context) error {
		store, ok := stores[c.Param("bucket")]
		if !ok {
			return echo.ErrNotFound
		}
		body, ct, err := store.Get(c.Request().Context(), c.Param("*"), 16<<20)
		if err != nil {
			return echo.ErrNotFound
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		c.Response().Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		return c.Blob(http.StatusOK, ct, body)
	}
}

// ipExtractor trusts forwarding headers only from configured proxies.
func ipExtractor(cfg config.HTTPConfig) echo.IPExtractor {
	var opts []echo.TrustOption
	var nets []*net.IPNet
	for _, cidr := range cfg.TrustedProxies {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			opts = append(opts, echo.TrustIPRange(n))
			nets = append(nets, n)
		}
	}
	switch cfg.IPSource {
	case "xff":
		return echo.ExtractIPFromXFFHeader(append(opts, echo.TrustLoopback(false), echo.TrustLinkLocal(false), echo.TrustPrivateNet(false))...)
	case "x-real-ip":
		return headerFromTrusted("X-Real-IP", nets) // Railway's edge
	case "cloudflare":
		return cloudflareIP(nets)
	}
	return echo.ExtractIPDirect()
}

// headerFromTrusted reads the client IP from a single-value header set by a
// reverse proxy, honoured only when the TCP peer is one of the trusted
// proxies so clients cannot spoof it.
func headerFromTrusted(header string, nets []*net.IPNet) echo.IPExtractor {
	direct := echo.ExtractIPDirect()
	return func(r *http.Request) string {
		peer := direct(r)
		if ip := strings.TrimSpace(r.Header.Get(header)); ip != "" && net.ParseIP(ip) != nil && inNets(peer, nets) {
			return ip
		}
		return peer
	}
}

func inNets(ip string, nets []*net.IPNet) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, n := range nets {
		if n.Contains(parsed) {
			return true
		}
	}
	return false
}

func parseSize(s string, def int64) int64 {
	s = strings.ToUpper(strings.TrimSpace(s))
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "KB"):
		mult, s = 1<<10, strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "MB"):
		mult, s = 1<<20, strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "B"):
		s = strings.TrimSuffix(s, "B")
	}
	var n int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return def
		}
		n = n*10 + int64(r-'0')
	}
	if n <= 0 {
		return def
	}
	return n * mult
}
