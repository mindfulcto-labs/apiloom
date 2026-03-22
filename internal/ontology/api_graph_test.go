package ontology_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockGraphStore implements ontology.GraphStore for unit testing.
type mockGraphStore struct {
	nodes map[uuid.UUID]*domain.GraphNode
	edges []domain.GraphEdge
}

func newMockGraphStore() *mockGraphStore {
	return &mockGraphStore{
		nodes: make(map[uuid.UUID]*domain.GraphNode),
		edges: []domain.GraphEdge{},
	}
}

func (m *mockGraphStore) GetNode(_ context.Context, _ domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error) {
	n, ok := m.nodes[nodeID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return n, nil
}

func (m *mockGraphStore) GetNeighbors(_ context.Context, nodeID uuid.UUID, _ domain.EdgeType) ([]domain.GraphNode, error) {
	var result []domain.GraphNode
	for _, e := range m.edges {
		if e.SourceID == nodeID {
			if n, ok := m.nodes[e.TargetID]; ok {
				result = append(result, *n)
			}
		}
	}
	return result, nil
}

func (m *mockGraphStore) UpsertNode(_ context.Context, node *domain.GraphNode) error {
	m.nodes[node.ID] = node
	return nil
}

func (m *mockGraphStore) UpsertEdge(_ context.Context, edge *domain.GraphEdge) error {
	m.edges = append(m.edges, *edge)
	return nil
}

func (m *mockGraphStore) DeleteNode(_ context.Context, _ domain.NodeType, nodeID uuid.UUID) error {
	delete(m.nodes, nodeID)
	return nil
}

func (m *mockGraphStore) ImpactAnalysis(_ context.Context, nodeID uuid.UUID, maxDepth int, minConfidence float64) ([]domain.ImpactResult, error) {
	// BFS forward traversal for mock.
	return m.traverseForward(nodeID, maxDepth, minConfidence), nil
}

func (m *mockGraphStore) DependencyGraph(_ context.Context, nodeID uuid.UUID, maxDepth int) ([]domain.DependencyResult, error) {
	// BFS backward traversal for mock.
	return m.traverseBackward(nodeID, maxDepth), nil
}

func (m *mockGraphStore) traverseForward(startID uuid.UUID, maxDepth int, minConfidence float64) []domain.ImpactResult {
	type item struct {
		id    uuid.UUID
		depth int
		path  []domain.GraphEdge
	}
	visited := map[uuid.UUID]bool{startID: true}
	queue := []item{{id: startID, depth: 0}}
	var results []domain.ImpactResult

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.depth >= maxDepth {
			continue
		}
		for _, e := range m.edges {
			if e.SourceID == curr.id && !visited[e.TargetID] && e.Confidence >= minConfidence {
				visited[e.TargetID] = true
				newPath := append(append([]domain.GraphEdge{}, curr.path...), e)
				d := curr.depth + 1
				if n, ok := m.nodes[e.TargetID]; ok {
					results = append(results, domain.ImpactResult{
						AffectedNode: *n,
						Path:         newPath,
						Depth:        d,
					})
				}
				queue = append(queue, item{id: e.TargetID, depth: d, path: newPath})
			}
		}
	}
	return results
}

func (m *mockGraphStore) traverseBackward(startID uuid.UUID, maxDepth int) []domain.DependencyResult {
	type item struct {
		id    uuid.UUID
		depth int
		path  []domain.GraphEdge
	}
	visited := map[uuid.UUID]bool{startID: true}
	queue := []item{{id: startID, depth: 0}}
	var results []domain.DependencyResult

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.depth >= maxDepth {
			continue
		}
		for _, e := range m.edges {
			if e.TargetID == curr.id && !visited[e.SourceID] {
				visited[e.SourceID] = true
				newPath := append(append([]domain.GraphEdge{}, curr.path...), e)
				d := curr.depth + 1
				if n, ok := m.nodes[e.SourceID]; ok {
					results = append(results, domain.DependencyResult{
						DependencyNode: *n,
						Path:           newPath,
						Depth:          d,
					})
				}
				queue = append(queue, item{id: e.SourceID, depth: d, path: newPath})
			}
		}
	}
	return results
}

// --- Test helpers ---

func makeNode(id uuid.UUID, name string, nodeType domain.NodeType) *domain.GraphNode {
	return &domain.GraphNode{
		ID:   id,
		Type: nodeType,
		Name: name,
	}
}

func makeEdge(sourceID, targetID uuid.UUID, edgeType domain.EdgeType, confidence float64) domain.GraphEdge {
	return domain.GraphEdge{
		ID:         uuid.New(),
		SourceID:   sourceID,
		TargetID:   targetID,
		Type:       edgeType,
		Confidence: confidence,
	}
}

