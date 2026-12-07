package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// CodeInvalidPasskey is returned when a passkey assertion does not verify.
const CodeInvalidPasskey apperror.Code = "invalid_passkey"

func invalidPasskey(attemptsLeft int) *apperror.Error {
	e := apperror.New(CodeInvalidPasskey, http.StatusUnauthorized, "We could not verify your passkey. Try again or use a recovery code.")
	if attemptsLeft >= 0 {
		e = e.WithDetails(map[string]any{"attempts_left": attemptsLeft})
	}
	return e
}

const (
	challengeStepUp   = "stepup"
	challengeRegister = "register"
	// maxPasskeys caps the credentials one administrator can register.
	maxPasskeys     = 10
	maxPasskeyName  = 60
	userHandleBytes = 32
)

// passkeyCloneError reports a signature counter that went backwards.
type passkeyCloneError struct{ passkeyID uuid.UUID }

func (e *passkeyCloneError) Error() string { return "admin auth: passkey signature counter regressed" }

// Unwrap makes a suspected clone an ordinary failed second factor.
func (e *passkeyCloneError) Unwrap() error { return errInvalidSecondFactor }

// PasskeyView is a registered passkey as the Security page lists it. It
// never carries the credential id or public key.
type PasskeyView struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	CreatedAt      time.Time  `json:"created_at"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	Transports     []string   `json:"transports"`
	BackupEligible bool       `json:"backup_eligible"`
	BackupState    bool       `json:"backup_state"`
}

// PasskeyList is the admin's second-factor method and passkeys.
type PasskeyList struct {
	Method string        `json:"method"`
	Items  []PasskeyView `json:"items"`
}

// PasskeyRequestOptions carries WebAuthn assertion options and the id of the
// challenge to answer them with.
type PasskeyRequestOptions struct {
	ChallengeID string                                     `json:"challenge_id"`
	Options     protocol.PublicKeyCredentialRequestOptions `json:"options"`
}

// PasskeyCreationOptions carries WebAuthn registration options and the id of
// the challenge to answer them with.
type PasskeyCreationOptions struct {
	ChallengeID string                                      `json:"challenge_id"`
	Options     protocol.PublicKeyCredentialCreationOptions `json:"options"`
}

// PasskeyAssertion is a browser's answer to PasskeyRequestOptions.
type PasskeyAssertion struct {
	ChallengeID string          `json:"challenge_id"`
	Credential  json.RawMessage `json:"credential"`
}

// PasskeyRegistration is a browser's answer to PasskeyCreationOptions.
type PasskeyRegistration struct {
	ChallengeID string          `json:"challenge_id"`
	Name        string          `json:"name"`
	Credential  json.RawMessage `json:"credential"`
}

// newWebAuthn configures the relying party: passkeys are bound to the admin
// console origins, user verification is mandatory and no attestation is
// requested (the credential is trusted on first use, like a TOTP secret).
func newWebAuthn(cfg AdminAuthSettings) (*webauthn.WebAuthn, error) {
	return webauthn.New(&webauthn.Config{
		RPID:                  cfg.WebAuthnRPID,
		RPDisplayName:         cfg.WebAuthnRPName,
		RPOrigins:             cfg.WebAuthnOrigins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementPreferred,
			RequireResidentKey: protocol.ResidentKeyNotRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
	})
}

// passkeyParameters are the accepted public key algorithms: ES256 and RS256.
func passkeyParameters() []protocol.CredentialParameter {
	return []protocol.CredentialParameter{
		{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgES256},
		{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgRS256},
	}
}

// adminWebAuthnUser adapts an administrator to webauthn.User. The user
// handle is the random per-admin value stored on admin_mfa, never the id.
type adminWebAuthnUser struct {
	handle      []byte
	name        string
	displayName string
	credentials []webauthn.Credential
}

func newWebAuthnUser(u *domain.User, handle []byte, passkeys []domain.AdminPasskey) *adminWebAuthnUser {
	creds := make([]webauthn.Credential, 0, len(passkeys))
	for i := range passkeys {
		creds = append(creds, passkeyCredential(&passkeys[i]))
	}
	display := u.DisplayName
	if display == "" {
		display = u.Email
	}
	return &adminWebAuthnUser{handle: handle, name: u.Email, displayName: display, credentials: creds}
}

func (a *adminWebAuthnUser) WebAuthnID() []byte                         { return a.handle }
func (a *adminWebAuthnUser) WebAuthnName() string                       { return a.name }
func (a *adminWebAuthnUser) WebAuthnDisplayName() string                { return a.displayName }
func (a *adminWebAuthnUser) WebAuthnCredentials() []webauthn.Credential { return a.credentials }

// passkeyCredential rebuilds the library credential from its stored row.
// Only passkeys that passed user verification are ever stored.
func passkeyCredential(p *domain.AdminPasskey) webauthn.Credential {
	transports := make([]protocol.AuthenticatorTransport, 0, len(p.Transports))
	for _, t := range p.Transports {
		transports = append(transports, protocol.AuthenticatorTransport(t))
	}
	return webauthn.Credential{
		ID: p.CredentialID, PublicKey: p.PublicKey, AttestationFormat: p.AttestationFmt, Transport: transports,
		Flags:         webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: p.BackupEligible, BackupState: p.BackupState},
		Authenticator: webauthn.Authenticator{AAGUID: p.AAGUID, SignCount: clampCounter(p.SignCount)},
	}
}

func clampCounter(n int64) uint32 {
	if n < 0 {
		return 0
	}
	if n > int64(^uint32(0)) {
		return ^uint32(0)
	}
	return uint32(n)
}

// newPasskeyRow stores a freshly registered credential.
func newPasskeyRow(userID uuid.UUID, name string, c *webauthn.Credential, now time.Time) *domain.AdminPasskey {
	transports := make(domain.StringList, 0, len(c.Transport))
	for _, t := range c.Transport {
		transports = append(transports, string(t))
	}
	return &domain.AdminPasskey{ID: domain.NewID(), UserID: userID, CredentialID: c.ID, PublicKey: c.PublicKey,
		SignCount: int64(c.Authenticator.SignCount), AAGUID: c.Authenticator.AAGUID, Transports: transports,
		AttestationFmt: c.AttestationFormat, BackupEligible: c.Flags.BackupEligible, BackupState: c.Flags.BackupState,
		Name: name, CreatedAt: now, UpdatedAt: now}
}

func passkeyView(p *domain.AdminPasskey) PasskeyView {
	transports := []string(p.Transports)
	if transports == nil {
		transports = []string{}
	}
	return PasskeyView{ID: p.ID, Name: p.Name, CreatedAt: p.CreatedAt, LastUsedAt: p.LastUsedAt, Transports: transports,
		BackupEligible: p.BackupEligible, BackupState: p.BackupState}
}

func passkeyViews(rows []domain.AdminPasskey) []PasskeyView {
	out := make([]PasskeyView, 0, len(rows))
	for i := range rows {
		out = append(out, passkeyView(&rows[i]))
	}
	return out
}

// cleanPasskeyName validates the label an admin gives a passkey.
func cleanPasskeyName(raw string) (string, error) {
	name := CleanText(raw)
	switch {
	case name == "":
		return "", apperror.Validation(map[string]string{"name": "Give the passkey a name."})
	case utf8.RuneCountInString(name) > maxPasskeyName:
		return "", apperror.Validation(map[string]string{"name": "The name can be at most 60 characters."})
	}
	return name, nil
}

func newUserHandle() ([]byte, error) {
	h := make([]byte, userHandleBytes)
	if _, err := rand.Read(h); err != nil {
		return nil, err
	}
	return h, nil
}

// --- ceremony storage -------------------------------------------------------

func ceremonyKey(token string) string { return "adm:wa:" + security.HashToken(token) }

// saveCeremony keeps the WebAuthn session data next to its challenge token.
func (s *AdminAuthService) saveCeremony(ctx context.Context, token string, session *webauthn.SessionData) error {
	raw, err := json.Marshal(session)
	if err != nil {
		return apperror.Internal(err)
	}
	if err := s.kv.Set(ctx, ceremonyKey(token), string(raw), s.cfg.ChallengeTTL); err != nil {
		return apperror.Unavailable(err)
	}
	return nil
}

func (s *AdminAuthService) loadCeremony(ctx context.Context, token string) (*webauthn.SessionData, error) {
	raw, ok, err := s.kv.Get(ctx, ceremonyKey(token))
	if err != nil {
		return nil, apperror.Unavailable(err)
	}
	var session webauthn.SessionData
	if !ok || json.Unmarshal([]byte(raw), &session) != nil {
		return nil, apperror.InvalidState("Start the passkey step again.")
	}
	return &session, nil
}

// newChallenge stores a challenge bound to a user and purpose.
func (s *AdminAuthService) newChallenge(ctx context.Context, userID uuid.UUID, purpose string) (string, error) {
	token, err := security.RandomToken(32)
	if err != nil {
		return "", apperror.Internal(err)
	}
	if err := s.kv.Set(ctx, challengeKey(token), userID.String()+"|"+purpose+"|0", s.cfg.ChallengeTTL); err != nil {
		return "", apperror.Unavailable(err)
	}
	return token, nil
}

// beginAssertion stores a fresh passkey assertion for the user under token
// and returns the options the browser needs.
func (s *AdminAuthService) beginAssertion(ctx context.Context, token string, u *domain.User, mfa *domain.AdminMFA) (*protocol.PublicKeyCredentialRequestOptions, error) {
	passkeys, err := s.admins.ListPasskeys(ctx, u.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if mfa.Method != domain.MFAMethodPasskey || len(passkeys) == 0 {
		return nil, apperror.InvalidState("Passkeys are not your sign-in method.")
	}
	assertion, session, err := s.wa.BeginLogin(newWebAuthnUser(u, mfa.WebAuthnUserHandle, passkeys),
		webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if err := s.saveCeremony(ctx, token, session); err != nil {
		return nil, err
	}
	return &assertion.Response, nil
}

// assertPasskey verifies a passkey assertion against the ceremony stored
// under token, inside the caller's transaction (mfa is the locked row). A
// signature counter that went backwards is a suspected clone: the
// transaction rolls back and the caller audits the *passkeyCloneError.
func (s *AdminAuthService) assertPasskey(ctx context.Context, u *domain.User, mfa *domain.AdminMFA, token string,
	credential json.RawMessage, now time.Time) error {
	if mfa.Method != domain.MFAMethodPasskey || len(mfa.WebAuthnUserHandle) == 0 {
		return errInvalidSecondFactor
	}
	session, err := s.loadCeremony(ctx, token)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(credential)
	if err != nil {
		return errInvalidSecondFactor
	}
	passkeys, err := s.admins.ListPasskeys(ctx, u.ID)
	if err != nil {
		return err
	}
	cred, err := s.wa.ValidateLogin(newWebAuthnUser(u, mfa.WebAuthnUserHandle, passkeys), *session, parsed)
	if err != nil {
		return errInvalidSecondFactor
	}
	for i := range passkeys {
		p := &passkeys[i]
		if subtle.ConstantTimeCompare(p.CredentialID, cred.ID) != 1 {
			continue
		}
		if cred.Authenticator.CloneWarning {
			return &passkeyCloneError{passkeyID: p.ID}
		}
		p.SignCount, p.BackupState, p.LastUsedAt = int64(cred.Authenticator.SignCount), cred.Flags.BackupState, &now
		return s.admins.SavePasskeyUsage(ctx, p)
	}
	return errInvalidSecondFactor
}

// noteCloneSuspected audits a regressed counter after the transaction that
// refused it has rolled back.
func (s *AdminAuthService) noteCloneSuspected(ctx context.Context, userID uuid.UUID, err error) {
	var clone *passkeyCloneError
	if errors.As(err, &clone) {
		s.recordAudit(ctx, userID, "admin.passkey_clone_suspected", map[string]any{"passkey_id": clone.passkeyID.String()})
	}
}

// --- sign-in with a passkey -------------------------------------------------

// VerifyPasskey completes sign-in with a passkey assertion.
func (s *AdminAuthService) VerifyPasskey(ctx context.Context, in PasskeyAssertion) (*IssuedAdminSession, error) {
	ch, err := s.loadChallenge(ctx, in.ChallengeID, challengeMFA)
	if err != nil {
		return nil, err
	}
	u, err := s.activeAdmin(ctx, ch.userID)
	if err != nil {
		return nil, err
	}
	var issued *IssuedAdminSession
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		mfa, err := s.admins.GetMFAForUpdate(ctx, u.ID)
		if err != nil {
			return err
		}
		if err := s.assertPasskey(ctx, u, mfa, in.ChallengeID, in.Credential, s.clock.Now()); err != nil {
			return err
		}
		issued, err = s.openSession(ctx, u, mfa)
		return err
	})
	if errors.Is(err, errInvalidSecondFactor) {
		s.noteCloneSuspected(ctx, u.ID, err)
		return nil, s.failChallenge(ctx, in.ChallengeID, ch, invalidPasskey)
	}
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	_ = s.kv.Del(ctx, challengeKey(in.ChallengeID), ceremonyKey(in.ChallengeID))
	s.recordAudit(ctx, u.ID, "admin.logged_in", map[string]any{"method": "passkey"})
	return issued, nil
}

// StepUpPasskeyOptions starts a passkey step-up for the signed-in admin.
func (s *AdminAuthService) StepUpPasskeyOptions(ctx context.Context) (*PasskeyRequestOptions, error) {
	a, ok := AdminFrom(ctx)
	if !ok {
		return nil, apperror.Unauthenticated("")
	}
	mfa, err := s.admins.GetMFA(ctx, a.User.ID)
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	token, err := s.newChallenge(ctx, a.User.ID, challengeStepUp)
	if err != nil {
		return nil, err
	}
	options, err := s.beginAssertion(ctx, token, a.User, mfa)
	if err != nil {
		_ = s.kv.Del(ctx, challengeKey(token))
		return nil, err
	}
	return &PasskeyRequestOptions{ChallengeID: token, Options: *options}, nil
}

// --- registration -----------------------------------------------------------

// ensureUserHandle returns the admin's WebAuthn user handle, creating it on
// first use under the row lock.
func (s *AdminAuthService) ensureUserHandle(ctx context.Context, userID uuid.UUID) ([]byte, error) {
	var handle []byte
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		mfa, err := s.admins.GetMFAForUpdate(ctx, userID)
		if err != nil {
			return err
		}
		if len(mfa.WebAuthnUserHandle) == 0 {
			if mfa.WebAuthnUserHandle, err = newUserHandle(); err != nil {
				return err
			}
			if err := s.admins.SaveMFA(ctx, mfa); err != nil {
				return err
			}
		}
		handle = mfa.WebAuthnUserHandle
		return nil
	})
	return handle, err
}

// beginRegistration builds creation options for user and stores the ceremony
// under token. Credentials the admin already registered are excluded.
func (s *AdminAuthService) beginRegistration(ctx context.Context, token string, u *domain.User, handle []byte, existing []domain.AdminPasskey) (*protocol.PublicKeyCredentialCreationOptions, error) {
	user := newWebAuthnUser(u, handle, existing)
	creation, session, err := s.wa.BeginRegistration(user,
		webauthn.WithCredentialParameters(passkeyParameters()),
		webauthn.WithExclusions(webauthn.Credentials(user.credentials).CredentialDescriptors()),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if err := s.saveCeremony(ctx, token, session); err != nil {
		return nil, err
	}
	return &creation.Response, nil
}

// finishRegistration verifies the browser's attestation against the ceremony
// session. The credential is returned unsaved.
func (s *AdminAuthService) finishRegistration(session *webauthn.SessionData, u *domain.User, existing []domain.AdminPasskey, credential json.RawMessage) (*webauthn.Credential, error) {
	failure := apperror.BadRequest("We could not verify this passkey. Try adding it again.")
	parsed, err := protocol.ParseCredentialCreationResponseBytes(credential)
	if err != nil {
		return nil, failure
	}
	cred, err := s.wa.CreateCredential(newWebAuthnUser(u, session.UserID, existing), *session, parsed)
	if err != nil || !cred.Flags.UserVerified {
		return nil, failure
	}
	return cred, nil
}

// PasskeyRegistrationOptions starts adding a passkey (step-up required).
func (s *AdminAuthService) PasskeyRegistrationOptions(ctx context.Context) (*PasskeyCreationOptions, error) {
	a, ok := AdminFrom(ctx)
	if !ok {
		return nil, apperror.Unauthenticated("")
	}
	existing, err := s.admins.ListPasskeys(ctx, a.User.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if len(existing) >= maxPasskeys {
		return nil, apperror.Conflict(apperror.CodeConflict, "You can register at most 10 passkeys. Remove one first.")
	}
	handle, err := s.ensureUserHandle(ctx, a.User.ID)
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	token, err := s.newChallenge(ctx, a.User.ID, challengeRegister)
	if err != nil {
		return nil, err
	}
	options, err := s.beginRegistration(ctx, token, a.User, handle, existing)
	if err != nil {
		_ = s.kv.Del(ctx, challengeKey(token))
		return nil, err
	}
	return &PasskeyCreationOptions{ChallengeID: token, Options: *options}, nil
}

// storePasskey inserts the credential under the locked MFA row, enforcing the
// per-admin cap and unique credential ids.
func (s *AdminAuthService) storePasskey(ctx context.Context, row *domain.AdminPasskey) error {
	existing, err := s.admins.ListPasskeys(ctx, row.UserID)
	if err != nil {
		return err
	}
	if len(existing) >= maxPasskeys {
		return apperror.Conflict(apperror.CodeConflict, "You can register at most 10 passkeys. Remove one first.")
	}
	if err := s.admins.CreatePasskey(ctx, row); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return apperror.Conflict(apperror.CodeConflict, "This passkey is already registered.")
		}
		return err
	}
	return nil
}

// RegisterPasskey completes adding a passkey (step-up required).
func (s *AdminAuthService) RegisterPasskey(ctx context.Context, in PasskeyRegistration) (*PasskeyView, error) {
	a, ok := AdminFrom(ctx)
	if !ok {
		return nil, apperror.Unauthenticated("")
	}
	name, err := cleanPasskeyName(in.Name)
	if err != nil {
		return nil, err
	}
	ch, err := s.loadChallenge(ctx, in.ChallengeID, challengeRegister)
	if err != nil {
		return nil, err
	}
	if ch.userID != a.User.ID {
		return nil, apperror.InvalidToken("Your sign-in attempt expired. Please sign in again.")
	}
	// A challenge answers one attempt, successful or not.
	_ = s.kv.Del(ctx, challengeKey(in.ChallengeID))
	defer func() { _ = s.kv.Del(ctx, ceremonyKey(in.ChallengeID)) }()
	var row *domain.AdminPasskey
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.admins.GetMFAForUpdate(ctx, a.User.ID); err != nil {
			return err
		}
		existing, err := s.admins.ListPasskeys(ctx, a.User.ID)
		if err != nil {
			return err
		}
		session, err := s.loadCeremony(ctx, in.ChallengeID)
		if err != nil {
			return err
		}
		cred, err := s.finishRegistration(session, a.User, existing, in.Credential)
		if err != nil {
			return err
		}
		row = newPasskeyRow(a.User.ID, name, cred, s.clock.Now())
		return s.storePasskey(ctx, row)
	})
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	s.recordAudit(ctx, a.User.ID, "admin.passkey_added", map[string]any{"passkey_id": row.ID.String(), "name": row.Name,
		"backup_eligible": row.BackupEligible})
	v := passkeyView(row)
	return &v, nil
}

// EnrollPasskeyOptions starts first-sign-in enrolment with a passkey.
func (s *AdminAuthService) EnrollPasskeyOptions(ctx context.Context, token string) (*PasskeyCreationOptions, error) {
	ch, err := s.loadChallenge(ctx, token, challengeEnroll)
	if err != nil {
		return nil, err
	}
	u, err := s.activeAdmin(ctx, ch.userID)
	if err != nil {
		return nil, err
	}
	handle, err := newUserHandle()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	options, err := s.beginRegistration(ctx, token, u, handle, nil)
	if err != nil {
		return nil, err
	}
	return &PasskeyCreationOptions{ChallengeID: token, Options: *options}, nil
}

// ConfirmPasskeyEnrollment registers the first passkey as the admin's second
// factor, issues the recovery codes and opens a session.
func (s *AdminAuthService) ConfirmPasskeyEnrollment(ctx context.Context, in PasskeyRegistration) (*IssuedAdminSession, error) {
	ch, err := s.loadChallenge(ctx, in.ChallengeID, challengeEnroll)
	if err != nil {
		return nil, err
	}
	u, err := s.activeAdmin(ctx, ch.userID)
	if err != nil {
		return nil, err
	}
	name, err := cleanPasskeyName(in.Name)
	if err != nil {
		return nil, err
	}
	session, err := s.loadCeremony(ctx, in.ChallengeID)
	if err != nil {
		return nil, err
	}
	cred, err := s.finishRegistration(session, u, nil, in.Credential)
	if err != nil {
		return nil, s.failChallenge(ctx, in.ChallengeID, ch, invalidPasskey)
	}
	codes, hashes, err := newRecoverySet()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := s.clock.Now()
	row := newPasskeyRow(u.ID, name, cred, now)
	var issued *IssuedAdminSession
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if existing, err := s.admins.GetMFAForUpdate(ctx, u.ID); err == nil && existing != nil {
			return apperror.Conflict(apperror.CodeConflict, "Two-step verification is already set up for this account.")
		} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		mfa := &domain.AdminMFA{UserID: u.ID, Method: domain.MFAMethodPasskey, WebAuthnUserHandle: session.UserID,
			RecoveryHashes: hashes, EnabledAt: now}
		if err := s.admins.SaveMFA(ctx, mfa); err != nil {
			return err
		}
		if err := s.storePasskey(ctx, row); err != nil {
			return err
		}
		var err error
		issued, err = s.openSession(ctx, u, mfa)
		return err
	})
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	_ = s.kv.Del(ctx, challengeKey(in.ChallengeID), ceremonyKey(in.ChallengeID))
	issued.View.RecoveryCodes = codes
	s.recordAudit(ctx, u.ID, "admin.mfa_enrolled", map[string]any{"method": domain.MFAMethodPasskey})
	s.recordAudit(ctx, u.ID, "admin.passkey_added", map[string]any{"passkey_id": row.ID.String(), "name": row.Name,
		"backup_eligible": row.BackupEligible})
	s.recordAudit(ctx, u.ID, "admin.logged_in", map[string]any{"method": "passkey_enrollment"})
	return issued, nil
}

// --- management ---------------------------------------------------------------

// Passkeys lists the admin's passkeys and second-factor method.
func (s *AdminAuthService) Passkeys(ctx context.Context) (*PasskeyList, error) {
	a, ok := AdminFrom(ctx)
	if !ok {
		return nil, apperror.Unauthenticated("")
	}
	mfa, err := s.admins.GetMFA(ctx, a.User.ID)
	if err != nil {
		return nil, mapRepoErr(err, "Admin")
	}
	rows, err := s.admins.ListPasskeys(ctx, a.User.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &PasskeyList{Method: mfa.Method, Items: passkeyViews(rows)}, nil
}

// RenamePasskey relabels one of the admin's passkeys.
func (s *AdminAuthService) RenamePasskey(ctx context.Context, id uuid.UUID, rawName string) (*PasskeyView, error) {
	a, ok := AdminFrom(ctx)
	if !ok {
		return nil, apperror.Unauthenticated("")
	}
	name, err := cleanPasskeyName(rawName)
	if err != nil {
		return nil, err
	}
	row, err := s.admins.RenamePasskey(ctx, a.User.ID, id, name)
	if err != nil {
		return nil, mapRepoErr(err, "Passkey")
	}
	s.recordAudit(ctx, a.User.ID, "admin.passkey_renamed", map[string]any{"passkey_id": id.String(), "name": name})
	v := passkeyView(row)
	return &v, nil
}

// DeletePasskey removes one of the admin's passkeys (step-up required). The
// last passkey stays while passkeys are the sign-in method.
func (s *AdminAuthService) DeletePasskey(ctx context.Context, id uuid.UUID) error {
	a, ok := AdminFrom(ctx)
	if !ok {
		return apperror.Unauthenticated("")
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		mfa, err := s.admins.GetMFAForUpdate(ctx, a.User.ID)
		if err != nil {
			return err
		}
		rows, err := s.admins.ListPasskeys(ctx, a.User.ID)
		if err != nil {
			return err
		}
		if mfa.Method == domain.MFAMethodPasskey && len(rows) <= 1 {
			return apperror.InvalidState("This is your only passkey. Switch to the authenticator app before removing it.")
		}
		return s.admins.DeletePasskey(ctx, a.User.ID, id)
	})
	if err != nil {
		return mapRepoErr(err, "Passkey")
	}
	s.recordAudit(ctx, a.User.ID, "admin.passkey_removed", map[string]any{"passkey_id": id.String()})
	return nil
}
