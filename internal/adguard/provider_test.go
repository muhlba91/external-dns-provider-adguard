package adguard

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sync"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"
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
	log.Ext1FieldLogger
}

var mockHTTPClient *MockHTTPClient
var testProvider Provider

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
			name:     "url with query parameters rejected",
			hasError: true,
			config: &Configuration{
				URL:    "https://domain.com?foo=bar",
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
			name:         "include and exclude domain filter",
			domainFilter: endpoint.NewDomainFilterWithExclusions([]string{"cluster1.domain.com"}, []string{"blocked.cluster1.domain.com"}),
			expectedJSON: `{"include":["cluster1.domain.com"],"exclude":["blocked.cluster1.domain.com"]}`,
			matches: map[string]bool{
				"app.cluster1.domain.com":     true,
				"blocked.cluster1.domain.com": false,
				"app.cluster2.domain.com":     false,
			},
		},
		{
			name:         "regex domain filter",
			domainFilter: endpoint.NewRegexDomainFilter(regexp.MustCompile(`\.cluster1\.domain\.com$`), regexp.MustCompile(`^internal\.`)),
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
			name:     "A record",
			text:     "|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeA, Targets: []string{"1.1.1.1"}},
		},
		{
			name:     "A record with flags",
			text:     "|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1,important",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeA, Targets: []string{"1.1.1.1"}},
		},
		{
			name:     "AAAA record",
			text:     "|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeAAAA, Targets: []string{"1111:1111::1"}},
		},
		{
			name:     "TXT record",
			text:     "|domain.com^$dnsrewrite=NOERROR;TXT;external-dns-txt",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeTXT, Targets: []string{"external-dns-txt"}},
		},
		{
			name:     "TXT owner record",
			text:     "|whoami.local^$dnsrewrite=NOERROR;TXT;heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route,important",
			endpoint: &endpoint.Endpoint{DNSName: "whoami.local", RecordType: endpoint.RecordTypeTXT, Targets: []string{"heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route"}},
		},
		{
			name:     "TXT owner record without important flag",
			text:     "|whoami.local^$dnsrewrite=NOERROR;TXT;heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route",
			endpoint: &endpoint.Endpoint{DNSName: "whoami.local", RecordType: endpoint.RecordTypeTXT, Targets: []string{"heritage=external-dns,external-dns/owner=default,external-dns/resource=httproute/default/whoami-http-route"}},
		},
		{
			name:     "quoted TXT owner record with important flag",
			text:     "|whoami.local^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\",important",
			endpoint: &endpoint.Endpoint{DNSName: "whoami.local", RecordType: endpoint.RecordTypeTXT, Targets: []string{"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\""}},
		},
		{
			name:     "quoted TXT owner record without important flag",
			text:     "|whoami.local^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\"",
			endpoint: &endpoint.Endpoint{DNSName: "whoami.local", RecordType: endpoint.RecordTypeTXT, Targets: []string{"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/app\""}},
		},
		{
			name:     "long TXT record",
			text:     "|domain.com^$dnsrewrite=NOERROR;TXT;\"external-dns-txt; d=abc; v=...\"",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeTXT, Targets: []string{"\"external-dns-txt; d=abc; v=...\""}},
		},
		{
			name:     "CNAME record",
			text:     "|domain.com^$dnsrewrite=NOERROR;CNAME;other.org",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeCNAME, Targets: []string{"other.org"}},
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
			name:        "unsupported record type",
			text:        "|domain.com^$dnsrewrite=NOERROR;SOA;ns1.domain.com",
			expectedErr: true,
		},
		{
			name:     "wildcard A record",
			text:     "|*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
			endpoint: &endpoint.Endpoint{DNSName: "*.domain.com", RecordType: endpoint.RecordTypeA, Targets: []string{"1.1.1.1"}},
		},
		{
			name:     "SRV record",
			text:     "|_sip._tcp.domain.com^$dnsrewrite=NOERROR;SRV;10 20 5060 sip.domain.com",
			endpoint: &endpoint.Endpoint{DNSName: "_sip._tcp.domain.com", RecordType: endpoint.RecordTypeSRV, Targets: []string{"10 20 5060 sip.domain.com"}},
		},
		{
			name:     "MX record",
			text:     "|domain.com^$dnsrewrite=NOERROR;MX;10 mail.domain.com.",
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeMX, Targets: []string{"10 mail.domain.com."}},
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
			name:     "A record",
			text:     []string{"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1"},
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeA, Targets: []string{"1.1.1.1"}},
		},
		{
			name:     "AAAA record",
			text:     []string{"|domain.com^$dnsrewrite=NOERROR;AAAA;1111:1111::1"},
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeAAAA, Targets: []string{"1111:1111::1"}},
		},
		{
			name:     "TXT record",
			text:     []string{"|domain.com^$dnsrewrite=NOERROR;TXT;external-dns-txt"},
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeTXT, Targets: []string{"external-dns-txt"}},
		},
		{
			name:     "CNAME record",
			text:     []string{"|domain.com^$dnsrewrite=NOERROR;CNAME;other.org"},
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeCNAME, Targets: []string{"other.org"}},
		},
		{
			name: "multiple records",
			text: []string{
				"|domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|domain.com^$dnsrewrite=NOERROR;A;2.2.2.2",
			},
			endpoint: &endpoint.Endpoint{DNSName: "domain.com", RecordType: endpoint.RecordTypeA, Targets: []string{"1.1.1.1", "2.2.2.2"}},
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
			requestError: fmt.Errorf("error"),
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d. %s", i+1, tc.name), func(t *testing.T) {
			mockHTTPClient = &MockHTTPClient{
				testCase: tc,
				t:        t,
			}
			testProvider = &AGProvider{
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
			name:         "rejects newline injection in DNSName",
			hasError:     true,
			domainFilter: *endpoint.NewDomainFilter([]string{"domain.com"}),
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
			name:         "rejects pattern breakout in DNSName",
			hasError:     true,
			domainFilter: *endpoint.NewDomainFilter([]string{"domain.com"}),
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
			name:         "rejects newline injection in Target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects unquoted comma modifier injection in TXT target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "app.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"hello,badfilter"},
					},
				},
			},
		},
		{
			name:         "rejects quote breakout modifier injection in TXT target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects invalid A record target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects invalid AAAA record target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects wildcard CNAME target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects invalid MX target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "rejects invalid SRV target",
			hasError:     true,
			domainFilter: endpoint.DomainFilter{},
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
			name:         "accepts valid wildcard, MX, SRV, and quoted TXT endpoints",
			hasError:     false,
			domainFilter: endpoint.DomainFilter{},
			exactOrder:   true,
			rules: []string{
				"|*.domain.com^$dnsrewrite=NOERROR;A;1.1.1.1",
				"|_sip._tcp.domain.com^$dnsrewrite=NOERROR;SRV;10 20 5060 .",
				"|domain.com^$dnsrewrite=NOERROR;MX;10 mail.domain.com.",
				"|domain.com^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=c1\"",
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
						Targets:    []string{"\"heritage=external-dns,external-dns/owner=c1\""},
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
			setError: fmt.Errorf("set failed"),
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
			requestError: fmt.Errorf("error"),
		},
		{
			name:          "nil changes skips api calls",
			hasError:      false,
			domainFilter:  endpoint.DomainFilter{},
			changes:       nil,
			expectNoCalls: true,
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
				"|c.domain.com^$dnsrewrite=NOERROR;TXT;\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/c\"",
			},
			changes: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "c.domain.com",
						RecordType: endpoint.RecordTypeTXT,
						Targets:    []string{"\"heritage=external-dns,external-dns/owner=cluster1,external-dns/resource=ingress/default/c\""},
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
			mockHTTPClient = &MockHTTPClient{
				testCase: tc,
				t:        t,
			}
			testProvider = &AGProvider{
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
			if tc.expectNoCalls {
				require.False(t, mockHTTPClient.getCalled)
				require.False(t, mockHTTPClient.setCalled)
			} else if !tc.hasError {
				require.True(t, mockHTTPClient.getCalled)
				require.True(t, mockHTTPClient.setCalled)
			} else if tc.setError == nil {
				require.False(t, mockHTTPClient.setCalled)
			} else {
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

func TestApplyChangesConcurrentAndNoSliceAliasing(t *testing.T) {
	mc := &threadSafeMockClient{}
	p := &AGProvider{
		Configuration: &Configuration{},
		client:        mc,
		domainFilter:  &endpoint.DomainFilter{},
	}

	// Verify caller slices with spare capacity are not mutated by ApplyChanges.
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

	// Verify concurrent ApplyChanges and Records do not race or lose updates.
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers*2)
	for i := range workers {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			ep := endpoint.NewEndpoint(fmt.Sprintf("w%d.domain.com", idx), endpoint.RecordTypeA, fmt.Sprintf("10.0.0.%d", idx+1))
			if err := p.ApplyChanges(context.Background(), &plan.Changes{Create: []*endpoint.Endpoint{ep}}); err != nil {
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
