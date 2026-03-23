package mcp_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestMCPHandler creates an HTTP handler for testing with "test-key" API key.
func newTestMCPHandler() http.Handler {
	opts := mcp.ServerOptions{
		APIBaseURL: "http://localhost:9999",
		OrgID:      "test-org",
		APIKey:     "test-key",
	}
	return mcp.NewMCPHTTPHandler(opts)
}

func initializeMsg(id int) []byte {
	msg := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"clientInfo": map[string]string{
				"name":    "test-client",
				"version": "1.0",
			},
			"apiKey": "test-key",
		},
	}
	data, _ := json.Marshal(msg)
	return data
}

// ---------------------------------------------------------------------------
// POST /mcp
// ---------------------------------------------------------------------------

func TestHTTPTransport_Initialize_Success(t *testing.T) {
	t.Parallel()

	handler := newTestMCPHandler()
	body := initializeMsg(1)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.NotEmpty(t, w.Header().Get("X-Request-Id"))

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "2.0", resp["jsonrpc"])
	assert.NotNil(t, resp["result"])

	result, ok := resp["result"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "2024-11-05", result["protocolVersion"])

	serverInfo, ok := result["serverInfo"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "0.3.0", serverInfo["version"])
}

func TestHTTPTransport_InvalidJSON(t *testing.T) {
	t.Parallel()

	handler := newTestMCPHandler()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code) // JSON-RPC errors still return 200

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotNil(t, resp["error"])

	rpcErr, ok := resp["error"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(-32700), rpcErr["code"]) // Parse error
}

func TestHTTPTransport_WrongMethod_NoContentType(t *testing.T) {
	t.Parallel()

	handler := newTestMCPHandler()
	body := initializeMsg(1)

	// Missing Content-Type header.
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	// No Content-Type set.
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	// Should still work (Content-Type check is lenient in MCP)
	// OR return 400 if we enforce it. The plan says "400 HTTP error".
	// Implementation choice: 400 for non-application/json.
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------------------------------------------------------------------------
// GET /mcp/stream
// ---------------------------------------------------------------------------

func TestHTTPTransport_SSEStream_NotImplemented(t *testing.T) {
	t.Parallel()

	handler := newTestMCPHandler()
	req := httptest.NewRequest(http.MethodGet, "/mcp/stream", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotImplemented, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotNil(t, resp["error"])
}
