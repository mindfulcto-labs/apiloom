package controlplane

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/obs"
)

// validAIWindows maps user-facing window strings to Postgres interval strings.
// Reuses the same set as heatmap windows.
var validAIWindows = map[string]string{
	"5m":  "5 minutes",
	"1h":  "1 hour",
	"24h": "24 hours",
	"7d":  "7 days",
}

// -- Postgres implementation -------------------------------------------

type postgresAIMetricsSource struct {
	pool *pgxpool.Pool
}

// NewPostgresAIMetricsSource creates an AIMetricsSource backed by Postgres.
func NewPostgresAIMetricsSource(pool *pgxpool.Pool) obs.AIMetricsSource {
	return &postgresAIMetricsSource{pool: pool}
}

func (s *postgresAIMetricsSource) GatherAIMetrics(ctx context.Context, orgID uuid.UUID, window string) (*obs.AIObsData, error) {
	interval, ok := validAIWindows[window]
	if !ok {
		return nil, fmt.Errorf("invalid window: %s", window)
	}

	// Query aggregated AI metrics per (provider, model).
	const providerQuery = `
		SELECT
		    COALESCE(ai_provider, 'unknown')  AS provider,
		    COALESCE(ai_model, 'unknown')     AS model,
		    SUM(ai_tokens_in)                 AS tokens_in,
		    SUM(ai_tokens_out)                AS tokens_out,
		    SUM(ai_cost_usd)                  AS cost_usd,
		    SUM(request_count)                AS request_count,
		    COALESCE(AVG(latency_p50_ms), 0)  AS avg_latency_ms,
		    COALESCE(AVG(latency_p99_ms), 0)  AS p99_latency_ms
		FROM obs_metrics_agg
		WHERE org_id = $1
		  AND bucket_time >= NOW() - $2::interval
		  AND ai_provider IS NOT NULL
		GROUP BY 1, 2
		ORDER BY cost_usd DESC
	`

	rows, err := s.pool.Query(ctx, providerQuery, orgID, interval)
	if err != nil {
		return nil, fmt.Errorf("querying AI provider metrics: %w", err)
	}
	defer rows.Close()

	var providers []obs.AIProviderMetrics
	var totalCost float64
	var totalTokens int64

	for rows.Next() {
		var p obs.AIProviderMetrics
		if err := rows.Scan(
			&p.Provider, &p.Model,
			&p.TokensIn, &p.TokensOut,
			&p.CostUSD, &p.RequestCount,
			&p.AvgLatencyMs, &p.P99LatencyMs,
		); err != nil {
			return nil, fmt.Errorf("scanning AI provider row: %w", err)
		}
		providers = append(providers, p)
		totalCost += p.CostUSD
		totalTokens += p.TokensIn + p.TokensOut
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating AI provider rows: %w", err)
	}

	if providers == nil {
		providers = []obs.AIProviderMetrics{}
	}

	// Query budget utilization from token_budgets table.
	budgetUtil := make(map[string]float64)

	const budgetQuery = `
		SELECT
		    consumer_id::text,
		    CASE WHEN max_cost_usd > 0 THEN LEAST(current_cost_usd / max_cost_usd, 1.0) ELSE 0 END AS utilization
		FROM token_budgets
		WHERE org_id = $1
		  AND max_cost_usd > 0
	`
	budgetRows, err := s.pool.Query(ctx, budgetQuery, orgID)
	if err == nil {
		defer budgetRows.Close()
		for budgetRows.Next() {
			var consumerID string
			var util float64
			if scanErr := budgetRows.Scan(&consumerID, &util); scanErr == nil {
				budgetUtil[consumerID] = util
			}
		}
		// Ignore budget query errors — non-critical, return empty map.
	}

	return &obs.AIObsData{
		Providers:         providers,
		TotalCostUSD:      totalCost,
		TotalTokens:       totalTokens,
		BudgetUtilization: budgetUtil,
	}, nil
}

// -- Handler ----------------------------------------------------------

// ObsAIHandler serves the AI observability endpoint.
type ObsAIHandler struct {
	source obs.AIMetricsSource
}

// NewObsAIHandler creates a new AI metrics handler.
func NewObsAIHandler(source obs.AIMetricsSource) *ObsAIHandler {
	return &ObsAIHandler{source: source}
}

// RegisterObsAIRoutes registers AI metrics routes on the provided mux.
func RegisterObsAIRoutes(mux *http.ServeMux, h *ObsAIHandler) {
	mux.HandleFunc("GET /api/v1/obs/ai/metrics", h.handleAIMetrics)
}

func (h *ObsAIHandler) handleAIMetrics(w http.ResponseWriter, r *http.Request) {
	window := r.URL.Query().Get("window")
	if window == "" {
		window = "24h"
	}
	if _, ok := validAIWindows[window]; !ok {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "invalid window; must be one of: 5m, 1h, 24h, 7d")
		return
	}

	orgID := orgIDFromRequest(r)

	data, err := h.source.GatherAIMetrics(r.Context(), orgID, window)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to gather AI metrics")
		return
	}

	// Ensure budget_utilization is never null in JSON.
	if data.BudgetUtilization == nil {
		data.BudgetUtilization = map[string]float64{}
	}

	WriteJSON(w, http.StatusOK, data)
}
