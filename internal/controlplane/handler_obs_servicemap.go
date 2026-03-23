package controlplane

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/obs"
)

// computeHealthScore returns a health score in [0, 100].
// If total is 0 (no traffic), we consider the node healthy.
func computeHealthScore(total, errors int64) float64 {
	if total == 0 {
		return 100
	}
	score := 100.0 * (1.0 - float64(errors)/float64(total))
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

// -- Postgres implementation -------------------------------------------

type postgresServiceMapQuerier struct {
	pool *pgxpool.Pool
}

// NewPostgresServiceMapQuerier creates a ServiceMapQuerier backed by Postgres.
func NewPostgresServiceMapQuerier(pool *pgxpool.Pool) obs.ServiceMapQuerier {
	return &postgresServiceMapQuerier{pool: pool}
}

func (q *postgresServiceMapQuerier) BuildServiceMap(ctx context.Context, orgID uuid.UUID) (*obs.ServiceMapData, error) {
	// 1. Fetch active routes and their backend IDs from config JSONB.
	const routeQuery = `
		SELECT id::text, name, COALESCE(config->>'backend_id', '') AS backend_id
		FROM routes
		WHERE org_id = $1 AND is_active = true
	`
	routeRows, err := q.pool.Query(ctx, routeQuery, orgID)
	if err != nil {
		return nil, fmt.Errorf("querying routes: %w", err)
	}
	defer routeRows.Close()

	type routeInfo struct {
		id        string
		name      string
		backendID string
	}
	var routeList []routeInfo
	routeIDSet := map[string]struct{}{}

	for routeRows.Next() {
		var ri routeInfo
		if err := routeRows.Scan(&ri.id, &ri.name, &ri.backendID); err != nil {
			return nil, fmt.Errorf("scanning route row: %w", err)
		}
		routeList = append(routeList, ri)
		routeIDSet[ri.id] = struct{}{}
	}
	if err := routeRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating routes: %w", err)
	}

	// 2. Fetch backends.
	const backendQuery = `SELECT id::text, name FROM backends WHERE org_id = $1`
	backendRows, err := q.pool.Query(ctx, backendQuery, orgID)
	if err != nil {
		return nil, fmt.Errorf("querying backends: %w", err)
	}
	defer backendRows.Close()

	type backendInfo struct {
		id   string
		name string
	}
	backendMap := map[string]backendInfo{}

	for backendRows.Next() {
		var bi backendInfo
		if err := backendRows.Scan(&bi.id, &bi.name); err != nil {
			return nil, fmt.Errorf("scanning backend row: %w", err)
		}
		backendMap[bi.id] = bi
	}
	if err := backendRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating backends: %w", err)
	}

	// 3. Aggregate metrics per route + per consumer from obs_metrics_agg (last 1h).
	const metricsQuery = `
		SELECT
		    COALESCE(route_id::text, '')     AS route_id,
		    COALESCE(consumer_id::text, '')  AS consumer_id,
		    SUM(request_count)               AS total,
		    SUM(error_count)                 AS errors,
		    COALESCE(AVG(latency_p50_ms), 0) AS avg_latency
		FROM obs_metrics_agg
		WHERE org_id = $1
		  AND bucket_time > NOW() - INTERVAL '1 hour'
		GROUP BY route_id, consumer_id
	`
	metricRows, err := q.pool.Query(ctx, metricsQuery, orgID)
	if err != nil {
		return nil, fmt.Errorf("querying metrics: %w", err)
	}
	defer metricRows.Close()

	type routeMetrics struct {
		total  int64
		errors int64
	}
	routeStats := map[string]*routeMetrics{}

	type edgeKey struct{ source, target string }
	edgeMap := map[edgeKey]*obs.ServiceMapEdge{}

	consumerSeen := map[string]struct{}{}

	for metricRows.Next() {
		var routeID, consumerID string
		var total, errors int64
		var avgLatency float64

		if err := metricRows.Scan(&routeID, &consumerID, &total, &errors, &avgLatency); err != nil {
			return nil, fmt.Errorf("scanning metrics row: %w", err)
		}

		// Accumulate route stats.
		if routeID != "" {
			if routeStats[routeID] == nil {
				routeStats[routeID] = &routeMetrics{}
			}
			routeStats[routeID].total += total
			routeStats[routeID].errors += errors
		}

		// Build consumer→route edges.
		if consumerID != "" && routeID != "" {
			consumerSeen[consumerID] = struct{}{}
			key := edgeKey{source: consumerID, target: routeID}
			if existing, ok := edgeMap[key]; ok {
				existing.ThroughputRPS += float64(total) / 3600.0
				existing.ErrorRate = float64(errors) / float64(max64(total, 1))
				existing.AvgLatencyMs = (existing.AvgLatencyMs + avgLatency) / 2
			} else {
				edgeMap[key] = &obs.ServiceMapEdge{
					Source:        consumerID,
					Target:        routeID,
					ThroughputRPS: float64(total) / 3600.0,
					AvgLatencyMs:  avgLatency,
					ErrorRate:     float64(errors) / float64(max64(total, 1)),
				}
			}
		}
	}
	if err := metricRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating metrics: %w", err)
	}

	// 4. Fetch consumer names for seen consumers.
	consumerMap := map[string]string{} // id → name
	if len(consumerSeen) > 0 {
		const consumerQuery = `SELECT id::text, name FROM consumers WHERE org_id = $1`
		cRows, err := q.pool.Query(ctx, consumerQuery, orgID)
		if err == nil {
			defer cRows.Close()
			for cRows.Next() {
				var id, name string
				if err := cRows.Scan(&id, &name); err == nil {
					consumerMap[id] = name
				}
			}
		}
		// Non-fatal if consumers query fails.
	}

	// 5. Assemble nodes.
	var nodes []obs.ServiceMapNode
	usedBackendIDs := map[string]struct{}{}

	// Route nodes.
	for _, r := range routeList {
		stats := routeStats[r.id]
		var total, errors int64
		if stats != nil {
			total, errors = stats.total, stats.errors
		}
		nodes = append(nodes, obs.ServiceMapNode{
			ID:          r.id,
			Label:       r.name,
			Type:        "route",
			HealthScore: computeHealthScore(total, errors),
			RPS:         float64(total) / 3600.0,
			ErrorRate:   float64(errors) / float64(max64(total, 1)),
		})

		// Route→backend edge.
		if r.backendID != "" {
			usedBackendIDs[r.backendID] = struct{}{}
			key := edgeKey{source: r.id, target: r.backendID}
			if _, exists := edgeMap[key]; !exists {
				edgeMap[key] = &obs.ServiceMapEdge{
					Source:        r.id,
					Target:        r.backendID,
					ThroughputRPS: float64(total) / 3600.0,
					AvgLatencyMs:  0,
					ErrorRate:     float64(errors) / float64(max64(total, 1)),
				}
			}
		}
	}

	// Consumer nodes.
	for id := range consumerSeen {
		name := consumerMap[id]
		if name == "" {
			name = id[:min8(len(id))]
		}
		nodes = append(nodes, obs.ServiceMapNode{
			ID:    id,
			Label: name,
			Type:  "consumer",
			HealthScore: 100, // consumers don't have individual health scores
		})
	}

	// Backend nodes (only used ones).
	for id := range usedBackendIDs {
		bi, ok := backendMap[id]
		if !ok {
			bi = backendInfo{id: id, name: "unknown"}
		}
		nodes = append(nodes, obs.ServiceMapNode{
			ID:    bi.id,
			Label: bi.name,
			Type:  "backend",
			HealthScore: 100,
		})
	}

	// 6. Assemble edges.
	var edges []obs.ServiceMapEdge
	for _, e := range edgeMap {
		edges = append(edges, *e)
	}

	if nodes == nil {
		nodes = []obs.ServiceMapNode{}
	}
	if edges == nil {
		edges = []obs.ServiceMapEdge{}
	}

	return &obs.ServiceMapData{Nodes: nodes, Edges: edges}, nil
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func min8(n int) int {
	if n > 8 {
		return 8
	}
	return n
}

// -- Handler ----------------------------------------------------------

// ObsServiceMapHandler serves the service map endpoint.
type ObsServiceMapHandler struct {
	querier obs.ServiceMapQuerier
}

// NewObsServiceMapHandler creates a new service map handler.
func NewObsServiceMapHandler(querier obs.ServiceMapQuerier) *ObsServiceMapHandler {
	return &ObsServiceMapHandler{querier: querier}
}

// RegisterObsServiceMapRoutes registers service map routes on the provided mux.
func RegisterObsServiceMapRoutes(mux *http.ServeMux, h *ObsServiceMapHandler) {
	mux.HandleFunc("GET /api/v1/obs/service-map", h.handleServiceMap)
}

func (h *ObsServiceMapHandler) handleServiceMap(w http.ResponseWriter, r *http.Request) {
	orgID := orgIDFromRequest(r)

	data, err := h.querier.BuildServiceMap(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to build service map")
		return
	}

	WriteJSON(w, http.StatusOK, data)
}
