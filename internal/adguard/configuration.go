package adguard

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const (
	importantFlag = ",important"
	redactedValue = "[REDACTED]"
	schemeHTTP    = "http"
	schemeHTTPS   = "https"
)

// Configuration holds AdGuard Home provider settings from environment variables.
type Configuration struct {
	// URL is the base URL of the AdGuard Home instance. Required.
	URL string `env:"ADGUARD_URL,notEmpty" json:"URL"`
	// User is the username for AdGuard Home HTTP basic authentication. Defaults to empty.
	User string `env:"ADGUARD_USER" json:"User"`
	// Password is the password for AdGuard Home HTTP basic authentication. Defaults to empty.
	Password string `env:"ADGUARD_PASSWORD" json:"-"`
	// DryRun disables mutating AdGuard Home API calls when true. Defaults to false.
	DryRun bool `env:"DRY_RUN" envDefault:"false" json:"DryRun"`
	// SetImportantFlag appends the important modifier to managed rewrite rules when true. Defaults to true.
	SetImportantFlag bool `env:"ADGUARD_SET_IMPORTANT_FLAG" envDefault:"true" json:"SetImportantFlag"`
	// Timeout is the HTTP client timeout for AdGuard Home requests. Defaults to 15s.
	Timeout time.Duration `env:"ADGUARD_TIMEOUT" envDefault:"15s" json:"Timeout"`
}

func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil ||
		(u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS) ||
		u.Hostname() == "" ||
		u.Opaque != "" ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return redactedValue
	}
	return u.Redacted()
}

// String returns a redacted string representation of Configuration.
func (c Configuration) String() string {
	password := ""
	if c.Password != "" {
		password = redactedValue
	}
	return fmt.Sprintf(
		"{URL:%s User:%s Password:%s DryRun:%t SetImportantFlag:%t Timeout:%s}",
		redactURL(c.URL), c.User, password, c.DryRun, c.SetImportantFlag, c.Timeout,
	)
}

// GoString returns a redacted Go-syntax representation of Configuration.
func (c Configuration) GoString() string {
	return c.String()
}

// MarshalJSON returns a JSON encoding of Configuration with URL credentials redacted and Password omitted.
func (c Configuration) MarshalJSON() ([]byte, error) {
	type alias Configuration
	sanitized := alias(c)
	sanitized.URL = redactURL(c.URL)
	return json.Marshal(sanitized)
}

// DNSEntryFlags returns additional modifiers appended to managed DNS rewrite rules.
func (c Configuration) DNSEntryFlags() string {
	flags := ""
	if c.SetImportantFlag {
		flags += importantFlag
	}
	return flags
}
