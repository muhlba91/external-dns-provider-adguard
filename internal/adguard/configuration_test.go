package adguard_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
)

func TestDNSEntryFlags(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	cases := []struct {
		name          string
		config        adguard.Configuration
		expectedFlags string
	}{
		{
			name:          "minimal config for adguard provider",
			config:        adguard.Configuration{},
			expectedFlags: "",
		},
		{
			name: "enable important flag",
			config: adguard.Configuration{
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

func TestConfiguration_Redaction(t *testing.T) {
	u := &url.URL{
		Scheme: "https",
		User:   url.UserPassword("user", "urlpass"),
		Host:   "adguard.example.com",
	}
	cfg := adguard.Configuration{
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
	assert.NotContains(t, string(raw), "urlpass")
	assert.JSONEq(
		t,
		`{"URL":"https://user:xxxxx@adguard.example.com","User":"admin","DryRun":false,"SetImportantFlag":true,"Timeout":15000000000}`,
		string(raw),
	)

	malformed := adguard.Configuration{URL: "https://user:secret@host:badport"}
	assert.NotContains(t, malformed.String(), "secret")
	assert.Contains(t, malformed.String(), "[REDACTED]")

	schemeless := adguard.Configuration{URL: "admin:" + "s3cret@adguard:3000"}
	assert.NotContains(t, schemeless.String(), "s3cret")
	assert.Contains(t, schemeless.String(), "[REDACTED]")
	schemelessJSON, err := json.Marshal(schemeless)
	require.NoError(t, err)
	assert.NotContains(t, string(schemelessJSON), "s3cret")

	queryToken := adguard.Configuration{URL: "https://adguard.example.com/?token=" + "s3cret"}
	assert.NotContains(t, queryToken.String(), "s3cret")
	assert.Contains(t, queryToken.String(), "[REDACTED]")
	queryJSON, err := json.Marshal(queryToken)
	require.NoError(t, err)
	assert.NotContains(t, string(queryJSON), "s3cret")
}
