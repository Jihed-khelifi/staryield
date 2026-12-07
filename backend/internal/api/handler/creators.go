package handler

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/reqctx"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// Creator partner program (docs/creator-program.md): public /r routes, the
// creator's portal and the admin console.

// creatorCookieName is the signed attribution cookie.
const creatorCookieName = "sy_cr"

func (h *Handler) creators() (*service.CreatorService, error) {
	if h.svc.Creators == nil {
		return nil, apperror.FeatureUnavailable("The creator program is not available right now.")
	}
	return h.svc.Creators, nil
}

func noStore(c echo.Context) { c.Response().Header().Set("Cache-Control", "private, no-store") }

// attributionAllowed is false for a request that refused attribution: Global
// Privacy Control, or a sy_consent cookie with marketing attribution off.
func attributionAllowed(r *http.Request) bool {
	consent := ""
	if ck, err := r.Cookie(service.ConsentCookieName); err == nil && len(ck.Value) <= 256 {
		consent = ck.Value
	}
	return service.AttributionAllowed(r.Header.Get("Sec-GPC"), consent)
}

// creatorCookieValue is the sy_cr value to honour at sign-up ("" when absent or
// when the request refused attribution).
func (h *Handler) creatorCookieValue(r *http.Request) string {
	if !attributionAllowed(r) {
		return ""
	}
	ck, err := r.Cookie(creatorCookieName)
	if err != nil || len(ck.Value) > 256 {
		return ""
	}
	return ck.Value
}

// CreatorLink handles GET /r/:slug and /r/:slug/:post: records the click, sets
// the attribution cookie for human clicks of an active creator (unless the
// visitor refused attribution) and redirects.
func (h *Handler) CreatorLink(c echo.Context) error {
	r := c.Request()
	hd := c.Response().Header()
	hd.Set("Cache-Control", "no-store")
	hd.Set("X-Robots-Tag", "noindex")
	s, err := h.creators()
	if err != nil {
		return c.Redirect(http.StatusFound, "/")
	}
	out := s.Click(r.Context(), c.Param("slug"), c.Param("post"), c.RealIP(), r.UserAgent(), r.Referer(), attributionAllowed(r))
	if out.Cookie != "" {
		c.SetCookie(h.cookie(creatorCookieName, out.Cookie, "/", out.CookieMaxAge, true, http.SameSiteLaxMode))
	}
	return c.Redirect(http.StatusFound, out.URL)
}

