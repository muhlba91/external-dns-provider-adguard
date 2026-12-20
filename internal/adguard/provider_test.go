package adguard //nolint:testpackage // tests unexported provider internals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"
	"sigs.k8s.io/external-dns/registry/mapper"
)

type testCase struct {
	name           string
	config         *Configuration
	filteringRules getFilteringRules
	hasError       bool
	requestError   error
	setError       error
	endpoints      []*endpoint.Endpoint
	changes        *plan.Changes
	rules          []string
	exactOrder     bool
	expectNoCalls  bool
	domainFilter   endpoint.DomainFilter
}

func TestNewAdguardProvider(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []struct {
		name        string
		config      *Configuration
		expectedURL string
		hasError    bool
	}{
		{
			name: "minimal provider config",
			config: &Configuration{
				URL:    "https://domain.com",
				DryRun: true,
			},
			expectedURL: "https://domain.com/control/",
		},
		{
			name: "url ending with custom control suffix",
			config: &Configuration{
				URL:    "https://domain.com/adguard-control",
				DryRun: true,
			},
			expectedURL: "https://domain.com/adguard-control/control/",
		},
		{
			name: "url already ending with control",
			config: &Configuration{
				URL:    "https://domain.com/control",
				DryRun: true,
			},
			expectedURL: "https://domain.com/control/",
		},
		{
			name:     "nil provider config",
			hasError: true,
			config:   nil,
		},
		{
			name:     "errornous provider config",
			hasError: true,
			config: &Configuration{
				URL:    "my domain",
				DryRun: false,
			},
		},
		{
			name:     "url with query parameters rejected without leaking query token",
			hasError: true,
			config: &Configuration{
				URL:    "https://domain.com?token=" + "s3cret",
				DryRun: true,
			},
		},
		{
			name:     "schemeless url with credentials rejected without leaking password",
			hasError: true,
			config: &Configuration{
				URL:    "admin:" + "s3cret@adguard:3000",
				DryRun: true,
			},
		},
		{
			name:     "url with bare trailing question mark rejected",
			hasError: true,
			config: &Configuration{
				URL:    "https://domain.com?",
				DryRun: true,
			},
		},
		{
			name:     "malformed url error redacts embedded credentials",
			hasError: true,
			config: &Configuration{
				URL:    "https://user:secretpass@domain.com:badport",
				DryRun: true,
			},
		},
		{
			name:     "malformed url with slash in password redacts credentials",
			hasError: true,
			config: &Configuration{
				URL:    "https://user:secretpass/123@domain.com",
				DryRun: true,
			},
		},
		{
			name:     "malformed url with invalid escape in password redacts credentials",
			hasError: true,
			config: &Configuration{
				URL:    "https://user:" + "tok%en@domain.com",
				DryRun: true,
			},
		},
		{
			name:     "url with empty hostname and port rejected",
			hasError: true,
			config: &Configuration{
				URL:    "https://:8080",
				DryRun: true,
			},
		},
		{
			name:     "unsupported scheme rejected",
			hasError: true,
			config: &Configuration{
				URL:    "ftp://domain.com",
				DryRun: true,
			},
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			var origURL string
			if tc.config != nil {
				origURL = tc.config.URL
			}
			p, err := NewAdguardProvider(&endpoint.DomainFilter{}, tc.config)
			if tc.hasError {
				require.Nil(t, p)
				require.Error(t, err)
				assert.NotContains(t, err.Error(), "secretpass")
				assert.NotContains(t, err.Error(), "%en")
				assert.NotContains(t, err.Error(), "s3cret")
			} else {
				require.NotNil(t, p)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedURL, p.(*AGProvider).Configuration.URL)
				assert.Equal(t, origURL, tc.config.URL)
			}
		})
	}
}

func TestGetDomainFilter(t *testing.T) {
	testCases := []struct {
		name         string
		domainFilter *endpoint.DomainFilter
		expectedJSON string
		matches      map[string]bool
	}{
		{
			name:         "nil domain filter",
			domainFilter: nil,
			expectedJSON: `{}`,
			matches: map[string]bool{
				"app.cluster1.domain.com": true,
				"app.cluster2.domain.com": true,
			},
		},
		{
			name:         "empty domain filter",
			domainFilter: &endpoint.DomainFilter{},
			expectedJSON: `{}`,
			matches: map[string]bool{
				"app.cluster1.domain.com": true,
				"app.cluster2.domain.com": true,
			},
		},
		{
			name: "include and exclude domain filter",
			domainFilter: endpoint.NewDomainFilterWithExclusions(
				[]string{"cluster1.domain.com"},
				[]string{"blocked.cluster1.domain.com"},
			),
			expectedJSON: `{"include":["cluster1.domain.com"],"exclude":["blocked.cluster1.domain.com"]}`,
			matches: map[string]bool{
				"app.cluster1.domain.com":     true,
				"blocked.cluster1.domain.com": false,
				"app.cluster2.domain.com":     false,
			},
		},
		{
			name: "regex domain filter",
			domainFilter: endpoint.NewRegexDomainFilter(
				regexp.MustCompile(`\.cluster1\.domain\.com$`),
				regexp.MustCompile(`^internal\.`),
			),
			expectedJSON: `{"regexInclude":"\\.cluster1\\.domain\\.com$","regexExclude":"^internal\\."}`,
			matches: map[string]bool{
				"app.cluster1.domain.com":      true,
				"internal.cluster1.domain.com": false,
				"app.cluster2.domain.com":      false,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewAdguardProvider(tc.domainFilter, &Configuration{
				URL:    "https://domain.com",
				DryRun: true,
			})
			require.NoError(t, err)

			df := p.GetDomainFilter()
			require.NotNil(t, df)

			for domain, want := range tc.matches {
				assert.Equal(t, want, df.Match(domain), "domain %s", domain)
			}

			raw, err := json.Marshal(df)
			require.NoError(t, err)
			assert.JSONEq(t, tc.expectedJSON, string(raw))
		})
	}

	t.Run("zero-value AGProvider nil domain filter", func(t *testing.T) {
		p := &AGProvider{}
		df := p.GetDomainFilter()
		require.NotNil(t, df)
		assert.True(t, df.Match("app.cluster1.domain.com"))

		raw, err := json.Marshal(df)
		require.NoError(t, err)
		assert.JSONEq(t, `{}`, string(raw))
	})
}

