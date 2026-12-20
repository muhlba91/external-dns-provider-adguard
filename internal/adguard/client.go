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

// Client interface for interacting with Adguard
// See the OpenAPI spec: https://raw.githubusercontent.com/AdguardTeam/AdGuardHome/master/openapi/openapi.yaml
type Client interface {
	GetFilteringRules(ctx context.Context) ([]string, error)
	SetFilteringRules(ctx context.Context, rules []string) error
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

	//nolint:gosec // adguard home url is operator-configured via ADGUARD_URL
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
			return nil, fmt.Errorf("%s request to %s was not successful: %d (%s)", method, path, resp.StatusCode, snippet)
		}
		return nil, fmt.Errorf("%s request to %s was not successful: %d", method, path, resp.StatusCode)
	}

	return resp, nil
}

func (c *httpClient) Status(ctx context.Context) (bool, error) {
	if c.config.DryRun {
		log.Info("would check adguard configuration")
		return true, nil
	}

	r, err := c.doRequest(ctx, http.MethodGet, "status", nil)
	if err != nil {
		return false, err
	}
	defer r.Body.Close()

	var resp adguardStatus
	if err := json.NewDecoder(io.LimitReader(r.Body, maxResponseBytes)).Decode(&resp); err != nil {
		return false, err
	}
	log.Debugf("retrieved status: %+v", resp)

	return resp.Running, nil
}

func (c *httpClient) GetFilteringRules(ctx context.Context) ([]string, error) {
	if c.config.DryRun {
		log.Info("would retrieve rules")
		return []string{}, nil
	}

	r, err := c.doRequest(ctx, http.MethodGet, "filtering/status", nil)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	var resp getFilteringRules
	if err := json.NewDecoder(io.LimitReader(r.Body, maxResponseBytes)).Decode(&resp); err != nil {
		return nil, err
	}
	log.Debugf("retrieved filtering rules: %+v", resp)

	return resp.UserRules, nil
}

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
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, maxErrorBodyBytes))
	_ = r.Body.Close()

	return nil
}
