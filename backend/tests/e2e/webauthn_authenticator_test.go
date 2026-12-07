package e2e

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"
)

// softAuthenticator is a software WebAuthn authenticator: a P-256 key that
// answers registration (attestation "none") and assertion ceremonies with the
// exact bytes a browser relays, so the server's verification is exercised for
// real (client data, authenticator data, signature, counter, flags).
type softAuthenticator struct {
	t       *testing.T
	rpID    string
	origin  string
	key     *ecdsa.PrivateKey
	credID  []byte
	handle  []byte
	counter uint32
	// uv and up are the flags the authenticator reports.
	uv, up, backupEligible, backupState bool
}

func newSoftAuthenticator(t *testing.T, rpID, origin string) *softAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("authenticator key: %v", err)
	}
	id := make([]byte, 32)
	if _, err := rand.Read(id); err != nil {
		t.Fatalf("credential id: %v", err)
	}
	return &softAuthenticator{t: t, rpID: rpID, origin: origin, key: key, credID: id, uv: true, up: true}
}

var b64 = base64.RawURLEncoding

// creationOptions is the part of PublicKeyCredentialCreationOptions the
// authenticator reads back.
type creationOptions struct {
	Challenge string `json:"challenge"`
	RP        struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"rp"`
	User struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		DisplayName string `json:"displayName"`
	} `json:"user"`
	PubKeyCredParams []struct {
		Type string `json:"type"`
		Alg  int    `json:"alg"`
	} `json:"pubKeyCredParams"`
	ExcludeCredentials []struct {
		ID string `json:"id"`
	} `json:"excludeCredentials"`
	AuthenticatorSelection struct {
		ResidentKey      string `json:"residentKey"`
		UserVerification string `json:"userVerification"`
	} `json:"authenticatorSelection"`
	Attestation string `json:"attestation"`
}

type requestOptions struct {
	Challenge        string `json:"challenge"`
	RPID             string `json:"rpId"`
	UserVerification string `json:"userVerification"`
	AllowCredentials []struct {
		ID string `json:"id"`
	} `json:"allowCredentials"`
}

func (a *softAuthenticator) flags(attested bool) byte {
	var f byte
	if a.up {
		f |= 0x01
	}
	if a.uv {
		f |= 0x04
	}
	if a.backupEligible {
		f |= 0x08
	}
	if a.backupState {
		f |= 0x10
	}
	if attested {
		f |= 0x40
	}
	return f
}

func (a *softAuthenticator) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": a.origin, "crossOrigin": false})
	return b
}

// coseKey is the COSE_Key (EC2, ES256, P-256) of the credential.
func (a *softAuthenticator) coseKey() []byte {
	x, y := make([]byte, 32), make([]byte, 32)
	a.key.PublicKey.X.FillBytes(x)
	a.key.PublicKey.Y.FillBytes(y)
	out := []byte{0xA5, 0x01, 0x02, 0x03, 0x26, 0x20, 0x01, 0x21, 0x58, 0x20}
	out = append(out, x...)
	out = append(out, 0x22, 0x58, 0x20)
	return append(out, y...)
}

func cborBytesHeader(n int) []byte {
	if n < 256 {
		return []byte{0x58, byte(n)}
	}
	return []byte{0x59, byte(n >> 8), byte(n)}
}

// register answers a registration ceremony and returns the credential JSON a
// browser would post.
func (a *softAuthenticator) register(raw json.RawMessage) json.RawMessage {
	a.t.Helper()
	var opts creationOptions
	if err := json.Unmarshal(raw, &opts); err != nil {
		a.t.Fatalf("creation options: %v", err)
	}
	if opts.RP.ID != a.rpID || opts.AuthenticatorSelection.UserVerification != "required" || opts.Attestation != "none" {
		a.t.Fatalf("unexpected creation options: %s", raw)
	}
	a.handle, _ = b64.DecodeString(opts.User.ID)
	rpHash := sha256.Sum256([]byte(a.rpID))
	authData := append([]byte{}, rpHash[:]...)
	authData = append(authData, a.flags(true))
	authData = binary.BigEndian.AppendUint32(authData, a.counter)
	authData = append(authData, make([]byte, 16)...) // AAGUID: none
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(a.credID)))
	authData = append(authData, a.credID...)
	authData = append(authData, a.coseKey()...)

	attObj := []byte{0xA3, 0x63, 'f', 'm', 't', 0x64, 'n', 'o', 'n', 'e', 0x67, 'a', 't', 't', 'S', 't', 'm', 't', 0xA0,
		0x68, 'a', 'u', 't', 'h', 'D', 'a', 't', 'a'}
	attObj = append(attObj, cborBytesHeader(len(authData))...)
	attObj = append(attObj, authData...)
	return mustJSON(a.t, map[string]any{"id": b64.EncodeToString(a.credID), "rawId": b64.EncodeToString(a.credID), "type": "public-key",
		"response": map[string]any{"clientDataJSON": b64.EncodeToString(a.clientData("webauthn.create", opts.Challenge)),
			"attestationObject": b64.EncodeToString(attObj), "transports": []string{"internal"}}})
}

// assert answers an assertion ceremony; the signature counter advances by one.
func (a *softAuthenticator) assert(raw json.RawMessage) json.RawMessage {
	a.t.Helper()
	a.counter++
	return a.assertWithCounter(raw, a.counter)
}

// assertWithCounter signs an assertion that reports counter (a regression
// simulates a cloned authenticator).
func (a *softAuthenticator) assertWithCounter(raw json.RawMessage, counter uint32) json.RawMessage {
	a.t.Helper()
	var opts requestOptions
	if err := json.Unmarshal(raw, &opts); err != nil {
		a.t.Fatalf("request options: %v", err)
	}
	if opts.RPID != a.rpID || opts.UserVerification != "required" {
		a.t.Fatalf("unexpected request options: %s", raw)
	}
	rpHash := sha256.Sum256([]byte(a.rpID))
	authData := append([]byte{}, rpHash[:]...)
	authData = append(authData, a.flags(false))
	authData = binary.BigEndian.AppendUint32(authData, counter)
	cd := a.clientData("webauthn.get", opts.Challenge)
	cdHash := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, authData...), cdHash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.t.Fatalf("sign: %v", err)
	}
	return mustJSON(a.t, map[string]any{"id": b64.EncodeToString(a.credID), "rawId": b64.EncodeToString(a.credID), "type": "public-key",
		"response": map[string]any{"authenticatorData": b64.EncodeToString(authData), "clientDataJSON": b64.EncodeToString(cd),
			"signature": b64.EncodeToString(sig), "userHandle": b64.EncodeToString(a.handle)}})
}
