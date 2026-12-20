package adguard

import (
	"fmt"
	"net/url"
	"time"
)

const importantFlag = ",important"

// Configuration holds configuration from environmental variables
type Configuration struct {
	URL              string        `env:"ADGUARD_URL,notEmpty"`
	User             string        `env:"ADGUARD_USER"`
	Password         string        `env:"ADGUARD_PASSWORD" json:"-"`
	DryRun           bool          `env:"DRY_RUN" envDefault:"false"`
	SetImportantFlag bool          `env:"ADGUARD_SET_IMPORTANT_FLAG" envDefault:"true"`
	Timeout          time.Duration `env:"ADGUARD_TIMEOUT" envDefault:"15s"`
}

// String returns a redacted string representation of Configuration.
func (c Configuration) String() string {
	redactedURL := c.URL
	if u, err := url.Parse(c.URL); err == nil {
		redactedURL = u.Redacted()
	}
	password := ""
	if c.Password != "" {
		password = "[REDACTED]"
	}
	return fmt.Sprintf(
		"{URL:%s User:%s Password:%s DryRun:%t SetImportantFlag:%t Timeout:%s}",
		redactedURL, c.User, password, c.DryRun, c.SetImportantFlag, c.Timeout,
	)
}

// GoString returns a redacted Go-syntax representation of Configuration.
func (c Configuration) GoString() string {
	return c.String()
}

// DNSEntryFlags returns additional flags set for DNS entries
func (c *Configuration) DNSEntryFlags() string {
	flags := ""
	if c.SetImportantFlag {
		flags += importantFlag
	}
	return flags
}
