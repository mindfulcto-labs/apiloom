package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/mcp"
)

func TestMcpServeFlags(t *testing.T) {
	// Verify the mcp serve command has expected flags.
	cmd := mcpServeCmd
	require.NotNil(t, cmd)

	assert.Equal(t, "serve", cmd.Use)

	// Check flags exist.
	f := cmd.Flags()
	apiKeyFlag := f.Lookup("api-key")
	require.NotNil(t, apiKeyFlag, "missing --api-key flag")
	assert.Equal(t, "", apiKeyFlag.DefValue)

	budgetFlag := f.Lookup("max-budget")
	require.NotNil(t, budgetFlag, "missing --max-budget flag")
	assert.Equal(t, "100", budgetFlag.DefValue)
}

func TestMcpCommandRegistered(t *testing.T) {
	// Verify mcp subcommand is on rootCmd.
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "mcp" {
			found = true
			// Check it has "serve" subcommand.
			serveFound := false
			for _, sub := range cmd.Commands() {
				if sub.Use == "serve" {
					serveFound = true
					break
				}
			}
			assert.True(t, serveFound, "mcp command should have 'serve' subcommand")
			break
		}
	}
	assert.True(t, found, "rootCmd should have 'mcp' subcommand")
}

func TestMcpServeHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"mcp", "serve", "--help"})
	err := rootCmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "api-key")
	assert.Contains(t, output, "max-budget")
	assert.Contains(t, output, "MCP")
}

func TestMcpEnvVarFallback(t *testing.T) {
	// Verify the flag description mentions FLEXGATEWAY_MCP_KEY.
	f := mcpServeCmd.Flags().Lookup("api-key")
	require.NotNil(t, f)
	assert.Contains(t, f.Usage, "FLEXGATEWAY_MCP_KEY")
}

func TestMcpToolCount(t *testing.T) {
	// Create a registry and register all tools to verify count.
	reg := mcp.NewRegistry()
	mcp.RegisterCRUDTools(reg, nil, "http://localhost:8081", "test-org")
	mcp.RegisterSearchTools(reg, nil, "http://localhost:8081", "test-org")
	mcp.RegisterOpsTools(reg, nil, "http://localhost:8081", "test-org")

	tools := reg.List()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}

	assert.Equal(t, 15, len(tools), "expected 15 total MCP tools, got: %v", names)

	// Verify all expected tools are present.
	expectedTools := []string{
		"list-routes", "get-route", "create-route", "update-route", "delete-route",
		"import-openapi", "list-consumers", "manage-consumer-keys", "search",
		"get-traffic-stats", "get-request-logs", "get-config-diff",
		"apply-config", "get-health", "troubleshoot",
	}
	nameSet := make(map[string]bool)
	for _, name := range names {
		nameSet[name] = true
	}
	for _, expected := range expectedTools {
		assert.True(t, nameSet[expected], "missing tool: %s", expected)
	}
}

func TestMcpServerIntegration(t *testing.T) {
	// Pipe JSON-RPC initialize message to a server via buffer transport.
	initMsg := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"clientInfo": map[string]any{
				"name":    "test-client",
				"version": "1.0.0",
			},
		},
	}

	listMsg := map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
		"params":  map[string]any{},
	}

	// Build input buffer with newline-delimited JSON.
	var input bytes.Buffer
	enc := json.NewEncoder(&input)
	require.NoError(t, enc.Encode(initMsg))
	require.NoError(t, enc.Encode(listMsg))

	var output bytes.Buffer

	transport := mcp.NewStdioTransport(&input, &output)
	srv := mcp.NewServer(mcp.ServerOptions{
		Transport:  transport,
		APIBaseURL: "http://localhost:8081",
		OrgID:      "test-org",
		MaxBudget:  100,
	})

	// Register all 15 tools.
	mcp.RegisterCRUDTools(srv.Registry(), nil, "http://localhost:8081", "test-org")
	mcp.RegisterSearchTools(srv.Registry(), nil, "http://localhost:8081", "test-org")
	mcp.RegisterOpsTools(srv.Registry(), nil, "http://localhost:8081", "test-org")

	// Run server until EOF.
	err := srv.Serve(t.Context())
	require.NoError(t, err)

	// Parse output lines.
	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	require.GreaterOrEqual(t, len(lines), 2, "expected at least 2 response messages")

	// Verify initialize response.
	var initResp mcp.Message
	require.NoError(t, json.Unmarshal(lines[0], &initResp))
	assert.Nil(t, initResp.Error)
	assert.NotNil(t, initResp.Result)

	var initResult map[string]any
	require.NoError(t, json.Unmarshal(initResp.Result, &initResult))
	serverInfo, ok := initResult["serverInfo"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "flexgateway-mcp", serverInfo["name"])

	// Verify tools/list response contains 15 tools.
	var listResp mcp.Message
	require.NoError(t, json.Unmarshal(lines[1], &listResp))
	assert.Nil(t, listResp.Error)

	var listResult map[string]any
	require.NoError(t, json.Unmarshal(listResp.Result, &listResult))
	tools, ok := listResult["tools"].([]any)
	require.True(t, ok)
	assert.Equal(t, 15, len(tools), "tools/list should return 15 tools")
}
