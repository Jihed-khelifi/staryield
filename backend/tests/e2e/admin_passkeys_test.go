package e2e

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
)

const passkeyRPID = "localhost" // host of the harness admin origin

// ceremony is the challenge and options of an options endpoint.
type ceremony struct {
	ChallengeID string          `json:"challenge_id"`
	Options     json.RawMessage `json:"options"`
}

// addPasskey registers the authenticator through the Security page flow.
func addPasskey(t *testing.T, c *client, auth *softAuthenticator, name string) service.PasskeyView {
	t.Helper()
	var cer ceremony
	c.must(http.StatusOK, http.MethodPost, "/api/v1/admin/me/passkeys/options", nil, &cer)
	var v service.PasskeyView
	c.must(http.StatusCreated, http.MethodPost, "/api/v1/admin/me/passkeys",
		map[string]any{"challenge_id": cer.ChallengeID, "name": name, "credential": auth.register(cer.Options)}, &v)
	return v
}

// loginChallenge posts the password step of the console sign-in.
func loginChallenge(t *testing.T, c *client, email string) service.LoginChallenge {
	t.Helper()
	var ch service.LoginChallenge
	c.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/login", map[string]any{"email": email, "password": strongPassword}, &ch)
	return ch
}

func passkeyVerify(c *client, ch service.LoginChallenge, credential json.RawMessage) response {
	return c.call(http.MethodPost, "/api/v1/admin/auth/passkey/verify", map[string]any{"challenge_id": ch.ChallengeID, "credential": credential})
}

func auditCount(e *env, action string) int64 {
	var n int64
	e.app.DB.Raw("SELECT count(*) FROM audit_logs WHERE action = ?", action).Scan(&n)
	return n
}

