package ontology

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock PromQuerier
// ---------------------------------------------------------------------------

type mockPromQuerier struct {
	// latencies maps "metric_name{label=value}" -> MetricResult
	latencies map[string][]MetricResult
	err       error
}

func (m *mockPromQuerier) QueryLatency(ctx context.Context, metricName string, labels map[string]string, tr TimeRange) (*LatencyResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	key := metricName
	for k, v := range labels {
		key += "{" + k + "=" + v + "}"
	}
	// Return zero if not found.
	return &LatencyResult{P50Seconds: 0, P99Seconds: 0}, nil
}

func (m *mockPromQuerier) QueryCostAggregation(ctx context.Context, groupBy string, tr TimeRange) ([]CostMetricResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.latencies[groupBy], nil
}

// mockCostQuerier provides configurable cost results.
type mockCostQuerier struct {
	results map[string][]CostMetricResult
	err     error
}

func (m *mockCostQuerier) QueryLatency(ctx context.Context, metricName string, labels map[string]string, tr TimeRange) (*LatencyResult, error) {
	return &LatencyResult{}, nil
}

func (m *mockCostQuerier) QueryCostAggregation(ctx context.Context, groupBy string, tr TimeRange) ([]CostMetricResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.results[groupBy], nil
}

// ---------------------------------------------------------------------------
// Mock GraphReader for attribution
// ---------------------------------------------------------------------------

type mockAttributionGraphReader struct {
	chain []domain.GraphNode
	err   error
}

