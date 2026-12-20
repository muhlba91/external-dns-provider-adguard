package adguard

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"
	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"
	"sigs.k8s.io/external-dns/provider"
)

// Provider extends the ExternalDNS provider interface with a health check.
type Provider interface {
	provider.Provider
	// Health reports whether the AdGuard Home backend is reachable and running.
	// ctx: Request context for the health probe.
	Health(ctx context.Context) bool
}

const (
	dnsRewritePrefix  = "^$dnsrewrite=NOERROR;"
	maxDNSNameLength  = 253
	maxDNSLabelLen    = 63
	mxFieldCount      = 2
	srvFieldCount     = 4
	srvTargetIndex    = 3
	minQuotedTXTLen   = 2
	minPrintableASCII = 0x20
	asciiDEL          = 0x7f
	c1ControlStart    = 0x80
	c1ControlEnd      = 0x9f
	healthCacheTTL    = 2 * time.Second
)

// AGProvider implements Provider against an AdGuard Home instance.
type AGProvider struct {
	provider.BaseProvider

	// Configuration holds the normalized AdGuard Home provider configuration.
	Configuration *Configuration

	mu              sync.RWMutex
	healthMu        sync.Mutex
	healthCheckedAt time.Time
	healthResult    bool
	healthInFlight  chan struct{}
	client          Client
	domainFilter    *endpoint.DomainFilter
}

var errNotManaged = errors.New("not managed by external-dns")

