package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestOpsServer(t *testing.T, handler http.HandlerFunc) (*Registry, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	reg := NewRegistry()
	RegisterOpsTools(reg, ts.Client(), ts.URL, "test-org-id")
	return reg, ts
}

func TestOpsToolRegistration(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tools := reg.List()
	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Name] = true
	}

	expected := []string{
		"get-traffic-stats",
		"get-request-logs",
		"get-config-diff",
		"apply-config",
		"get-health",
		"troubleshoot",
	}
	for _, name := range expected {
		assert.True(t, names[name], "missing tool: %s", name)
	}
	assert.Equal(t, 6, len(tools), "expected exactly 6 ops tools")
}

func TestGetHealth(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" && r.Method == http.MethodGet {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 3600.0,
				"database": map[string]any{
					"status":     "healthy",
					"latency_ms": 1.2,
				},
				"resources": map[string]any{
					"routes":    5,
					"backends":  3,
					"consumers": 2,
				},
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "get-health", json.RawMessage(`{}`))
	require.NoError(t, err)

	resultStr := string(result)
	assert.Contains(t, resultStr, "healthy")
	assert.Contains(t, resultStr, "0.2.0")
}

func TestGetTrafficStats(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" && r.Method == http.MethodGet {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 7200.0,
				"database": map[string]any{
					"status":     "healthy",
					"latency_ms": 0.8,
				},
				"resources": map[string]any{
					"routes":    10,
					"backends":  5,
					"consumers": 3,
				},
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "get-traffic-stats", json.RawMessage(`{"time_window":"1h"}`))
	require.NoError(t, err)

	resultStr := string(result)
	assert.Contains(t, resultStr, "time_window")
	assert.Contains(t, resultStr, "1h")
}

func TestGetRequestLogs(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 100.0,
				"database":       map[string]any{"status": "healthy", "latency_ms": 1.0},
				"resources":      map[string]any{"routes": 1, "backends": 1, "consumers": 1},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()

	t.Run("default limit", func(t *testing.T) {
		result, err := reg.Call(ctx, "get-request-logs", json.RawMessage(`{}`))
		require.NoError(t, err)
		assert.Contains(t, string(result), "limit")
	})

	t.Run("limit capped at 100", func(t *testing.T) {
		result, err := reg.Call(ctx, "get-request-logs", json.RawMessage(`{"limit":500}`))
		require.NoError(t, err)
		// The response should show the capped limit
		assert.Contains(t, string(result), "100")
	})

	t.Run("with filters", func(t *testing.T) {
		result, err := reg.Call(ctx, "get-request-logs", json.RawMessage(`{"method":"GET","status_code":200,"path":"/api/v1"}`))
		require.NoError(t, err)
		assert.Contains(t, string(result), "GET")
	})
}

func TestGetConfigDiff(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/config/versions/1":
			resp := map[string]any{
				"id":          "aaa",
				"version":     1,
				"author":      "admin",
				"description": "initial",
				"snapshot": map[string]any{
					"routes": []string{"route-a"},
					"ttl":    30,
				},
			}
			json.NewEncoder(w).Encode(resp)
		case "/api/v1/config/versions/2":
			resp := map[string]any{
				"id":          "bbb",
				"version":     2,
				"author":      "admin",
				"description": "updated",
				"snapshot": map[string]any{
					"routes":  []string{"route-a", "route-b"},
					"ttl":     60,
					"logging": true,
				},
			}
			json.NewEncoder(w).Encode(resp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "get-config-diff", json.RawMessage(`{"from_version":1,"to_version":2}`))
	require.NoError(t, err)

	resultStr := string(result)
	// Should show meaningful diff info
	assert.Contains(t, resultStr, "ttl")
	assert.Contains(t, resultStr, "logging")
}

func TestGetConfigDiffMissingParams(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	ctx := context.Background()
	_, err := reg.Call(ctx, "get-config-diff", json.RawMessage(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "from_version")
}

func TestApplyConfig(t *testing.T) {
	var receivedMethod, receivedPath string
	var receivedBody map[string]any

	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/config/versions" && r.Method == http.MethodPost {
			receivedMethod = r.Method
			receivedPath = r.URL.Path
			json.NewDecoder(r.Body).Decode(&receivedBody)
			resp := map[string]any{
				"id":          "ccc",
				"version":     3,
				"author":      "mcp",
				"description": "applied via MCP",
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "apply-config", json.RawMessage(`{"config":{"routes":["a","b"]},"description":"test apply"}`))
	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, receivedMethod)
	assert.Equal(t, "/api/v1/config/versions", receivedPath)
	assert.Contains(t, string(result), "version")
}

func TestTroubleshoot(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 100.0,
				"database": map[string]any{
					"status":     "unhealthy",
					"latency_ms": 500.0,
				},
				"resources": map[string]any{
					"routes":    0,
					"backends":  0,
					"consumers": 0,
				},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "troubleshoot", json.RawMessage(`{}`))
	require.NoError(t, err)

	resultStr := string(result)
	// Should produce diagnostic output
	assert.Contains(t, resultStr, "Issue")
	assert.Contains(t, resultStr, "Suggested")
}

func TestTroubleshootWithErrorType(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 100.0,
				"database":       map[string]any{"status": "healthy", "latency_ms": 1.0},
				"resources":      map[string]any{"routes": 5, "backends": 3, "consumers": 2},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "troubleshoot", json.RawMessage(`{"error_type":"5xx"}`))
	require.NoError(t, err)

	resultStr := string(result)
	assert.Contains(t, resultStr, "5xx")
}

func TestApplyConfigDescription(t *testing.T) {
	// Verify the tool description mentions it's mutating
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tools := reg.List()
	for _, tool := range tools {
		if tool.Name == "apply-config" {
			assert.Contains(t, tool.Description, "IMPORTANT")
			assert.Contains(t, tool.Description, "modifies")
			return
		}
	}
	t.Fatal("apply-config tool not found")
}

func TestGetTrafficStatsDefaultWindow(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/status" {
			resp := map[string]any{
				"version":        "0.2.0",
				"uptime_seconds": 100.0,
				"database":       map[string]any{"status": "healthy", "latency_ms": 1.0},
				"resources":      map[string]any{"routes": 1, "backends": 1, "consumers": 1},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ctx := context.Background()
	// No time_window arg should default to "1h"
	result, err := reg.Call(ctx, "get-traffic-stats", json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.Contains(t, string(result), "1h")
}

func TestGetConfigDiffProducesMeaningfulOutput(t *testing.T) {
	reg, _ := newTestOpsServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/config/versions/10":
			json.NewEncoder(w).Encode(map[string]any{
				"version":  10,
				"snapshot": map[string]any{"key_a": "val1", "key_b": "val2"},
			})
		case "/api/v1/config/versions/11":
			json.NewEncoder(w).Encode(map[string]any{
				"version":  11,
				"snapshot": map[string]any{"key_a": "val1_changed", "key_c": "new_val"},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()
	result, err := reg.Call(ctx, "get-config-diff", json.RawMessage(`{"from_version":10,"to_version":11}`))
	require.NoError(t, err)

	resultStr := string(result)
	// Should report changes, additions, and removals
	fmt.Println("Diff result:", resultStr)
	assert.Contains(t, resultStr, "key_a")  // changed
	assert.Contains(t, resultStr, "key_b")  // removed
	assert.Contains(t, resultStr, "key_c")  // added
}
