package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// RegisterOpsTools registers the 6 operational tools with the given registry.
func RegisterOpsTools(reg *Registry, client *http.Client, apiBaseURL, orgID string) {
	h := &crudHelper{client: client, baseURL: strings.TrimRight(apiBaseURL, "/"), orgID: orgID}

	reg.Register(&Tool{
		Name:        "get-traffic-stats",
		Description: "Get traffic statistics including request counts, latency percentiles, and error rates for a time window",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"time_window":{"type":"string","description":"Time window (e.g. 1h, 24h, 7d). Default: 1h"}}}`),
		Handler:     h.getTrafficStats,
	})

	reg.Register(&Tool{
		Name:        "get-request-logs",
		Description: "Get recent request log entries with optional filtering by path, status code, or method",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"Filter by request path"},"status_code":{"type":"integer","description":"Filter by HTTP status code"},"method":{"type":"string","description":"Filter by HTTP method (GET, POST, etc.)"},"limit":{"type":"integer","description":"Max entries to return (1-100, default 50)"}}}`),
		Handler:     h.getRequestLogs,
	})

	reg.Register(&Tool{
		Name:        "get-config-diff",
		Description: "Show the diff between two config versions, reporting added, removed, and changed keys",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"from_version":{"type":"integer","description":"Source version number"},"to_version":{"type":"integer","description":"Target version number"}},"required":["from_version","to_version"]}`),
		Handler:     h.getConfigDiff,
	})

	reg.Register(&Tool{
		Name:        "apply-config",
		Description: "Apply a configuration change by creating a new config version. IMPORTANT: This modifies configuration.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"config":{"type":"object","description":"Configuration snapshot to apply"},"description":{"type":"string","description":"Description of the change"}},"required":["config","description"]}`),
		Handler:     h.applyConfig,
	})

	reg.Register(&Tool{
		Name:        "get-health",
		Description: "Get gateway and control plane health status including uptime, database status, and resource counts",
		InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		Handler:     h.getHealth,
	})

	reg.Register(&Tool{
		Name:        "troubleshoot",
		Description: "Analyze gateway health and recent errors to produce a diagnostic summary with suggested fixes. Read-only analytical tool.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"error_type":{"type":"string","description":"Filter by error type (e.g. 5xx, timeout, auth_failure)"}}}`),
		Handler:     h.troubleshoot,
	})
}

// --- Operational tool handlers ---

type trafficStatsArgs struct {
	TimeWindow string `json:"time_window"`
}

func (h *crudHelper) getTrafficStats(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a trafficStatsArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}
	if a.TimeWindow == "" {
		a.TimeWindow = "1h"
	}

	// Fetch status which contains resource counts and uptime.
	status, err := h.fetchStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching status: %w", err)
	}

	// Synthesize traffic stats from available data.
	stats := map[string]any{
		"time_window":     a.TimeWindow,
		"total_requests":  "N/A (traffic endpoint not yet available)",
		"error_rate":      "N/A",
		"avg_latency_ms":  "N/A",
		"p95_latency_ms":  "N/A",
		"p99_latency_ms":  "N/A",
		"uptime_seconds":  status["uptime_seconds"],
		"active_routes":   getNestedInt(status, "resources", "routes"),
		"active_backends": getNestedInt(status, "resources", "backends"),
		"note":            "Detailed traffic metrics will be available when the metrics endpoint is implemented. Currently showing system status.",
	}

	return json.MarshalIndent(stats, "", "  ")
}

type requestLogsArgs struct {
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	Method     string `json:"method"`
	Limit      int    `json:"limit"`
}

const maxLogLimit = 100

func (h *crudHelper) getRequestLogs(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a requestLogsArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}
	if a.Limit <= 0 {
		a.Limit = 50
	}
	if a.Limit > maxLogLimit {
		a.Limit = maxLogLimit
	}

	// Build response with applied filters.
	resp := map[string]any{
		"limit":   a.Limit,
		"filters": buildLogFilters(a),
		"entries": []any{},
		"note":    "Request log endpoint not yet available. Filters applied: " + describeFilters(a),
	}

	return json.MarshalIndent(resp, "", "  ")
}

type configDiffArgs struct {
	FromVersion int `json:"from_version"`
	ToVersion   int `json:"to_version"`
}

