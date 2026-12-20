package webhook_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/external-dns/endpoint"

	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
	"github.com/muhlba91/external-dns-provider-adguard/pkg/webhook"
)

func TestNegotiate(t *testing.T) {
	const mediaType = "application/external.dns.webhook+json;version=1"

	testCases := []struct {
		name         string
		domainFilter *endpoint.DomainFilter
		expectedJSON string
	}{
		{
			name:         "empty domain filter",
			domainFilter: &endpoint.DomainFilter{},
			expectedJSON: `{}`,
		},
		{
			name: "include and exclude domain filter",
			domainFilter: endpoint.NewDomainFilterWithExclusions(
				[]string{"cluster1.domain.com"},
				[]string{"blocked.cluster1.domain.com"},
			),
			expectedJSON: `{"include":["cluster1.domain.com"],"exclude":["blocked.cluster1.domain.com"]}`,
		},
		{
			name: "regex domain filter",
			domainFilter: endpoint.NewRegexDomainFilter(
				regexp.MustCompile(`\.cluster1\.domain\.com$`),
				regexp.MustCompile(`^internal\.`),
			),
			expectedJSON: `{"regexInclude":"\\.cluster1\\.domain\\.com$","regexExclude":"^internal\\."}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := adguard.NewAdguardProvider(
				tc.domainFilter,
				&adguard.Configuration{
					URL:    "https://domain.com",
					DryRun: true,
				},
			)
			require.NoError(t, err)

			wh := webhook.New(p)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept", mediaType)
			rec := httptest.NewRecorder()

			wh.Negotiate(rec, req)

			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, mediaType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedJSON, rec.Body.String())
		})
	}
}