func TestAdminPasskeyLifecycle(t *testing.T) {
	e := newEnv(t)
	adminID, email := e.insertAdmin()
	admin := e.enrollAdmin(adminID, email, strongPassword)
	target := e.registerClient()
	auth := newSoftAuthenticator(t, passkeyRPID, adminOrigin)

	// Adding a passkey is a sensitive action: it needs a fresh step-up.
	e.clock.Advance(11 * time.Minute)
	if r := admin.call(http.MethodPost, "/api/v1/admin/me/passkeys/options", nil); r.errCode(t) != "step_up_required" {
		t.Fatalf("options without step-up: %d %s", r.status, r.body)
	}
	admin.stepUp()

	// Switching to passkeys needs a registered passkey.
	if r := admin.call(http.MethodPut, "/api/v1/admin/me/mfa-method", map[string]any{"method": "passkey"}); r.status != http.StatusConflict {
		t.Fatalf("switch without passkey: %d %s", r.status, r.body)
	}
	pk := addPasskey(t, admin, auth, "  MacBook  ")
	if pk.Name != "MacBook" || pk.LastUsedAt != nil || len(pk.Transports) != 1 {
		t.Fatalf("passkey view: %+v", pk)
	}
	var list service.PasskeyList
	r := admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/me/passkeys", nil, &list)
	if list.Method != "totp" || len(list.Items) != 1 || strings.Contains(string(r.body), b64.EncodeToString(auth.credID)) {
		t.Fatalf("list must not leak credential material: %s", r.body)
	}

	// Name validation maps to the field; registering the same authenticator
	// twice is refused.
	if r := admin.call(http.MethodPatch, "/api/v1/admin/me/passkeys/"+pk.ID.String(), map[string]any{"name": "  "}); r.errCode(t) != "validation_failed" || !strings.Contains(string(r.body), `"name"`) {
		t.Fatalf("empty name: %s", r.body)
	}
	if r := admin.call(http.MethodPatch, "/api/v1/admin/me/passkeys/"+pk.ID.String(), map[string]any{"name": strings.Repeat("x", 61)}); r.errCode(t) != "validation_failed" {
		t.Fatalf("long name: %s", r.body)
	}
	admin.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/me/passkeys/"+pk.ID.String(), map[string]any{"name": "Work laptop"}, &pk)
	if pk.Name != "Work laptop" {
		t.Fatalf("rename: %+v", pk)
	}
	var again ceremony
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/me/passkeys/options", nil, &again)
	if !strings.Contains(string(again.Options), b64.EncodeToString(auth.credID)) {
		t.Fatalf("existing credential must be excluded: %s", again.Options)
	}
	if r := admin.call(http.MethodPost, "/api/v1/admin/me/passkeys", map[string]any{"challenge_id": again.ChallengeID, "name": "Dup", "credential": auth.register(again.Options)}); r.status != http.StatusConflict {
		t.Fatalf("duplicate credential: %d %s", r.status, r.body)
	}
	// A challenge answers one attempt only.
	if r := admin.call(http.MethodPost, "/api/v1/admin/me/passkeys", map[string]any{"challenge_id": again.ChallengeID, "name": "Dup", "credential": auth.register(again.Options)}); r.status != http.StatusBadRequest {
		t.Fatalf("reused registration challenge: %d %s", r.status, r.body)
	}
	// A registration without user verification is refused.
	noUV := newSoftAuthenticator(t, passkeyRPID, adminOrigin)
	noUV.uv = false
	var cer ceremony
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/me/passkeys/options", nil, &cer)
	if r := admin.call(http.MethodPost, "/api/v1/admin/me/passkeys", map[string]any{"challenge_id": cer.ChallengeID, "name": "Weak", "credential": noUV.register(cer.Options)}); r.status != http.StatusBadRequest {
		t.Fatalf("passkey without UV: %d %s", r.status, r.body)
	}

	// Recovery codes work for both methods.
	var codes struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}
	admin.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/recovery-codes", nil, &codes)

	// Switch to passkeys: the TOTP secret is gone.
	var sess service.AdminSessionView
	admin.must(http.StatusOK, http.MethodPut, "/api/v1/admin/me/mfa-method", map[string]any{"method": "passkey"}, &sess)
	if sess.MFAMethod != "passkey" {
		t.Fatalf("method: %+v", sess)
	}
	var secret *string
	e.app.DB.Raw("SELECT NULLIF(secret_enc, '') FROM admin_mfa WHERE user_id = ?", adminID).Scan(&secret)
	if secret != nil {
		t.Fatal("the TOTP secret must be removed when switching to passkeys")
	}

	// Sign-in: password, then the passkey; the authenticator app no longer works.
	c2 := e.adminClient()
	ch := loginChallenge(t, c2, email)
	if ch.Status != service.StatusPasskeyRequired || ch.ChallengeID == "" || ch.Challenge != "" || len(ch.Options.AllowedCredentials) != 1 {
		t.Fatalf("passkey challenge: %+v", ch)
	}
	e.clock.Advance(security.TOTPPeriod)
	if r := c2.call(http.MethodPost, "/api/v1/admin/auth/verify", map[string]any{"challenge": ch.ChallengeID, "code": totpNow(e, admin.totp)}); r.errCode(t) != "invalid_code" {
		t.Fatalf("TOTP after switching: %d %s", r.status, r.body)
	}
	other := newSoftAuthenticator(t, passkeyRPID, adminOrigin)
	other.credID = auth.credID // same id, different key: the signature must not verify
	other.handle = auth.handle
	r = passkeyVerify(c2, ch, other.assert(mustJSON(t, ch.Options)))
	if r.status != http.StatusUnauthorized || r.errCode(t) != "invalid_passkey" {
		t.Fatalf("forged assertion: %d %s", r.status, r.body)
	}
	r = passkeyVerify(c2, ch, auth.assert(mustJSON(t, ch.Options)))
	if r.status != http.StatusOK {
		t.Fatalf("passkey sign-in: %d %s", r.status, r.body)
	}
	r.decode(t, &sess)
	if sess.MFAMethod != "passkey" || sess.CSRFToken == "" || sess.IdleTimeoutSeconds != 4*3600 {
		t.Fatalf("session: %+v", sess)
	}
	c2.must(http.StatusOK, http.MethodGet, "/api/v1/admin/users", nil, nil)
	if r := passkeyVerify(c2, ch, auth.assert(mustJSON(t, ch.Options))); r.status != http.StatusBadRequest || r.errCode(t) != "invalid_token" {
		t.Fatalf("reused sign-in challenge: %d %s", r.status, r.body)
	}
	// An assertion for another origin or without UV is refused.
	c3 := e.adminClient()
	ch3 := loginChallenge(t, c3, email)
	auth.uv = false
	if r := passkeyVerify(c3, ch3, auth.assert(mustJSON(t, ch3.Options))); r.errCode(t) != "invalid_passkey" {
		t.Fatalf("assertion without UV: %d %s", r.status, r.body)
	}
	auth.uv = true
	// Recovery code through the same challenge.
	c3.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/verify", map[string]any{"challenge": ch3.ChallengeID, "recovery_code": codes.RecoveryCodes[0]}, &sess)
	if sess.RecoveryCodesLeft != 9 || sess.MFAMethod != "passkey" {
		t.Fatalf("recovery sign-in: %+v", sess)
	}

	// Step-up with a passkey: one touch. A TOTP code is refused, and a
	// challenge is bound to the admin that asked for it.
	e.clock.Advance(11 * time.Minute)
	ban := map[string]any{"status": "banned", "status_reason": "Abuse"}
	if r := c2.call(http.MethodPatch, "/api/v1/admin/users/"+target.user.ID.String(), ban); r.errCode(t) != "step_up_required" {
		t.Fatalf("ban without step-up: %s", r.body)
	}
	if r := c2.call(http.MethodPost, "/api/v1/admin/auth/step-up", map[string]any{"code": totpNow(e, admin.totp)}); r.errCode(t) != "invalid_code" {
		t.Fatalf("TOTP step-up after switching: %s", r.body)
	}
	if r := c2.call(http.MethodPost, "/api/v1/admin/auth/step-up", map[string]any{"code": "123456", "passkey": map[string]any{"challenge_id": "x", "credential": map[string]any{}}}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("both factors: %d %s", r.status, r.body)
	}
	var su ceremony
	c2.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/step-up/passkey/options", nil, &su)
	intruder := e.createAdmin()
	if r := intruder.call(http.MethodPost, "/api/v1/admin/auth/step-up", map[string]any{"passkey": map[string]any{"challenge_id": su.ChallengeID, "credential": auth.assert(su.Options)}}); r.status != http.StatusBadRequest {
		t.Fatalf("another admin's step-up challenge: %d %s", r.status, r.body)
	}
	c2.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/step-up", map[string]any{"passkey": map[string]any{"challenge_id": su.ChallengeID, "credential": auth.assert(su.Options)}}, &sess)
	if sess.MFAMethod != "passkey" {
		t.Fatalf("step-up view: %+v", sess)
	}
	c2.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/users/"+target.user.ID.String(), ban, nil)
	if r := c2.call(http.MethodPost, "/api/v1/admin/auth/step-up", map[string]any{"passkey": map[string]any{"challenge_id": su.ChallengeID, "credential": auth.assert(su.Options)}}); r.status != http.StatusBadRequest {
		t.Fatalf("reused step-up challenge: %d %s", r.status, r.body)
	}

	// The only passkey cannot be removed while passkeys are the method.
	if r := c2.call(http.MethodDelete, "/api/v1/admin/me/passkeys/"+pk.ID.String(), nil); r.status != http.StatusConflict || r.errCode(t) != "invalid_state" {
		t.Fatalf("remove last passkey: %d %s", r.status, r.body)
	}
	second := newSoftAuthenticator(t, passkeyRPID, adminOrigin)
	second.backupEligible, second.backupState = true, true
	addPasskey(t, c2, second, "Phone")
	c2.must(http.StatusNoContent, http.MethodDelete, "/api/v1/admin/me/passkeys/"+pk.ID.String(), nil, nil)
	c2.must(http.StatusOK, http.MethodGet, "/api/v1/admin/me/passkeys", nil, &list)
	if len(list.Items) != 1 || list.Items[0].Name != "Phone" || !list.Items[0].BackupState {
		t.Fatalf("after removal: %+v", list)
	}

	// A signature counter that goes backwards is a suspected clone.
	for i := 0; i < 2; i++ {
		cx := e.adminClient()
		chx := loginChallenge(t, cx, email)
		if r := passkeyVerify(cx, chx, second.assert(mustJSON(t, chx.Options))); r.status != http.StatusOK {
			t.Fatalf("sign-in %d: %d %s", i, r.status, r.body)
		}
	}
	cx := e.adminClient()
	chx := loginChallenge(t, cx, email)
	if r := passkeyVerify(cx, chx, second.assertWithCounter(mustJSON(t, chx.Options), 1)); r.errCode(t) != "invalid_passkey" {
		t.Fatalf("cloned authenticator: %d %s", r.status, r.body)
	}
	if auditCount(e, "admin.passkey_clone_suspected") != 1 {
		t.Fatal("clone suspicion must be audited")
	}
	var stored int64
	e.app.DB.Raw("SELECT sign_count FROM admin_passkeys WHERE user_id = ?", adminID).Scan(&stored)
	if stored != 2 {
		t.Fatalf("a rejected assertion must not move the counter: %d", stored)
	}

	// Back to the authenticator app: a confirmed enrolment is required.
	var enr service.Enrollment
	c2.must(http.StatusOK, http.MethodPost, "/api/v1/admin/me/totp", nil, &enr)
	if r := c2.call(http.MethodPut, "/api/v1/admin/me/mfa-method", map[string]any{"method": "totp"}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("totp without code: %d %s", r.status, r.body)
	}
	if r := c2.call(http.MethodPut, "/api/v1/admin/me/mfa-method", map[string]any{"method": "totp", "code": "000000"}); r.errCode(t) != "invalid_code" {
		t.Fatalf("totp with a wrong code: %s", r.body)
	}
	c2.must(http.StatusOK, http.MethodPut, "/api/v1/admin/me/mfa-method", map[string]any{"method": "totp", "code": totpNow(e, enr.Secret)}, &sess)
	if sess.MFAMethod != "totp" {
		t.Fatalf("back to totp: %+v", sess)
	}
	c4 := e.adminClient()
	ch4 := loginChallenge(t, c4, email)
	if ch4.Status != service.StatusMFARequired || ch4.Challenge == "" || ch4.Options != nil {
		t.Fatalf("totp challenge: %+v", ch4)
	}
	e.clock.Advance(security.TOTPPeriod)
	c4.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/verify", map[string]any{"challenge": ch4.Challenge, "code": totpNow(e, enr.Secret)}, &sess)
	// Passkeys stay registered but are not accepted while the method is totp.
	c5 := e.adminClient()
	ch5 := loginChallenge(t, c5, email)
	if r := c5.call(http.MethodPost, "/api/v1/admin/auth/passkey/verify", map[string]any{"challenge_id": ch5.Challenge, "credential": second.assert(su.Options)}); r.status < 400 {
		t.Fatalf("passkey while method is totp: %d %s", r.status, r.body)
	}

	for _, action := range []string{"admin.passkey_added", "admin.passkey_renamed", "admin.passkey_removed", "admin.mfa_method_changed", "admin.step_up"} {
		if auditCount(e, action) == 0 {
			t.Errorf("audit missing %s", action)
		}
	}
	var leaked int64
	e.app.DB.Raw("SELECT count(*) FROM audit_logs WHERE action LIKE 'admin.passkey%' AND (metadata::text LIKE ? OR metadata::text LIKE '%public%' OR metadata::text LIKE '%credential_id%')",
		"%"+b64.EncodeToString(auth.credID)+"%").Scan(&leaked)
	if leaked != 0 {
		t.Fatal("audit metadata must not carry credential material")
	}
}