func (h *crudHelper) getConfigDiff(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a configDiffArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.FromVersion <= 0 || a.ToVersion <= 0 {
		return nil, fmt.Errorf("from_version and to_version are both required and must be positive integers")
	}

	// Fetch both versions.
	fromData, err := h.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/v1/config/versions/%d", a.FromVersion), nil)
	if err != nil {
		return nil, fmt.Errorf("fetching version %d: %w", a.FromVersion, err)
	}
	toData, err := h.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/v1/config/versions/%d", a.ToVersion), nil)
	if err != nil {
		return nil, fmt.Errorf("fetching version %d: %w", a.ToVersion, err)
	}

	// Parse snapshots from version responses.
	var fromVersion, toVersion map[string]json.RawMessage
	_ = json.Unmarshal(fromData, &fromVersion)
	_ = json.Unmarshal(toData, &toVersion)

	var fromSnapshot, toSnapshot map[string]any
	if snap, ok := fromVersion["snapshot"]; ok {
		_ = json.Unmarshal(snap, &fromSnapshot)
	}
	if snap, ok := toVersion["snapshot"]; ok {
		_ = json.Unmarshal(snap, &toSnapshot)
	}

	if fromSnapshot == nil {
		fromSnapshot = map[string]any{}
	}
	if toSnapshot == nil {
		toSnapshot = map[string]any{}
	}

	// Compute diff.
	diff := computeJSONDiff(fromSnapshot, toSnapshot)

	result := map[string]any{
		"from_version": a.FromVersion,
		"to_version":   a.ToVersion,
		"changes":      diff,
	}

	return json.MarshalIndent(result, "", "  ")
}

type applyConfigArgs struct {
	Config      json.RawMessage `json:"config"`
	Description string          `json:"description"`
}

func (h *crudHelper) applyConfig(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a applyConfigArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.Description == "" {
		a.Description = "Applied via MCP"
	}

	body := map[string]any{
		"snapshot":    a.Config,
		"description": a.Description,
		"author":      "mcp",
	}

	data, err := h.doRequest(ctx, http.MethodPost, "/api/v1/config/versions", body)
	if err != nil {
		return nil, fmt.Errorf("applying config: %w", err)
	}

	// Parse response to extract version number.
	var resp map[string]any
	_ = json.Unmarshal(data, &resp)

	result := map[string]any{
		"status":      "applied",
		"version":     resp["version"],
		"description": a.Description,
	}

	return json.MarshalIndent(result, "", "  ")
}

func (h *crudHelper) getHealth(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
	status, err := h.fetchStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching health: %w", err)
	}
	return json.MarshalIndent(status, "", "  ")
}

type troubleshootArgs struct {
	ErrorType string `json:"error_type"`
}

func (h *crudHelper) troubleshoot(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a troubleshootArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}

	// Fetch health status for diagnostics.
	status, err := h.fetchStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching status for troubleshooting: %w", err)
	}

	diagnostics := buildDiagnostics(status, a.ErrorType)
	return json.MarshalIndent(diagnostics, "", "  ")
}

// --- Helper functions ---

// fetchStatus calls GET /api/v1/status and returns parsed response.
func (h *crudHelper) fetchStatus(ctx context.Context) (map[string]any, error) {
	data, err := h.doRequest(ctx, http.MethodGet, "/api/v1/status", nil)
	if err != nil {
		return nil, err
	}
	var status map[string]any
	if err := json.Unmarshal(data, &status); err != nil {
		return nil, fmt.Errorf("parsing status: %w", err)
	}
	return status, nil
}

// getNestedInt extracts an integer from a nested map path.
func getNestedInt(m map[string]any, keys ...string) any {
	var current any = m
	for _, key := range keys {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = obj[key]
	}
	return current
}

// computeJSONDiff compares two snapshots and returns a list of changes.
func computeJSONDiff(from, to map[string]any) []map[string]any {
	var changes []map[string]any

	// Find changed and removed keys.
	for key, fromVal := range from {
		if toVal, exists := to[key]; exists {
			fromJSON, _ := json.Marshal(fromVal)
			toJSON, _ := json.Marshal(toVal)
			if string(fromJSON) != string(toJSON) {
				changes = append(changes, map[string]any{
					"key":    key,
					"type":   "changed",
					"before": fromVal,
					"after":  toVal,
				})
			}
		} else {
			changes = append(changes, map[string]any{
				"key":    key,
				"type":   "removed",
				"before": fromVal,
			})
		}
	}

	// Find added keys.
	for key, toVal := range to {
		if _, exists := from[key]; !exists {
			changes = append(changes, map[string]any{
				"key":   key,
				"type":  "added",
				"after": toVal,
			})
		}
	}

	if changes == nil {
		changes = []map[string]any{}
	}

	return changes
}

