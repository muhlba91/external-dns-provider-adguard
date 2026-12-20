package server_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/server"
	"github.com/muhlba91/external-dns-provider-adguard/pkg/webhook"
)

const (
	webhookMediaType = "application/external.dns.webhook+json;version=1"
	plainContentType = "text/plain; charset=utf-8"
)

type testCase struct {
	name                      string
	healthOK                  bool
	returnRecords             []*endpoint.Endpoint
	returnAdjustedEndpoints   []*endpoint.Endpoint
	returnDomainFilter        endpoint.DomainFilter
	hasError                  error
	method                    string
	path                      string
	headers                   map[string]string
	body                      string
	expectedStatusCode        int
	expectedResponseHeaders   map[string]string
	expectedBody              string
	expectedChanges           *plan.Changes
	expectedEndpointsToAdjust []*endpoint.Endpoint
}

type mockProvider struct {
	mu       sync.Mutex
	t        *testing.T
	testCase testCase
}

func (m *mockProvider) setCase(t *testing.T, tc testCase) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = t
	m.testCase = tc
}

func (m *mockProvider) Health(_ context.Context) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.testCase.healthOK
}

func (m *mockProvider) Records(_ context.Context) ([]*endpoint.Endpoint, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.testCase.returnRecords, m.testCase.hasError
}

func (m *mockProvider) ApplyChanges(_ context.Context, changes *plan.Changes) error {
	m.mu.Lock()
	tc := m.testCase
	t := m.t
	m.mu.Unlock()

	if tc.hasError != nil {
		return tc.hasError
	}
	assert.Equal(t, tc.expectedChanges, changes)
	return nil
}

func (m *mockProvider) AdjustEndpoints(endpoints []*endpoint.Endpoint) ([]*endpoint.Endpoint, error) {
	m.mu.Lock()
	tc := m.testCase
	t := m.t
	m.mu.Unlock()

	if tc.hasError != nil {
		return nil, tc.hasError
	}
	assert.Equal(t, tc.expectedEndpointsToAdjust, endpoints)
	return tc.returnAdjustedEndpoints, nil
}

func (m *mockProvider) GetDomainFilter() endpoint.DomainFilterInterface {
	m.mu.Lock()
	defer m.mu.Unlock()
	df := m.testCase.returnDomainFilter
	return &df
}

func startTestServers(t *testing.T) (string, string, *mockProvider) {
	t.Helper()
	log.SetLevel(log.DebugLevel)

	mp := &mockProvider{}
	hook := webhook.New(mp)
	cfg := configuration.Config{
		ServerHost:         "127.0.0.1",
		ServerPort:         0,
		HealthzHost:        "127.0.0.1",
		HealthzPort:        0,
		ServerReadTimeout:  5 * time.Second,
		ServerWriteTimeout: 5 * time.Second,
	}

	srv, _, err := server.Init(cfg, hook)
	require.NoError(t, err)
	healthz, _, err := server.InitHealthz(cfg, hook)
	require.NoError(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		_ = healthz.Shutdown(ctx)
	})

	return "http://" + srv.Addr, "http://" + healthz.Addr, mp
}

func executeRequests(t *testing.T, baseURL string, mp *mockProvider, testCases []testCase) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mp.setCase(t, tc)

			var bodyReader io.Reader
			if tc.body != "" {
				bodyReader = strings.NewReader(tc.body)
			}

			req, err := http.NewRequestWithContext(context.Background(), tc.method, baseURL+tc.path, bodyReader)
			require.NoError(t, err)

			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, tc.expectedStatusCode, resp.StatusCode)

			for k, v := range tc.expectedResponseHeaders {
				assert.Equal(t, v, resp.Header.Get(k))
			}

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			if tc.expectedBody != "" {
				assert.Equal(t, tc.expectedBody, strings.TrimSpace(string(body)))
			}
		})
	}
}

func TestInit_BindError(t *testing.T) {
	mp := &mockProvider{}
	hook := webhook.New(mp)
	cfg := configuration.Config{
		ServerHost:  "127.0.0.1",
		ServerPort:  0,
		HealthzHost: "127.0.0.1",
		HealthzPort: 0,
	}

	srv, _, err := server.Init(cfg, hook)
	require.NoError(t, err)
	defer func() { _ = srv.Close() }()

	badCfg := cfg
	badCfg.ServerHost = "256.256.256.256"
	_, _, err = server.Init(badCfg, hook)
	require.Error(t, err)

	badCfg.HealthzHost = "256.256.256.256"
	_, _, err = server.InitHealthz(badCfg, hook)
	require.Error(t, err)
}

func TestHealth(t *testing.T) {
	_, healthzURL, mp := startTestServers(t)

	testCases := []testCase{
		{
			name:               "livez ok when healthy",
			healthOK:           true,
			method:             http.MethodGet,
			path:               "/livez",
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "livez ok when upstream unhealthy",
			healthOK:           false,
			method:             http.MethodGet,
			path:               "/livez",
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "health ok",
			healthOK:           true,
			method:             http.MethodGet,
			path:               "/healthz",
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "health unavailable",
			healthOK:           false,
			method:             http.MethodGet,
			path:               "/healthz",
			expectedStatusCode: http.StatusServiceUnavailable,
		},
	}

	executeRequests(t, healthzURL, mp, testCases)
}

