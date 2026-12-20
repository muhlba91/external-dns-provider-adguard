package adguard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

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

// Provider type for interfacing with Adguard
type AGProvider struct {
	provider.BaseProvider

	Configuration *Configuration

	client       Client
	domainFilter *endpoint.DomainFilter
}

var (
	errNotManaged = fmt.Errorf("not managed by external-dns")
)

// NewAdguardProvider initializes a new provider
func NewAdguardProvider(domainFilter *endpoint.DomainFilter, config *Configuration) (Provider, error) {
	log.Debugf("using adguard at %s", config.URL)

	// URL adjustment according to the specification
	if !strings.HasSuffix(config.URL, "/") {
		config.URL = config.URL + "/"
	}
	if !strings.HasSuffix(config.URL, "control/") {
		config.URL = config.URL + "control/"
	}

	c, err := newAdguardClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create the adguard client: %w", err)
	}

	if domainFilter == nil {
		domainFilter = &endpoint.DomainFilter{}
	}

	p := &AGProvider{
		Configuration: config,
		client:        c,
		domainFilter:  domainFilter,
	}

	return p, nil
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
	s, _ := p.client.Status(ctx)
	return s
}

// ApplyChanges syncs the desired state with Adguard
func (p *AGProvider) ApplyChanges(ctx context.Context, changes *plan.Changes) error {
	log.Debugf("received changes: %+v", changes)

	if !hasMatchingChanges(changes, p.domainFilter) {
		log.Debug("no changes to apply")
		return nil
	}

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
			eps[epk].Targets = append(eps[epk].Targets, ep.Targets...)
		} else {
			eps[epk] = ep
		}
	}

	// delete all records to be updated or deleted
	for _, dep := range append(changes.UpdateOld, changes.Delete...) {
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

	// add all endpoints and targets to be created
	for _, cep := range append(changes.Create, changes.UpdateNew...) {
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

		epk := endpointKey(cep)
		if ep, ok := eps[epk]; ok {
			ep.Targets = append(ep.Targets, cep.Targets...)
			log.Debugf("adding target %s to existing rule for %s %s", ep.Targets, ep.DNSName, ep.RecordType)
		} else {
			ep = &endpoint.Endpoint{
				DNSName:    cep.DNSName,
				RecordType: cep.RecordType,
				Targets:    cep.Targets,
			}
			eps[epk] = ep
			log.Debugf("adding rule %s", cep)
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
			if err == errNotManaged {
				continue
			}
			return nil, err
		}

		if !p.domainFilter.Match(ep.DNSName) {
			continue
		}

		epk := endpointKey(ep)
		if eep, ok := eps[epk]; ok {
			eep.Targets = append(eep.Targets, ep.Targets...)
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

func deserializeToEndpoint(rule string) (*endpoint.Endpoint, error) {
	// format: "|DNS.NAME^dnsrewrite=NOERROR;RECORD_TYPE;TARGET,important"
	p := strings.SplitN(rule, ";", 3)
	if len(p) != 3 {
		return nil, errNotManaged
	}
	dp := strings.SplitN(p[0], "^", 2)
	if strings.HasPrefix(dp[0], "||") {
		return nil, errNotManaged
	}
	if len(dp) != 2 {
		return nil, fmt.Errorf("invalid rule: %s", rule)
	}

	d := strings.TrimPrefix(dp[0], "|")

	// strip only the provider's modifier so commas inside TXT values stay intact
	t := strings.TrimSuffix(p[2], importantFlag)

	// see serializeToString for the format
	r := &endpoint.Endpoint{
		RecordType: p[1],
		DNSName:    d,
		Targets:    endpoint.Targets{t},
	}

	return r, nil
}

func serializeToString(e *endpoint.Endpoint, f string) []string {
	r := []string{}
	for _, t := range e.Targets {
		// format: "|DNS.NAME^dnsrewrite=NOERROR;RECORD_TYPE;TARGET(,additional_flags)"
		r = append(r, fmt.Sprintf("|%s^$dnsrewrite=NOERROR;%s;%s%s", e.DNSName, e.RecordType, t, f))
	}
	return r
}
