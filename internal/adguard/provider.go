package adguard

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
	"golang.org/x/exp/maps"
	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"
	"sigs.k8s.io/external-dns/provider"
)

// Provider interface for interfacing with Adguard
type Provider interface {
	provider.Provider
	Health(ctx context.Context) bool
}

const (
	dnsRewritePrefix = "^$dnsrewrite=NOERROR;"
	maxDNSNameLength = 253
	maxDNSLabelLen   = 63
	mxFieldCount     = 2
	srvFieldCount    = 4
)

// Provider type for interfacing with Adguard
type AGProvider struct {
	provider.BaseProvider

	Configuration *Configuration

	mu           sync.RWMutex
	client       Client
	domainFilter *endpoint.DomainFilter
}

var (
	errNotManaged = fmt.Errorf("not managed by external-dns")
)

// NewAdguardProvider initializes a new provider
func NewAdguardProvider(domainFilter *endpoint.DomainFilter, config *Configuration) (Provider, error) {
	if config == nil {
		return nil, errors.New("adguard configuration must not be nil")
	}

	cfg := *config
	normalizedURL, err := normalizeAdguardURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid adguard url: %w", err)
	}
	cfg.URL = normalizedURL

	if parsedURL, err := url.Parse(cfg.URL); err == nil {
		log.Debugf("using adguard at %s", parsedURL.Redacted())
		if parsedURL.Scheme == "http" && (cfg.User != "" || cfg.Password != "") {
			log.Warn("adguard url uses cleartext http with basic authentication")
		}
	}

	c, err := newAdguardClient(&cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create the adguard client: %w", err)
	}

	if domainFilter == nil {
		domainFilter = &endpoint.DomainFilter{}
	}

	p := &AGProvider{
		Configuration: &cfg,
		client:        c,
		domainFilter:  domainFilter,
	}

	return p, nil
}

func normalizeAdguardURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("url %q must include http or https scheme and host", u.Redacted())
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("url %q must not include query parameters or fragments", u.Redacted())
	}

	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	if !strings.HasSuffix(u.Path, "/control/") {
		u.Path += "control/"
	}

	return u.String(), nil
}

// GetDomainFilter returns the configured domain filter.
func (p *AGProvider) GetDomainFilter() endpoint.DomainFilterInterface {
	if p.domainFilter == nil {
		return &endpoint.DomainFilter{}
	}
	return p.domainFilter
}

// Health checks if AdGuard is available
func (p *AGProvider) Health(ctx context.Context) bool {
	s, err := p.client.Status(ctx)
	if err != nil {
		log.WithError(err).Warn("adguard health check failed")
		return false
	}
	return s
}