func TestRecords(t *testing.T) {
	baseURL, _, mp := startTestServers(t)

	testCases := []testCase{
		{
			name: "valid case",
			returnRecords: []*endpoint.Endpoint{
				{
					DNSName:    "test.example.com",
					Targets:    []string{"1.2.3.4"},
					RecordType: "A",
					RecordTTL:  3600,
					Labels: map[string]string{
						"label1": "value1",
					},
				},
			},
			method:             http.MethodGet,
			headers:            map[string]string{"Accept": webhookMediaType},
			path:               "/records",
			expectedStatusCode: http.StatusOK,
			expectedResponseHeaders: map[string]string{
				"Content-Type": webhookMediaType,
				"Vary":         "Accept",
			},
			expectedBody: `[{"dnsName":"test.example.com","targets":["1.2.3.4"],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1"}}]`,
		},
		{
			name:               "no accept header",
			method:             http.MethodGet,
			path:               "/records",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide an accept header",
		},
		{
			name:               "wrong accept header",
			method:             http.MethodGet,
			headers:            map[string]string{"Accept": "invalid"},
			path:               "/records",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a valid versioned media type in the accept header: unsupported media type version; supported media types are: 'application/external.dns.webhook+json;version=1'",
		},
		{
			name:               "backend error",
			hasError:           errors.New("backend error"),
			method:             http.MethodGet,
			headers:            map[string]string{"Accept": webhookMediaType},
			path:               "/records",
			expectedStatusCode: http.StatusInternalServerError,
		},
	}

	executeRequests(t, baseURL, mp, testCases)
}

func TestApplyChanges(t *testing.T) {
	baseURL, _, mp := startTestServers(t)

	testCases := []testCase{
		{
			name:               "valid case",
			method:             http.MethodPost,
			headers:            map[string]string{"Content-Type": webhookMediaType},
			path:               "/records",
			body:               `{"Create":[{"dnsName":"test.example.com","targets":["11.11.11.11"],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1","label2":"value2"}}]}`,
			expectedStatusCode: http.StatusNoContent,
			expectedChanges: &plan.Changes{
				Create: []*endpoint.Endpoint{
					{
						DNSName:    "test.example.com",
						Targets:    []string{"11.11.11.11"},
						RecordType: "A",
						RecordTTL:  3600,
						Labels: map[string]string{
							"label1": "value1",
							"label2": "value2",
						},
					},
				},
			},
		},
		{
			name:    "valid case with updates",
			method:  http.MethodPost,
			headers: map[string]string{"Content-Type": webhookMediaType},
			path:    "/records",
			body: `{"UpdateOld":[{"dnsName":"test.example.com","targets":["11.11.11.11"],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1"}}],` +
				`"UpdateNew":[{"dnsName":"test.example.com","targets":["22.22.22.22"],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1"}}]}`,
			expectedStatusCode: http.StatusNoContent,
			expectedChanges: &plan.Changes{
				UpdateOld: []*endpoint.Endpoint{
					{
						DNSName:    "test.example.com",
						Targets:    []string{"11.11.11.11"},
						RecordType: "A",
						RecordTTL:  3600,
						Labels:     map[string]string{"label1": "value1"},
					},
				},
				UpdateNew: []*endpoint.Endpoint{
					{
						DNSName:    "test.example.com",
						Targets:    []string{"22.22.22.22"},
						RecordType: "A",
						RecordTTL:  3600,
						Labels:     map[string]string{"label1": "value1"},
					},
				},
			},
		},
		{
			name:               "no content type header",
			method:             http.MethodPost,
			path:               "/records",
			expectedStatusCode: http.StatusUnsupportedMediaType,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a content type",
		},
		{
			name:               "wrong content type header",
			method:             http.MethodPost,
			headers:            map[string]string{"Content-Type": "invalid"},
			path:               "/records",
			expectedStatusCode: http.StatusUnsupportedMediaType,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a valid versioned media type in the content type: unsupported media type version; supported media types are: 'application/external.dns.webhook+json;version=1'",
		},
		{
			name:   "invalid json",
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/records",
			body:               "invalid",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "invalid request body",
		},
		{
			name:     "backend error",
			hasError: errors.New("backend error"),
			method:   http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/records",
			body:               `{"Create":[{"dnsName":"test.example.com","targets":["11.11.11.11"],"recordType":"A"}]}`,
			expectedStatusCode: http.StatusInternalServerError,
		},
		{
			name:               "request body exceeds limit",
			method:             http.MethodPost,
			headers:            map[string]string{"Content-Type": webhookMediaType},
			path:               "/records",
			body:               `{"Create":[{"dnsName":"` + strings.Repeat("a", 16<<20) + `"}]}`,
			expectedStatusCode: http.StatusRequestEntityTooLarge,
			expectedBody:       "request body too large",
		},
	}

	executeRequests(t, baseURL, mp, testCases)
}

