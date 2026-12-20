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
	var domainFilter *endpoint.DomainFilter
	createMsg := "creating adguard provider with "

	if config.RegexDomainFilter != "" || config.RegexDomainExclusion != "" {
		if len(config.DomainFilter) > 0 || len(config.ExcludeDomains) > 0 {
			log.Warn("both regexp and list domain filters are set; regexp filters take precedence")
		}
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