// ApplyChanges syncs the desired state with Adguard
func (p *AGProvider) ApplyChanges(ctx context.Context, changes *plan.Changes) error {
	log.Debugf("received changes: %+v", changes)

	if !hasMatchingChanges(changes, p.domainFilter) {
		log.Debug("no changes to apply")
		return nil
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	or, err := p.client.GetFilteringRules(ctx)
	if err != nil {
		return err
	}

	// resulting rules
	rr := make([]string, 0)
	// list of endpoints to create - endpoints are referenced by dns name and record type
	eps := make(map[string]*endpoint.Endpoint)

	// collect all non-managed rules and existing endpoints managed by external-dns
	for _, r := range or {
		ep, err := deserializeToEndpoint(r)
		if err != nil {
			// rules not managed by external-dns are kept
			if errors.Is(err, errNotManaged) {
				rr = append(rr, r)
				continue
			}
			return fmt.Errorf("failed to parse rule %s: %w", r, err)
		}

		// preserve rules outside this instance's domain filter verbatim
		if !p.domainFilter.Match(ep.DNSName) {
			rr = append(rr, r)
			continue
		}

		epk := endpointKey(ep)
		if eps[epk] != nil {
			for _, t := range ep.Targets {
				if !slices.Contains(eps[epk].Targets, t) {
					eps[epk].Targets = append(eps[epk].Targets, t)
				}
			}
		} else {
			eps[epk] = ep
		}
	}

	// delete all records to be updated or deleted
	for _, list := range [][]*endpoint.Endpoint{changes.UpdateOld, changes.Delete} {
		for _, dep := range list {
			if dep == nil {
				continue
			}
			if !p.domainFilter.Match(dep.DNSName) {
				log.Debugf("skipping out-of-filter endpoint: %s", dep)
				continue
			}
			epk := endpointKey(dep)
			if ep, ok := eps[epk]; ok {
				for _, t := range dep.Targets {
					for i, target := range ep.Targets {
						if target == t {
							ep.Targets = append(ep.Targets[:i], ep.Targets[i+1:]...)
							log.Debugf("deleting target %s for %s %s", t, dep.DNSName, dep.RecordType)
							break
						}
					}
					if len(ep.Targets) == 0 {
						delete(eps, epk)
						log.Debugf("deleting rule %s %s", dep.DNSName, dep.RecordType)
						break
					}
				}
			}
		}
	}

	// add all endpoints and targets to be created
	for _, list := range [][]*endpoint.Endpoint{changes.Create, changes.UpdateNew} {
		for _, cep := range list {
			if cep == nil {
				continue
			}
			if !p.domainFilter.Match(cep.DNSName) {
				log.Debugf("skipping out-of-filter endpoint: %s", cep)
				continue
			}
			if !endpointSupported(cep) {
				log.Warnf("requested unsupported endpoint creation: %s", cep)
				continue
			}
			if err := validateEndpoint(cep); err != nil {
				return fmt.Errorf("invalid endpoint %q (%s): %w", cep.DNSName, cep.RecordType, err)
			}

			epk := endpointKey(cep)
			if ep, ok := eps[epk]; ok {
				for _, t := range cep.Targets {
					if !slices.Contains(ep.Targets, t) {
						ep.Targets = append(ep.Targets, t)
					}
				}
				log.Debugf("adding target %s to existing rule for %s %s", cep.Targets, ep.DNSName, ep.RecordType)
			} else {
				targets := make(endpoint.Targets, 0, len(cep.Targets))
				for _, t := range cep.Targets {
					if !slices.Contains(targets, t) {
						targets = append(targets, t)
					}
				}
				ep = &endpoint.Endpoint{
					DNSName:    cep.DNSName,
					RecordType: cep.RecordType,
					Targets:    targets,
				}
				eps[epk] = ep
				log.Debugf("adding rule %s", cep)
			}
		}
	}

	// convert endpoints to rules in deterministic order
	managed := make([]string, 0, len(eps))
	for _, e := range eps {
		managed = append(managed, serializeToString(e, p.Configuration.DNSEntryFlags())...)
	}
	slices.Sort(managed)
	rr = append(rr, managed...)

	return p.client.SetFilteringRules(ctx, rr)
}

// Records reads all endpoints from Adguard
func (p *AGProvider) Records(ctx context.Context) ([]*endpoint.Endpoint, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	resp, err := p.client.GetFilteringRules(ctx)
	if err != nil {
		return nil, err
	}

	// deserialize all endpoints managed by external-dns
	// endpoints are referenced by dns name and record type
	eps := make(map[string]*endpoint.Endpoint)
	for _, rule := range resp {
		ep, err := deserializeToEndpoint(rule)
		if err != nil {
			// unmanaged rules are ignored
			if errors.Is(err, errNotManaged) {
				continue
			}
			return nil, err
		}

		if !p.domainFilter.Match(ep.DNSName) {
			continue
		}

		epk := endpointKey(ep)
		if eep, ok := eps[epk]; ok {
			for _, t := range ep.Targets {
				if !slices.Contains(eep.Targets, t) {
					eep.Targets = append(eep.Targets, t)
				}
			}
			log.Debugf("found target %s for existing rule for %s %s", ep.Targets, ep.DNSName, ep.RecordType)
		} else {
			eps[epk] = ep
			log.Debugf("found rule %s", ep)
		}
	}

	return maps.Values(eps), nil
}

func endpointKey(e *endpoint.Endpoint) string {
	return e.DNSName + "\x00" + e.RecordType
}

func hasMatchingChanges(changes *plan.Changes, filter *endpoint.DomainFilter) bool {
	if changes == nil {
		return false
	}
	for _, list := range [][]*endpoint.Endpoint{changes.Create, changes.UpdateOld, changes.UpdateNew, changes.Delete} {
		for _, ep := range list {
			if ep != nil && filter.Match(ep.DNSName) {
				return true
			}
		}
	}
	return false
}

func endpointSupported(e *endpoint.Endpoint) bool {
	// Adguard does not have any restriction, and we can allow all upstream/external-dns ones
	return e.RecordType == endpoint.RecordTypeA ||
		e.RecordType == endpoint.RecordTypeTXT ||
		e.RecordType == endpoint.RecordTypeAAAA ||
		e.RecordType == endpoint.RecordTypeCNAME ||
		e.RecordType == endpoint.RecordTypeSRV ||
		e.RecordType == endpoint.RecordTypeNS ||
		e.RecordType == endpoint.RecordTypePTR ||
		e.RecordType == endpoint.RecordTypeMX
}

func validateEndpoint(e *endpoint.Endpoint) error {
	if err := validateDNSName(e.DNSName, true); err != nil {
		return err
	}
	for _, t := range e.Targets {
		if err := validateTarget(e.RecordType, t, true); err != nil {
			return err
		}
	}
	return nil
}

func validateDNSName(name string, allowWildcard bool) error {
	if name == "" || containsControlChar(name) {
		return fmt.Errorf("invalid dns name %q", name)
	}
	trimmed := strings.TrimSuffix(name, ".")
	if trimmed == "" || len(trimmed) > maxDNSNameLength {
		return fmt.Errorf("invalid dns name %q", name)
	}
	if strings.HasPrefix(trimmed, "*.") {
		if !allowWildcard {
			return fmt.Errorf("wildcard not allowed in %q", name)
		}
		trimmed = strings.TrimPrefix(trimmed, "*.")
		if trimmed == "" {
			return fmt.Errorf("invalid dns name %q", name)
		}
	}
	for _, label := range strings.Split(trimmed, ".") {
		if len(label) == 0 || len(label) > maxDNSLabelLen {
			return fmt.Errorf("invalid dns label %q in %q", label, name)
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return fmt.Errorf("invalid dns label %q in %q", label, name)
		}
		for i := range len(label) {
			c := label[i]
			isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
			if !isAlphaNum && c != '-' && c != '_' {
				return fmt.Errorf("invalid character %q in dns name %q", c, name)
			}
		}
	}
	return nil
}

func validateTarget(recordType, target string, strictTXT bool) error {
	if target == "" || containsControlChar(target) {
		return fmt.Errorf("invalid target %q", target)
	}
	switch recordType {
	case endpoint.RecordTypeA:
		addr, err := netip.ParseAddr(target)
		if err != nil || !addr.Is4() || addr.Zone() != "" {
			return fmt.Errorf("invalid ipv4 address %q", target)
		}
		return nil
	case endpoint.RecordTypeAAAA:
		addr, err := netip.ParseAddr(target)
		if err != nil || !addr.Is6() || addr.Is4In6() || addr.Zone() != "" {
			return fmt.Errorf("invalid ipv6 address %q", target)
		}
		return nil
	case endpoint.RecordTypeCNAME, endpoint.RecordTypeNS, endpoint.RecordTypePTR:
		return validateDNSName(target, false)
	case endpoint.RecordTypeMX:
		fields := strings.Fields(target)
		if len(fields) != mxFieldCount {
			return fmt.Errorf("invalid mx target %q", target)
		}
		if _, err := strconv.ParseUint(fields[0], 10, 16); err != nil {
			return fmt.Errorf("invalid mx preference in %q: %w", target, err)
		}
		return validateDNSName(fields[1], false)
	case endpoint.RecordTypeSRV:
		fields := strings.Fields(target)
		if len(fields) != srvFieldCount {
			return fmt.Errorf("invalid srv target %q", target)
		}
		for _, num := range fields[:3] {
			if _, err := strconv.ParseUint(num, 10, 16); err != nil {
				return fmt.Errorf("invalid srv numeric field in %q: %w", target, err)
			}
		}
		if fields[3] == "." {
			return nil
		}
		return validateDNSName(fields[3], false)
	case endpoint.RecordTypeTXT:
		if strictTXT || strings.HasPrefix(target, "\"") {
			return validateTXTTarget(target)
		}
		return nil
	default:
		return fmt.Errorf("unsupported record type %q", recordType)
	}
}

func validateTXTTarget(target string) error {
	if strings.HasPrefix(target, "\"") {
		if len(target) < 2 || !strings.HasSuffix(target, "\"") {
			return fmt.Errorf("unterminated quoted txt target %q", target)
		}
		inner := target[1 : len(target)-1]
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\\' && i+1 < len(inner) {
				i++
				continue
			}
			if inner[i] == '"' {
				return fmt.Errorf("unescaped quote in txt target %q", target)
			}
		}
		return nil
	}
	if strings.Contains(target, ",") {
		return fmt.Errorf("unquoted comma in txt target %q", target)
	}
	return nil
}

