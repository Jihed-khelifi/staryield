package handler

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

// setAdminCookie writes the admin console session cookie: HttpOnly, Secure
// in production (__Host- prefix, host-only), SameSite=Strict.
func (h *Handler) setAdminCookie(c echo.Context, token string, expires time.Time) {
	c.SetCookie(h.cookie(h.cookies.Names.Admin, token, "/", time.Until(expires), true, http.SameSiteStrictMode))
}

func (h *Handler) clearAdminCookie(c echo.Context) {
	c.SetCookie(h.cookie(h.cookies.Names.Admin, "", "/", 0, true, http.SameSiteStrictMode))
}

func (h *Handler) adminSessionResponse(c echo.Context, issued *service.IssuedAdminSession) error {
	h.setAdminCookie(c, issued.Token, issued.Expires)
	issued.View.CSRFToken = h.rotateCSRF(c)
	return ok(c, issued.View)
}

type adminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AdminLogin verifies an administrator's password and returns a second
// factor challenge.
func (h *Handler) AdminLogin(c echo.Context) error {
	var req adminLoginRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return err
	}
	return ok(c, out)
}

type challengeRequest struct {
	Challenge    string `json:"challenge"`
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

// AdminEnroll starts authenticator enrolment.
func (h *Handler) AdminEnroll(c echo.Context) error {
	var req challengeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.StartEnrollment(c.Request().Context(), req.Challenge)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminEnrollConfirm finishes enrolment and signs in.
func (h *Handler) AdminEnrollConfirm(c echo.Context) error {
	var req challengeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	issued, err := h.svc.AdminAuth.ConfirmEnrollment(c.Request().Context(), req.Challenge, req.Code)
	if err != nil {
		return err
	}
	return h.adminSessionResponse(c, issued)
}

// AdminVerify completes sign-in with a TOTP or recovery code.
func (h *Handler) AdminVerify(c echo.Context) error {
	var req challengeRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	issued, err := h.svc.AdminAuth.Verify(c.Request().Context(), req.Challenge, req.Code, req.RecoveryCode)
	if err != nil {
		return err
	}
	return h.adminSessionResponse(c, issued)
}

// AdminSessionInfo returns the current admin session.
func (h *Handler) AdminSessionInfo(c echo.Context) error {
	out, err := h.svc.AdminAuth.Session(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminStepUp re-verifies the second factor (TOTP code or passkey) for
// sensitive actions.
func (h *Handler) AdminStepUp(c echo.Context) error {
	var req service.StepUpInput
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.StepUp(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminStepUpPasskeyOptions starts a passkey step-up.
func (h *Handler) AdminStepUpPasskeyOptions(c echo.Context) error {
	out, err := h.svc.AdminAuth.StepUpPasskeyOptions(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminVerifyPasskey completes sign-in with a passkey assertion.
func (h *Handler) AdminVerifyPasskey(c echo.Context) error {
	var req service.PasskeyAssertion
	if err := bind(c, &req); err != nil {
		return err
	}
	issued, err := h.svc.AdminAuth.VerifyPasskey(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return h.adminSessionResponse(c, issued)
}

type challengeIDRequest struct {
	ChallengeID string `json:"challenge_id"`
}

// AdminEnrollPasskeyOptions starts first-sign-in enrolment with a passkey.
func (h *Handler) AdminEnrollPasskeyOptions(c echo.Context) error {
	var req challengeIDRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.EnrollPasskeyOptions(c.Request().Context(), req.ChallengeID)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminEnrollPasskey finishes enrolment with a passkey and signs in.
func (h *Handler) AdminEnrollPasskey(c echo.Context) error {
	var req service.PasskeyRegistration
	if err := bind(c, &req); err != nil {
		return err
	}
	issued, err := h.svc.AdminAuth.ConfirmPasskeyEnrollment(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return h.adminSessionResponse(c, issued)
}

// AdminLogout ends the admin session.
func (h *Handler) AdminLogout(c echo.Context) error {
	err := h.svc.AdminAuth.Logout(c.Request().Context(), refreshCookie(c, h.cookies.Names.Admin))
	h.clearAdminCookie(c)
	if err != nil {
		return err
	}
	return noContent(c)
}

// AdminAuthSessions lists the admin's active console sessions.
func (h *Handler) AdminAuthSessions(c echo.Context) error {
	out, err := h.svc.AdminAuth.Sessions(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, map[string]any{"items": orEmpty(out)})
}

// AdminRevokeAuthSession ends one of the admin's console sessions.
func (h *Handler) AdminRevokeAuthSession(c echo.Context) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.svc.AdminAuth.RevokeSession(c.Request().Context(), id); err != nil {
		return err
	}
	return noContent(c)
}

// AdminRecoveryCodes regenerates recovery codes.
func (h *Handler) AdminRecoveryCodes(c echo.Context) error {
	codes, err := h.svc.AdminAuth.RegenerateRecoveryCodes(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, map[string]any{"recovery_codes": codes})
}

// AdminPasskeys lists the admin's passkeys and second-factor method.
func (h *Handler) AdminPasskeys(c echo.Context) error {
	out, err := h.svc.AdminAuth.Passkeys(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminPasskeyOptions starts adding a passkey.
func (h *Handler) AdminPasskeyOptions(c echo.Context) error {
	out, err := h.svc.AdminAuth.PasskeyRegistrationOptions(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminAddPasskey completes adding a passkey.
func (h *Handler) AdminAddPasskey(c echo.Context) error {
	var req service.PasskeyRegistration
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.RegisterPasskey(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return created(c, out)
}

type renamePasskeyRequest struct {
	Name string `json:"name"`
}

// AdminRenamePasskey relabels a passkey.
func (h *Handler) AdminRenamePasskey(c echo.Context) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	var req renamePasskeyRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.RenamePasskey(c.Request().Context(), id, req.Name)
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminDeletePasskey removes a passkey.
func (h *Handler) AdminDeletePasskey(c echo.Context) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.svc.AdminAuth.DeletePasskey(c.Request().Context(), id); err != nil {
		return err
	}
	return noContent(c)
}

// AdminTOTPSetup creates a pending authenticator secret for switching the
// second-factor method back to the authenticator app.
func (h *Handler) AdminTOTPSetup(c echo.Context) error {
	out, err := h.svc.AdminAuth.StartTOTPSetup(c.Request().Context())
	if err != nil {
		return err
	}
	return ok(c, out)
}

// AdminSetMFAMethod switches between the authenticator app and passkeys.
func (h *Handler) AdminSetMFAMethod(c echo.Context) error {
	var req service.MFAMethodInput
	if err := bind(c, &req); err != nil {
		return err
	}
	out, err := h.svc.AdminAuth.SetMFAMethod(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return ok(c, out)
}
