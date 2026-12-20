package configuration_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
)

func TestInit_Defaults(t *testing.T) {
	cfg := configuration.Init()

	assert.Equal(t, "localhost", cfg.ServerHost)
	assert.Equal(t, 8888, cfg.ServerPort)
	assert.Equal(t, "0.0.0.0", cfg.HealthzHost)
	assert.Equal(t, 8080, cfg.HealthzPort)
	assert.Equal(t, 10*time.Second, cfg.ServerReadTimeout)
	assert.Equal(t, 60*time.Second, cfg.ServerWriteTimeout)
}

func TestInit_Overrides(t *testing.T) {
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "9999")
	t.Setenv("SERVER_READ_TIMEOUT", "5s")
	t.Setenv("SERVER_WRITE_TIMEOUT", "15s")
	t.Setenv("DOMAIN_FILTER", "a.example.com,b.example.com")

	cfg := configuration.Init()

	assert.Equal(t, "127.0.0.1", cfg.ServerHost)
	assert.Equal(t, 9999, cfg.ServerPort)
	assert.Equal(t, 5*time.Second, cfg.ServerReadTimeout)
	assert.Equal(t, 15*time.Second, cfg.ServerWriteTimeout)
	assert.Equal(t, []string{"a.example.com", "b.example.com"}, cfg.DomainFilter)
}