func TestEndpointSupported(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []struct {
		name     string
		endpoint *endpoint.Endpoint
		valid    bool
	}{
		{
			name:     "A record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeA, "1.1.1.1"),
			valid:    true,
		},
		{
			name:     "AAAA record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeAAAA, "1111:1111::1"),
			valid:    true,
		},
		{
			name:     "TXT record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeTXT, "text"),
			valid:    true,
		},
		{
			name:     "CNAME record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeCNAME, "other.org"),
			valid:    true,
		},
		{
			name:     "SRV record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeSRV, "rsv"),
			valid:    true,
		},
		{
			name:     "NS record",
			endpoint: endpoint.NewEndpoint("domain.com", endpoint.RecordTypeNS, "1.1.1.1"),
			valid:    true,
		},
		{
			name:     "PTR record",
			endpoint: endpoint.NewEndpoint("1.1.1.1", endpoint.RecordTypePTR, "domain.com"),
			valid:    true,
		},
		{
			name:     "MX record",
			endpoint: endpoint.NewEndpoint("1.1.1.1", endpoint.RecordTypeMX, "10 mail.domain.com."),
			valid:    true,
		},
		{
			name:     "SOA record",
			endpoint: endpoint.NewEndpoint("1.1.1.1", "SOA", "invalid record"),
			valid:    false,
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			require.Equal(t, tc.valid, endpointSupported(tc.endpoint))
		})
	}
}

