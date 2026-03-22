package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/flexgateway/flexgateway/internal/mcp"
)

var (
	mcpAPIKey    string
	mcpMaxBudget int
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP (Model Context Protocol) server commands",
	Long:  "Commands for running the FlexGateway MCP server, enabling AI agent integration.",
}

var mcpServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server on stdio",
	Long: `Start the FlexGateway MCP server using JSON-RPC over stdio (stdin/stdout).

The server exposes 15 tools for AI coding agents to manage routes, consumers,
configurations, and monitor gateway health. Logging goes to stderr only.

Configure via flags or environment variables:
  --api-key or FLEXGATEWAY_MCP_KEY for authentication
  --max-budget to limit operations per session (default: 100)`,
	RunE: runMCPServe,
}

func init() {
	mcpServeCmd.Flags().StringVar(&mcpAPIKey, "api-key", "", "API key for MCP session authentication (env: FLEXGATEWAY_MCP_KEY)")
	mcpServeCmd.Flags().IntVar(&mcpMaxBudget, "max-budget", 100, "Maximum operations per session")

	mcpCmd.AddCommand(mcpServeCmd)
	rootCmd.AddCommand(mcpCmd)
}

func runMCPServe(_ *cobra.Command, _ []string) error {
	// Logging to stderr only -- stdout is MCP protocol.
	log.SetOutput(os.Stderr)

	// Resolve API key from flag or env var.
	key := mcpAPIKey
	if key == "" {
		key = os.Getenv("FLEXGATEWAY_MCP_KEY")
	}

	// Create stdio transport.
	transport := mcp.NewStdioTransport(os.Stdin, os.Stdout)

	// Create HTTP client for control plane API calls.
	client := &http.Client{Timeout: 30 * time.Second}

	// Create MCP server.
	srv := mcp.NewServer(mcp.ServerOptions{
		Transport:  transport,
		APIBaseURL: apiURL,
		OrgID:      orgID,
		APIKey:     key,
		MaxBudget:  mcpMaxBudget,
		HTTPClient: client,
	})

	// Register all 15 tools.
	mcp.RegisterCRUDTools(srv.Registry(), client, apiURL, orgID)
	mcp.RegisterSearchTools(srv.Registry(), client, apiURL, orgID)
	mcp.RegisterOpsTools(srv.Registry(), client, apiURL, orgID)

	// Set up signal handling for clean shutdown.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		log.Println("Received shutdown signal, stopping MCP server...")
		cancel()
	}()

	log.Printf("FlexGateway MCP server starting (api-url=%s, org=%s, budget=%d)", apiURL, orgID, mcpMaxBudget)
	return srv.Serve(ctx)
}
