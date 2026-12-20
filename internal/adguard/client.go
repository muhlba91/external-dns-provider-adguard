package adguard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

const (
	defaultClientTimeout = 15 * time.Second
	maxResponseBytes     = 16 << 20
	maxErrorBodyBytes    = 1024
)

// Client defines the AdGuard Home HTTP API operations used by the provider.
// See the OpenAPI spec: https://raw.githubusercontent.com/AdguardTeam/AdGuardHome/master/openapi/openapi.yaml
type Client interface {
	// GetFilteringRules retrieves all user filtering rules from AdGuard Home.
	// ctx: Request context for the HTTP call.
	GetFilteringRules(ctx context.Context) ([]string, error)
	// SetFilteringRules replaces the user filtering rules in AdGuard Home.
	// ctx: Request context for the HTTP call.
	// rules: Full list of AdGuard Home filtering rules to store.
	SetFilteringRules(ctx context.Context, rules []string) error
	// Status reports whether AdGuard Home is running.
	// ctx: Request context for the HTTP call.
	Status(ctx context.Context) (bool, error)
}

type httpClient struct {
	hc     *http.Client
	config *Configuration
}

type adguardStatus struct {
	Version string `json:"version"`
	Running bool   `json:"running"`
}

type getFilteringRules struct {
	UserRules []string `json:"user_rules"`
}

type setFilteringRules struct {
	Rules []string `json:"rules"`
}

func newAdguardClient(config *Configuration) (*httpClient, error) {
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = defaultClientTimeout
	}

	hc := http.Client{Timeout: timeout}
	c := &httpClient{
		hc:     &hc,
		config: config,
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	s, err := c.Status(ctx)
	if err != nil {
		return nil, err
	}
	if !s {
		return nil, errors.New("adguard home is not running")
	}

	return c, nil
}

func (c *httpClient) doRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	log.Debugf("making %s request to /%s", method, path)

	req, err := http.NewRequestWithContext(ctx, method, c.config.URL+path, body)
	if err != nil {
		return nil, err
	}

	if c.config.User != "" || c.config.Password != "" {
		req.SetBasicAuth(c.config.User, c.config.Password)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}

	log.Debugf("response code from %s request to %s: %d", method, path, resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		_ = resp.Body.Close()
		snippet := strings.TrimSpace(string(errBody))
		if snippet != "" {
			return nil, fmt.Errorf(
				"%s request to %s was not successful: %d (%s)",
				method,
				path,
				resp.StatusCode,
				snippet,
			)
		}
		return nil, fmt.Errorf("%s request to %s was not successful: %d", method, path, resp.StatusCode)
	}

	return resp, nil
}

func drainBody(r io.Reader) {
	_, _ = io.Copy(io.Discard, io.LimitReader(r, maxErrorBodyBytes))
}

// Status checks whether AdGuard Home is running.
// ctx: Request context for the HTTP call.
func (c *httpClient) Status(ctx context.Context) (bool, error) {
	if c.config.DryRun {
		log.Info("would check adguard configuration")
		return true, nil
	}

	r, err := c.doRequest(ctx, http.MethodGet, "status", nil)
	if err != nil {
		return false, err
	}
	defer func() {
		drainBody(r.Body)
		_ = r.Body.Close()
	}()

	var resp adguardStatus
	if decodeErr := json.NewDecoder(io.LimitReader(r.Body, maxResponseBytes)).Decode(&resp); decodeErr != nil {
		return false, decodeErr
	}
	log.Debugf("retrieved status: %+v", resp)

	return resp.Running, nil
}

// GetFilteringRules retrieves all user filtering rules from AdGuard Home.
// ctx: Request context for the HTTP call.
func (c *httpClient) GetFilteringRules(ctx context.Context) ([]string, error) {
	if c.config.DryRun {
		log.Info("would retrieve rules")
		return []string{}, nil
	}

	r, err := c.doRequest(ctx, http.MethodGet, "filtering/status", nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		drainBody(r.Body)
		_ = r.Body.Close()
	}()

	var resp getFilteringRules
	if decodeErr := json.NewDecoder(io.LimitReader(r.Body, maxResponseBytes)).Decode(&resp); decodeErr != nil {
		return nil, decodeErr
	}
	log.Debugf("retrieved filtering rules: %+v", resp)

	return resp.UserRules, nil
}

// SetFilteringRules replaces the user filtering rules in AdGuard Home.
// ctx: Request context for the HTTP call.
// rules: Full list of AdGuard Home filtering rules to store.
func (c *httpClient) SetFilteringRules(ctx context.Context, rules []string) error {
	if c.config.DryRun {
		log.Infof("would set rules: %+v", rules)
		return nil
	}

	body := setFilteringRules{Rules: rules}
	log.Debugf("sending filtering rules: %s", body)

	b := bytes.NewBuffer(nil)
	if err := json.NewEncoder(b).Encode(body); err != nil {
		return err
	}

	r, err := c.doRequest(ctx, http.MethodPost, "filtering/set_rules", b)
	if err != nil {
		return err
	}
	defer func() {
		drainBody(r.Body)
		_ = r.Body.Close()
	}()

	return nil
}