func TestDeserializeToEndpoint(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []struct {
		name        string
		text        string
		endpoint    *endpoint.Endpoint
		expectedErr bool
	}{
		{
			name: "A record",
			text: "|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeA,
				Targets:    []string{"1.1.1.1"},
			},
		},
		{
			name: "A record with flags",
			text: "|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1,important",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeA,
				Targets:    []string{"1.1.1.1"},
			},
		},
		{
			name: "AAAA record",
			text: "|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeAAAA,
				Targets:    []string{"1111:1111::1"},
			},
		},
		{
			name: "TXT record",
			text: "|domain.com^$dnsrewrite=NOERROR;TXT;external-dns-txt",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{"external-dns-txt"},
			},
		},
		{
			name: "TXT owner record",
			text: "|whoami.local^$dnsrewrite=NOERROR;TXT;heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route,important",
			endpoint: &endpoint.Endpoint{
				DNSName:    "whoami.local",
				RecordType: endpoint.RecordTypeTXT,
				Targets: []string{
					"heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route",
				},
			},
		},
		{
			name: "TXT owner record without important flag",
			text: "|whoami.local^$dnsrewrite=NOERROR;TXT;heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route",
			endpoint: &endpoint.Endpoint{
				DNSName:    "whoami.local",
				RecordType: endpoint.RecordTypeTXT,
				Targets: []string{
					"heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route",
				},
			},
		},
		{
			name: "quoted TXT owner record with important flag",
			text: "|whoami.local^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\",important",
			endpoint: &endpoint.Endpoint{
				DNSName:    "whoami.local",
				RecordType: endpoint.RecordTypeTXT,
				Targets: []string{
					"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\"",
				},
			},
		},
		{
			name: "quoted TXT owner record without important flag",
			text: "|whoami.local^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\"",
			endpoint: &endpoint.Endpoint{
				DNSName:    "whoami.local",
				RecordType: endpoint.RecordTypeTXT,
				Targets: []string{
					"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\"",
				},
			},
		},
		{
			name: "long TXT record",
			text: "|domain.com^$dnsrewrite=NOERROR;TXT;\"external-dns-txt; d=abc; v=...\"",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{"\"external-dns-txt; d=abc; v=...\""},
			},
		},
		{
			name: "CNAME record",
			text: "|domain.com^$dnsrewrite=NOERROR;CNAME;other.org",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeCNAME,
				Targets:    []string{"other.org"},
			},
		},
		{
			name:        "invalid A record",
			text:        "||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "invalid record 1",
			text:        "@@||abc.com",
			expectedErr: true,
		},
		{
			name:        "invalid record 2",
			text:        "@@|abc.com",
			expectedErr: true,
		},
		{
			name:        "unmanaged record",
			text:        "@@||abc.com",
			expectedErr: true,
		},
		{
			name:        "migration A record",
			text:        "||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "comment with semicolons",
			text:        "! note; a; b",
			expectedErr: true,
		},
		{
			name:        "exception rule with single pipe",
			text:        "@@|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "exception rule with double pipe",
			text:        "@@||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "bare domain without leading pipe",
			text:        "domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "non-NOERROR dnsrewrite",
			text:        "|domain.com^$dnsrewrite=REFUSED;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "extra client modifier before dnsrewrite",
			text:        "|domain.com^$client=10.0.0.1,dnsrewrite=NOERROR;A;1.1.1.1",
			expectedErr: true,
		},
		{
			name:        "extra client modifier after A target",
			text:        "|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1,client=10.0.0.1",
			expectedErr: true,
		},
		{
			name:        "extra client modifier after quoted TXT target",
			text:        "|domain.com^$dnsrewrite=NOERROR;TXT;\"hello\",client=10.0.0.1",
			expectedErr: true,
		},
		{
			name:        "extra client modifier after unquoted TXT target",
			text:        "|domain.com^$dnsrewrite=NOERROR;TXT;hello,client=10.0.0.1",
			expectedErr: true,
		},
		{
			name:        "duplicate important modifier on unquoted TXT target",
			text:        "|domain.com^$dnsrewrite=NOERROR;TXT;hello,important,important",
			expectedErr: true,
		},
		{
			name:        "unescaped options delimiter in TXT target",
			text:        "|domain.com^$dnsrewrite=NOERROR;TXT;hello$badfilter",
			expectedErr: true,
		},
		{
			name:        "unquoted TXT rule with trailing backslash",
			text:        `|domain.com^$dnsrewrite=NOERROR;TXT;foo\`,
			expectedErr: true,
		},
		{
			name:        "TXT rule with unicode bidi format character",
			text:        "|domain.com^$dnsrewrite=NOERROR;TXT;\"hello\u202eworld\"",
			expectedErr: true,
		},
		{
			name:        "TXT rule with double backslash before comma modifier",
			text:        `|domain.com^$dnsrewrite=NOERROR;TXT;foo\\,client=10.0.0.1`,
			expectedErr: true,
		},
		{
			name:        "TXT rule with double backslash before options delimiter",
			text:        `|domain.com^$dnsrewrite=NOERROR;TXT;foo\\$badfilter`,
			expectedErr: true,
		},
		{
			name: "escaped TXT owner record with commas and dollar",
			text: `|whoami.local^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=c1\,cost=\$5",important`,
			endpoint: &endpoint.Endpoint{
				DNSName:    "whoami.local",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{`"heritage=external-dns,external-dns/owner=c1,cost=$5"`},
			},
		},
		{
			name: "escaped unquoted DMARC TXT record",
			text: `|domain.com^$dnsrewrite=NOERROR;TXT;v=DMARC1; p=none; rua=mailto:a@example.com\,mailto:b@example.com,important`,
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{"v=DMARC1; p=none; rua=mailto:a@example.com,mailto:b@example.com"},
			},
		},
		{
			name: "wildcard default TXT ownership name",
			text: fmt.Sprintf(
				`|%s^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=default",important`,
				mapper.NewAffixNameMapper("", "", "").ToTXTName("*.domain.com", "A"),
			),
			endpoint: &endpoint.Endpoint{
				DNSName:    "a-*.domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{`"heritage=external-dns,external-dns/owner=default"`},
			},
		},
		{
			name: "wildcard dotted-prefix TXT ownership name",
			text: fmt.Sprintf(
				`|%s^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=default",important`,
				mapper.NewAffixNameMapper("%{record_type}-own.", "", "").ToTXTName("*.domain.com", "A"),
			),
			endpoint: &endpoint.Endpoint{
				DNSName:    "a-own.*.domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{`"heritage=external-dns,external-dns/owner=default"`},
			},
		},
		{
			name:        "non-TXT record with wildcard in prefixed label rejected",
			text:        `|a-*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1`,
			expectedErr: true,
		},
		{
			name:        "unsupported record type",
			text:        "|domain.com^$dnsrewrite=NOERROR;SOA;ns1.domain.com",
			expectedErr: true,
		},
		{
			name: "wildcard A record",
			text: "|*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			endpoint: &endpoint.Endpoint{
				DNSName:    "*.domain.com",
				RecordType: endpoint.RecordTypeA,
				Targets:    []string{"1.1.1.1"},
			},
		},
		{
			name: "SRV record",
			text: "|_sip._tcp.domain.com^$dnsrewrite=NOERROR;SRV;10 20 5060 sip.domain.com",
			endpoint: &endpoint.Endpoint{
				DNSName:    "_sip._tcp.domain.com",
				RecordType: endpoint.RecordTypeSRV,
				Targets:    []string{"10 20 5060 sip.domain.com"},
			},
		},
		{
			name: "MX record",
			text: "|domain.com^$dnsrewrite=NOERROR;MX;10 mail.domain.com.",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeMX,
				Targets:    []string{"10 mail.domain.com."},
			},
		},
		{
			name: "null MX record",
			text: "|domain.com^$dnsrewrite=NOERROR;MX;0 .",
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeMX,
				Targets:    []string{"0 ."},
			},
		},
		{
			name:        "non-zero null MX record rejected",
			text:        "|domain.com^$dnsrewrite=NOERROR;MX;10 .",
			expectedErr: true,
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			ep, err := deserializeToEndpoint(tc.text)
			if tc.expectedErr {
				require.ErrorIs(t, err, errNotManaged)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.endpoint, ep)
			}
		})
	}
}

