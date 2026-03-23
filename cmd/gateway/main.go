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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/block/schemafp"
	"github.com/flexgateway/flexgateway/internal/block/tracecollector"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/gateway"
	"github.com/flexgateway/flexgateway/internal/mcp"
	"github.com/flexgateway/flexgateway/internal/observability"
	"github.com/flexgateway/flexgateway/internal/ontology"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version":
			fmt.Printf("flexgateway %s (commit: %s, built: %s)\n", version, commit, date)
			os.Exit(0)
		case "healthcheck":
			resp, err := http.Get("http://localhost:8080/healthz")
			if err != nil || resp.StatusCode != 200 {
				os.Exit(1)
			}
			os.Exit(0)
		}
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
	poolCfg.MinConns = int32(parseIntOrDefault("FLEXGW_DB_MIN_CONNS", 5))
	poolCfg.MaxConns = int32(parseIntOrDefault("FLEXGW_DB_MAX_CONNS", 20))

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
	// onReload callback will be set after DynamicHandler is created.
	var reloadCallback func(old, newCfg *domain.GatewayConfig)
	store := config.NewConfigStore(pool)
	loader := config.NewLoader(store, config.WithOnReload(func(old, newCfg *domain.GatewayConfig) {
		if reloadCallback != nil {
			reloadCallback(old, newCfg)
		}
	}))
	watcher := config.NewWatcher(cfg.databaseURL, loader,
		config.WithLogger(slog.Default()),
	)

	// Initial config load. On first-time empty DB, log warning but continue.
	if err := loader.InitialLoad(ctx); err != nil {
		slog.Warn("initial config load failed, continuing with empty config", "error", err)
	}

	// Initialize OTel tracing.
	tracingShutdown, err := observability.InitTracer(ctx, observability.TracingConfig{
		ServiceName:    "flexgateway",
		OTLPEndpoint:   cfg.otlpEndpoint,
		SampleRate:     cfg.otelSampleRate,
		ServiceVersion: version,
	})
	if err != nil {
		return fmt.Errorf("initializing tracer: %w", err)
	}

	// Create Prometheus registry and metrics.
	promReg := prometheus.NewRegistry()
	gwMetrics := observability.NewMetrics(promReg)
	aiMetrics := observability.NewAIMetrics(promReg)

	slog.Info("observability initialized",
		"otlp_endpoint", cfg.otlpEndpoint,
		"sample_rate", cfg.otelSampleRate,
		"metrics_path", cfg.metricsPath,
	)

	// --- Traffic observation pipeline setup ---

	// Shared buffered channel bridging TraceCollector block and TraceWriter worker.
	traceCh := tracecollector.NewChannel()

	// TraceCollector captures every proxied request off the hot path.
	traceBlock := tracecollector.NewWithChannel(
		traceCh,
		tracecollector.WithLogger(slog.Default()),
	)

	// SchemaFingerprintBlock computes SHA-256 structural fingerprints of JSON bodies.
	fpStore := ontology.NewSchemaFingerprintStore(pool)
	schemaFPBlock := schemafp.New(
		fpStore,
		schemafp.WithLogger(slog.Default()),
	)

	// Create block chain. TraceCollector and SchemaFingerprintBlock go first so they
	// capture all traffic regardless of auth/ratelimit outcomes.
	chain := gateway.NewBlockChain(traceBlock, schemaFPBlock)

	// Create health handler.
	healthHandler := gateway.NewHealthHandler(loader, pool)

	// Build dynamic gateway handler that rebuilds on config reload.
	dynamicHandler, err := gateway.NewDynamicHandler(loader, chain, slog.Default())
	if err != nil {
		return fmt.Errorf("building gateway handler: %w", err)
	}

	// Wire config reload to handler rebuild.
	// The watcher calls loader.Reload() → onReload callback → dynamicHandler.Rebuild().
	reloadCallback = func(_, _ *domain.GatewayConfig) {
		if err := dynamicHandler.Rebuild(); err != nil {
			slog.Error("failed to rebuild handler on config reload", "error", err)
		}
	}

	// Wrap gateway handler with observability middleware.
	// Order: LoggingMiddleware(TracingMiddleware(MetricsMiddleware(handler)))
	// so trace_id is available to logging middleware.
	var wrappedHandler http.Handler = dynamicHandler
	wrappedHandler = gwMetrics.Middleware(wrappedHandler)
	wrappedHandler = observability.TracingMiddleware(wrappedHandler)
	wrappedHandler = observability.LoggingMiddleware(slog.Default(), observability.LoggingConfig{
		Level: slog.LevelDebug,
	})(wrappedHandler)

	// Combine health endpoints, metrics, and gateway handler on a single mux.
	var mcpHTTPHandler *mcp.MCPHTTPHandler
	if cfg.mcpEnabled {
		// Build DLP scanner (Presidio sidecar).
		presidioClient := &http.Client{Timeout: 100 * time.Millisecond}
		dlpScanner, dlpErr := mcp.NewDLPScanner(cfg.mcpPresidioURL, presidioClient)
		if dlpErr != nil {
			slog.Warn("MCP DLP scanner init failed, DLP gate disabled", "error", dlpErr)
		}

		// Build audit logger using the Postgres pool.
		auditLogger := audit.NewAgentAuditLogger(pool)

		// Build rate limiter (Postgres-backed). TODO: wire real RateLimitStore.
		// For now, MCP_RATE_LIMIT_RPM is read but store is nil → no rate limiting.
		_ = cfg.mcpRateLimitRPM

		// Build recursion detector.
		recursionDetector := mcp.NewRecursionDetector(cfg.mcpMaxDepth)

		// Build the server factory. Each SSE connection gets an isolated Server instance.
		factory := func() *mcp.Server {
			return mcp.NewServer(mcp.ServerOptions{
				APIBaseURL:        cfg.listenAddr,
				DLPScanner:        dlpScanner,
				AuditLogger:       auditLogger,
				RecursionDetector: recursionDetector,
			})
		}
		mcpHTTPHandler = mcp.NewMCPHTTPHandler(factory)
		slog.Info("MCP gateway enabled",
			"presidio_url", cfg.mcpPresidioURL,
			"max_depth", cfg.mcpMaxDepth,
			"rate_limit_rpm", cfg.mcpRateLimitRPM,
		)
	}

	combined := buildCombinedHandler(healthHandler, wrappedHandler, cfg.metricsPath, observability.MetricsHandler(promReg), mcpHTTPHandler)

	_ = aiMetrics // AI metrics passed to handler via WithAIMetrics option when AI handler is wired.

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

	// --- Traffic pipeline background workers ---

	// TraceWriter drains the channel and bulk-inserts into request_traces.
	traceWriter := tracecollector.NewTraceWriter(
		pool,
		traceCh,
		tracecollector.WithBatchSize(500),
		tracecollector.WithFlushInterval(100*time.Millisecond),
		tracecollector.WithWriterLogger(slog.Default()),
	)

	// WindowAggregator processes 1-minute windows of request_traces into
	// consumer_profiles and relationships tables.
	aggregator := ontology.NewWindowAggregator(
		pool,
		ontology.WithAggregatorInterval(parseDurationOrDefault("FLEXGW_AGGREGATOR_INTERVAL", 60*time.Second)),
		ontology.WithAggregatorLogger(slog.Default()),
	)

	// TrafficPopulator reads relationships and upserts graph nodes/edges.
	ageStore := ontology.NewAGEStore(pool)
	populator := ontology.NewTrafficPopulator(
		ageStore,
		pool,
		ontology.WithPopulatorInterval(parseDurationOrDefault("FLEXGW_POPULATOR_INTERVAL", 60*time.Second)),
		ontology.WithPopulatorLogger(slog.Default()),
	)

	// ConfidenceDecayer applies exponential decay to stale traffic-inferred edges.
	decayer := ontology.NewConfidenceDecayer(
		pool,
		ontology.WithDecayInterval(parseDurationOrDefault("FLEXGW_DECAY_INTERVAL", 6*time.Hour)),
		ontology.WithDecayLogger(slog.Default()),
	)

	slog.Info("traffic observation pipeline configured",
		"trace_channel_cap", 10_000,
		"trace_batch_size", 500,
		"trace_flush_interval", 100*time.Millisecond,
	)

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

	// Traffic pipeline workers.
	g.Go(func() error { return traceWriter.Run(gCtx) })
	g.Go(func() error { return aggregator.Run(gCtx) })
	g.Go(func() error { return populator.Run(gCtx) })
	g.Go(func() error { return decayer.Run(gCtx) })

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

		// Flush OTel spans and metrics (concurrency.md step 7).
		otelCtx, otelCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer otelCancel()
		if err := tracingShutdown(otelCtx); err != nil {
			slog.Error("otel tracing shutdown error", "error", err)
		}

		slog.Info("shutdown complete")
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("errgroup: %w", err)
	}

	return nil
}

