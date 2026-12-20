package configuration

import (
	"time"

	"github.com/caarlos0/env/v11"
	log "github.com/sirupsen/logrus"
)

// Config holds webhook server and domain filter configuration from environment variables.
type Config struct {
	// ServerHost is the bind host for the webhook HTTP server. Defaults to localhost.
	ServerHost string `env:"SERVER_HOST" envDefault:"localhost"`
	// ServerPort is the TCP port for the webhook HTTP server. Defaults to 8888.
	ServerPort int `env:"SERVER_PORT" envDefault:"8888"`
	// HealthzHost is the bind host for the health and metrics HTTP server. Defaults to 0.0.0.0.
	HealthzHost string `env:"HEALTHZ_HOST" envDefault:"0.0.0.0"`
	// HealthzPort is the TCP port for the health and metrics HTTP server. Defaults to 8080.
	HealthzPort int `env:"HEALTHZ_PORT" envDefault:"8080"`
	// ServerReadTimeout is the HTTP server read timeout duration. Defaults to 10s.
	ServerReadTimeout time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"10s"`
	// ServerWriteTimeout is the HTTP server write timeout duration. Defaults to 60s.
	ServerWriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"60s"`
	// DomainFilter is the list of domains managed by the provider. Defaults to empty.
	DomainFilter []string `env:"DOMAIN_FILTER" envDefault:""`
	// ExcludeDomains is the list of domains excluded from management. Defaults to empty.
	ExcludeDomains []string `env:"EXCLUDE_DOMAIN_FILTER" envDefault:""`
	// RegexDomainFilter is the regular expression matching managed domains. Defaults to empty.
	RegexDomainFilter string `env:"REGEXP_DOMAIN_FILTER" envDefault:""`
	// RegexDomainExclusion is the regular expression matching excluded domains. Defaults to empty.
	RegexDomainExclusion string `env:"REGEXP_DOMAIN_FILTER_EXCLUSION" envDefault:""`
}

// Init parses webhook configuration from environment variables.
func Init() Config {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("error reading configuration from environment: %v", err)
	}
	return cfg
}
