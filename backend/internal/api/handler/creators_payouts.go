package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/bankdetails"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// Creator program phase 2: payouts, payout accounts, tax forms and partner
// reading bookings (docs/creator-program.md §4, §5).

// ---------------------------------------------------------------------------
// Portal
// ---------------------------------------------------------------------------

// MyCreatorPayouts handles GET /me/creator/payouts.
func (h *Handler) MyCreatorPayouts(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.MyPayouts(c.Request().Context(), principal(c).UserID)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// MyPayoutAccount handles GET /me/creator/payout-account (null when none).
func (h *Handler) MyPayoutAccount(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.MyPayoutAccount(c.Request().Context(), principal(c).UserID)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// SaveMyPayoutAccount handles PUT /me/creator/payout-account.
func (h *Handler) SaveMyPayoutAccount(c echo.Context) error {
	var req bankdetails.Input
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.SavePayoutAccount(c.Request().Context(), principal(c).UserID, req)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// UploadMyTaxForm handles POST /me/creator/tax-form (multipart file, kind).
func (h *Handler) UploadMyTaxForm(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	data, values, err := readMultipart(c, "file", service.TaxFormMaxBytes, fileUpload)
	if err != nil {
		return err
	}
	tax, err := s.UploadTaxForm(c.Request().Context(), principal(c).UserID, values["kind"], data)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, map[string]any{"tax": tax})
}

// MyBookingOptions handles GET /me/creator/booking-options (?psychic_id= narrows the slots to one advisor).
func (h *Handler) MyBookingOptions(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	psychic, err := optionalUUID(c, "psychic_id")
	if err != nil {
		return err
	}
	out, err := s.BookingOptions(c.Request().Context(), principal(c).UserID, psychic)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// CreateMyBooking handles POST /me/creator/bookings.
func (h *Handler) CreateMyBooking(c echo.Context) error {
	var req service.BookingInput
	if err := bind(c, &req); err != nil {
		return err
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.CreateBooking(c.Request().Context(), principal(c).UserID, req)
	if err != nil {
		return err
	}
	noStore(c)
	return created(c, out)
}

// MyBookings handles GET /me/creator/bookings.
func (h *Handler) MyBookings(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	items, err := s.MyBookings(c.Request().Context(), principal(c).UserID)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, map[string]any{"items": items})
}

// CancelMyBooking handles POST /me/creator/bookings/:id/cancel.
func (h *Handler) CancelMyBooking(c echo.Context) error {
	var req struct {
		Reason string `json:"reason"`
	}
	if c.Request().ContentLength != 0 {
		if err := bind(c, &req); err != nil {
			return err
		}
	}
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := s.CancelBooking(c.Request().Context(), principal(c).UserID, id, req.Reason)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// StartMyBooking handles POST /me/creator/bookings/:id/start.
func (h *Handler) StartMyBooking(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	sessionID, err := s.StartBooking(c.Request().Context(), principal(c).UserID, id)
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, map[string]any{"session_id": sessionID})
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

// AdminCreatorPayouts handles GET /admin/creators/:id/payouts.
func (h *Handler) AdminCreatorPayouts(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.CreatorPayouts(c.Request().Context(), id, c.QueryParam("cursor"))
	})
}

// AdminPayCreatorNow handles POST /admin/creators/:id/payouts.
func (h *Handler) AdminPayCreatorNow(c echo.Context) error {
	var req struct {
		IdempotencyKey string `json:"idempotency_key"`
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
	out, err := s.PayNow(c.Request().Context(), id, req.IdempotencyKey)
	if err != nil {
		return err
	}
	return created(c, out)
}

// AdminCreatorPayoutsAll handles GET /admin/creator-payouts.
func (h *Handler) AdminCreatorPayoutsAll(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	out, err := s.AllPayouts(c.Request().Context(), c.QueryParam("status"), c.QueryParam("cursor"))
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminMarkCreatorPayoutPaid handles POST /admin/creator-payouts/:id/mark-paid.
func (h *Handler) AdminMarkCreatorPayoutPaid(c echo.Context) error {
	var req service.MarkPaidInput
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.MarkPayoutPaid(c.Request().Context(), id, req)
	})
}

// AdminCancelCreatorPayout handles POST /admin/creator-payouts/:id/cancel.
func (h *Handler) AdminCancelCreatorPayout(c echo.Context) error {
	var req creatorReasonRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.CancelPayout(c.Request().Context(), id, req.Reason)
	})
}

// AdminRetryCreatorPayout handles POST /admin/creator-payouts/:id/retry.
func (h *Handler) AdminRetryCreatorPayout(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.RetryPayout(c.Request().Context(), id)
	})
}

// AdminCreatorTaxReminder handles POST /admin/creators/:id/tax-reminder.
func (h *Handler) AdminCreatorTaxReminder(c echo.Context) error {
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.RemindTax(c.Request().Context(), id)
	})
}

// AdminCreatorTaxFormFile handles GET /admin/creators/:id/tax-forms/:formId/file.
func (h *Handler) AdminCreatorTaxFormFile(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	formID, err := uuidParam(c, "formId")
	if err != nil {
		return err
	}
	file, err := s.TaxFormFileForAdmin(c.Request().Context(), id, formID, c.QueryParam("reason"))
	if err != nil {
		return err
	}
	hd := c.Response().Header()
	hd.Set("Cache-Control", "private, no-store")
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Content-Disposition", "attachment; filename="+strconv.Quote(file.Filename))
	return c.Blob(http.StatusOK, file.ContentType, file.Data)
}

// AdminReviewCreatorTaxForm handles POST /admin/creators/:id/tax-forms/:formId/review.
func (h *Handler) AdminReviewCreatorTaxForm(c echo.Context) error {
	var req service.TaxReview
	if err := bind(c, &req); err != nil {
		return err
	}
	formID, err := uuidParam(c, "formId")
	if err != nil {
		return apperror.NotFound("Tax form")
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.ReviewTaxForm(c.Request().Context(), id, formID, req)
	})
}

// AdminSetCreatorTaxStatus handles PUT /admin/creators/:id/tax-status.
func (h *Handler) AdminSetCreatorTaxStatus(c echo.Context) error {
	var req service.TaxStatusInput
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.SetTaxStatus(c.Request().Context(), id, req)
	})
}

// AdminCreatorPayoutAccount handles GET /admin/creators/:id/payout-account.
func (h *Handler) AdminCreatorPayoutAccount(c echo.Context) error {
	s, err := h.creators()
	if err != nil {
		return err
	}
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := s.PayoutAccountForAdmin(c.Request().Context(), id, c.QueryParam("reason"))
	if err != nil {
		return err
	}
	noStore(c)
	return ok(c, out)
}

// AdminLinkCreatorRecipient handles PUT /admin/creators/:id/payout-account/provider.
func (h *Handler) AdminLinkCreatorRecipient(c echo.Context) error {
	var req struct {
		ProviderRecipientID string `json:"provider_recipient_id"`
	}
	if err := bind(c, &req); err != nil {
		return err
	}
	return h.creatorAction(c, func(s *service.CreatorService, id uuid.UUID) (any, error) {
		return s.LinkProviderRecipient(c.Request().Context(), id, req.ProviderRecipientID)
	})
}