// setupLinearGraph creates: A -> B -> C -> D
func setupLinearGraph(store *mockGraphStore) (a, b, c, d uuid.UUID) {
	a, b, c, d = uuid.New(), uuid.New(), uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "service-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "service-b", domain.NodeTypeService)
	store.nodes[c] = makeNode(c, "service-c", domain.NodeTypeService)
	store.nodes[d] = makeNode(d, "service-d", domain.NodeTypeService)
	store.edges = append(store.edges,
		makeEdge(a, b, domain.EdgeTypeDependsOn, 0.95),
		makeEdge(b, c, domain.EdgeTypeDependsOn, 0.90),
		makeEdge(c, d, domain.EdgeTypeDependsOn, 0.85),
	)
	return
}

// --- DependencyGraph tests ---

func TestDependencyGraph_DirectDependencies(t *testing.T) {
	store := newMockGraphStore()
	_, b, c, _ := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraph(context.Background(), c, 1)
	require.NoError(t, err)

	require.Len(t, result.Nodes, 2, "should have origin + 1 dependency")
	require.Len(t, result.Edges, 1, "should have 1 edge")

	// b -> c edge should be present.
	assert.Equal(t, b, result.Edges[0].Source)
	assert.Equal(t, c, result.Edges[0].Target)
}

func TestDependencyGraph_ThreeHops(t *testing.T) {
	store := newMockGraphStore()
	a, _, _, d := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraph(context.Background(), d, 3)
	require.NoError(t, err)

	require.Len(t, result.Nodes, 4, "should have origin + 3 upstream deps")

	// Check node a is in result.
	found := false
	for _, n := range result.Nodes {
		if n.ID == a {
			found = true
			break
		}
	}
	assert.True(t, found, "node A should be reachable at depth 3")
}

func TestDependencyGraph_MaxDepthRespected(t *testing.T) {
	store := newMockGraphStore()
	a, _, _, d := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraph(context.Background(), d, 2)
	require.NoError(t, err)

	// At depth 2 from D: C and B are reachable, A is not.
	for _, n := range result.Nodes {
		assert.NotEqual(t, a, n.ID, "node A should NOT be reachable at depth 2")
	}
}

func TestDependencyGraph_NodeNotFound(t *testing.T) {
	store := newMockGraphStore()
	svc := ontology.NewGraphQueryService(store)

	_, err := svc.DependencyGraph(context.Background(), uuid.New(), 3)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// --- ImpactAnalysis tests ---

func TestImpactAnalysis_DownstreamNodes(t *testing.T) {
	store := newMockGraphStore()
	a, _, _, _ := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.ImpactAnalysis(context.Background(), a)
	require.NoError(t, err)

	// A -> B -> C -> D, all impacted.
	require.Len(t, result, 3, "should have 3 downstream nodes")

	// Impact scores should decrease with depth.
	for i := 1; i < len(result); i++ {
		assert.LessOrEqual(t, result[i].ImpactScore, result[i-1].ImpactScore,
			"impact score should decrease with distance")
	}
}

func TestImpactAnalysis_NoDependents(t *testing.T) {
	store := newMockGraphStore()
	_, _, _, d := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.ImpactAnalysis(context.Background(), d)
	require.NoError(t, err)

	assert.Empty(t, result, "node with no dependents should return empty")
}

func TestImpactAnalysis_ScoreCalculation(t *testing.T) {
	store := newMockGraphStore()
	a, _, _, _ := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.ImpactAnalysis(context.Background(), a)
	require.NoError(t, err)

	for _, item := range result {
		assert.Greater(t, item.ImpactScore, 0.0, "impact score should be positive")
		assert.LessOrEqual(t, item.ImpactScore, 1.0, "impact score should not exceed 1.0")
	}
}

// --- JSON serialization test ---

func TestDependencyGraphResponse_JSON(t *testing.T) {
	resp := ontology.GraphResponse{
		Nodes: []ontology.GraphNodeResponse{
			{ID: uuid.New(), Type: "Service", Label: "user-service", Metadata: json.RawMessage(`{}`)},
		},
		Edges: []ontology.GraphEdgeResponse{
			{Source: uuid.New(), Target: uuid.New(), Relationship: "depends_on", Confidence: 0.95},
		},
	}

	b, err := json.Marshal(resp)
	require.NoError(t, err)

	var parsed map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(b, &parsed))
	assert.Contains(t, string(parsed["nodes"]), "user-service")
	assert.Contains(t, string(parsed["edges"]), "depends_on")
}