// NewAdguardProvider initializes a new AdGuard Home provider.
// domainFilter: Domain filter limiting which records this provider manages.
// config: AdGuard Home connection and behavior configuration.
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

	if parsedURL, parseErr := url.Parse(cfg.URL); parseErr == nil {
		log.Debugf("using adguard at %s", parsedURL.Redacted())
		if parsedURL.Scheme == schemeHTTP && (cfg.User != "" || cfg.Password != "" || parsedURL.User != nil) {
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
		return "", errors.New("invalid url syntax")
	}
	if (u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS) || u.Hostname() == "" {
		return "", errors.New("url must include http or https scheme and host")
	}
	if u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("url must not include query parameters or fragments")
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

// Health checks if AdGuard is available, caching and coalescing concurrent probe traffic.
// ctx: Request context for the health probe.
func (p *AGProvider) Health(ctx context.Context) bool {
	p.healthMu.Lock()
	if !p.healthCheckedAt.IsZero() && time.Since(p.healthCheckedAt) < healthCacheTTL {
		res := p.healthResult
		p.healthMu.Unlock()
		return res
	}
	if inFlight := p.healthInFlight; inFlight != nil {
		p.healthMu.Unlock()
		select {
		case <-inFlight:
			p.healthMu.Lock()
			res := p.healthResult
			p.healthMu.Unlock()
			return res
		case <-ctx.Done():
			return false
		}
	}

	done := make(chan struct{})
	p.healthInFlight = done
	p.healthMu.Unlock()

	var (
		s         bool
		completed bool
	)
	defer func() {
		p.healthMu.Lock()
		if completed {
			p.healthResult = s
			p.healthCheckedAt = time.Now()
		} else {
			p.healthResult = false
		}
		p.healthInFlight = nil
		close(done)
		p.healthMu.Unlock()
	}()

	timeout := defaultClientTimeout
	if p.Configuration != nil && p.Configuration.Timeout > 0 {
		timeout = p.Configuration.Timeout
	}
	// decouple the shared upstream probe from a single caller's disconnect so probes cannot poison the cache
	probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	var err error
	s, err = p.client.Status(probeCtx)
	cancel()
	if err != nil {
		log.WithError(err).Warn("adguard health check failed")
		s = false
	}
	completed = true

	return s
}

// ApplyChanges syncs the desired record changes with AdGuard Home.
// ctx: Request context for AdGuard Home API calls.
// changes: Planned creates, updates and deletes to apply.
func (p *AGProvider) ApplyChanges(ctx context.Context, changes *plan.Changes) error {
	log.Debugf("received changes: %+v", changes)

	if !hasMatchingChanges(changes, p.domainFilter) {
		log.Debug("no changes to apply")
		return nil
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	existingRules, err := p.client.GetFilteringRules(ctx)
	if err != nil {
		return err
	}

	resultRules, managedEndpoints, err := collectManagedEndpoints(existingRules, p.domainFilter)
	if err != nil {
		return err
	}

	skipUpdateOld := invalidUpdateKeys(changes.UpdateNew, p.domainFilter)
	applyRemovals(managedEndpoints, changes, p.domainFilter, skipUpdateOld)
	applyAdditions(managedEndpoints, changes, p.domainFilter)

	managedRules := serializeManagedRules(managedEndpoints, p.Configuration.DNSEntryFlags())
	resultRules = append(resultRules, managedRules...)

	return p.client.SetFilteringRules(ctx, resultRules)
}

func collectManagedEndpoints(
	existingRules []string,
	filter *endpoint.DomainFilter,
) ([]string, map[string]*endpoint.Endpoint, error) {
	preserved := make([]string, 0)
	managed := make(map[string]*endpoint.Endpoint)

	for _, rule := range existingRules {
		ep, parseErr := deserializeToEndpoint(rule)
		if parseErr != nil {
			if errors.Is(parseErr, errNotManaged) {
				preserved = append(preserved, rule)
				continue
			}
			return nil, nil, fmt.Errorf("failed to parse rule %s: %w", rule, parseErr)
		}

		// preserve rules outside this instance's domain filter verbatim
		if !filter.Match(ep.DNSName) {
			preserved = append(preserved, rule)
			continue
		}

		key := endpointKey(ep)
		if existing, ok := managed[key]; ok {
			mergeEndpointTargets(existing, ep.Targets)
		} else {
			managed[key] = ep
		}
	}

	return preserved, managed, nil
}

func mergeEndpointTargets(dst *endpoint.Endpoint, targets endpoint.Targets) {
	for _, target := range targets {
		if !slices.Contains(dst.Targets, target) {
			dst.Targets = append(dst.Targets, target)
		}
	}
}

func uniqueTargets(targets endpoint.Targets) endpoint.Targets {
	result := make(endpoint.Targets, 0, len(targets))
	for _, target := range targets {
		if !slices.Contains(result, target) {
			result = append(result, target)
		}
	}
	return result
}

func invalidUpdateKeys(updates []*endpoint.Endpoint, filter *endpoint.DomainFilter) map[string]struct{} {
	skip := make(map[string]struct{})
	for _, ep := range updates {
		if ep == nil || !filter.Match(ep.DNSName) {
			continue
		}
		if !endpointSupported(ep) || validateEndpoint(ep) != nil {
			skip[endpointKey(ep)] = struct{}{}
		}
	}
	return skip
}

func applyRemovals(
	managed map[string]*endpoint.Endpoint,
	changes *plan.Changes,
	filter *endpoint.DomainFilter,
	skipUpdateOld map[string]struct{},
) {
	removeEndpointList(managed, changes.UpdateOld, filter, skipUpdateOld)
	removeEndpointList(managed, changes.Delete, filter, nil)
}

func removeEndpointList(
	managed map[string]*endpoint.Endpoint,
	list []*endpoint.Endpoint,
	filter *endpoint.DomainFilter,
	skipKeys map[string]struct{},
) {
	for _, ep := range list {
		if ep == nil {
			continue
		}
		if !filter.Match(ep.DNSName) {
			log.Debugf("skipping out-of-filter endpoint: %s", ep)
			continue
		}
		key := endpointKey(ep)
		if _, skip := skipKeys[key]; skip {
			log.Warnf(
				"keeping existing rule for %s %s because replacement endpoint is invalid",
				ep.DNSName,
				ep.RecordType,
			)
			continue
		}
		removeEndpointTargets(managed, key, ep)
	}
}

func removeEndpointTargets(managed map[string]*endpoint.Endpoint, key string, toRemove *endpoint.Endpoint) {
	existing, ok := managed[key]
	if !ok {
		return
	}

	for _, target := range toRemove.Targets {
		if idx := slices.Index(existing.Targets, target); idx >= 0 {
			existing.Targets = append(existing.Targets[:idx], existing.Targets[idx+1:]...)
			log.Debugf("deleting target %s for %s %s", target, toRemove.DNSName, toRemove.RecordType)
		}
		if len(existing.Targets) == 0 {
			delete(managed, key)
			log.Debugf("deleting rule %s %s", toRemove.DNSName, toRemove.RecordType)
			return
		}
	}
}

func applyAdditions(
	managed map[string]*endpoint.Endpoint,
	changes *plan.Changes,
	filter *endpoint.DomainFilter,
) {
	for _, list := range [][]*endpoint.Endpoint{changes.Create, changes.UpdateNew} {
		for _, ep := range list {
			addEndpoint(managed, ep, filter)
		}
	}
}

func addEndpoint(managed map[string]*endpoint.Endpoint, ep *endpoint.Endpoint, filter *endpoint.DomainFilter) {
	if ep == nil {
		return
	}
	if !filter.Match(ep.DNSName) {
		log.Debugf("skipping out-of-filter endpoint: %s", ep)
		return
	}
	if !endpointSupported(ep) {
		log.Warnf("requested unsupported endpoint creation: %s", ep)
		return
	}
	if err := validateEndpoint(ep); err != nil {
		log.Warnf("skipping invalid endpoint %q (%s): %v", ep.DNSName, ep.RecordType, err)
		return
	}

	key := endpointKey(ep)
	if existing, ok := managed[key]; ok {
		mergeEndpointTargets(existing, ep.Targets)
		log.Debugf("adding target %s to existing rule for %s %s", ep.Targets, existing.DNSName, existing.RecordType)
		return
	}

	managed[key] = &endpoint.Endpoint{
		DNSName:    ep.DNSName,
		RecordType: ep.RecordType,
		Targets:    uniqueTargets(ep.Targets),
	}
	log.Debugf("adding rule %s", ep)
}

func serializeManagedRules(managed map[string]*endpoint.Endpoint, flags string) []string {
	rules := make([]string, 0, len(managed))
	for _, ep := range managed {
		rules = append(rules, serializeToString(ep, flags)...)
	}
	slices.Sort(rules)
	return rules
}

// Records reads all managed endpoints from AdGuard Home.
// ctx: Request context for AdGuard Home API calls.
func (p *AGProvider) Records(ctx context.Context) ([]*endpoint.Endpoint, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	resp, err := p.client.GetFilteringRules(ctx)
	if err != nil {
		return nil, err
	}

	// deserialize all endpoints managed by external-dns
	// endpoints are referenced by dns name and record type
	managed := make(map[string]*endpoint.Endpoint)
	for _, rule := range resp {
		ep, parseErr := deserializeToEndpoint(rule)
		if parseErr != nil {
			if errors.Is(parseErr, errNotManaged) {
				continue
			}
			return nil, parseErr
		}

		if !p.domainFilter.Match(ep.DNSName) {
			continue
		}

		key := endpointKey(ep)
		if existing, ok := managed[key]; ok {
			mergeEndpointTargets(existing, ep.Targets)
			log.Debugf("found target %s for existing rule for %s %s", ep.Targets, ep.DNSName, ep.RecordType)
		} else {
			managed[key] = ep
			log.Debugf("found rule %s", ep)
		}
	}

	records := make([]*endpoint.Endpoint, 0, len(managed))
	for _, ep := range managed {
		records = append(records, ep)
	}
	slices.SortFunc(records, func(a, b *endpoint.Endpoint) int {
		if c := cmp.Compare(a.DNSName, b.DNSName); c != 0 {
			return c
		}
		return cmp.Compare(a.RecordType, b.RecordType)
	})

	return records, nil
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
	if err := validateDNSName(e.DNSName, true, e.RecordType == endpoint.RecordTypeTXT); err != nil {
		return err
	}
	if len(e.Targets) == 0 {
		return fmt.Errorf("empty targets for %q (%s)", e.DNSName, e.RecordType)
	}
	for _, t := range e.Targets {
		if err := validateTarget(e.RecordType, t, true); err != nil {
			return err
		}
	}
	return nil
}

func validateDNSName(name string, allowWildcard, allowLabelWildcard bool) error {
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
		if err := validateDNSLabel(label, name, allowLabelWildcard); err != nil {
			return err
		}
	}
	return nil
}

func validateDNSLabel(label, fullName string, allowLabelWildcard bool) error {
	if len(label) == 0 || len(label) > maxDNSLabelLen {
		return fmt.Errorf("invalid dns label %q in %q", label, fullName)
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return fmt.Errorf("invalid dns label %q in %q", label, fullName)
	}
	for _, r := range label {
		if !isValidDNSLabelRune(r, allowLabelWildcard) {
			return fmt.Errorf("invalid character %q in dns name %q", r, fullName)
		}
	}
	return nil
}

func isValidDNSLabelRune(r rune, allowWildcard bool) bool {
	isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
	return isAlphaNum || r == '-' || r == '_' || (allowWildcard && r == '*')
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
		return validateDNSName(target, false, false)
	case endpoint.RecordTypeMX:
		return validateMXTarget(target)
	case endpoint.RecordTypeSRV:
		return validateSRVTarget(target)
	case endpoint.RecordTypeTXT:
		if strictTXT {
			return validateTXTTarget(target)
		}
		return validateExistingTXTRuleTarget(target)
	default:
		return fmt.Errorf("unsupported record type %q", recordType)
	}
}

