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

// Configuration holds configuration from environmental variables
type Configuration struct {
	URL              string `env:"ADGUARD_URL,notEmpty" json:"URL"`
	User             string `env:"ADGUARD_USER" json:"User"`
	Password         string `env:"ADGUARD_PASSWORD" json:"-"`
	DryRun           bool   `env:"DRY_RUN" envDefault:"false" json:"DryRun"`
	SetImportantFlag bool   `env:"ADGUARD_SET_IMPORTANT_FLAG" envDefault:"true" json:"SetImportantFlag"`
	// Timeout is the HTTP client timeout for AdGuard Home requests. Defaults to 15s.
	Timeout time.Duration `env:"ADGUARD_TIMEOUT" envDefault:"15s" json:"Timeout"`
}

func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS) || u.Hostname() == "" || u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" {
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

// DNSEntryFlags returns additional flags set for DNS entries
func (c Configuration) DNSEntryFlags() string {
	flags := ""
	if c.SetImportantFlag {
		flags += importantFlag
	}
	return flags
}
