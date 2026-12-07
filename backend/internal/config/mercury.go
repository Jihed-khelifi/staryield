package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// MercuryConfig configures the Mercury payout adapter of the creator program
// (docs/creator-program.md §9). Without the token and the account id the
// Mercury provider is unavailable (a payout is held with
// provider_unavailable; the manual provider needs no configuration).
type MercuryConfig struct {
	// APIToken is Mercury's API token. Secret: never logged.
	APIToken string `env:"api_token"`
	// AccountID is the Mercury account payouts leave.
	AccountID string `env:"account_id"`
	// BaseURL defaults to https://api.mercury.com/api/v1 (tests: a fake Mercury).
	BaseURL string `env:"base_url"`
	// Timeout bounds one Mercury request.
	Timeout time.Duration `env:"timeout"`
}

// Mercury timeout bounds.
const (
	MercuryTimeoutMin = 2 * time.Second
	MercuryTimeoutMax = time.Minute
)

// Configured reports whether Mercury can be used.
func (m MercuryConfig) Configured() bool { return m.APIToken != "" && m.AccountID != "" }

// String redacts the token, so the configuration can be printed or logged.
func (m MercuryConfig) String() string {
	token := ""
	if m.APIToken != "" {
		token = "[redacted]"
	}
	return fmt.Sprintf("{APIToken:%s AccountID:%s BaseURL:%s Timeout:%s}", token, m.AccountID, m.BaseURL, m.Timeout)
}

// GoString implements fmt.GoStringer with the same redaction.
func (m MercuryConfig) GoString() string { return "config.MercuryConfig" + m.String() }

// validateMercury checks the Mercury settings.
func (c *Config) validateMercury(add func(string, ...any)) {
	m := c.Mercury
	e := EnvVar
	if (m.APIToken == "") != (m.AccountID == "") {
		add("%s and %s must be set together", e("mercury.api_token"), e("mercury.account_id"))
	}
	if m.Timeout < MercuryTimeoutMin || m.Timeout > MercuryTimeoutMax {
		add("%s must be within %s..%s", e("mercury.timeout"), MercuryTimeoutMin, MercuryTimeoutMax)
	}
	if m.BaseURL != "" {
		u, err := url.Parse(m.BaseURL)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			add("%s must be an http(s) URL", e("mercury.base_url"))
		} else if c.IsProduction() && !strings.HasPrefix(m.BaseURL, "https://api.mercury.com/") {
			add("%s may only be changed outside production", e("mercury.base_url"))
		}
	}
}