func validateMXTarget(target string) error {
	fields := strings.Split(target, " ")
	if len(fields) != mxFieldCount {
		return fmt.Errorf("invalid mx target %q", target)
	}
	if _, err := strconv.ParseUint(fields[0], 10, 16); err != nil {
		return fmt.Errorf("invalid mx preference in %q: %w", target, err)
	}
	if fields[0] == "0" && fields[1] == "." {
		return nil
	}
	return validateDNSName(fields[1], false, false)
}

func validateSRVTarget(target string) error {
	fields := strings.Split(target, " ")
	if len(fields) != srvFieldCount {
		return fmt.Errorf("invalid srv target %q", target)
	}
	for _, num := range fields[:srvTargetIndex] {
		if _, err := strconv.ParseUint(num, 10, 16); err != nil {
			return fmt.Errorf("invalid srv numeric field in %q: %w", target, err)
		}
	}
	if fields[srvTargetIndex] == "." {
		return nil
	}
	return validateDNSName(fields[srvTargetIndex], false, false)
}

func validateTXTTarget(target string) error {
	if strings.HasSuffix(target, "\\") {
		return fmt.Errorf("trailing escape in txt target %q", target)
	}
	if strings.Contains(target, `\,`) || strings.Contains(target, `\$`) {
		return fmt.Errorf("escaped delimiter sequence in txt target %q", target)
	}
	if strings.HasPrefix(target, "\"") {
		return validateQuotedTXT(target)
	}
	return nil
}

