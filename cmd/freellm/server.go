// server.go owns the normal gateway mode: config loading, node pool, channels,
// gateway router and HTTP server lifecycle.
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
	"github.com/zhuweiyou/freellm/internal/gateway"
	"github.com/zhuweiyou/freellm/internal/kilo"
	"github.com/zhuweiyou/freellm/internal/opencode"
	"github.com/zhuweiyou/freellm/internal/proxypool"
	"github.com/zhuweiyou/freellm/internal/randid"
	"github.com/zhuweiyou/freellm/internal/transport"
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

	channels := cfg.Channels
	if len(channels) == 0 {
		channels = config.AllChannels
	}
	wantOpencode := config.HasChannel(channels, config.ChannelOpencode)
	wantKilo := config.HasChannel(channels, config.ChannelKilo)

	pool := proxypool.New(
		cfg.Subscriptions,
		cfg.HealthCheckInterval,
		cfg.SubscriptionRefreshInterval,
		cfg.Strategy,
		printfLogger{},
	)
	pool.SetRetry(cfg.Retry)
	pool.SetProbeTargets(config.ProbeTargets(cfg, channels))
	if err := pool.Start(ctx); err != nil {
		return err
	}
	defer pool.Shutdown()

	internalKey := "freellm-internal-" + randid.RandomHex(32)

	var channelList []gateway.Channel
	if wantOpencode {
		oc, err := opencode.New(opencode.Config{
			Listen:           cfg.Listen,
			ServerKeys:       []string{internalKey},
			UpstreamOpencode: cfg.UpstreamOpencode,
			Retry:            cfg.Retry,
			LogLevel:         cfg.LogLevel,
		}, pool, cfg.ConnectTimeout, logger)
		if err != nil {
			return err
		}
		oc.Start(ctx)
		channelList = append(channelList, oc)
	}
	if wantKilo {
		channelList = append(channelList, kilo.New(
			cfg.UpstreamKilo,
			transport.NewHTTPClient(pool, cfg.ConnectTimeout),
			logger,
		))
	}

	handler := gateway.New(gateway.Options{
		Channels:      channelList,
		Stats:         pool,
		Subscriptions: len(cfg.Subscriptions),
		ServerKeys:    cfg.ServerKeys,
		InternalKey:   internalKey,
		PrefixModels:  true,
	}).Handler()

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