// ApplyCreatorCode handles POST /me/creator-code.
func (h *Handler) ApplyCreatorCode(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := s.ApplyCode(c.Request().Context(), principal(c).UserID, req.Code)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// ---------------------------------------------------------------------------
// Portal
// ---------------------------------------------------------------------------

// CreatorInviteInfo handles GET /me/creator/invite (signed in or not).
func (h *Handler) CreatorInviteInfo(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	token := strings.TrimSpace(c.QueryParam("token"))
	if token == "" || len(token) > 200 {
		return apperror.Validation(map[string]string{"token": "Open the link from your invitation e-mail."})
	}
	var uid *uuid.UUID
	if p, found := reqctx.PrincipalFrom(c.Request().Context()); found {
		uid = &p.UserID
	}
	out, err := s.InviteInfo(c.Request().Context(), token, uid)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// AcceptCreatorInvite handles POST /me/creator/accept.
func (h *Handler) AcceptCreatorInvite(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	var req struct {
		Token            string `json:"token"`
		AgreementVersion string `json:"agreement_version"`
	}
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := s.Accept(c.Request().Context(), principal(c).UserID, strings.TrimSpace(req.Token), req.AgreementVersion, "")
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// MyCreator handles GET /me/creator.
func (h *Handler) MyCreator(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.Dashboard(c.Request().Context(), principal(c).UserID, c.QueryParam("range"))
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// MyCreatorLinks handles GET /me/creator/links.
func (h *Handler) MyCreatorLinks(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.Links(c.Request().Context(), principal(c).UserID, c.QueryParam("range"))
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// CreateMyCreatorLink handles POST /me/creator/links (201, or 200 for an existing link).
func (h *Handler) CreateMyCreatorLink(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	var req service.CreatorPostInput
	if err := bind(c, &req); err != nil {
		return err
	}
	row, isNew, err := s.CreatePostLink(c.Request().Context(), principal(c).UserID, req)
	if err != nil {
		return err
	}
	noStore(c)
	if isNew {
		return created(c, row)
	}
	return ok(c, row)
}

// MyCreatorLedger handles GET /me/creator/ledger.
func (h *Handler) MyCreatorLedger(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	limit, err := limitParam(c, 25, 50)
	if err != nil {
		return err
	}
	out, err := s.PortalLedger(c.Request().Context(), principal(c).UserID, c.QueryParam("type"), c.QueryParam("cursor"), limit)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

// AdminCreators handles GET /admin/creators.
func (h *Handler) AdminCreators(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	limit, err := limitParam(c, 50, 100)
	if err != nil {
		return err
	}
	founding, err := optionalBool(c, "founding")
	if err != nil {
		return err
	}
	out, err := s.List(c.Request().Context(), service.CreatorListInput{Query: c.QueryParam("q"), Status: c.QueryParam("status"),
		Platform: c.QueryParam("platform"), Founding: founding, Limit: limit}, c.QueryParam("cursor"))
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminCreatorSummary handles GET /admin/creators/summary.
func (h *Handler) AdminCreatorSummary(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.Summary(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminCreatorCodeCheck handles GET /admin/creators/code-check.
func (h *Handler) AdminCreatorCodeCheck(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	except, err := optionalUUID(c, "exclude_creator_id")
	if err != nil {
		return err
	}
	out, err := s.CheckCode(c.Request().Context(), c.QueryParam("code"), except)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminCreatorSuggest handles GET /admin/creators/suggest.
func (h *Handler) AdminCreatorSuggest(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.Suggest(c.Request().Context(), c.QueryParam("name"), c.QueryParam("handle"))
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminInviteCreator handles POST /admin/creators.
func (h *Handler) AdminInviteCreator(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	var req service.CreatorInvite
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := s.Invite(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return created(c, out)
}

// creatorAction runs fn with the :id of the route.
func (h *Handler) creatorAction(c echo.Context, fn func(s *service.CreatorService, id uuid.UUID) (any, error)) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := fn(s, id)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminCreator handles GET /admin/creators/:id.
func (h *Handler) AdminCreator(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) { return s.Detail(c.Request().Context(), id) })
}

// AdminCreatorReport handles GET /admin/creators/:id/report.
func (h *Handler) AdminCreatorReport(c echo.Context) error {
	r, err := h.reportRange(c)
	if err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.Report(c.Request().Context(), id, r, c.QueryParam("interval"))
	})
}

// AdminCreatorLedger handles GET /admin/creators/:id/ledger.
func (h *Handler) AdminCreatorLedger(c echo.Context) error {
	limit, err := limitParam(c, 50, 100)
	if err != nil {
		return err
	}
	from, err := optionalTime(c, "from")
	if err != nil {
		return err
	}
	to, err := optionalTime(c, "to")
	if err != nil {
		return err
	}
	q := service.CreatorLedgerQuery{Type: c.QueryParam("type"), Status: c.QueryParam("status"), From: from, To: to, Limit: limit}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.Ledger(c.Request().Context(), id, q, c.QueryParam("cursor"))
	})
}

// AdminAdjustCreator handles POST /admin/creators/:id/adjustments (201).
func (h *Handler) AdminAdjustCreator(c echo.Context) error {
	var req service.CreatorAdjustmentInput
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := s.Adjust(c.Request().Context(), id, req)
	if err != nil {
		return err
	}
	return created(c, out)
}

// AdminCreatorTerms handles POST /admin/creators/:id/terms.
func (h *Handler) AdminCreatorTerms(c echo.Context) error {
	var req service.CreatorTermsInput
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.ChangeTerms(c.Request().Context(), id, req)
	})
}

// AdminCreatorCustomers handles GET /admin/creators/:id/customers.
func (h *Handler) AdminCreatorCustomers(c echo.Context) error {
	limit, err := limitParam(c, 50, 100)
	if err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.Customers(c.Request().Context(), id, c.QueryParam("cursor"), limit)
	})
}

// AdminCreatorContent handles GET /admin/creators/:id/content.
func (h *Handler) AdminCreatorContent(c echo.Context) error {
	from, err := optionalTime(c, "from")
	if err != nil {
		return err
	}
	to, err := optionalTime(c, "to")
	if err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		items, err := s.Content(c.Request().Context(), id, from, to)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	})
}

