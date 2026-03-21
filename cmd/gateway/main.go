// Package main is the entry point for the FlexGateway data plane binary.
// It wires config store, loader, watcher, server, and health endpoints
// into a single process with graceful shutdown.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/gateway"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("flexgateway %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	if err := run(); err != nil {
		slog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

// run contains the actual application logic, separated from main for testability.
func run() error {
	// Parse environment variables.
	cfg := parseEnvConfig()

	// Setup structured logging.
	setupLogger(cfg.logLevel)

	slog.Info("flexgateway starting",
		"version", version,
		"commit", commit,
		"listen_addr", cfg.listenAddr,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create Postgres connection pool.
	poolCfg, err := pgxpool.ParseConfig(cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("parsing database URL: %w", err)
	}
	poolCfg.MinConns = 5
	poolCfg.MaxConns = 20

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("creating connection pool: %w", err)
	}
	defer pool.Close()

	// Verify database connectivity.
	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	defer pingCancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	slog.Info("database connected")

	// Run migrations.
	if err := config.RunMigrations(ctx, cfg.databaseURL); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	slog.Info("migrations complete")

	// Create config store, loader, and watcher.
	store := config.NewConfigStore(pool)
	loader := config.NewLoader(store)
	watcher := config.NewWatcher(cfg.databaseURL, loader,
		config.WithLogger(slog.Default()),
	)

	// Initial config load. On first-time empty DB, log warning but continue.
	if err := loader.InitialLoad(ctx); err != nil {
		slog.Warn("initial config load failed, continuing with empty config", "error", err)
	}

	// Create block chain (empty for now, blocks added in future phases).
	chain := gateway.NewBlockChain()

	// Create health handler.
	healthHandler := gateway.NewHealthHandler(loader, pool)

	// Build gateway handler from config.
	gatewayHandler, err := gateway.BuildHandler(loader, chain)
	if err != nil {
		return fmt.Errorf("building gateway handler: %w", err)
	}

	// Combine health endpoints with gateway handler on a single mux.
	combined := buildCombinedHandler(healthHandler, gatewayHandler)

	// Create the HTTP server.
	httpServer := &http.Server{
		Handler:      combined,
		ReadTimeout:  cfg.readTimeout,
		WriteTimeout: cfg.writeTimeout,
		IdleTimeout:  cfg.idleTimeout,
	}

	ln, err := net.Listen("tcp", cfg.listenAddr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", cfg.listenAddr, err)
	}

	slog.Info("gateway server listening", "addr", ln.Addr().String())

	// Use errgroup for goroutine lifecycle.
	g, gCtx := errgroup.WithContext(ctx)

	// Signal handler.
	g.Go(func() error {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

		select {
		case sig := <-sigCh:
			slog.Info("received signal, initiating shutdown", "signal", sig)
			cancel()
			return nil
		case <-gCtx.Done():
			return nil
		}
	})

	// Config watcher.
	g.Go(func() error {
		return watcher.Run(gCtx)
	})

	// HTTP server.
	g.Go(func() error {
		if err := httpServer.Serve(ln); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("serving: %w", err)
		}
		return nil
	})

	// Graceful shutdown handler.
	g.Go(func() error {
		<-gCtx.Done()

		slog.Info("shutting down gracefully", "timeout", cfg.shutdownTimeout)

		// Per concurrency rules: wait 3-5s for K8s endpoint removal propagation.
		time.Sleep(3 * time.Second)

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.shutdownTimeout)
		defer shutdownCancel()

		// Shutdown HTTP server (drains in-flight requests).
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Error("http server shutdown error", "error", err)
		}

		slog.Info("shutdown complete")
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("errgroup: %w", err)
	}

	return nil
}

// buildCombinedHandler returns an http.Handler that routes health endpoints
// to the health handler and everything else to the gateway handler.
func buildCombinedHandler(health *gateway.HealthHandler, gw http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			health.HandleLiveness(w, r)
		case r.URL.Path == "/readyz":
			health.HandleReadiness(w, r)
		case strings.HasPrefix(r.URL.Path, "/healthz/"):
			health.HandleDeep(w, r)
		default:
			gw.ServeHTTP(w, r)
		}
	})
}

// envConfig holds parsed environment configuration.
type envConfig struct {
	databaseURL     string
	listenAddr      string
	logLevel        string
	shutdownTimeout time.Duration
	readTimeout     time.Duration
	writeTimeout    time.Duration
	idleTimeout     time.Duration
}

// parseEnvConfig reads configuration from environment variables with defaults.
func parseEnvConfig() envConfig {
	cfg := envConfig{
		databaseURL:     os.Getenv("FLEXGW_DATABASE_URL"),
		listenAddr:      envOrDefault("FLEXGW_LISTEN_ADDR", ":8080"),
		logLevel:        envOrDefault("FLEXGW_LOG_LEVEL", "info"),
		shutdownTimeout: parseDurationOrDefault("FLEXGW_SHUTDOWN_TIMEOUT", 30*time.Second),
		readTimeout:     parseDurationOrDefault("FLEXGW_READ_TIMEOUT", 30*time.Second),
		writeTimeout:    parseDurationOrDefault("FLEXGW_WRITE_TIMEOUT", 60*time.Second),
		idleTimeout:     parseDurationOrDefault("FLEXGW_IDLE_TIMEOUT", 120*time.Second),
	}

	if cfg.databaseURL == "" {
		slog.Error("FLEXGW_DATABASE_URL is required")
		os.Exit(1)
	}

	return cfg
}

// setupLogger configures slog with JSON handler at the given level.
func setupLogger(level string) {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slogLevel,
	})
	slog.SetDefault(slog.New(handler))
}

// envOrDefault returns the environment variable value or the default.
func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// parseDurationOrDefault parses a duration from env var or returns the default.
func parseDurationOrDefault(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		slog.Warn("invalid duration, using default", "key", key, "value", v, "default", defaultVal)
		return defaultVal
	}
	return d
}
