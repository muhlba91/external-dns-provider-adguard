package adguard //nolint:testpackage // tests unexported http client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAdguardClient(t *testing.T) {
	t.Run("running true succeeds", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/control/status", r.URL.Path)
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Empty(t, r.Header.Get("Authorization"))
			assert.Empty(t, r.Header.Get("Content-Type"))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"version":"0.107.0","running":true}`))
		}))
		defer srv.Close()

		c, err := newAdguardClient(&Configuration{URL: srv.URL + "/control/"})
		require.NoError(t, err)
		require.NotNil(t, c)
	})

	t.Run("running false fails closed with non-nil error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"version":"0.107.0","running":false}`))
		}))
		defer srv.Close()

		c, err := newAdguardClient(&Configuration{URL: srv.URL + "/control/"})
		require.Nil(t, c)
		require.ErrorContains(t, err, "not running")
	})

	t.Run("non-200 status includes body snippet", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("invalid credentials\n"))
		}))
		defer srv.Close()

		c, err := newAdguardClient(&Configuration{URL: srv.URL + "/control/"})
		require.Nil(t, c)
		require.ErrorContains(t, err, "401")
		require.ErrorContains(t, err, "invalid credentials")
	})

	t.Run("timeout aborts stalled server", func(t *testing.T) {
		done := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			<-done
			w.WriteHeader(http.StatusOK)
		}))
		defer func() {
			close(done)
			srv.Close()
		}()

		c, err := newAdguardClient(&Configuration{
			URL:     srv.URL + "/control/",
			Timeout: 50 * time.Millisecond,
		})
		require.Nil(t, c)
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}

func TestHTTPClient_Operations(t *testing.T) {
	var savedRules []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "admin", user)
		assert.Equal(t, "secret", pass)

		switch r.URL.Path {
		case "/control/status":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"running":true}`))
		case "/control/filtering/status":
			assert.Equal(t, http.MethodGet, r.Method)
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(getFilteringRules{UserRules: savedRules})
		case "/control/filtering/set_rules":
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
			var body setFilteringRules
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			savedRules = body.Rules
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := newAdguardClient(&Configuration{
		URL:      srv.URL + "/control/",
		User:     "admin",
		Password: "secret",
		Timeout:  5 * time.Second,
	})
	require.NoError(t, err)

	want := []string{"|app.example.com^$dnsrewrite=NOERROR;A;1.2.3.4,important"}
	require.NoError(t, c.SetFilteringRules(context.Background(), want))

	got, err := c.GetFilteringRules(context.Background())
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestHTTPClient_DryRun(t *testing.T) {
	c, err := newAdguardClient(&Configuration{
		URL:    "https://domain.com/control/",
		DryRun: true,
	})
	require.NoError(t, err)

	running, err := c.Status(context.Background())
	require.NoError(t, err)
	assert.True(t, running)

	rules, err := c.GetFilteringRules(context.Background())
	require.NoError(t, err)
	assert.Empty(t, rules)

	require.NoError(
		t,
		c.SetFilteringRules(context.Background(), []string{"|a.example.com^$dnsrewrite=NOERROR;A;1.1.1.1"}),
	)
}
