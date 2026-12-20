package dnsprovider

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/caarlos0/env/v11"
	log "github.com/sirupsen/logrus"
	"sigs.k8s.io/external-dns/endpoint"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
)

// Init creates an AdGuard Home provider from webhook configuration and environment variables.
// config: Webhook configuration containing domain filter settings.
func Init(config configuration.Config) (adguard.Provider, error) {
	domainFilter, err := buildDomainFilter(config)
	if err != nil {
		return nil, err
	}

	adguardConfig := adguard.Configuration{}
	if parseErr := env.Parse(&adguardConfig); parseErr != nil {
		return nil, fmt.Errorf("reading adguard configuration failed: %w", parseErr)
	}

	return adguard.NewAdguardProvider(domainFilter, &adguardConfig)
}

func buildDomainFilter(config configuration.Config) (*endpoint.DomainFilter, error) {
	if config.RegexDomainFilter != "" || config.RegexDomainExclusion != "" {
		return buildRegexDomainFilter(config)
	}

	var parts []string
	if len(config.DomainFilter) > 0 {
		parts = append(parts, fmt.Sprintf("domain filter: '%s'", strings.Join(config.DomainFilter, ",")))
	}
	if len(config.ExcludeDomains) > 0 {
		parts = append(parts, fmt.Sprintf("exclude domain filter: '%s'", strings.Join(config.ExcludeDomains, ",")))
	}
	logDomainFilter(parts)

	return endpoint.NewDomainFilterWithExclusions(config.DomainFilter, config.ExcludeDomains), nil
}

func buildRegexDomainFilter(config configuration.Config) (*endpoint.DomainFilter, error) {
	if len(config.DomainFilter) > 0 || len(config.ExcludeDomains) > 0 {
		log.Warn("both regexp and list domain filters are set; regexp filters take precedence")
	}

	var parts []string
	var regexInclude, regexExclude *regexp.Regexp
	var err error

	if config.RegexDomainFilter != "" {
		parts = append(parts, fmt.Sprintf("regexp domain filter: '%s'", config.RegexDomainFilter))
		regexInclude, err = regexp.Compile(config.RegexDomainFilter)
		if err != nil {
			return nil, fmt.Errorf("compiling regexp domain filter %q: %w", config.RegexDomainFilter, err)
		}
	}
	if config.RegexDomainExclusion != "" {
		parts = append(parts, fmt.Sprintf("regexp domain filter exclusion: '%s'", config.RegexDomainExclusion))
		regexExclude, err = regexp.Compile(config.RegexDomainExclusion)
		if err != nil {
			return nil, fmt.Errorf("compiling regexp domain filter exclusion %q: %w", config.RegexDomainExclusion, err)
		}
	}
	logDomainFilter(parts)

	return endpoint.NewRegexDomainFilter(regexInclude, regexExclude), nil
}

func logDomainFilter(parts []string) {
	if len(parts) == 0 {
		log.Info("creating adguard provider with no kind of domain filters")
		return
	}
	log.Infof("creating adguard provider with %s", strings.Join(parts, ", "))
}
