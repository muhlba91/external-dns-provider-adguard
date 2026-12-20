package dnsprovider_test

import (
	"encoding/json"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/dnsprovider"
	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
)

func TestInit(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	cases := []struct {
		name          string
		config        configuration.Config
		env           map[string]string
		expectedError string
		expectedFlags string
		expectedJSON  string
		matches       map[string]bool
	}{
		{
			name:   "minimal config for adguard provider",
			config: configuration.Config{},
			env: map[string]string{
				"ADGUARD_URL": "https://domain.com",
				"DRY_RUN":     "true",
			},
			expectedFlags: ",important",
			expectedJSON:  `{}`,
		},
		{
			name: "domain filter config for adguard provider",
			config: configuration.Config{
				DomainFilter:   []string{"domain.com"},
				ExcludeDomains: []string{"sub.domain.com"},
			},
			env: map[string]string{
				"ADGUARD_URL": "https://domain.com",
				"DRY_RUN":     "true",
			},
			expectedFlags: ",important",
			expectedJSON:  `{"include":["domain.com"],"exclude":["sub.domain.com"]}`,
			matches: map[string]bool{
				"app.domain.com": true,
				"sub.domain.com": false,
			},
		},
		{
			name: "regex domain filter config for adguard provider",
			config: configuration.Config{
				RegexDomainFilter:    "domain.com",
				RegexDomainExclusion: "sub.domain.com",
			},
			env: map[string]string{
				"ADGUARD_URL": "https://domain.com",
				"DRY_RUN":     "true",
			},
			expectedFlags: ",important",
			expectedJSON:  `{"regexInclude":"domain.com","regexExclude":"sub.domain.com"}`,
			matches: map[string]bool{
				"app.domain.com": true,
				"sub.domain.com": false,
			},
		},
		{
			name: "regex domain filter takes precedence over list filter",
			config: configuration.Config{
				DomainFilter:      []string{"other.com"},
				RegexDomainFilter: `\.cluster1\.domain\.com$`,
			},
			env: map[string]string{
				"ADGUARD_URL": "https://domain.com",
				"DRY_RUN":     "true",
			},
			expectedFlags: ",important",
			expectedJSON:  `{"regexInclude":"\\.cluster1\\.domain\\.com$"}`,
			matches: map[string]bool{
				"app.cluster1.domain.com": true,
				"app.other.com":           false,
			},
		},
		{
			name: "regex domain exclusion only config for adguard provider",
			config: configuration.Config{
				RegexDomainExclusion: `\.cluster2\.domain\.com$`,
			},
			env: map[string]string{
				"ADGUARD_URL": "https://domain.com",
				"DRY_RUN":     "true",
			},
			expectedFlags: ",important",
			expectedJSON:  `{"regexExclude":"\\.cluster2\\.domain\\.com$"}`,
			matches: map[string]bool{
				"app.cluster1.domain.com": true,
				"app.cluster2.domain.com": false,
			},
		},
		{
			name:   "disable setting important flag for entries",
			config: configuration.Config{},
			env: map[string]string{
				"ADGUARD_URL":                "https://domain.com",
				"DRY_RUN":                    "true",
				"ADGUARD_SET_IMPORTANT_FLAG": "false",
			},
			expectedFlags: "",
			expectedJSON:  `{}`,
		},
		{
			name: "invalid regex domain filter",
			config: configuration.Config{
				RegexDomainFilter: "[invalid",
			},
			expectedError: "compiling regexp domain filter \"[invalid\": error parsing regexp: missing closing ]: `[invalid`",
		},
		{
			name: "invalid regex domain exclusion",
			config: configuration.Config{
				RegexDomainExclusion: "[invalid",
			},
			expectedError: "compiling regexp domain filter exclusion \"[invalid\": error parsing regexp: missing closing ]: `[invalid`",
		},
		{
			name:          "empty configuration",
			config:        configuration.Config{},
			expectedError: "reading adguard configuration failed: env: environment variable \"ADGUARD_URL\" should not be empty",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			dnsProvider, err := dnsprovider.Init(tc.config)

			if tc.expectedError != "" {
				assert.EqualError(t, err, tc.expectedError, "expecting error")
				return
			}

			require.NoError(t, err, "error creating provider")
			require.NotNil(t, dnsProvider)
			assert.Equal(t, tc.expectedFlags, dnsProvider.(*adguard.AGProvider).Configuration.DNSEntryFlags())

			df := dnsProvider.GetDomainFilter()
			require.NotNil(t, df)
			for domain, want := range tc.matches {
				assert.Equal(t, want, df.Match(domain), "domain %s", domain)
			}

			raw, err := json.Marshal(df)
			require.NoError(t, err)
			assert.JSONEq(t, tc.expectedJSON, string(raw))
		})
	}
}
