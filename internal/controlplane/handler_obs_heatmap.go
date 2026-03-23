package controlplane

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/obs"
)

// validHeatmapWindows maps user-facing window strings to Postgres interval strings.
var validHeatmapWindows = map[string]string{
	"5m":  "5 minutes",
	"1h":  "1 hour",
	"24h": "24 hours",
	"7d":  "7 days",
}

// -- Postgres implementation -------------------------------------------

type postgresHeatmapQuerier struct {
	pool *pgxpool.Pool
}

// NewPostgresHeatmapQuerier creates a HeatmapQuerier backed by Postgres.
func NewPostgresHeatmapQuerier(pool *pgxpool.Pool) obs.HeatmapQuerier {
	return &postgresHeatmapQuerier{pool: pool}
}

func (q *postgresHeatmapQuerier) QueryHeatmap(ctx context.Context, orgID uuid.UUID, window string) (*obs.HeatmapData, error) {
	interval, ok := validHeatmapWindows[window]
	if !ok {
		return nil, fmt.Errorf("invalid window: %s", window)
	}

	const query = `
		SELECT
		    TO_CHAR(DATE_TRUNC('minute', bucket_time) AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS bucket,
		    COALESCE(r.name, 'unknown') AS route_name,
		    COALESCE(AVG(latency_p50_ms), 0) AS p50_ms,
		    COALESCE(AVG(latency_p95_ms), 0) AS p95_ms,
		    COALESCE(AVG(latency_p99_ms), 0) AS p99_ms,
		    SUM(request_count)              AS request_count
		FROM obs_metrics_agg m
		LEFT JOIN routes r ON r.id = m.route_id
		WHERE m.org_id = $1
		  AND m.bucket_time >= NOW() - $2::interval
		  AND m.route_id IS NOT NULL
		GROUP BY 1, 2
		ORDER BY 1, 2
	`

	rows, err := q.pool.Query(ctx, query, orgID, interval)
	if err != nil {
		return nil, fmt.Errorf("querying heatmap: %w", err)
	}
	defer rows.Close()

	var cells []obs.HeatmapCell
	routeSet := map[string]struct{}{}
	bucketSet := map[string]struct{}{}

	for rows.Next() {
		var cell obs.HeatmapCell
		if err := rows.Scan(&cell.Time, &cell.Route, &cell.P50Ms, &cell.P95Ms, &cell.P99Ms, &cell.RequestCount); err != nil {
			return nil, fmt.Errorf("scanning heatmap row: %w", err)
		}
		cells = append(cells, cell)
		routeSet[cell.Route] = struct{}{}
		bucketSet[cell.Time] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating heatmap rows: %w", err)
	}

	routes := sortedKeys(routeSet)
	buckets := sortedKeys(bucketSet)

	if cells == nil {
		cells = []obs.HeatmapCell{}
	}

	return &obs.HeatmapData{
		Cells:       cells,
		Routes:      routes,
		TimeBuckets: buckets,
	}, nil
}

// sortedKeys returns a sorted slice of map keys.
func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// simple sort for deterministic output
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

// -- Handler ----------------------------------------------------------

// ObsHeatmapHandler serves the latency heatmap endpoint.
type ObsHeatmapHandler struct {
	querier obs.HeatmapQuerier
}

// NewObsHeatmapHandler creates a new heatmap handler.
func NewObsHeatmapHandler(querier obs.HeatmapQuerier) *ObsHeatmapHandler {
	return &ObsHeatmapHandler{querier: querier}
}

// RegisterObsHeatmapRoutes registers heatmap routes on the provided mux.
func RegisterObsHeatmapRoutes(mux *http.ServeMux, h *ObsHeatmapHandler) {
	mux.HandleFunc("GET /api/v1/obs/metrics/heatmap", h.handleHeatmap)
}

func (h *ObsHeatmapHandler) handleHeatmap(w http.ResponseWriter, r *http.Request) {
	window := r.URL.Query().Get("window")
	if window == "" {
		window = "1h"
	}
	if _, ok := validHeatmapWindows[window]; !ok {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "invalid window; must be one of: 5m, 1h, 24h, 7d")
		return
	}

	// In production, org ID comes from auth middleware. Use nil UUID for now.
	orgID := orgIDFromRequest(r)

	data, err := h.querier.QueryHeatmap(r.Context(), orgID, window)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to query heatmap")
		return
	}

	WriteJSON(w, http.StatusOK, data)
}
