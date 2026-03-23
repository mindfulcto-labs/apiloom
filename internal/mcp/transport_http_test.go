package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestMCPHTTPHandler creates an MCPHTTPHandler for testing with "test-key" API key.
func newTestMCPHTTPHandler() *mcp.MCPHTTPHandler {
	factory := func() *mcp.Server {
		return mcp.NewServer(mcp.ServerOptions{
			APIBaseURL: "http://localhost:9999",
			OrgID:      "test-org",
			APIKey:     "test-key",
		})
	}
	return mcp.NewMCPHTTPHandler(factory)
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
// POST /mcp/messages
// ---------------------------------------------------------------------------

func TestHTTPTransport_Initialize_Success(t *testing.T) {
	t.Parallel()

	h := newTestMCPHTTPHandler()
	body := initializeMsg(1)

	req := httptest.NewRequest(http.MethodPost, "/mcp/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.HandleMessages(w, req)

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

	h := newTestMCPHTTPHandler()
	req := httptest.NewRequest(http.MethodPost, "/mcp/messages", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.HandleMessages(w, req)

	// HandleMessages returns 400 for invalid JSON (RFC 7807).
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHTTPTransport_SSEHeaders(t *testing.T) {
	t.Parallel()

	h := newTestMCPHTTPHandler()
	req := httptest.NewRequest(http.MethodGet, "/mcp/sse", nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	h.HandleSSE(w, req)

	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
}