func validateQuotedTXT(target string) error {
	if len(target) < minQuotedTXTLen || !strings.HasSuffix(target, "\"") {
		return fmt.Errorf("unterminated quoted txt target %q", target)
	}
	inner := target[1 : len(target)-1]
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			if i+1 >= len(inner) {
				return fmt.Errorf("trailing escape in quoted txt target %q", target)
			}
			i++
			continue
		}
		if inner[i] == '"' {
			return fmt.Errorf("unescaped quote in txt target %q", target)
		}
	}
	return nil
}

func validateExistingTXTRuleTarget(rawTarget string) error {
	if strings.HasSuffix(rawTarget, "\\") {
		return fmt.Errorf("trailing escape in txt rule %q", rawTarget)
	}
	if hasUnescapedByte(rawTarget, '$') {
		return fmt.Errorf("unescaped options delimiter in txt rule %q", rawTarget)
	}
	if strings.HasPrefix(rawTarget, "\"") {
		return validateQuotedTXT(rawTarget)
	}
	if hasUnescapedByte(rawTarget, ',') {
		// allow legacy unquoted ExternalDNS TXT ownership records, but reject operator rules with AdGuard modifiers
		if !strings.HasPrefix(rawTarget, "heritage=external-dns,") {
			return fmt.Errorf("unquoted comma in txt rule %q", rawTarget)
		}
		for _, part := range strings.Split(rawTarget, ",")[1:] {
			if !strings.HasPrefix(part, "external-dns/") {
				return fmt.Errorf("unexpected modifier %q in txt rule %q", part, rawTarget)
			}
		}
	}
	return nil
}

