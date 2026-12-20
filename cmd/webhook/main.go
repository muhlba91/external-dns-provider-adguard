package main

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/dnsprovider"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/logging"
	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/server"
	"github.com/muhlba91/external-dns-provider-adguard/pkg/webhook"
)

const banner = `
external-dns-provider-adguard
version: %s (%s)

`

var (
	// Version is the application version set at build time.
	Version = "local" //nolint:gochecknoglobals // set at build time using ldflags
	// Gitsha is the Git commit hash set at build time.
	Gitsha = "?" //nolint:gochecknoglobals // set at build time using ldflags
)

// main is the entry point of the AdGuard Home ExternalDNS webhook.
func main() {
	_, _ = fmt.Fprintf(os.Stdout, banner, Version, Gitsha)

	logging.Init()

	config := configuration.Init()
	provider, err := dnsprovider.Init(config)
	if err != nil {
		log.Fatalf("failed to initialize provider: %v", err)
	}

	hook := webhook.New(provider)
	srv, srvErr, err := server.Init(config, hook)
	if err != nil {
		log.Fatalf("failed to start webhook server: %v", err)
	}
	healthz, healthzErr, err := server.InitHealthz(config, hook)
	if err != nil {
		_ = srv.Close()
		log.Fatalf("failed to start healthz server: %v", err)
	}
	if shutdownErr := server.ShutdownGracefully(srv, healthz, srvErr, healthzErr); shutdownErr != nil {
		log.Fatalf("server exited with error: %v", shutdownErr)
	}
}