func TestAdminPasskeyFirstSignInAndReset(t *testing.T) {
	e := newEnv(t)
	id, email := e.insertAdmin()
	auth := newSoftAuthenticator(t, passkeyRPID, adminOrigin)

	// First sign-in offers a passkey as well as the authenticator app.
	c := e.adminClient()
	ch := loginChallenge(t, c, email)
	if ch.Status != service.StatusEnrollmentRequired || ch.Challenge == "" {
		t.Fatalf("enrolment challenge: %+v", ch)
	}
	var cer ceremony
	c.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/enroll/passkey/options", map[string]any{"challenge_id": ch.Challenge}, &cer)
	if r := c.call(http.MethodPost, "/api/v1/admin/auth/enroll/passkey", map[string]any{"challenge_id": ch.Challenge, "name": "", "credential": auth.register(cer.Options)}); r.errCode(t) != "validation_failed" {
		t.Fatalf("empty name: %s", r.body)
	}
	if r := c.call(http.MethodPost, "/api/v1/admin/auth/enroll/passkey", map[string]any{"challenge_id": ch.Challenge, "name": "Key", "credential": map[string]any{"id": "x"}}); r.errCode(t) != "invalid_passkey" {
		t.Fatalf("garbage credential: %d %s", r.status, r.body)
	}
	var sess service.AdminSessionView
	c.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/enroll/passkey", map[string]any{"challenge_id": ch.Challenge, "name": "Security key", "credential": auth.register(cer.Options)}, &sess)
	if sess.MFAMethod != "passkey" || len(sess.RecoveryCodes) != 10 || sess.CSRFToken == "" {
		t.Fatalf("enrolment session: %+v", sess)
	}
	var handle int
	e.app.DB.Raw("SELECT octet_length(webauthn_user_handle) FROM admin_mfa WHERE user_id = ?", id).Scan(&handle)
	if handle != 32 {
		t.Fatalf("user handle: %d bytes", handle)
	}
	c.must(http.StatusOK, http.MethodGet, "/api/v1/admin/users", nil, nil)

	// The next sign-in uses the passkey.
	c2 := e.adminClient()
	ch2 := loginChallenge(t, c2, email)
	if ch2.Status != service.StatusPasskeyRequired {
		t.Fatalf("second sign-in: %+v", ch2)
	}
	c2.must(http.StatusOK, http.MethodPost, "/api/v1/admin/auth/passkey/verify", map[string]any{"challenge_id": ch2.ChallengeID, "credential": auth.assert(mustJSON(t, ch2.Options))}, &sess)

	// Another administrator demotes and re-promotes the account: the second
	// factor, method and passkeys are gone and the admin enrols again.
	other := e.createAdmin()
	other.stepUp()
	other.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/users/"+id.String(), map[string]any{"role": "client"}, nil)
	other.must(http.StatusOK, http.MethodPatch, "/api/v1/admin/users/"+id.String(), map[string]any{"role": "admin"}, nil)
	var rows int64
	e.app.DB.Raw("SELECT (SELECT count(*) FROM admin_passkeys WHERE user_id = ?) + (SELECT count(*) FROM admin_mfa WHERE user_id = ?)", id, id).Scan(&rows)
	if rows != 0 {
		t.Fatalf("reset must delete the passkeys and the method: %d rows", rows)
	}
	if r := c2.call(http.MethodGet, "/api/v1/admin/users", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("sessions must end on reset: %d", r.status)
	}
	if ch := loginChallenge(t, e.adminClient(), email); ch.Status != service.StatusEnrollmentRequired {
		t.Fatalf("after reset: %+v", ch)
	}
}