func isEscapedAt(s string, idx int) bool {
	backslashes := 0
	for i := idx - 1; i >= 0 && s[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func hasUnescapedByte(s string, target byte) bool {
	for i := range len(s) {
		if s[i] == target && !isEscapedAt(s, i) {
			return true
		}
	}
	return false
}

func escapeTXTTarget(t string) string {
	t = strings.ReplaceAll(t, "$", `\$`)
	t = strings.ReplaceAll(t, ",", `\,`)
	return t
}

func unescapeTXTTarget(t string) string {
	t = strings.ReplaceAll(t, `\,`, ",")
	t = strings.ReplaceAll(t, `\$`, "$")
	return t
}

func containsControlChar(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for _, r := range s {
		if r < minPrintableASCII || r == asciiDEL || (r >= c1ControlStart && r <= c1ControlEnd) ||
			r == '\u2028' || r == '\u2029' || unicode.Is(unicode.Cf, r) {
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
		if strings.Contains(rule, "$dnsrewrite=") {
			log.Debugf("ignoring unmanaged dnsrewrite rule %q: unsupported dnsrewrite format", rule)
		}
		return nil, errNotManaged
	}

	recordType, rawTarget, ok := strings.Cut(rest, ";")
	if !ok {
		log.Warnf("ignoring unmanaged dnsrewrite rule %q: missing record target", rule)
		return nil, errNotManaged
	}

	// strip only an unescaped trailing provider modifier so escaped TXT content stays intact
	t := rawTarget
	if strings.HasSuffix(t, importantFlag) && !isEscapedAt(t, len(t)-len(importantFlag)) {
		t = strings.TrimSuffix(t, importantFlag)
	}

	r := &endpoint.Endpoint{
		RecordType: recordType,
		DNSName:    domain,
		Targets:    endpoint.Targets{t},
	}
	if !endpointSupported(r) {
		log.Warnf("ignoring unmanaged dnsrewrite rule %q: unsupported record type %q", rule, recordType)
		return nil, errNotManaged
	}
	if err := validateDNSName(domain, true, recordType == endpoint.RecordTypeTXT); err != nil {
		log.Warnf("ignoring unmanaged dnsrewrite rule %q: %v", rule, err)
		return nil, errNotManaged
	}
	if err := validateTarget(recordType, t, false); err != nil {
		log.Warnf("ignoring unmanaged dnsrewrite rule %q: %v", rule, err)
		return nil, errNotManaged
	}
	if recordType == endpoint.RecordTypeTXT {
		r.Targets = endpoint.Targets{unescapeTXTTarget(t)}
	}

	return r, nil
}

func serializeToString(e *endpoint.Endpoint, f string) []string {
	r := make([]string, 0, len(e.Targets))
	for _, t := range e.Targets {
		value := t
		if e.RecordType == endpoint.RecordTypeTXT {
			value = escapeTXTTarget(t)
		}
		// format: "|DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET(,additional_flags)"
		r = append(r, fmt.Sprintf("|%s%s%s;%s%s", e.DNSName, dnsRewritePrefix, e.RecordType, value, f))
	}
	return r
}
