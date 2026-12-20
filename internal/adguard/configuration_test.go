package adguard

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDNSEntryFlags(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	cases := []struct {
		name          string
		config        Configuration
		expectedFlags string
	}{
		{
			name:          "minimal config for adguard provider",
			config:        Configuration{},
			expectedFlags: "",
		},
		{
			name: "enable important flag",
			config: Configuration{
				SetImportantFlag: true,
			},
			expectedFlags: ",important",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flags := tc.config.DNSEntryFlags()
			assert.Equal(t, tc.expectedFlags, flags)
		})
	}
}

func TestConfigurationRedaction(t *testing.T) {
	u := &url.URL{
		Scheme: "https",
		User:   url.UserPassword("user", "urlpass"),
		Host:   "adguard.example.com",
	}
	cfg := Configuration{
		URL:              u.String(),
		User:             "admin",
		Password:         "example-pass-value",
		SetImportantFlag: true,
		Timeout:          15 * time.Second,
	}

	formatted := fmt.Sprintf("%s %#v", cfg, cfg)
	assert.NotContains(t, formatted, "example-pass-value")
	assert.NotContains(t, formatted, "urlpass")
	assert.Contains(t, formatted, "[REDACTED]")

	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "example-pass-value")
}