func TestAdminIdleTimeoutIsFourHours(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()
	var sess service.AdminSessionView
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/auth/session", nil, &sess)
	if sess.IdleTimeoutSeconds != 4*3600 || sess.IdleExpiresAt.Sub(e.clock.Now()) > 4*time.Hour || sess.MFAMethod != "totp" {
		t.Fatalf("session policy: %+v", sess)
	}
	// An hour of inactivity does not end the session, and activity slides it.
	e.clock.Advance(time.Hour)
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/users", nil, nil)
	e.clock.Advance(3*time.Hour + 59*time.Minute)
	admin.must(http.StatusOK, http.MethodGet, "/api/v1/admin/users", nil, nil)
	// Four hours without activity end it.
	e.clock.Advance(4 * time.Hour)
	if r := admin.call(http.MethodGet, "/api/v1/admin/users", nil); r.status != http.StatusUnauthorized || r.errCode(t) != "session_expired" {
		t.Fatalf("idle session: %d %s", r.status, r.body)
	}
	// The absolute lifetime (8 h) still applies to an active session.
	active := e.createAdmin()
	for i := 0; i < 3; i++ {
		e.clock.Advance(3 * time.Hour)
		if i < 2 {
			active.must(http.StatusOK, http.MethodGet, "/api/v1/admin/users", nil, nil)
		}
	}
	if r := active.call(http.MethodGet, "/api/v1/admin/users", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("absolute lifetime: %d %s", r.status, r.body)
	}
}
