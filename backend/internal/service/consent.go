package service

import (
	"net/url"
	"regexp"
	"strings"
)

// ConsentCookieName is the browser's copy of the signed-in user's privacy
// choices (frontend/src/lib/consent.ts), e.g. "v=2026-11&a=0&m=0&p=1".
const ConsentCookieName = "sy_consent"

var consentVersionPattern = regexp.MustCompile(`^[\w.-]{1,32}$`)

// Consent mirrors the frontend's ConsentChoices.
type Consent struct {
	Analytics            bool
	MarketingAttribution bool
	Personalization      bool
	Version              string
}

// DecodeConsent parses the sy_consent value; ok is false when it is absent or
// malformed (the same rules as the frontend's decodeConsent).
func DecodeConsent(value string) (Consent, bool) {
	if value == "" {
		return Consent{}, false
	}
	q, err := url.ParseQuery(value)
	if err != nil {
		return Consent{}, false
	}
	flag := func(key string) (bool, bool) {
		switch q.Get(key) {
		case "1":
			return true, true
		case "0":
			return false, true
		}
		return false, false
	}
	a, okA := flag("a")
	m, okM := flag("m")
	p, okP := flag("p")
	v := q.Get("v")
	if !okA || !okM || !okP || !consentVersionPattern.MatchString(v) {
		return Consent{}, false
	}
	return Consent{Analytics: a, MarketingAttribution: m, Personalization: p, Version: v}, true
}

// AttributionAllowed reports whether the request may carry or set the
// creator attribution cookie: not under Global Privacy Control and not when
// the sy_consent cookie refuses marketing attribution. Without either signal
// the defaults apply (allowed). Typed creator codes do not depend on it.
func AttributionAllowed(secGPC, consentCookie string) bool {
	if strings.TrimSpace(secGPC) == "1" {
		return false
	}
	if raw, err := url.QueryUnescape(consentCookie); err == nil {
		consentCookie = raw
	}
	if c, ok := DecodeConsent(consentCookie); ok && !c.MarketingAttribution {
		return false
	}
	return true
}
