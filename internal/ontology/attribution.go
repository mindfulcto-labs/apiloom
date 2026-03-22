package ontology

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

const (
	// defaultTimeRange is the fallback when no time range is specified.
	defaultTimeRange = 24 * time.Hour

	// queryTimeout is the per-query timeout for Prometheus calls.
	queryTimeout = 5 * time.Second

	// totalTimeout is the overall timeout for an attribution call.
	totalTimeout = 10 * time.Second
)

// TimeRange represents a time window for attribution queries.
type TimeRange struct {
	From time.Time
	To   time.Time
}

// normalize returns a TimeRange with defaults applied. If both From and To
// are zero, it defaults to the last 24 hours.
func (tr TimeRange) normalize() TimeRange {
	if tr.From.IsZero() && tr.To.IsZero() {
		now := time.Now()
		return TimeRange{
			From: now.Add(-defaultTimeRange),
			To:   now,
		}
	}
	if tr.From.IsZero() {
		tr.From = tr.To.Add(-defaultTimeRange)
	}
	if tr.To.IsZero() {
		tr.To = time.Now()
	}
	return tr
}

// HopLatency represents the latency contribution of a single hop in a
// request chain.
type HopLatency struct {
	NodeID         uuid.UUID `json:"node_id"`
	NodeType       string    `json:"node_type"`
	Label          string    `json:"label"`
	P50Ms          float64   `json:"p50_ms"`
	P99Ms          float64   `json:"p99_ms"`
	PercentOfTotal float64   `json:"percent_of_total"`
}

// CostItem represents a cost attribution entry grouped by a dimension.
type CostItem struct {
	GroupKey         string  `json:"group_key"`
	GroupValue       string  `json:"group_value"`
	TotalCostDollars float64 `json:"total_cost_dollars"`
	TokenCount       int64   `json:"token_count"`
	RequestCount     int64   `json:"request_count"`
}

// LatencyResult holds quantile latency data returned by PromQuerier.
type LatencyResult struct {
	P50Seconds float64
	P99Seconds float64
}

// CostMetricResult holds aggregated cost data returned by PromQuerier.
type CostMetricResult struct {
	GroupValue       string
	TotalCostDollars float64
	TokenCount       int64
	RequestCount     int64
}

// MetricResult is a generic metric query result (used for type compatibility).
type MetricResult = CostMetricResult

// PromQuerier abstracts Prometheus metric queries so tests can use mocks.
type PromQuerier interface {
	// QueryLatency returns p50/p99 latency for a given metric and label set.
	QueryLatency(ctx context.Context, metricName string, labels map[string]string, tr TimeRange) (*LatencyResult, error)

	// QueryCostAggregation returns cost data grouped by the specified dimension.
	QueryCostAggregation(ctx context.Context, groupBy string, tr TimeRange) ([]CostMetricResult, error)
}

// AttributionEngine combines graph topology with metrics data to produce
// latency and cost attribution reports.
type AttributionEngine struct {
	graph   GraphReader
	querier PromQuerier
}

// NewAttributionEngine creates a new AttributionEngine.
func NewAttributionEngine(graph GraphReader, querier PromQuerier) *AttributionEngine {
	return &AttributionEngine{
		graph:   graph,
		querier: querier,
	}
}

// LatencyAttribution traverses the request chain starting from routeID and
// returns per-hop latency breakdown with percentage contribution.
func (e *AttributionEngine) LatencyAttribution(ctx context.Context, routeID uuid.UUID, tr TimeRange) ([]HopLatency, error) {
	ctx, cancel := context.WithTimeout(ctx, totalTimeout)
	defer cancel()

	tr = tr.normalize()

	// Build the chain by traversing the graph from the route node.
	chain, err := e.buildChain(ctx, routeID)
	if err != nil {
		return nil, err
	}

	// Query latency for each hop.
	hops := make([]HopLatency, 0, len(chain))
	for _, node := range chain {
		latency, qErr := e.queryNodeLatency(ctx, node, tr)
		if qErr != nil {
			return nil, fmt.Errorf("querying latency for node %s: %w", node.ID, qErr)
		}
		hops = append(hops, HopLatency{
			NodeID:   node.ID,
			NodeType: node.Type.String(),
			Label:    node.Name,
			P50Ms:    latency.P50Seconds * 1000,
			P99Ms:    latency.P99Seconds * 1000,
		})
	}

	// Calculate percent of total.
	var totalP50 float64
	for _, h := range hops {
		totalP50 += h.P50Ms
	}
	if totalP50 > 0 {
		for i := range hops {
			hops[i].PercentOfTotal = (hops[i].P50Ms / totalP50) * 100
		}
	}

	return hops, nil
}

// CostAttribution returns cost data grouped by the specified dimension
// (consumer, model, or service).
func (e *AttributionEngine) CostAttribution(ctx context.Context, orgID uuid.UUID, tr TimeRange, groupBy string) ([]CostItem, error) {
	ctx, cancel := context.WithTimeout(ctx, totalTimeout)
	defer cancel()

	tr = tr.normalize()

	results, err := e.querier.QueryCostAggregation(ctx, groupBy, tr)
	if err != nil {
		return nil, fmt.Errorf("querying cost aggregation: %w", err)
	}

	items := make([]CostItem, 0, len(results))
	for _, r := range results {
		items = append(items, CostItem{
			GroupKey:         groupBy,
			GroupValue:       r.GroupValue,
			TotalCostDollars: r.TotalCostDollars,
			TokenCount:       r.TokenCount,
			RequestCount:     r.RequestCount,
		})
	}

	// Sort by cost descending.
	sort.Slice(items, func(i, j int) bool {
		return items[i].TotalCostDollars > items[j].TotalCostDollars
	})

	return items, nil
}

// buildChain traverses the graph from routeID following routes_to edges
// to build the request chain in hop order.
func (e *AttributionEngine) buildChain(ctx context.Context, routeID uuid.UUID) ([]domain.GraphNode, error) {
	// Get the starting route node.
	routeNode, err := e.graph.GetNode(ctx, domain.NodeTypeRoute, routeID)
	if err != nil {
		return nil, fmt.Errorf("getting route node: %w", err)
	}

	chain := []domain.GraphNode{*routeNode}
	visited := map[uuid.UUID]bool{routeID: true}
	current := routeID

	// Walk the routes_to edges to build the chain.
	for {
		neighbors, err := e.graph.GetNeighbors(ctx, current, domain.EdgeTypeRoutesTo)
		if err != nil {
			return nil, fmt.Errorf("getting neighbors of %s: %w", current, err)
		}
		if len(neighbors) == 0 {
			break
		}
		next := neighbors[0]
		if visited[next.ID] {
			break // Avoid cycles.
		}
		visited[next.ID] = true
		chain = append(chain, next)
		current = next.ID
	}

	return chain, nil
}

// queryNodeLatency queries Prometheus for the latency of a specific node,
// using the appropriate metric name based on node type.
func (e *AttributionEngine) queryNodeLatency(ctx context.Context, node domain.GraphNode, tr TimeRange) (*LatencyResult, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var metricName string
	labels := make(map[string]string)

	switch node.Type {
	case domain.NodeTypeModel:
		metricName = "flexgw_llm_request_duration_seconds"
		labels["model"] = node.ID.String()
	case domain.NodeTypeRoute:
		metricName = "flexgw_request_duration_seconds"
		labels["route"] = node.ID.String()
	default:
		metricName = "flexgw_upstream_request_duration_seconds"
		labels["upstream"] = node.ID.String()
	}

	return e.querier.QueryLatency(ctx, metricName, labels, tr)
}