// buildLogFilters creates a filter description map.
func buildLogFilters(a requestLogsArgs) map[string]any {
	filters := map[string]any{}
	if a.Path != "" {
		filters["path"] = a.Path
	}
	if a.StatusCode > 0 {
		filters["status_code"] = a.StatusCode
	}
	if a.Method != "" {
		filters["method"] = a.Method
	}
	return filters
}

// describeFilters returns a human-readable filter summary.
func describeFilters(a requestLogsArgs) string {
	var parts []string
	if a.Method != "" {
		parts = append(parts, "method="+a.Method)
	}
	if a.Path != "" {
		parts = append(parts, "path="+a.Path)
	}
	if a.StatusCode > 0 {
		parts = append(parts, fmt.Sprintf("status=%d", a.StatusCode))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// buildDiagnostics produces a diagnostic summary from health data.
func buildDiagnostics(status map[string]any, errorType string) map[string]any {
	diag := map[string]any{}

	// Check database health.
	dbStatus := "unknown"
	dbLatency := 0.0
	if db, ok := status["database"].(map[string]any); ok {
		if s, ok := db["status"].(string); ok {
			dbStatus = s
		}
		if l, ok := db["latency_ms"].(float64); ok {
			dbLatency = l
		}
	}

	// Check resource counts.
	routeCount := 0.0
	if res, ok := status["resources"].(map[string]any); ok {
		if r, ok := res["routes"].(float64); ok {
			routeCount = r
		}
	}

	var issues []map[string]string

	// Database health check.
	if dbStatus != "healthy" {
		issues = append(issues, map[string]string{
			"Issue":         "Database is " + dbStatus,
			"Likely cause":  "Database connection issue, high load, or service unavailable",
			"Suggested fix": "Check database connectivity, review pg_stat_activity, verify connection pool settings",
		})
	}

	// High database latency.
	if dbLatency > 100 {
		issues = append(issues, map[string]string{
			"Issue":         fmt.Sprintf("High database latency: %.1fms", dbLatency),
			"Likely cause":  "Slow queries, missing indexes, or resource contention",
			"Suggested fix": "Review slow query log, check for missing indexes, verify resource allocation",
		})
	}

	// No routes configured.
	if routeCount == 0 {
		issues = append(issues, map[string]string{
			"Issue":         "No routes configured",
			"Likely cause":  "Gateway not yet configured or all routes deleted",
			"Suggested fix": "Use create-route tool or import-openapi to add routes",
		})
	}

	// Error type specific analysis.
	if errorType != "" {
		issues = append(issues, buildErrorTypeIssue(errorType))
	}

	if len(issues) == 0 {
		issues = append(issues, map[string]string{
			"Issue":         "No issues detected",
			"Likely cause":  "System appears healthy",
			"Suggested fix": "No action required",
		})
	}

	diag["status"] = dbStatus
	diag["uptime_seconds"] = status["uptime_seconds"]
	diag["issues"] = issues

	return diag
}

// buildErrorTypeIssue returns diagnostic info for a specific error type.
func buildErrorTypeIssue(errorType string) map[string]string {
	switch errorType {
	case "5xx":
		return map[string]string{
			"Issue":         "5xx server errors reported",
			"Likely cause":  "Backend service failures, timeout exceeded, or configuration errors",
			"Suggested fix": "Check backend health, review route configurations, verify backend URLs are reachable",
		}
	case "timeout":
		return map[string]string{
			"Issue":         "Request timeouts reported",
			"Likely cause":  "Backend services slow to respond, network issues, or aggressive timeout settings",
			"Suggested fix": "Increase timeout values, check backend performance, review network connectivity",
		}
	case "auth_failure":
		return map[string]string{
			"Issue":         "Authentication failures reported",
			"Likely cause":  "Invalid API keys, expired tokens, or misconfigured auth blocks",
			"Suggested fix": "Verify API key validity, check token expiration, review auth block configuration",
		}
	default:
		return map[string]string{
			"Issue":         errorType + " errors reported",
			"Likely cause":  "Requires further investigation based on error details",
			"Suggested fix": "Review request logs and gateway configuration for the specific error type",
		}
	}
}
