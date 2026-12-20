package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	log "github.com/sirupsen/logrus"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/configuration"
	"github.com/muhlba91/external-dns-provider-adguard/pkg/webhook"
)

const (
	defaultReadHeaderTimeout = 5 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	shutdownTimeout          = 30 * time.Second
)

// Init starts the ExternalDNS webhook HTTP server.
// config: Webhook server configuration.
// p: Webhook HTTP handler instance.
func Init(config configuration.Config, p *webhook.Webhook) (*http.Server, <-chan error, error) {
	r := chi.NewRouter()

	r.Get("/", p.Negotiate)
	r.Get("/records", p.Records)
	r.Post("/records", p.ApplyChanges)
	r.Post("/adjustendpoints", p.AdjustEndpoints)

	addr := net.JoinHostPort(config.ServerHost, strconv.Itoa(config.ServerPort))
	return startHTTPServer("server", addr, r, config.ServerReadTimeout, config.ServerWriteTimeout)
}

// InitHealthz starts the health and metrics HTTP server.
// config: Webhook server configuration.
// p: Webhook HTTP handler instance.
func InitHealthz(config configuration.Config, p *webhook.Webhook) (*http.Server, <-chan error, error) {
	r := chi.NewRouter()

	r.Get("/livez", p.Live)
	r.Get("/healthz", p.Health)
	r.Get("/metrics", promhttp.Handler().ServeHTTP)

	addr := net.JoinHostPort(config.HealthzHost, strconv.Itoa(config.HealthzPort))
	return startHTTPServer("healthz", addr, r, config.ServerReadTimeout, config.ServerWriteTimeout)
}

func startHTTPServer(
	name, addr string,
	handler http.Handler,
	readTimeout, writeTimeout time.Duration,
) (*http.Server, <-chan error, error) {
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("binding %s on %q: %w", name, addr, err)
	}

	srv := createHTTPServer(ln.Addr().String(), handler, readTimeout, writeTimeout)
	errCh := make(chan error, 1)

	go func() {
		log.Infof("starting %s on addr: '%s'", name, srv.Addr)
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Errorf("can't serve %s on addr: '%s', error: %v", name, srv.Addr, serveErr)
			errCh <- fmt.Errorf("serving %s on %q: %w", name, srv.Addr, serveErr)
		}
		close(errCh)
	}()

	return srv, errCh, nil
}

func createHTTPServer(addr string, handler http.Handler, readTimeout, writeTimeout time.Duration) *http.Server {
	return &http.Server{
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		IdleTimeout:       defaultIdleTimeout,
		Addr:              addr,
		Handler:           handler,
	}
}

// ShutdownGracefully waits for a termination signal or unexpected server error and shuts down both servers.
// srv: The webhook HTTP server.
// healthz: The healthz/metrics HTTP server.
// srvErr: Error channel from the webhook server.
// healthzErr: Error channel from the healthz server.
func ShutdownGracefully(srv *http.Server, healthz *http.Server, srvErr <-chan error, healthzErr <-chan error) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(sigCh)

	var exitErr error
	select {
	case sig := <-sigCh:
		log.Infof("shutting down server due to received signal: %v", sig)
	case err := <-srvErr:
		exitErr = err
	case err := <-healthzErr:
		exitErr = err
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var wg sync.WaitGroup
	shutdown := func(name string, s *http.Server) {
		if s == nil {
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.Shutdown(ctx); err != nil {
				log.Errorf("error shutting down %s: %v", name, err)
			}
		}()
	}

	shutdown("healthz", healthz)
	shutdown("server", srv)
	wg.Wait()

	return exitErr
}