type creatorReasonRequest struct {
	Reason  string `json:"reason"`
	Confirm string `json:"confirm"`
}

// AdminPauseCreator, AdminResumeCreator and AdminEndCreator change a creator's status.
func (h *Handler) AdminPauseCreator(c echo.Context) error {
	var req creatorReasonRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.Pause(c.Request().Context(), id, req.Reason)
	})
}

// AdminResumeCreator resumes a paused creator.
func (h *Handler) AdminResumeCreator(c echo.Context) error {
	var req creatorReasonRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.Resume(c.Request().Context(), id, req.Reason)
	})
}

// AdminEndCreator ends a creator's partnership.
func (h *Handler) AdminEndCreator(c echo.Context) error {
	var req creatorReasonRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.End(c.Request().Context(), id, req.Reason, req.Confirm)
	})
}

// AdminRegenerateCreatorCode handles POST /admin/creators/:id/regenerate-code.
func (h *Handler) AdminRegenerateCreatorCode(c echo.Context) error {
	var req struct {
		Code string `json:"code"`
	}
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.RegenerateCode(c.Request().Context(), id, req.Code)
	})
}

// AdminDeactivateCreatorCode handles POST /admin/creator-codes/:id/deactivate.
func (h *Handler) AdminDeactivateCreatorCode(c echo.Context) error {
	var req creatorReasonRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.DeactivateCode(c.Request().Context(), id, req.Reason)
	})
}

// AdminResendCreatorInvite handles POST /admin/creators/:id/resend-invite.
func (h *Handler) AdminResendCreatorInvite(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.ResendInvite(c.Request().Context(), id)
	})
}

// AdminCreatorFlags handles GET /admin/creators/:id/flags.
func (h *Handler) AdminCreatorFlags(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		items, err := s.Flags(c.Request().Context(), id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	})
}

// AdminOpenCreatorFlag handles POST /admin/creators/:id/flags (a manual hold).
func (h *Handler) AdminOpenCreatorFlag(c echo.Context) error {
	var req struct {
		Note string `json:"note"`
	}
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := s.ManualFlag(c.Request().Context(), id, req.Note)
	if err != nil {
		return err
	}
	return created(c, out)
}

// AdminCreatorFlagsAll handles GET /admin/creator-flags.
func (h *Handler) AdminCreatorFlagsAll(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	items, err := s.AllFlags(c.Request().Context(), c.QueryParam("status"))
	if err != nil {
		return err
	}
	return ok(c, map[string]any{"items": items})
}

// AdminResolveCreatorFlag handles POST /admin/creator-flags/:id/resolve.
func (h *Handler) AdminResolveCreatorFlag(c echo.Context) error {
	var req service.CreatorFlagResolution
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.ResolveFlag(c.Request().Context(), id, req)
	})
}

// AdminCreatorMilestoneSets handles GET /admin/creator-milestone-sets.
func (h *Handler) AdminCreatorMilestoneSets(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	items, err := s.MilestoneSets(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, map[string]any{"items": items})
}

// AdminCreateCreatorMilestoneSet handles POST /admin/creator-milestone-sets.
func (h *Handler) AdminCreateCreatorMilestoneSet(c echo.Context) error {
	var req service.MilestoneSetInput
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.SaveMilestoneSet(c.Request().Context(), nil, req)
	if err != nil {
		return err
	}
	return created(c, out)
}

// AdminUpdateCreatorMilestoneSet handles PUT /admin/creator-milestone-sets/:id.
func (h *Handler) AdminUpdateCreatorMilestoneSet(c echo.Context) error {
	var req service.MilestoneSetInput
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.SaveMilestoneSet(c.Request().Context(), &id, req)
	})
}

// AdminDeleteCreatorMilestoneSet handles DELETE /admin/creator-milestone-sets/:id.
func (h *Handler) AdminDeleteCreatorMilestoneSet(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	if err := s.DeleteMilestoneSet(c.Request().Context(), id); err != nil {
		return err
	}
	return noContent(c)
}

// AdminCreatorSettings handles GET /admin/creators/settings.
func (h *Handler) AdminCreatorSettings(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.Settings(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminUpdateCreatorSettings handles PUT /admin/creators/settings.
func (h *Handler) AdminUpdateCreatorSettings(c echo.Context) error {
	var req service.CreatorProgramInput
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.UpdateSettings(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return ok(c, out)
}