func TestSerializeToString(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []struct {
		name     string
		text     []string
		endpoint *endpoint.Endpoint
		flags    string
	}{
		{
			name: "A record",
			text: []string{"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1"},
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeA,
				Targets:    []string{"1.1.1.1"},
			},
		},
		{
			name: "AAAA record",
			text: []string{"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1"},
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeAAAA,
				Targets:    []string{"1111:1111::1"},
			},
		},
		{
			name: "TXT record",
			text: []string{"|domain.com^$dnsrewrite=NOERROR;TXT;external-dns-txt"},
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeTXT,
				Targets:    []string{"external-dns-txt"},
			},
		},
		{
			name: "CNAME record",
			text: []string{"|domain.com^$dnsrewrite=NOERROR;CNAME;other.org"},
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeCNAME,
				Targets:    []string{"other.org"},
			},
		},
		{
			name: "multiple records",
			text: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
			},
			endpoint: &endpoint.Endpoint{
				DNSName:    "domain.com",
				RecordType: endpoint.RecordTypeA,
				Targets:    []string{"1.1.1.1", "2.2.2.2"},
			},
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			rr := serializeToString(tc.endpoint, tc.flags)
			require.Equal(t, tc.text, rr)
		})
	}
}

func TestRecords(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []*testCase{
		{
			name:         "valid case",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
					"|other.org^$dnsrewrite=NOERROR;A;3.3.3.3",
					"|whoami.local^$dnsrewrite=NOERROR;TXT;heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route,important",
				},
			},
			endpoints: []*endpoint.Endpoint{
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeA,
					Targets: []string{
						"1.1.1.1",
						"2.2.2.2",
					},
				},
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeAAAA,
					Targets: []string{
						"1111:1111::1",
					},
				},
				{
					DNSName:    "other.org",
					RecordType: endpoint.RecordTypeA,
					Targets: []string{
						"3.3.3.3",
					},
				},
				{
					DNSName:    "whoami.local",
					RecordType: endpoint.RecordTypeTXT,
					Targets: []string{
						"heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route",
					},
				},
			},
		},
		{
			name:         "unmanaged filters",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
					"@@||other.org",
				},
			},
			endpoints: []*endpoint.Endpoint{
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeA,
					Targets: []string{
						"1.1.1.1",
						"2.2.2.2",
					},
				},
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeAAAA,
					Targets: []string{
						"1111:1111::1",
					},
				},
			},
		},
		{
			name:         "valid case with domain filter",
			hasError:     false,
			domainFilter: *endpoint.NewDomainFilter([]string{"domain.com"}),
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
					"|other.org^$dnsrewrite=NOERROR;A;3.3.3.3",
				},
			},
			endpoints: []*endpoint.Endpoint{
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeA,
					Targets: []string{
						"1.1.1.1",
						"2.2.2.2",
					},
				},
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeAAAA,
					Targets: []string{
						"1111:1111::1",
					},
				},
			},
		},
		{
			name:         "old rule format",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"||domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
					"|other.org^$dnsrewrite=NOERROR;A;3.3.3.3",
				},
			},
			endpoints: []*endpoint.Endpoint{
				{
					DNSName:    "domain.com",
					RecordType: endpoint.RecordTypeAAAA,
					Targets: []string{
						"1111:1111::1",
					},
				},
				{
					DNSName:    "other.org",
					RecordType: endpoint.RecordTypeA,
					Targets: []string{
						"3.3.3.3",
					},
				},
			},
		},
		{
			name:         "unmanaged and malformed rules are ignored",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"! comment; with; semicolons",
					"|domain.com$dnsrewrite=NOERROR;A;1.1.1.1 whatever",
					"||domain1.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"@@||domain2.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|domain3.com^$dnsrewrite=REFUSED;A;1.1.1.1",
					"|domain4.com^$dnsrewrite=NOERROR;A;1.1.1.1,client=10.0.0.1",
				},
			},
			endpoints: []*endpoint.Endpoint{},
		},
		{
			name:         "request error",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{},
			},
			requestError: errors.New("error"),
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			mockHTTPClient := &MockHTTPClient{
				testCase: tc,
				t:        t,
			}
			testProvider := &AGProvider{
				client:       mockHTTPClient,
				domainFilter: &tc.domainFilter,
			}

			records, err := testProvider.Records(context.TODO())
			if tc.hasError {
				require.Error(t, err)
			} else {
				require.ElementsMatch(t, tc.endpoints, records)
			}
		})
	}
}