func TestAdjustEndpoints(t *testing.T) {
	baseURL, _, mp := startTestServers(t)

	testCases := []testCase{
		{
			name: "happy case",
			returnAdjustedEndpoints: []*endpoint.Endpoint{
				{
					DNSName:    "adjusted.example.com",
					Targets:    []string{"1.2.3.4"},
					RecordType: "A",
					RecordTTL:  3600,
					Labels:     map[string]string{"label1": "value1"},
				},
			},
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/adjustendpoints",
			body:               `[{"dnsName":"toadjust.example.com","targets":[],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1"}}]`,
			expectedStatusCode: http.StatusOK,
			expectedResponseHeaders: map[string]string{
				"Content-Type": webhookMediaType,
				"Vary":         "Accept",
			},
			expectedBody: `[{"dnsName":"adjusted.example.com","targets":["1.2.3.4"],"recordType":"A","recordTTL":3600,"labels":{"label1":"value1"}}]`,
			expectedEndpointsToAdjust: []*endpoint.Endpoint{
				{
					DNSName:    "toadjust.example.com",
					Targets:    []string{},
					RecordType: "A",
					RecordTTL:  3600,
					Labels:     map[string]string{"label1": "value1"},
				},
			},
		},
		{
			name:               "no content type header",
			method:             http.MethodPost,
			headers:            map[string]string{"Accept": webhookMediaType},
			path:               "/adjustendpoints",
			expectedStatusCode: http.StatusUnsupportedMediaType,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a content type",
		},
		{
			name:   "wrong content type header",
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": "invalid",
				"Accept":       webhookMediaType,
			},
			path:               "/adjustendpoints",
			expectedStatusCode: http.StatusUnsupportedMediaType,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a valid versioned media type in the content type: unsupported media type version; supported media types are: 'application/external.dns.webhook+json;version=1'",
		},
		{
			name:               "no accept header",
			method:             http.MethodPost,
			headers:            map[string]string{"Content-Type": webhookMediaType},
			path:               "/adjustendpoints",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide an accept header",
		},
		{
			name:   "wrong accept header",
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       "invalid",
			},
			path:               "/adjustendpoints",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a valid versioned media type in the accept header: unsupported media type version; supported media types are: 'application/external.dns.webhook+json;version=1'",
		},
		{
			name:   "invalid json with percent sign",
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/adjustendpoints",
			body:               "%invalid",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "invalid request body",
		},
		{
			name:     "backend error",
			hasError: errors.New("adjust error"),
			method:   http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/adjustendpoints",
			body:               `[]`,
			expectedStatusCode: http.StatusInternalServerError,
		},
		{
			name:   "request body exceeds limit",
			method: http.MethodPost,
			headers: map[string]string{
				"Content-Type": webhookMediaType,
				"Accept":       webhookMediaType,
			},
			path:               "/adjustendpoints",
			body:               `[{"dnsName":"` + strings.Repeat("a", 16<<20) + `"}]`,
			expectedStatusCode: http.StatusRequestEntityTooLarge,
			expectedBody:       "request body too large",
		},
	}

	executeRequests(t, baseURL, mp, testCases)
}

func TestNegotiate(t *testing.T) {
	baseURL, _, mp := startTestServers(t)

	testCases := []testCase{
		{
			name:               "happy case",
			returnDomainFilter: *endpoint.NewDomainFilter([]string{"a.de"}),
			method:             http.MethodGet,
			headers:            map[string]string{"Accept": webhookMediaType},
			path:               "/",
			expectedStatusCode: http.StatusOK,
			expectedResponseHeaders: map[string]string{
				"Content-Type": webhookMediaType,
				"Vary":         "Accept",
			},
			expectedBody: `{"include":["a.de"]}`,
		},
		{
			name:               "no accept header",
			method:             http.MethodGet,
			path:               "/",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide an accept header",
		},
		{
			name:               "wrong accept header",
			method:             http.MethodGet,
			headers:            map[string]string{"Accept": "invalid"},
			path:               "/",
			expectedStatusCode: http.StatusNotAcceptable,
			expectedResponseHeaders: map[string]string{
				"Content-Type":           plainContentType,
				"X-Content-Type-Options": "nosniff",
			},
			expectedBody: "client must provide a valid versioned media type in the accept header: unsupported media type version; supported media types are: 'application/external.dns.webhook+json;version=1'",
		},
	}

	executeRequests(t, baseURL, mp, testCases)
}

func TestShutdownGracefully_OnServerError(t *testing.T) {
	errCh := make(chan error, 1)
	wantErr := errors.New("serve failed")
	errCh <- wantErr

	err := server.ShutdownGracefully(nil, nil, errCh, nil)
	require.ErrorIs(t, err, wantErr)
}
