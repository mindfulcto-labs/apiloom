package obs

import (
	"context"

	"github.com/google/uuid"
)

// HeatmapCell is a single cell in the latency heatmap: one (time bucket, route) pair.
type HeatmapCell struct {
	Time         string  `json:"time"`
	Route        string  `json:"route"`
	P50Ms        float64 `json:"p50_ms"`
	P95Ms        float64 `json:"p95_ms"`
	P99Ms        float64 `json:"p99_ms"`
	RequestCount int64   `json:"request_count"`
}

// HeatmapData is the full heatmap response.
type HeatmapData struct {
	Cells       []HeatmapCell `json:"cells"`
	Routes      []string      `json:"routes"`
	TimeBuckets []string      `json:"time_buckets"`
}

// AIProviderMetrics holds aggregated AI metrics for a single (provider, model) pair.
type AIProviderMetrics struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	TokensIn     int64   `json:"tokens_in"`
	TokensOut    int64   `json:"tokens_out"`
	CostUSD      float64 `json:"cost_usd"`
	RequestCount int64   `json:"request_count"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	P99LatencyMs float64 `json:"p99_latency_ms"`
}

// AIObsData is the full AI observability response.
type AIObsData struct {
	Providers         []AIProviderMetrics `json:"providers"`
	TotalCostUSD      float64             `json:"total_cost_usd"`
	TotalTokens       int64               `json:"total_tokens"`
	BudgetUtilization map[string]float64  `json:"budget_utilization"`
}

// HeatmapQuerier is the interface consumed by the heatmap handler.
type HeatmapQuerier interface {
	QueryHeatmap(ctx context.Context, orgID uuid.UUID, window string) (*HeatmapData, error)
}

// AIMetricsSource is the interface consumed by the AI metrics handler.
type AIMetricsSource interface {
	GatherAIMetrics(ctx context.Context, orgID uuid.UUID, window string) (*AIObsData, error)
}