func (m *mockAttributionGraphReader) GetNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i := range m.chain {
		if m.chain[i].ID == nodeID {
			return &m.chain[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockAttributionGraphReader) GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error) {
	if m.err != nil {
		return nil, m.err
	}
	// Return nodes that come after nodeID in the chain.
	for i, n := range m.chain {
		if n.ID == nodeID && i+1 < len(m.chain) {
			return m.chain[i+1 : i+2], nil
		}
	}
	return []domain.GraphNode{}, nil
}

// GetAllEdges is required by the GraphReader interface.
// The mock returns an empty edge list since attribution tests don't exercise this method.
func (m *mockAttributionGraphReader) GetAllEdges(_ context.Context, _ uuid.UUID) ([]domain.GraphEdge, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []domain.GraphEdge{}, nil
}

// ---------------------------------------------------------------------------
// Mock PromQuerier with per-node latency
// ---------------------------------------------------------------------------

type mockLatencyQuerier struct {
	// nodeLatencies maps node entity_id -> LatencyResult
	nodeLatencies map[uuid.UUID]*LatencyResult
	err           error
}

func (m *mockLatencyQuerier) QueryLatency(ctx context.Context, metricName string, labels map[string]string, tr TimeRange) (*LatencyResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	// Parse the route label to find the node.
	for id, lr := range m.nodeLatencies {
		if labels["route"] == id.String() || labels["upstream"] == id.String() || labels["model"] == id.String() {
			return lr, nil
		}
	}
	return &LatencyResult{P50Seconds: 0, P99Seconds: 0}, nil
}

func (m *mockLatencyQuerier) QueryCostAggregation(ctx context.Context, groupBy string, tr TimeRange) ([]CostMetricResult, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// TestLatencyAttribution
// ---------------------------------------------------------------------------

func TestLatencyAttribution_HopBreakdown(t *testing.T) {
	routeID := uuid.New()
	svcA := uuid.New()
	svcB := uuid.New()
	svcC := uuid.New()

	chain := []domain.GraphNode{
		{ID: routeID, Type: domain.NodeTypeRoute, Name: "route-entry"},
		{ID: svcA, Type: domain.NodeTypeService, Name: "service-a"},
		{ID: svcB, Type: domain.NodeTypeService, Name: "service-b"},
		{ID: svcC, Type: domain.NodeTypeService, Name: "service-c"},
	}

	reader := &mockAttributionGraphReader{chain: chain}
	querier := &mockLatencyQuerier{
		nodeLatencies: map[uuid.UUID]*LatencyResult{
			routeID: {P50Seconds: 0.010, P99Seconds: 0.015}, // 10ms p50
			svcA:    {P50Seconds: 0.010, P99Seconds: 0.012},
			svcB:    {P50Seconds: 0.050, P99Seconds: 0.070}, // 50ms p50 -- dominant
			svcC:    {P50Seconds: 0.005, P99Seconds: 0.008},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	tr := TimeRange{
		From: time.Now().Add(-1 * time.Hour),
		To:   time.Now(),
	}

	hops, err := engine.LatencyAttribution(ctx, routeID, tr)
	require.NoError(t, err)
	require.Len(t, hops, 4)

	// Verify hop order
	assert.Equal(t, routeID, hops[0].NodeID)
	assert.Equal(t, svcA, hops[1].NodeID)
	assert.Equal(t, svcB, hops[2].NodeID)
	assert.Equal(t, svcC, hops[3].NodeID)

	// Verify latencies in milliseconds
	assert.InDelta(t, 10.0, hops[0].P50Ms, 0.01)
	assert.InDelta(t, 50.0, hops[2].P50Ms, 0.01)
	assert.InDelta(t, 5.0, hops[3].P50Ms, 0.01)

	// Verify percentOfTotal: B should be ~66.7% of total (50/(10+10+50+5) = 66.7%)
	totalP50 := 10.0 + 10.0 + 50.0 + 5.0
	expectedBPercent := 50.0 / totalP50 * 100
	assert.InDelta(t, expectedBPercent, hops[2].PercentOfTotal, 0.1)

	// All percents should sum to ~100
	var totalPercent float64
	for _, h := range hops {
		totalPercent += h.PercentOfTotal
	}
	assert.InDelta(t, 100.0, totalPercent, 0.1)
}

func TestLatencyAttribution_UnknownRoute(t *testing.T) {
	reader := &mockAttributionGraphReader{
		chain: []domain.GraphNode{},
		err:   domain.ErrNotFound,
	}
	querier := &mockLatencyQuerier{}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	tr := TimeRange{
		From: time.Now().Add(-1 * time.Hour),
		To:   time.Now(),
	}

	_, err := engine.LatencyAttribution(ctx, uuid.New(), tr)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestLatencyAttribution_EmptyTimeRangeDefaultsTo24h(t *testing.T) {
	routeID := uuid.New()
	chain := []domain.GraphNode{
		{ID: routeID, Type: domain.NodeTypeRoute, Name: "test-route"},
	}

	reader := &mockAttributionGraphReader{chain: chain}
	querier := &mockLatencyQuerier{
		nodeLatencies: map[uuid.UUID]*LatencyResult{
			routeID: {P50Seconds: 0.010, P99Seconds: 0.015},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	// Empty time range -- should default to last 24h.
	hops, err := engine.LatencyAttribution(ctx, routeID, TimeRange{})
	require.NoError(t, err)
	require.Len(t, hops, 1)
	assert.InDelta(t, 10.0, hops[0].P50Ms, 0.01)
}

// ---------------------------------------------------------------------------
// TestCostAttribution
// ---------------------------------------------------------------------------

func TestCostAttribution_GroupByConsumer(t *testing.T) {
	orgID := uuid.New()

	reader := &mockAttributionGraphReader{}
	querier := &mockCostQuerier{
		results: map[string][]CostMetricResult{
			"consumer": {
				{GroupValue: "consumer-a", TotalCostDollars: 12.50, TokenCount: 50000, RequestCount: 100},
				{GroupValue: "consumer-b", TotalCostDollars: 5.25, TokenCount: 20000, RequestCount: 50},
			},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	tr := TimeRange{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	}

	items, err := engine.CostAttribution(ctx, orgID, tr, "consumer")
	require.NoError(t, err)
	require.Len(t, items, 2)

	// Sorted by cost descending.
	assert.Equal(t, "consumer", items[0].GroupKey)
	assert.Equal(t, "consumer-a", items[0].GroupValue)
	assert.InDelta(t, 12.50, items[0].TotalCostDollars, 0.001)
	assert.Equal(t, int64(50000), items[0].TokenCount)
	assert.Equal(t, int64(100), items[0].RequestCount)

	assert.Equal(t, "consumer-b", items[1].GroupValue)
	assert.InDelta(t, 5.25, items[1].TotalCostDollars, 0.001)
}

func TestCostAttribution_GroupByModel(t *testing.T) {
	orgID := uuid.New()

	reader := &mockAttributionGraphReader{}
	querier := &mockCostQuerier{
		results: map[string][]CostMetricResult{
			"model": {
				{GroupValue: "gpt-4", TotalCostDollars: 30.0, TokenCount: 100000, RequestCount: 200},
				{GroupValue: "claude-3", TotalCostDollars: 15.0, TokenCount: 80000, RequestCount: 150},
			},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	tr := TimeRange{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	}

	items, err := engine.CostAttribution(ctx, orgID, tr, "model")
	require.NoError(t, err)
	require.Len(t, items, 2)

	assert.Equal(t, "model", items[0].GroupKey)
	assert.Equal(t, "gpt-4", items[0].GroupValue)
	assert.InDelta(t, 30.0, items[0].TotalCostDollars, 0.001)
}

func TestCostAttribution_GroupByService(t *testing.T) {
	orgID := uuid.New()

	reader := &mockAttributionGraphReader{}
	querier := &mockCostQuerier{
		results: map[string][]CostMetricResult{
			"service": {
				{GroupValue: "payment-svc", TotalCostDollars: 20.0, TokenCount: 60000, RequestCount: 120},
			},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	tr := TimeRange{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	}

	items, err := engine.CostAttribution(ctx, orgID, tr, "service")
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "service", items[0].GroupKey)
	assert.Equal(t, "payment-svc", items[0].GroupValue)
}

func TestCostAttribution_EmptyTimeRangeDefaultsTo24h(t *testing.T) {
	orgID := uuid.New()

	reader := &mockAttributionGraphReader{}
	querier := &mockCostQuerier{
		results: map[string][]CostMetricResult{
			"consumer": {
				{GroupValue: "consumer-x", TotalCostDollars: 1.0, TokenCount: 1000, RequestCount: 10},
			},
		},
	}

	engine := NewAttributionEngine(reader, querier)

	ctx := context.Background()
	items, err := engine.CostAttribution(ctx, orgID, TimeRange{}, "consumer")
	require.NoError(t, err)
	require.Len(t, items, 1)
}
