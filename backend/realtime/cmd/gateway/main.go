// Command gateway is the entrypoint and composition root for the realtime gateway.
// It loads config, wires infra/usecase/delivery layers, and runs gRPC and HTTP servers.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	grpcdelivery "github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/delivery/grpc"
	httpdelivery "github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/delivery/http"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/appconfig"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/centrifugo"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/metrics"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/redisstore"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/infra/token"
	"github.com/NgMinPhuc/QuizBattle/backend/realtime/internal/usecase"
)

const (
	defaultGRPCAddr = ":9090"
	defaultHTTPAddr = ":8081"
	// Bound graceful shutdown so a wedged client cannot block process exit indefinitely.
	shutdownTimeout = 5 * time.Second
)

// config holds startup settings loaded from environment variables.
type config struct {
	centrifugoURLs      []string // ordered Centrifugo HTTP API base URLs for failover
	centrifugoKey       string   // Centrifugo server API key
	connSecret          string   // HMAC secret for connection JWTs
	subSecret           string   // separate HMAC secret for subscription JWTs
	appsFile            string   // path to YAML declaring calling apps and channel rules
	grpcAddr            string   // listen address for gRPC RealtimeGatewayService
	httpAddr            string   // listen address for HTTP health, metrics and publish proxy
	redisAddr           string   // optional standalone Redis host:port (dev)
	redisSentinelAddrs  []string // optional Redis Sentinel host:port list (deploy)
	redisSentinelMaster string   // Sentinel master name (required when redisSentinelAddrs is set)
	redisPassword       string   // optional Redis AUTH password
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// loadConfig reads and validates required gateway settings from getenv.
// Missing or empty required values fail fast at startup.
func loadConfig(getenv func(string) string) (config, error) {
	require := func(name string) (string, error) {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			return "", fmt.Errorf("missing required environment variable %s", name)
		}
		return v, nil
	}

	rawURLs, err := require("CENTRIFUGO_API_URLS")
	if err != nil {
		return config{}, err
	}
	urls := splitCSV(rawURLs)
	if len(urls) == 0 {
		return config{}, errors.New("CENTRIFUGO_API_URLS contains no URLs")
	}

	apiKey, err := require("CENTRIFUGO_API_KEY")
	if err != nil {
		return config{}, err
	}
	connSecret, err := require("CENTRIFUGO_HMAC_SECRET")
	if err != nil {
		return config{}, err
	}
	subSecret, err := require("CENTRIFUGO_SUB_HMAC_SECRET")
	if err != nil {
		return config{}, err
	}
	appsFile, err := require("GATEWAY_APPS_FILE")
	if err != nil {
		return config{}, err
	}

	grpcAddr := strings.TrimSpace(getenv("GATEWAY_GRPC_ADDR"))
	if grpcAddr == "" {
		grpcAddr = defaultGRPCAddr
	}
	httpAddr := strings.TrimSpace(getenv("GATEWAY_HTTP_ADDR"))
	if httpAddr == "" {
		httpAddr = defaultHTTPAddr
	}

	sentinelAddrs := splitCSV(getenv("REDIS_SENTINEL_ADDRS"))
	sentinelMaster := strings.TrimSpace(getenv("REDIS_SENTINEL_MASTER"))
	if len(sentinelAddrs) > 0 && sentinelMaster == "" {
		return config{}, errors.New("REDIS_SENTINEL_MASTER is required when REDIS_SENTINEL_ADDRS is set")
	}

	return config{
		centrifugoURLs:      urls,
		centrifugoKey:       apiKey,
		connSecret:          connSecret,
		subSecret:           subSecret,
		appsFile:            appsFile,
		grpcAddr:            grpcAddr,
		httpAddr:            httpAddr,
		redisAddr:           strings.TrimSpace(getenv("REDIS_ADDR")),
		redisSentinelAddrs:  sentinelAddrs,
		redisSentinelMaster: sentinelMaster,
		redisPassword:       strings.TrimSpace(getenv("REDIS_PASSWORD")),
	}, nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("gateway exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// run wires dependencies, starts gRPC and HTTP servers, and handles graceful shutdown.
func run(logger *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}

	apps, err := appconfig.Load(cfg.appsFile, os.Getenv)
	if err != nil {
		return err
	}
	tokens, err := token.NewIssuer(cfg.connSecret, cfg.subSecret, time.Now)
	if err != nil {
		return err
	}
	cfClient, err := centrifugo.NewClient(cfg.centrifugoURLs, cfg.centrifugoKey, centrifugo.DefaultNodeTimeout)
	if err != nil {
		return err
	}

	var perms *redisstore.Store
	if len(cfg.redisSentinelAddrs) > 0 || cfg.redisAddr != "" {
		perms, err = redisstore.New(redisstore.Config{
			Addr:          cfg.redisAddr,
			SentinelAddrs: cfg.redisSentinelAddrs,
			MasterName:    cfg.redisSentinelMaster,
			Password:      cfg.redisPassword,
		})
		if err != nil {
			return fmt.Errorf("init redis store: %w", err)
		}
		defer func() { _ = perms.Close() }()
	} else {
		logger.Warn("redis not configured; client publish permissions and chat proxy will reject requests")
	}

	collector := metrics.NewCollector()
	var permPort usecase.PermissionStore
	if perms != nil {
		permPort = perms
	}
	gw := usecase.NewGateway(apps, tokens, cfClient, permPort, collector, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var lc net.ListenConfig
	grpcLis, err := lc.Listen(ctx, "tcp", cfg.grpcAddr)
	if err != nil {
		return fmt.Errorf("listen grpc %s: %w", cfg.grpcAddr, err)
	}
	httpLis, err := lc.Listen(ctx, "tcp", cfg.httpAddr)
	if err != nil {
		_ = grpcLis.Close()
		return fmt.Errorf("listen http %s: %w", cfg.httpAddr, err)
	}

	grpcSrv := grpcdelivery.NewGRPCServer(grpcdelivery.NewServer(gw, logger), collector)

	httpSrv := &http.Server{
		Handler:           httpdelivery.NewHandler(gw, collector),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.Info("grpc server listening", slog.String("addr", grpcLis.Addr().String()))
		if err := grpcSrv.Serve(grpcLis); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.Info("http server listening", slog.String("addr", httpLis.Addr().String()))
		if err := httpSrv.Serve(httpLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http serve: %w", err)
		}
	}()

	var serveErr error
	select {
	case <-ctx.Done():
		logger.Info("shutting down gateway")
	case serveErr = <-errCh:
	}

	// Stop HTTP first so probes fail before gRPC drains in-flight calls.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("http server shutdown error", slog.String("error", err.Error()))
	}

	grpcDone := make(chan struct{})
	go func() {
		grpcSrv.GracefulStop()
		close(grpcDone)
	}()
	select {
	case <-grpcDone:
	case <-time.After(shutdownTimeout):
		logger.Warn("grpc graceful stop timed out; forcing stop")
		grpcSrv.Stop()
		<-grpcDone
	}

	wg.Wait()
	return serveErr
}
