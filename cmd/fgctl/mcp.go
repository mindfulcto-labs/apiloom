package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/spf13/cobra"

	"github.com/flexgateway/flexgateway/internal/mcp"
)

var (
	mcpAPIKey    string
	mcpMaxBudget int
	mcpHTTPAddr  string
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP (Model Context Protocol) server commands",
	Long:  "Commands for running the FlexGateway MCP server, enabling AI agent integration.",
}

var mcpServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server on stdio (or HTTP with --http)",
	Long: `Start the FlexGateway MCP server using JSON-RPC over stdio (stdin/stdout).

Use --http :8082 to start in HTTP mode instead of stdio.

The server exposes tools for AI coding agents to manage routes, consumers,
configurations, monitor gateway health, and run intelligence queries.
Logging goes to stderr only (stdio mode).

Configure via flags or environment variables:
  --api-key or FLEXGATEWAY_MCP_KEY for authentication
  --max-budget to limit operations per session (default: 100)
  --http :8082 to start HTTP transport instead of stdio`,
	RunE: runMCPServe,
}

func init() {
	mcpServeCmd.Flags().StringVar(&mcpAPIKey, "api-key", "", "API key for MCP session authentication (env: FLEXGATEWAY_MCP_KEY)")
	mcpServeCmd.Flags().IntVar(&mcpMaxBudget, "max-budget", 100, "Maximum operations per session")
	mcpServeCmd.Flags().StringVar(&mcpHTTPAddr, "http", "", "Listen address for HTTP transport (e.g. :8082). If empty, stdio is used.")

	mcpCmd.AddCommand(mcpServeCmd)
	rootCmd.AddCommand(mcpCmd)
}

func runMCPServe(_ *cobra.Command, _ []string) error {
	// Resolve API key from flag or env var.
	key := mcpAPIKey
	if key == "" {
		key = os.Getenv("FLEXGATEWAY_MCP_KEY")
	}

	// Create HTTP client for control plane API calls.
	client := &http.Client{Timeout: 30 * time.Second}

	opts := mcp.ServerOptions{
		APIBaseURL: apiURL,
		OrgID:      orgID,
		APIKey:     key,
		MaxBudget:  mcpMaxBudget,
		HTTPClient: client,
	}

	if mcpHTTPAddr != "" {
		return runMCPHTTP(opts, client, mcpHTTPAddr)
	}
	return runMCPStdio(opts, client)
}

// runMCPStdio runs the MCP server on stdin/stdout.
func runMCPStdio(opts mcp.ServerOptions, client *http.Client) error {
	// Logging to stderr only -- stdout is MCP protocol.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	// Create stdio transport.
	transport := mcp.NewStdioTransport(os.Stdin, os.Stdout)
	opts.Transport = transport

	// Create MCP server.
	srv := mcp.NewServer(opts)

	// Register all tools: CRUD, search, ops, intelligence.
	mcp.RegisterCRUDTools(srv.Registry(), client, apiURL, orgID)
	mcp.RegisterSearchTools(srv.Registry(), client, apiURL, orgID)
	mcp.RegisterOpsTools(srv.Registry(), client, apiURL, orgID)
	mcp.RegisterIntelligenceTools(srv.Registry(), client, apiURL, orgID)

	slog.Info("FlexGateway MCP server starting",
		"transport", "stdio",
		"api-url", apiURL,
		"org", orgID,
		"budget", mcpMaxBudget,
		"tools", srv.Registry().Count())

	// Set up signal handling for clean shutdown.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		slog.Info("Received shutdown signal, stopping MCP server...")
		cancel()
	}()

	return srv.Serve(ctx)
}

// runMCPHTTP runs the MCP server with HTTP transport and graceful shutdown.
func runMCPHTTP(opts mcp.ServerOptions, client *http.Client, addr string) error {
	// Build the HTTP handler using a factory that creates an isolated Server per connection.
	factory := func() *mcp.Server {
		srv := mcp.NewServer(opts)
		mcp.RegisterCRUDTools(srv.Registry(), client, apiURL, orgID)
		mcp.RegisterSearchTools(srv.Registry(), client, apiURL, orgID)
		mcp.RegisterOpsTools(srv.Registry(), client, apiURL, orgID)
		mcp.RegisterIntelligenceTools(srv.Registry(), client, apiURL, orgID)
		return srv
	}
	mcpHandler := mcp.NewMCPHTTPHandler(factory)

	// Build the full mux with MCP and health endpoints.
	mux := http.NewServeMux()
	mux.Handle("/mcp/sse", mcpHandler)
	mux.Handle("/mcp/messages", mcpHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	slog.Info("MCP server listening",
		"addr", addr,
		"transport", "http")

	// Set up listener.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", addr, err)
	}

	httpSrv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown using errgroup (no bare goroutines per concurrency rules).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g, ctx := errgroup.WithContext(ctx)

	// Signal handler goroutine.
	g.Go(func() error {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		select {
		case sig := <-sigCh:
			slog.Info("Received shutdown signal", "signal", sig.String())
			cancel()
		case <-ctx.Done():
		}
		return nil
	})

	// HTTP server goroutine.
	g.Go(func() error {
		slog.Info("HTTP server accepting connections", "addr", ln.Addr().String())
		if serveErr := httpSrv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			return fmt.Errorf("http server: %w", serveErr)
		}
		return nil
	})

	// Shutdown watcher goroutine.
	g.Go(func() error {
		<-ctx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()
		slog.Info("Shutting down HTTP MCP server...")
		if shutdownErr := httpSrv.Shutdown(shutdownCtx); shutdownErr != nil {
			return fmt.Errorf("shutdown: %w", shutdownErr)
		}
		return nil
	})

	return g.Wait()
}
