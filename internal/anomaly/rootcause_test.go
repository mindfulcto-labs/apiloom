package anomaly

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockGraphQuerier implements GraphQuerier for testing.
type mockGraphQuerier struct {
	upstreams map[string][]GraphNode
}

func newMockGraph() *mockGraphQuerier {
	return &mockGraphQuerier{
		upstreams: make(map[string][]GraphNode),
	}
}

func (m *mockGraphQuerier) GetUpstream(_ context.Context, nodeID string) ([]GraphNode, error) {
	nodes, ok := m.upstreams[nodeID]
	if !ok {
		return nil, nil
	}
	return nodes, nil
}

func (m *mockGraphQuerier) addUpstream(fromID string, nodes ...GraphNode) {
	m.upstreams[fromID] = append(m.upstreams[fromID], nodes...)
}

func TestRootCause_TracesUpstream(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()

	// Chain: ServiceA -> ServiceB -> ServiceC (root cause)
	graph.addUpstream("service-a", GraphNode{ID: "service-b", Type: "Service", Label: "Service B"})
	graph.addUpstream("service-b", GraphNode{ID: "service-c", Type: "Service", Label: "Service C"})
	// Service C has no upstream.

	// Service B is anomalous (elevated latency).
	bQL := fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{service=%q}[5m]))`, "service-b")
	prom.setMetric(bQL, 0.5, 0.1, 0.05) // (0.5 - 0.1) / 0.05 = 8 sigma

	// Service C is anomalous (elevated latency).
	cQL := fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{service=%q}[5m]))`, "service-c")
	prom.setMetric(cQL, 0.4, 0.1, 0.05) // (0.4 - 0.1) / 0.05 = 6 sigma

	analyzer := NewRootCauseAnalyzer(graph, prom)

	anomaly := &Anomaly{
		Type:       KindLatencySpike,
		NodeID:     "service-a",
		NodeType:   "Service",
		NodeLabel:  "Service A",
		CurrentVal: 0.6,
	}

	rc, err := analyzer.AnalyzeRootCause(context.Background(), anomaly)
	require.NoError(t, err)
	require.NotNil(t, rc)

	assert.Equal(t, "service-c", rc.OriginNodeID)
	assert.Equal(t, "Service", rc.OriginNodeType)
	assert.Equal(t, "Service C", rc.OriginNodeLabel)
	assert.Len(t, rc.Chain, 3) // A -> B -> C
	assert.Contains(t, rc.Explanation, "Root cause traced from Service A")
	assert.Contains(t, rc.Explanation, "Service C")
}

func TestRootCause_NoUpstreamAnomaly(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()

	// Service A has an upstream but it's not anomalous.
	graph.addUpstream("service-a", GraphNode{ID: "service-b", Type: "Service", Label: "Service B"})

	// Service B is normal (within 1 sigma).
	bQL := fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{service=%q}[5m]))`, "service-b")
	prom.setMetric(bQL, 0.105, 0.1, 0.01)

	analyzer := NewRootCauseAnalyzer(graph, prom)

	anomaly := &Anomaly{
		Type:       KindLatencySpike,
		NodeID:     "service-a",
		NodeType:   "Service",
		NodeLabel:  "Service A",
		CurrentVal: 0.5,
	}

	rc, err := analyzer.AnalyzeRootCause(context.Background(), anomaly)
	require.NoError(t, err)
	require.NotNil(t, rc)

	assert.Equal(t, "service-a", rc.OriginNodeID)
	assert.Len(t, rc.Chain, 1)
	assert.Contains(t, rc.Explanation, "Issue appears to originate in Service A itself")
}

func TestRootCause_NoUpstreamNodes(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()
	// No upstreams defined for service-a.

	analyzer := NewRootCauseAnalyzer(graph, prom)

	anomaly := &Anomaly{
		Type:       KindLatencySpike,
		NodeID:     "service-a",
		NodeType:   "Service",
		NodeLabel:  "Service A",
		CurrentVal: 0.5,
	}

	rc, err := analyzer.AnalyzeRootCause(context.Background(), anomaly)
	require.NoError(t, err)
	require.NotNil(t, rc)

	assert.Equal(t, "service-a", rc.OriginNodeID)
	assert.Len(t, rc.Chain, 1)
	assert.Contains(t, rc.Explanation, "Issue appears to originate in Service A itself")
}

func TestRootCause_CyclicGraphHandled(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()

	// Create cycle: A -> B -> A.
	graph.addUpstream("service-a", GraphNode{ID: "service-b", Type: "Service", Label: "Service B"})
	graph.addUpstream("service-b", GraphNode{ID: "service-a", Type: "Service", Label: "Service A"})

	// Service B is anomalous.
	bQL := fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{service=%q}[5m]))`, "service-b")
	prom.setMetric(bQL, 0.5, 0.1, 0.05) // 8 sigma

	analyzer := NewRootCauseAnalyzer(graph, prom)

	anomaly := &Anomaly{
		Type:       KindLatencySpike,
		NodeID:     "service-a",
		NodeType:   "Service",
		NodeLabel:  "Service A",
		CurrentVal: 0.5,
	}

	rc, err := analyzer.AnalyzeRootCause(context.Background(), anomaly)
	require.NoError(t, err)
	require.NotNil(t, rc)

	// Should NOT loop forever; visited set prevents revisiting service-a.
	assert.Equal(t, "service-b", rc.OriginNodeID)
	assert.Len(t, rc.Chain, 2) // A -> B (can't go back to A)
}

func TestRootCause_ThroughputDrop(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()

	graph.addUpstream("service-a", GraphNode{ID: "service-b", Type: "Service", Label: "Service B"})

	// Service B has a throughput drop.
	bQL := fmt.Sprintf(`rate(flexgw_requests_total{service=%q}[5m])`, "service-b")
	prom.setMetric(bQL, 200, 1000, 100) // (1000 - 200) / 100 = 8 sigma

	analyzer := NewRootCauseAnalyzer(graph, prom)

	anomaly := &Anomaly{
		Type:       KindThroughputDrop,
		NodeID:     "service-a",
		NodeType:   "Service",
		NodeLabel:  "Service A",
		CurrentVal: 300,
	}

	rc, err := analyzer.AnalyzeRootCause(context.Background(), anomaly)
	require.NoError(t, err)
	require.NotNil(t, rc)

	assert.Equal(t, "service-b", rc.OriginNodeID)
	assert.Len(t, rc.Chain, 2)
}

func TestRootCause_NilAnomaly(t *testing.T) {
	prom := newMockProm()
	graph := newMockGraph()
	analyzer := NewRootCauseAnalyzer(graph, prom)

	rc, err := analyzer.AnalyzeRootCause(context.Background(), nil)
	assert.Error(t, err)
	assert.Nil(t, rc)
}
