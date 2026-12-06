package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/cache"
	"github.com/Jihed-khelifi/staryield/backend/internal/clock"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

func passkeyTestService(t *testing.T) *AdminAuthService {
	t.Helper()
	cfg := AdminAuthSettings{ChallengeTTL: 5 * time.Minute, WebAuthnRPID: "admin.staryield.net", WebAuthnRPName: "Staryield admin",
		WebAuthnOrigins: []string{"https://admin.staryield.net"}}
	wa, err := newWebAuthn(cfg)
	if err != nil {
		t.Fatalf("relying party: %v", err)
	}
	clk := clock.NewFake(time.Now())
	return &AdminAuthService{kv: cache.NewMemory(clk.Now), clock: clk, cfg: cfg, wa: wa}
}

func TestRegistrationOptionsFollowThePolicy(t *testing.T) {
	s := passkeyTestService(t)
	u := &domain.User{ID: uuid.New(), Email: "ada@staryield.test", DisplayName: "Ada"}
	handle, _ := newUserHandle()
	existing := []domain.AdminPasskey{{ID: uuid.New(), CredentialID: []byte("credential-one-id"), PublicKey: []byte("pk")}}
	opts, err := s.beginRegistration(context.Background(), "tok", u, handle, existing)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(opts)
	var got struct {
		RP     struct{ ID, Name string }              `json:"rp"`
		User   struct{ ID, Name, DisplayName string } `json:"user"`
		Params []struct {
			Alg int `json:"alg"`
		} `json:"pubKeyCredParams"`
		Exclude []struct {
			ID string `json:"id"`
		} `json:"excludeCredentials"`
		Select      struct{ ResidentKey, UserVerification string } `json:"authenticatorSelection"`
		Attestation string                                         `json:"attestation"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.RP.ID != "admin.staryield.net" || got.RP.Name != "Staryield admin" {
		t.Errorf("relying party: %+v", got.RP)
	}
	if got.Select.ResidentKey != "preferred" || got.Select.UserVerification != "required" || got.Attestation != "none" {
		t.Errorf("selection: %+v attestation %q", got.Select, got.Attestation)
	}
	if len(got.Params) != 2 || got.Params[0].Alg != -7 || got.Params[1].Alg != -257 {
		t.Errorf("algorithms must be ES256 and RS256: %+v", got.Params)
	}
	if len(got.Exclude) != 1 {
		t.Errorf("existing credentials must be excluded: %+v", got.Exclude)
	}
	// The user handle is the random per-admin value, never the user id.
	if got.User.ID == "" || strings.Contains(string(raw), u.ID.String()) || len(handle) != userHandleBytes {
		t.Errorf("user handle: %+v", got.User)
	}
	if _, ok, _ := s.kv.Get(context.Background(), ceremonyKey("tok")); !ok {
		t.Error("the ceremony must be stored under the challenge token")
	}
}

func TestPasskeyRowRoundTripKeepsSignCountAndFlags(t *testing.T) {
	row := &domain.AdminPasskey{ID: uuid.New(), CredentialID: []byte{1, 2, 3}, PublicKey: []byte{4}, SignCount: 41, BackupEligible: true,
		BackupState: true, Transports: domain.StringList{"internal", "hybrid"}, AttestationFmt: "none"}
	c := passkeyCredential(row)
	if c.Authenticator.SignCount != 41 || !c.Flags.UserVerified || !c.Flags.BackupEligible || !c.Flags.BackupState || len(c.Transport) != 2 {
		t.Fatalf("credential: %+v", c)
	}
	// A counter that did not advance is the clone signal the service rejects.
	c.Authenticator.UpdateCounter(41)
	if !c.Authenticator.CloneWarning {
		t.Fatal("a repeated non-zero counter must raise the clone warning")
	}
	back := newPasskeyRow(row.UserID, "Key", &c, time.Now())
	if back.SignCount != 41 || !back.BackupState || back.Name != "Key" || len(back.Transports) != 2 {
		t.Fatalf("row: %+v", back)
	}
	// Authenticators without a counter always report zero: that is fine.
	z := passkeyCredential(&domain.AdminPasskey{})
	z.Authenticator.UpdateCounter(0)
	if z.Authenticator.CloneWarning {
		t.Fatal("zero counters must not raise the clone warning")
	}
	if clampCounter(-5) != 0 || clampCounter(1<<40) != ^uint32(0) {
		t.Fatal("counter clamping")
	}
}

func TestPasskeyNameValidation(t *testing.T) {
	for raw, want := range map[string]string{"  Laptop  ": "Laptop", "Phone\n": "Phone", strings.Repeat("é", 60): strings.Repeat("é", 60)} {
		if got, err := cleanPasskeyName(raw); err != nil || got != want {
			t.Errorf("%q: %q %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "   ", "\n\t", strings.Repeat("x", 61)} {
		if _, err := cleanPasskeyName(raw); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
}
