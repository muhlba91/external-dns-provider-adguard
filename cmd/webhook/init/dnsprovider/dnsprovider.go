package dnsprovider

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/provider"

	log "github.com/sirupsen/logrus"
)

type AdguardProviderFactory func(baseProvider *provider.BaseProvider, adguardConfig *adguard.Configuration) provider.Provider

func Init(config configuration.Config) (adguard.Provider, error) {
	var domainFilter *endpoint.DomainFilter
	createMsg := "creating adguard provider with "

	if config.RegexDomainFilter != "" || config.RegexDomainExclusion != "" {
		var err error
		var regexInclude, regexExclude *regexp.Regexp
		if config.RegexDomainFilter != "" {
			createMsg += fmt.Sprintf("regexp domain filter: '%s', ", config.RegexDomainFilter)
			regexInclude, err = regexp.Compile(config.RegexDomainFilter)
			if err != nil {
				return nil, fmt.Errorf("compiling regexp domain filter %q: %w", config.RegexDomainFilter, err)
			}
		}
		if config.RegexDomainExclusion != "" {
			createMsg += fmt.Sprintf("regexp domain filter exclusion: '%s', ", config.RegexDomainExclusion)
			regexExclude, err = regexp.Compile(config.RegexDomainExclusion)
			if err != nil {
				return nil, fmt.Errorf("compiling regexp domain filter exclusion %q: %w", config.RegexDomainExclusion, err)
			}
		}
		domainFilter = endpoint.NewRegexDomainFilter(regexInclude, regexExclude)
	} else {
		if len(config.DomainFilter) > 0 {
			createMsg += fmt.Sprintf("domain filter: '%s', ", strings.Join(config.DomainFilter, ","))
		}
		if len(config.ExcludeDomains) > 0 {
			createMsg += fmt.Sprintf("exclude domain filter: '%s', ", strings.Join(config.ExcludeDomains, ","))
		}
		domainFilter = endpoint.NewDomainFilterWithExclusions(config.DomainFilter, config.ExcludeDomains)
	}

	createMsg = strings.TrimSuffix(createMsg, ", ")
	if strings.HasSuffix(createMsg, "with ") {
		createMsg += "no kind of domain filters"
	}
	log.Info(createMsg)

	adguardConfig := adguard.Configuration{}
	if err := env.Parse(&adguardConfig); err != nil {
		return nil, fmt.Errorf("reading adguard configuration failed: %v", err)
	}

	return adguard.NewAdguardProvider(domainFilter, &adguardConfig)
}