func containsControlChar(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func deserializeToEndpoint(rule string) (*endpoint.Endpoint, error) {
	// format: "|DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET(,important)"
	if !strings.HasPrefix(rule, "|") || strings.HasPrefix(rule, "||") {
		return nil, errNotManaged
	}

	domain, rest, ok := strings.Cut(rule[1:], dnsRewritePrefix)
	if !ok {
		return nil, errNotManaged
	}
	if err := validateDNSName(domain, true); err != nil {
		return nil, errNotManaged
	}

	recordType, rawTarget, ok := strings.Cut(rest, ";")
	if !ok {
		return nil, errNotManaged
	}

	// strip only the provider's modifier so commas inside TXT values stay intact
	t := strings.TrimSuffix(rawTarget, importantFlag)

	r := &endpoint.Endpoint{
		RecordType: recordType,
		DNSName:    domain,
		Targets:    endpoint.Targets{t},
	}
	if !endpointSupported(r) {
		return nil, errNotManaged
	}
	if err := validateTarget(recordType, t, false); err != nil {
		return nil, errNotManaged
	}

	return r, nil
}

func serializeToString(e *endpoint.Endpoint, f string) []string {
	r := make([]string, 0, len(e.Targets))
	for _, t := range e.Targets {
		// format: "|DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET(,additional_flags)"
		r = append(r, fmt.Sprintf("|%s%s%s;%s%s", e.DNSName, dnsRewritePrefix, e.RecordType, t, f))
	}
	return r
}
