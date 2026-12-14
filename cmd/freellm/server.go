// server.go owns the normal gateway mode: config loading, the shared gateway
// assembly, and the HTTP server lifecycle.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zhuweiyou/freellm/internal/config"
)

// runServer loads config and runs the normal gateway mode.
func runServer(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runGateway(ctx, cfg)
}

func runGateway(ctx context.Context, cfg config.Config) error {
	logger := newLogger(cfg.LogLevel)
	handler, pool, channels, err := assemble(ctx, cfg, logger, true)
	if err != nil {
		return err
	}
	defer pool.Shutdown()

	server := &http.Server{
		Addr:              cfg.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		logger.Info("freellm listening", "address", cfg.Listen, "channels", channels, "strategy", pool.Strategy())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		return err
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