func TestApplyChanges(t *testing.T) {
	log.SetLevel(log.DebugLevel)

	testCases := []*testCase{
		{
			name:         "valid create",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
				"|other.org^$dnsrewrite=NOERROR;A;3.3.3.3",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
							"2.2.2.2",
						},
					},
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
					{
						DNSName:    "other.org",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"3.3.3.3",
						},
					},
				},
			},
		},
		{
			name:         "create of existing resources with old format",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"||domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				},
			},
			rules: []string{
				"||domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
				"|other.org^$dnsrewrite=NOERROR;A;3.3.3.3",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
							"2.2.2.2",
						},
					},
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
					{
						DNSName:    "other.org",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"3.3.3.3",
						},
					},
				},
			},
		},
		{
			name:         "valid update replaces existing target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				},
			},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"2.2.2.2",
						},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
			},
		},
		{
			name:         "valid update same rule",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
			},
		},
		{
			name:         "valid update no old target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
			},
		},
		{
			name:         "valid delete",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				},
			},
			rules: []string{},
			changes: &plan.Changes{
				Delete: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"2.2.2.2",
						},
					},
				},
			},
		},
		{
			name:         "valid partial delete",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				},
			},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				Delete: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"2.2.2.2",
						},
					},
				},
			},
		},
		{
			name:         "valid delete and create",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				},
			},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
				},
				Delete: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"2.2.2.2",
						},
					},
				},
			},
		},
		{
			name:         "valid create and update",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;3.3.3.3",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"3.3.3.3",
						},
					},
				},
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"2.2.2.2",
						},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
			},
		},
		{
			name:         "valid unmanaged rules filter",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"@@||other.org",
					"@@|other.org",
				},
			},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
				"@@||other.org",
				"@@|other.org",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
				},
			},
		},
		{
			name:         "update same rule with old rule format",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				},
			},
			rules: []string{
				"||domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets: []string{
							"1.1.1.1",
						},
					},
				},
			},
		},
		{
			name:         "invalid type",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: "SOA",
						Targets: []string{
							"srv",
						},
					},
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
				},
			},
		},
		{
			name:         "unmanaged rules and comments preserved verbatim",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"! comment; with; semicolons",
					"|domain.com$dnsrewrite=NOERROR;A;2.2.2.2 whatever",
					"@@||domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2,client=10.0.0.1",
					"|domain.com^$dnsrewrite=REFUSED;A;2.2.2.2",
				},
			},
			exactOrder: true,
			rules: []string{
				"! comment; with; semicolons",
				"|domain.com$dnsrewrite=NOERROR;A;2.2.2.2 whatever",
				"@@||domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2,client=10.0.0.1",
				"|domain.com^$dnsrewrite=REFUSED;A;2.2.2.2",
				"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets: []string{
							"1111:1111::1",
						},
					},
				},
			},
		},
		{
			name:         "deduplicates targets on create and existing endpoints",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				},
			},
			exactOrder: true,
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|new.domain.com^$dnsrewrite=NOERROR;A;3.3.3.3",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1", "2.2.2.2", "2.2.2.2"},
					},
					{
						DNSName:    "new.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"3.3.3.3", "3.3.3.3"},
					},
				},
			},
		},
		{
			name:         "skips newline injection in DNSName",
			hasError:     false,
			domainFilter: *endpoint.NewDomainFilter([]string{"domain.com"}),
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "evil.org^$dnsrewrite=NOERROR;A;6.6.6.6\napp.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
				},
			},
		},
		{
			name:         "skips pattern breakout in DNSName",
			hasError:     false,
			domainFilter: *endpoint.NewDomainFilter([]string{"domain.com"}),
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "evil.org^$dnsrewrite=NOERROR;A;6.6.6.6#a.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
				},
			},
		},
		{
			name:         "skips newline injection in Target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"\"ok\"\n|evil.org^$dnsrewrite=NOERROR;A;6.6.6.6"},
					},
				},
			},
		},
		{
			name:         "escapes unquoted commas in TXT target on write",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				`|_dmarc.domain.com^$dnsrewrite=NOERROR;TXT;v=DMARC1; p=none; rua=mailto:a@example.com\,mailto:b@example.com`,
				`|app.domain.com^$dnsrewrite=NOERROR;TXT;h=sha1\,sha256`,
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "_dmarc.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"v=DMARC1; p=none; rua=mailto:a@example.com,mailto:b@example.com"},
					},
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"h=sha1,sha256"},
					},
				},
			},
		},
		{
			name:         "skips quote breakout modifier injection in TXT target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"\"hello\",client=10.0.0.1"},
					},
				},
			},
		},
		{
			name:         "skips trailing escape in unquoted TXT target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`hello\`},
					},
				},
			},
		},
		{
			name:         "skips trailing escape in quoted TXT target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"hello\"`},
					},
				},
			},
		},
		{
			name:         "skips double spaces in MX target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeMX,
						Targets:    []string{"10  mail.domain.com"},
					},
				},
			},
		},
		{
			name:         "skips unicode line separator in TXT target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"hello\u2028world"},
					},
				},
			},
		},
		{
			name:         "skips invalid A record target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1,badfilter"},
					},
				},
			},
		},
		{
			name:         "skips invalid AAAA record target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeAAAA,
						Targets:    []string{"1.1.1.1"},
					},
				},
			},
		},
		{
			name:         "skips wildcard CNAME target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeCNAME,
						Targets:    []string{"*.other.org"},
					},
				},
			},
		},
		{
			name:         "skips invalid MX target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeMX,
						Targets:    []string{"notanumber mail.domain.com"},
					},
				},
			},
		},
		{
			name:         "skips invalid SRV target",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "_sip._tcp.domain.com",
						RecordType: endpoint.RecordTypeSRV,
						Targets:    []string{"10 20 badport sip.domain.com"},
					},
				},
			},
		},
		{
			name:         "skips invalid create while applying valid sibling and TXT ownership record",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				`|a-bad.domain.com^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=default"`,
				`|good.domain.com^$dnsrewrite=NOERROR;A;2.2.2.2`,
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "bad.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"not-an-ip"},
					},
					{
						DNSName:    mapper.NewAffixNameMapper("", "", "").ToTXTName("bad.domain.com", "A"),
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"heritage=external-dns,external-dns/owner=default"`},
					},
					{
						DNSName:    "good.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"2.2.2.2"},
					},
				},
			},
		},
		{
			name:         "skips invalid UpdateNew and keeps matching UpdateOld intact",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"|app.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
					"|empty.domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
					"|other.domain.com^$dnsrewrite=NOERROR;A;3.3.3.3",
				},
			},
			exactOrder: true,
			rules: []string{
				"|app.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|empty.domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				"|other.domain.com^$dnsrewrite=NOERROR;A;4.4.4.4",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "nocreate.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{},
					},
				},
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
					{
						DNSName:    "empty.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"2.2.2.2"},
					},
					{
						DNSName:    "other.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"3.3.3.3"},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1,badfilter"},
					},
					{
						DNSName:    "empty.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{},
					},
					{
						DNSName:    "other.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"4.4.4.4"},
					},
				},
			},
		},
		{
			name:         "accepts wildcard records with ExternalDNS TXT registry names",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				"|*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				`|a-*.domain.com^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=default"`,
				`|a-own.*.domain.com^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=default"`,
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "*.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
					{
						DNSName:    mapper.NewAffixNameMapper("", "", "").ToTXTName("*.domain.com", "A"),
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"heritage=external-dns,external-dns/owner=default"`},
					},
					{
						DNSName: mapper.NewAffixNameMapper("%{record_type}-own.", "", "").
							ToTXTName("*.domain.com", "A"),
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"heritage=external-dns,external-dns/owner=default"`},
					},
				},
			},
		},
		{
			name:         "accepts valid wildcard, MX, SRV, and escaped TXT endpoints",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				"|*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|_sip._tcp.domain.com^$dnsrewrite=NOERROR;SRV;10 20 5060 .",
				"|domain.com^$dnsrewrite=NOERROR;MX;10 mail.domain.com.",
				`|domain.com^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=c1\,cost=\$5"`,
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "*.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
					{
						DNSName:    "_sip._tcp.domain.com",
						RecordType: endpoint.RecordTypeSRV,
						Targets:    []string{"10 20 5060 ."},
					},
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeMX,
						Targets:    []string{"10 mail.domain.com."},
					},
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"heritage=external-dns,external-dns/owner=c1,cost=$5"`},
					},
				},
			},
		},
		{
			name:         "set filtering rules error",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{},
			},
			rules: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
				},
			},
			setError: errors.New("set failed"),
		},
		{
			name:         "request error",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{},
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
				},
			},
			requestError: errors.New("error"),
		},
		{
			name:          "nil changes skips api calls",
			hasError:      false,
			domainFilter:  endpoint.DomainFilter{},
			changes:       nil,
			expectNoCalls: true,
		},
		{
			name:         "skips quoted txt target with escaped comma",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "a.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`"foo\,client=10.0.0.1"`},
					},
				},
			},
		},
		{
			name:         "skips txt target with escaped dollar",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			rules:        []string{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "a.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{`foo\$badfilter`},
					},
				},
			},
		},
		{
			name:          "empty changes skips api calls",
			hasError:      false,
			domainFilter:  endpoint.DomainFilter{},
			changes:       &plan.Changes{},
			expectNoCalls: true,
		},
		{
			name: "preserves out-of-filter rules verbatim and skips out-of-filter changes",
			config: &Configuration{
				SetImportantFlag: true,
			},
			hasError:     false,
			domainFilter: *endpoint.NewDomainFilter([]string{"cluster1.domain.com"}),
			filteringRules: getFilteringRules{
				UserRules: []string{
					"@@||blocked.org",
					"|app.cluster2.domain.com^$dnsrewrite=NOERROR;A;10.0.0.2",
					"|app.cluster2.domain.com^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster2,external-dns/resource=ingress/default/app\"",
					"|old.cluster1.domain.com^$dnsrewrite=NOERROR;A;10.0.0.1,important",
				},
			},
			exactOrder: true,
			rules: []string{
				"@@||blocked.org",
				"|app.cluster2.domain.com^$dnsrewrite=NOERROR;A;10.0.0.2",
				"|app.cluster2.domain.com^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster2,external-dns/resource=ingress/default/app\"",
				"|new.cluster1.domain.com^$dnsrewrite=NOERROR;A;10.0.0.10,important",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "new.cluster1.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.10"},
					},
					{
						DNSName:    "ignored.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.20"},
					},
				},
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "app.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.2"},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "app.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.3"},
					},
				},
				Delete: []*endpoint.Endpoint{
					{
						DNSName:    "old.cluster1.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.1"},
					},
					{
						DNSName:    "app.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.2"},
					},
				},
			},
		},
		{
			name:          "only out-of-filter changes skips api calls",
			hasError:      false,
			domainFilter:  *endpoint.NewDomainFilter([]string{"cluster1.domain.com"}),
			expectNoCalls: true,
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "new.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.20"},
					},
				},
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "app.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.2"},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "app.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.3"},
					},
				},
				Delete: []*endpoint.Endpoint{
					{
						DNSName:    "old.cluster2.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"10.0.0.4"},
					},
				},
			},
		},
		{
			name:          "only nil endpoints in changes skips api calls",
			hasError:      false,
			domainFilter:  endpoint.DomainFilter{},
			expectNoCalls: true,
			changes: &plan.Changes{
				Create:    []*endpoint.Endpoint{nil},
				UpdateOld: []*endpoint.Endpoint{nil},
				UpdateNew: []*endpoint.Endpoint{nil},
				Delete:    []*endpoint.Endpoint{nil},
			},
		},
		{
			name:         "ignores nil endpoints alongside valid changes",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				"|a.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					nil,
					{
						DNSName:    "a.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
				},
				Delete: []*endpoint.Endpoint{nil},
			},
		},
		{
			name:         "deterministic rule ordering",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			filteringRules: getFilteringRules{
				UserRules: []string{
					"@@||zeta.org",
					"@@||alpha.org",
				},
			},
			exactOrder: true,
			rules: []string{
				"@@||zeta.org",
				"@@||alpha.org",
				"|a.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|b.domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
				`|c.domain.com^$dnsrewrite=NOERROR;TXT;"heritage=external-dns\,external-dns/owner=cluster1\,external-dns/resource=ingress/default/c"`,
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "c.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets: []string{
							"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/c\"",
						},
					},
					{
						DNSName:    "a.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"1.1.1.1"},
					},
					{
						DNSName:    "b.domain.com",
						RecordType: endpoint.RecordTypeA,
						Targets:    []string{"2.2.2.2"},
					},
				},
			},
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			cfg := tc.config
			if cfg == nil {
				cfg = &Configuration{}
			}
			mockHTTPClient := &MockHTTPClient{
				testCase: tc,
				t:        t,
			}
			testProvider := &AGProvider{
				Configuration: cfg,
				client:        mockHTTPClient,
				domainFilter:  &tc.domainFilter,
			}

			err := testProvider.ApplyChanges(context.TODO(), tc.changes)
			if tc.hasError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			switch {
			case tc.expectNoCalls:
				require.False(t, mockHTTPClient.getCalled)
				require.False(t, mockHTTPClient.setCalled)
			case !tc.hasError:
				require.True(t, mockHTTPClient.getCalled)
				require.True(t, mockHTTPClient.setCalled)
			case tc.setError == nil:
				require.False(t, mockHTTPClient.setCalled)
			default:
				require.True(t, mockHTTPClient.setCalled)
			}
		})
	}
}

type MockHTTPClient struct {
	t         *testing.T
	testCase  *testCase
	getCalled bool
	setCalled bool
}

func (d *MockHTTPClient) GetFilteringRules(_ context.Context) ([]string, error) {
	d.getCalled = true
	return d.testCase.filteringRules.UserRules, d.testCase.requestError
}

func (d *MockHTTPClient) SetFilteringRules(_ context.Context, rules []string) error {
	d.setCalled = true
	if d.testCase.exactOrder {
		require.Equal(d.t, d.testCase.rules, rules)
	} else {
		require.ElementsMatch(d.t, d.testCase.rules, rules)
	}
	return d.testCase.setError
}

func (d *MockHTTPClient) Status(_ context.Context) (bool, error) {
	return true, nil
}

type threadSafeMockClient struct {
	mu    sync.Mutex
	rules []string
}

func (c *threadSafeMockClient) GetFilteringRules(_ context.Context) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.rules))
	copy(out, c.rules)
	return out, nil
}

func (c *threadSafeMockClient) SetFilteringRules(_ context.Context, rules []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rules = make([]string, len(rules))
	copy(c.rules, rules)
	return nil
}

func (c *threadSafeMockClient) Status(_ context.Context) (bool, error) {
	return true, nil
}

func TestApplyChanges_ConcurrentAndNoSliceAliasing(t *testing.T) {
	mc := &threadSafeMockClient{}
	p := &AGProvider{
		Configuration: &Configuration{},
		client:        mc,
		domainFilter:  &endpoint.DomainFilter{},
	}

	// verify caller slices with spare capacity are not mutated by ApplyChanges
	createSlice := make([]*endpoint.Endpoint, 1, 4)
	createSlice[0] = endpoint.NewEndpoint("a.domain.com", endpoint.RecordTypeA, "1.1.1.1")
	updateOldSlice := make([]*endpoint.Endpoint, 1, 4)
	updateOldSlice[0] = endpoint.NewEndpoint("old.domain.com", endpoint.RecordTypeA, "9.9.9.9")
	changes := &plan.Changes{
		Create:    createSlice,
		UpdateOld: updateOldSlice,
		UpdateNew: []*endpoint.Endpoint{endpoint.NewEndpoint("b.domain.com", endpoint.RecordTypeA, "2.2.2.2")},
		Delete:    []*endpoint.Endpoint{endpoint.NewEndpoint("del.domain.com", endpoint.RecordTypeA, "8.8.8.8")},
	}
	require.NoError(t, p.ApplyChanges(context.Background(), changes))
	assert.Len(t, createSlice, 1)
	assert.Len(t, updateOldSlice, 1)

	// verify concurrent ApplyChanges and Records do not race or lose updates
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers*2)
	for i := range workers {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			ep := endpoint.NewEndpoint(
				fmt.Sprintf("w%d.domain.com", idx),
				endpoint.RecordTypeA,
				fmt.Sprintf("10.0.0.%d", idx+1),
			)
			if err := p.ApplyChanges(
				context.Background(),
				&plan.Changes{Create: []*endpoint.Endpoint{ep}},
			); err != nil {
				errs <- err
			}
		}(i)
		go func() {
			defer wg.Done()
			if _, err := p.Records(context.Background()); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	records, err := p.Records(context.Background())
	require.NoError(t, err)
	// a.domain.com + b.domain.com + 8 worker endpoints = 10
	assert.Len(t, records, workers+2)
}

type countingStatusClient struct {
	mu        sync.Mutex
	calls     int
	running   bool
	err       error
	delay     time.Duration
	panicOnce bool
}

func (c *countingStatusClient) GetFilteringRules(_ context.Context) ([]string, error) {
	return nil, nil
}

func (c *countingStatusClient) SetFilteringRules(_ context.Context, _ []string) error {
	return nil
}

func (c *countingStatusClient) Status(ctx context.Context) (bool, error) {
	c.mu.Lock()
	shouldPanic := c.panicOnce
	c.panicOnce = false
	c.mu.Unlock()
	if shouldPanic {
		panic("unexpected status panic")
	}
	if c.delay > 0 {
		select {
		case <-time.After(c.delay):
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	return c.running, c.err
}

func TestHealth_Caching(t *testing.T) {
	t.Run("caches healthy status within ttl", func(t *testing.T) {
		sc := &countingStatusClient{running: true}
		p := &AGProvider{client: sc, domainFilter: &endpoint.DomainFilter{}}

		assert.True(t, p.Health(context.Background()))
		assert.True(t, p.Health(context.Background()))
		assert.Equal(t, 1, sc.calls)
	})

	t.Run("returns false on status error and caches within ttl", func(t *testing.T) {
		sc := &countingStatusClient{running: false, err: errors.New("upstream down")}
		p := &AGProvider{client: sc, domainFilter: &endpoint.DomainFilter{}}

		assert.False(t, p.Health(context.Background()))
		assert.False(t, p.Health(context.Background()))
		assert.Equal(t, 1, sc.calls)
	})

	t.Run("canceled caller context does not poison health cache", func(t *testing.T) {
		sc := &countingStatusClient{running: true, delay: 20 * time.Millisecond}
		p := &AGProvider{client: sc, domainFilter: &endpoint.DomainFilter{}}

		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()

		assert.True(t, p.Health(canceledCtx))
		assert.True(t, p.Health(context.Background()))
		assert.Equal(t, 1, sc.calls)
	})

	t.Run("coalesces concurrent probes into a single upstream call", func(t *testing.T) {
		sc := &countingStatusClient{running: true, delay: 30 * time.Millisecond}
		p := &AGProvider{client: sc, domainFilter: &endpoint.DomainFilter{}}

		const callers = 6
		var wg sync.WaitGroup
		results := make([]bool, callers)
		for i := range callers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				results[idx] = p.Health(context.Background())
			}(i)
		}
		wg.Wait()

		for _, ok := range results {
			assert.True(t, ok)
		}
		assert.Equal(t, 1, sc.calls)
	})

	t.Run("recovers in-flight state if status probe panics", func(t *testing.T) {
		sc := &countingStatusClient{running: true, panicOnce: true}
		p := &AGProvider{client: sc, domainFilter: &endpoint.DomainFilter{}}

		assert.Panics(t, func() {
			p.Health(context.Background())
		})

		assert.True(t, p.Health(context.Background()))
		assert.Equal(t, 1, sc.calls)
	})
}

func TestRecords_DeterministicAndNonNilEmpty(t *testing.T) {
	t.Run("empty rules returns non-nil empty slice", func(t *testing.T) {
		mc := &threadSafeMockClient{}
		p := &AGProvider{client: mc, domainFilter: &endpoint.DomainFilter{}}

		records, err := p.Records(context.Background())
		require.NoError(t, err)
		require.NotNil(t, records)
		assert.Empty(t, records)

		raw, err := json.Marshal(records)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(raw))
	})

	t.Run("records are sorted by DNSName then RecordType", func(t *testing.T) {
		mc := &threadSafeMockClient{
			rules: []string{
				"|z.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|a.domain.com^$dnsrewrite=NOERROR;TXT;\"ok\"",
				"|a.domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
			},
		}
		p := &AGProvider{client: mc, domainFilter: &endpoint.DomainFilter{}}

		records, err := p.Records(context.Background())
		require.NoError(t, err)
		require.Len(t, records, 3)
		assert.Equal(t, "a.domain.com", records[0].DNSName)
		assert.Equal(t, endpoint.RecordTypeA, records[0].RecordType)
		assert.Equal(t, "a.domain.com", records[1].DNSName)
		assert.Equal(t, endpoint.RecordTypeTXT, records[1].RecordType)
		assert.Equal(t, "z.domain.com", records[2].DNSName)
		assert.Equal(t, endpoint.RecordTypeA, records[2].RecordType)
	})
}

func TestValidateDNSName_NonASCIIRune(t *testing.T) {
	err := validateDNSName("münchen.example.com", true, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "'ü'")
}
