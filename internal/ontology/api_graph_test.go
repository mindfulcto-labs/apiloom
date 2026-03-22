package ontology_test

import (
	"context"
	"encoding/json"
	"strings"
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

func (m *mockGraphStore) GetAllEdges(_ context.Context, nodeID uuid.UUID) ([]domain.GraphEdge, error) {
	var result []domain.GraphEdge
	for _, e := range m.edges {
		if e.SourceID == nodeID || e.TargetID == nodeID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockGraphStore) SearchNodes(_ context.Context, query string, types []domain.NodeType, limit int, offset int) ([]domain.GraphNode, error) {
	typeSet := make(map[domain.NodeType]struct{}, len(types))
	for _, t := range types {
		typeSet[t] = struct{}{}
	}

	var result []domain.GraphNode
	for _, n := range m.nodes {
		if len(typeSet) > 0 {
			if _, ok := typeSet[n.Type]; !ok {
				continue
			}
		}
		if query != "" && !strings.Contains(strings.ToLower(n.Name), strings.ToLower(query)) {
			continue
		}
		result = append(result, *n)
	}

	if offset >= len(result) {
		return []domain.GraphNode{}, nil
	}
	result = result[offset:]
	if limit > 0 && len(result) > limit {
		result = result[:limit]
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
	return m.traverseForward(nodeID, maxDepth, minConfidence), nil
}

func (m *mockGraphStore) DependencyGraph(_ context.Context, nodeID uuid.UUID, maxDepth int) ([]domain.DependencyResult, error) {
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

// ExecuteCypher satisfies the CypherExecutor interface. The mock always returns empty results.
func (m *mockGraphStore) ExecuteCypher(_ context.Context, _ string) ([]map[string]any, error) {
	return []map[string]any{}, nil
}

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

func TestDependencyGraph_DirectDependencies(t *testing.T) {
	store := newMockGraphStore()
	_, b, c, _ := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraph(context.Background(), c, 1)
	require.NoError(t, err)

	require.Len(t, result.Nodes, 2, "should have origin + 1 dependency")
	require.Len(t, result.Edges, 1, "should have 1 edge")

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

func TestDependencyGraphFiltered_ConfidenceFilter(t *testing.T) {
	store := newMockGraphStore()
	a := uuid.New()
	b := uuid.New()
	store.nodes[a] = makeNode(a, "node-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "node-b", domain.NodeTypeRoute)
	store.edges = append(store.edges, makeEdge(b, a, domain.EdgeTypeDependsOn, 0.3))

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraphFiltered(context.Background(), a, 1, nil, 0.5)
	require.NoError(t, err)
	assert.Empty(t, result.Edges, "low confidence edge should be filtered")
}

func TestDependencyGraphFiltered_TypeFilter(t *testing.T) {
	store := newMockGraphStore()
	a := uuid.New()
	b := uuid.New()
	store.nodes[a] = makeNode(a, "node-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "route-b", domain.NodeTypeRoute)
	store.edges = append(store.edges, makeEdge(b, a, domain.EdgeTypeDependsOn, 0.9))

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.DependencyGraphFiltered(context.Background(), a, 1, []domain.NodeType{domain.NodeTypeService}, 0.0)
	require.NoError(t, err)

	for _, n := range result.Nodes {
		assert.Equal(t, "Service", n.Type, "only Service nodes should be in result")
	}
}

func TestImpactAnalysis_DownstreamNodes(t *testing.T) {
	store := newMockGraphStore()
	a, _, _, _ := setupLinearGraph(store)

	svc := ontology.NewGraphQueryService(store)
	result, err := svc.ImpactAnalysis(context.Background(), a)
	require.NoError(t, err)

	require.Len(t, result, 3, "should have 3 downstream nodes")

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

func TestSearchNodes_EmptyQuery_ReturnsAll(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	for i := 0; i < 3; i++ {
		id := uuid.New()
		store.nodes[id] = makeNode(id, "node-"+string(rune('a'+i)), domain.NodeTypeService)
	}

	svc := ontology.NewGraphQueryService(store)
	resp, err := svc.SearchNodes(context.Background(), "", nil, 0.0, 20, "")
	require.NoError(t, err)
	assert.Len(t, resp.Data, 3)
	assert.False(t, resp.HasMore)
	assert.Empty(t, resp.NextCursor)
}

func TestSearchNodes_QueryFilter(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	idA := uuid.New()
	idB := uuid.New()
	store.nodes[idA] = makeNode(idA, "payments-service", domain.NodeTypeService)
	store.nodes[idB] = makeNode(idB, "auth-service", domain.NodeTypeService)

	svc := ontology.NewGraphQueryService(store)
	resp, err := svc.SearchNodes(context.Background(), "payments", nil, 0.0, 20, "")
	require.NoError(t, err)
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "payments-service", resp.Data[0].Label)
}

func TestSearchNodes_TypeFilter(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	svcID := uuid.New()
	routeID := uuid.New()
	store.nodes[svcID] = makeNode(svcID, "svc", domain.NodeTypeService)
	store.nodes[routeID] = makeNode(routeID, "route", domain.NodeTypeRoute)

	svc := ontology.NewGraphQueryService(store)
	resp, err := svc.SearchNodes(context.Background(), "", []domain.NodeType{domain.NodeTypeRoute}, 0.0, 20, "")
	require.NoError(t, err)
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "Route", resp.Data[0].Type)
}

func TestSearchNodes_NoResults(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	id := uuid.New()
	store.nodes[id] = makeNode(id, "alpha", domain.NodeTypeService)

	svc := ontology.NewGraphQueryService(store)
	resp, err := svc.SearchNodes(context.Background(), "zzzzz", nil, 0.0, 20, "")
	require.NoError(t, err)
	assert.Empty(t, resp.Data)
	assert.False(t, resp.HasMore)
}

func TestSearchNodes_Pagination(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	for i := 0; i < 5; i++ {
		id := uuid.New()
		store.nodes[id] = makeNode(id, "node-"+string(rune('a'+i)), domain.NodeTypeService)
	}

	svc := ontology.NewGraphQueryService(store)
	resp1, err := svc.SearchNodes(context.Background(), "", nil, 0.0, 3, "")
	require.NoError(t, err)
	assert.Len(t, resp1.Data, 3)
	assert.True(t, resp1.HasMore)
	assert.NotEmpty(t, resp1.NextCursor)

	resp2, err := svc.SearchNodes(context.Background(), "", nil, 0.0, 3, resp1.NextCursor)
	require.NoError(t, err)
	assert.Len(t, resp2.Data, 2)
	assert.False(t, resp2.HasMore)
}

func TestGetNodeDetail_Found(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	nodeID := uuid.New()
	peerID := uuid.New()
	store.nodes[nodeID] = makeNode(nodeID, "my-route", domain.NodeTypeRoute)
	store.nodes[peerID] = makeNode(peerID, "my-consumer", domain.NodeTypeConsumer)
	store.edges = append(store.edges, makeEdge(peerID, nodeID, domain.EdgeTypeConsumes, 0.9))

	svc := ontology.NewGraphQueryService(store)
	detail, err := svc.GetNodeDetail(context.Background(), nodeID)
	require.NoError(t, err)

	assert.Equal(t, nodeID, detail.ID)
	assert.Equal(t, "Route", detail.Type)
	assert.Equal(t, "my-route", detail.Label)
	assert.NotEmpty(t, detail.Actions)
	require.Len(t, detail.Edges, 1)
	assert.Equal(t, "inbound", detail.Edges[0].Direction)
	assert.Equal(t, peerID, detail.Edges[0].PeerID)
}

func TestGetNodeDetail_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	svc := ontology.NewGraphQueryService(store)

	_, err := svc.GetNodeDetail(context.Background(), uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestNodeTypeActions_RouteHasSixActions(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	id := uuid.New()
	store.nodes[id] = makeNode(id, "test-route", domain.NodeTypeRoute)
	svc := ontology.NewGraphQueryService(store)
	detail, err := svc.GetNodeDetail(context.Background(), id)
	require.NoError(t, err)
	assert.Len(t, detail.Actions, 6)
}

func TestNodeTypeActions_ConsumerHasFiveActions(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	id := uuid.New()
	store.nodes[id] = makeNode(id, "test-consumer", domain.NodeTypeConsumer)
	svc := ontology.NewGraphQueryService(store)
	detail, err := svc.GetNodeDetail(context.Background(), id)
	require.NoError(t, err)
	assert.Len(t, detail.Actions, 5)
}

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

// --- Shadow API injection tests ---

func TestDependencyGraph_ShadowNodesInjected(t *testing.T) {
	t.Parallel()
	store := newMockGraphStore()
	orgID := uuid.New()
	rootID := uuid.New()
	store.nodes[rootID] = &domain.GraphNode{
		ID:    rootID,
		Type:  domain.NodeTypeOrg,
		OrgID: orgID,
		Name:  "my-org",
	}

	// Create a ShadowDetector with a known undeclared path.
	obs := []ontology.TrafficObservation{
		{
			Path:       "/v1/secret-api",
			Method:     "GET",
			ConsumerID: "svc-a",
			Count:      5,
		},
	}
	shadowDetector := ontology.NewShadowDetectorWithData(store, obs, []string{})

	svc := ontology.NewGraphQueryServiceWithShadow(store, shadowDetector)
	result, err := svc.DependencyGraph(context.Background(), rootID, 1)
	require.NoError(t, err)

	// Should have the root node + 1 shadow API node.
	shadowFound := false
	for _, n := range result.Nodes {
		if n.Type == "ShadowAPI" {
			shadowFound = true
			assert.Equal(t, "GET /v1/secret-api", n.Label)
			// Metadata should have shadow: true
			var meta map[string]interface{}
			require.NoError(t, json.Unmarshal(n.Metadata, &meta))
			assert.Equal(t, true, meta["shadow"])
			assert.NotEmpty(t, meta["first_seen"])
		}
	}
	assert.True(t, shadowFound, "shadow API node should be injected into graph response")
}