// buildCombinedHandler returns an http.Handler that routes health endpoints,
// the metrics endpoint, optional MCP endpoints, and gateway traffic.
// mcpHandler may be nil (when MCP_ENABLED=false).
func buildCombinedHandler(health *gateway.HealthHandler, gw http.Handler, metricsPath string, metricsHandler http.Handler, mcpHandler *mcp.MCPHTTPHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/healthz":
			health.HandleLiveness(w, r)
		case r.URL.Path == "/readyz":
			health.HandleReadiness(w, r)
		case strings.HasPrefix(r.URL.Path, "/healthz/"):
			health.HandleDeep(w, r)
		case r.URL.Path == metricsPath:
			metricsHandler.ServeHTTP(w, r)
		case mcpHandler != nil && r.URL.Path == "/mcp/sse":
			mcpHandler.HandleSSE(w, r)
		case mcpHandler != nil && r.URL.Path == "/mcp/messages":
			mcpHandler.HandleMessages(w, r)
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
	otlpEndpoint    string
	otelSampleRate  float64
	metricsPath     string
	// MCP gateway feature flag (AGT-*).
	mcpEnabled     bool
	mcpPresidioURL string
	mcpRateLimitRPM int
	mcpMaxDepth    int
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
		otlpEndpoint:    os.Getenv("FLEXGW_OTLP_ENDPOINT"),
		otelSampleRate:  parseFloatOrDefault("FLEXGW_OTEL_SAMPLE_RATE", 1.0),
		metricsPath:     envOrDefault("FLEXGW_METRICS_PATH", "/metrics"),
	}

	if cfg.databaseURL == "" {
		slog.Error("FLEXGW_DATABASE_URL is required")
		os.Exit(1)
	}

	// MCP gateway config (feature-flagged, default off).
	cfg.mcpEnabled = os.Getenv("MCP_ENABLED") == "true"
	cfg.mcpPresidioURL = envOrDefault("MCP_PRESIDIO_URL", "http://localhost:5002")
	cfg.mcpRateLimitRPM = parseIntOrDefault("MCP_RATE_LIMIT_RPM", 60)
	cfg.mcpMaxDepth = parseIntOrDefault("MCP_MAX_DEPTH", 10)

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

// parseFloatOrDefault parses a float64 from env var or returns the default.
func parseFloatOrDefault(key string, defaultVal float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		slog.Warn("invalid float, using default", "key", key, "value", v, "default", defaultVal)
		return defaultVal
	}
	return f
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

// parseIntOrDefault reads an int from env var or returns the default.
func parseIntOrDefault(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		slog.Warn("invalid int, using default", "key", key, "value", v, "default", defaultVal)
		return defaultVal
	}
	return n
}
