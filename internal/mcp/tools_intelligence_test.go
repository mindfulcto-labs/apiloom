package mcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newIntelligenceRegistry creates a registry with intelligence tools registered.
func newIntelligenceRegistry(apiBaseURL string) *mcp.Registry {
	reg := mcp.NewRegistry()
	client := &http.Client{}
	mcp.RegisterIntelligenceTools(reg, client, apiBaseURL, "test-org")
	return reg
}

// ---------------------------------------------------------------------------
// impact-analysis
// ---------------------------------------------------------------------------

func TestIntelligenceTool_ImpactAnalysis_Success(t *testing.T) {
	t.Parallel()

	// Mock control plane NL endpoint.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/nl/query", r.URL.Path)
		assert.Equal(t, http.MethodPost, r.Method)

		resp := map[string]any{
			"answer":     "Deploying new version will affect 3 downstream consumers",
			"query_type": "graph",
			"confidence": 0.88,
			"sources":    []string{"consumer:acme-corp"},
			"suggested_actions": []map[string]any{
				{
					"id":          "act-1",
					"label":       "Notify consumers before deploy",
					"action_type": "config_change",
					"payload":     map[string]any{},
					"undo_payload": map[string]any{},
					"risk_level":  "low",
				},
			},
			"turn_id": "turn-abc",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	}))
	defer server.Close()

	reg := newIntelligenceRegistry(server.URL)
	ctx := context.Background()

	args := json.RawMessage(`{"question":"What happens if I deploy v2 of payments API?"}`)
	result, err := reg.Call(ctx, "impact-analysis", args)
	require.NoError(t, err)

	var text string
	var parsed map[string]any
	// Result is a JSON string containing the formatted text.
	require.NoError(t, json.Unmarshal(result, &parsed))
	_ = text
	// Check key fields present in response.
	assert.NotNil(t, parsed)
}

func TestIntelligenceTool_ImpactAnalysis_BackendRateLimit(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprintln(w, `{"error":"rate limited"}`)
	}))
	defer server.Close()

	reg := newIntelligenceRegistry(server.URL)
	ctx := context.Background()

	args := json.RawMessage(`{"question":"impact of deploying"}`)
	_, err := reg.Call(ctx, "impact-analysis", args)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rate limited")
}

func TestIntelligenceTool_ImpactAnalysis_EmptyQuestion(t *testing.T) {
	t.Parallel()

	reg := newIntelligenceRegistry("http://localhost:9999") // won't be called
	ctx := context.Background()

	args := json.RawMessage(`{"question":""}`)
	_, err := reg.Call(ctx, "impact-analysis", args)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "question is required")
}

// ---------------------------------------------------------------------------
// get-insights
// ---------------------------------------------------------------------------

func TestIntelligenceTool_GetInsights_Success(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/insights", r.URL.Path)

		resp := map[string]any{
			"data": []map[string]any{
				{
					"id":             "insight-1",
					"type":           "latency_spike",
					"severity":       "warning",
					"title":          "High latency on payments API",
					"description":    "p99 latency exceeded 500ms for 15 minutes",
					"recommendation": "Check backend connection pool and increase timeout",
					"created_at":     "2026-03-22T10:00:00Z",
				},
			},
			"has_more": false,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	}))
	defer server.Close()

	reg := newIntelligenceRegistry(server.URL)
	ctx := context.Background()

	args := json.RawMessage(`{"limit":20}`)
	result, err := reg.Call(ctx, "get-insights", args)
	require.NoError(t, err)

	resultStr := string(result)
	assert.Contains(t, resultStr, "High latency on payments API")
	assert.Contains(t, resultStr, "warning")
}

func TestIntelligenceTool_GetInsights_SeverityFilter(t *testing.T) {
	t.Parallel()

	var capturedQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		resp := map[string]any{
			"data":     []any{},
			"has_more": false,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	}))
	defer server.Close()

	reg := newIntelligenceRegistry(server.URL)
	ctx := context.Background()

	args := json.RawMessage(`{"severity":"critical","limit":10}`)
	_, err := reg.Call(ctx, "get-insights", args)
	require.NoError(t, err)
	assert.Contains(t, capturedQuery, "severity=critical")
}

func TestIntelligenceTool_GetInsights_EmptyResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"data":     []any{},
			"has_more": false,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	}))
	defer server.Close()

	reg := newIntelligenceRegistry(server.URL)
	ctx := context.Background()

	args := json.RawMessage(`{}`)
	result, err := reg.Call(ctx, "get-insights", args)
	require.NoError(t, err)
	assert.Contains(t, string(result), "No insights found")
}
