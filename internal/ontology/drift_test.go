package ontology_test

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// driftTestStore extends mockGraphStore with edge queries needed for drift detection.
type driftTestStore struct {
	*mockGraphStore
	// configEdges are declared in config (confidence=1.0).
	configEdges []domain.GraphEdge
	// trafficEdges are observed in traffic (confidence<1.0).
	trafficEdges []domain.GraphEdge
}

func newDriftTestStore() *driftTestStore {
	return &driftTestStore{
		mockGraphStore: newMockGraphStore(),
	}
}

// AllEdges returns all edges grouped by source for the drift detector.
func (s *driftTestStore) AllEdges() []domain.GraphEdge {
	all := make([]domain.GraphEdge, 0, len(s.configEdges)+len(s.trafficEdges))
	all = append(all, s.configEdges...)
	all = append(all, s.trafficEdges...)
	return all
}

func TestDetectDrift_FullyConsistent(t *testing.T) {
	store := newDriftTestStore()
	a, b := uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "svc-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "svc-b", domain.NodeTypeService)

	edgeID := uuid.New()
	// Config declares dependency.
	store.configEdges = append(store.configEdges, domain.GraphEdge{
		ID: edgeID, SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 1.0, OrgID: uuid.New(),
	})
	// Traffic confirms it.
	store.trafficEdges = append(store.trafficEdges, domain.GraphEdge{
		ID: edgeID, SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 0.9, OrgID: uuid.New(),
	})

	detector := ontology.NewDriftDetector(store.mockGraphStore)
	items, err := detector.DetectDrift(context.Background())
	require.NoError(t, err)
	assert.Empty(t, items, "fully consistent config/traffic should return empty drift")
}

func TestDetectDrift_MissingDependency(t *testing.T) {
	store := newDriftTestStore()
	a, b := uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "svc-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "svc-b", domain.NodeTypeService)

	// Config declares dependency but traffic has no matching edge.
	configEdge := domain.GraphEdge{
		ID: uuid.New(), SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 1.0, OrgID: uuid.New(),
	}

	detector := ontology.NewDriftDetectorWithEdges(store.mockGraphStore,
		[]domain.GraphEdge{configEdge}, // config edges
		[]domain.GraphEdge{},           // no traffic edges
	)
	items, err := detector.DetectDrift(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, ontology.DriftMissingDependency, items[0].DriftType)
}

func TestDetectDrift_UndeclaredDependency(t *testing.T) {
	store := newDriftTestStore()
	a, b := uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "svc-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "svc-b", domain.NodeTypeService)

	// Traffic shows dependency not in config.
	trafficEdge := domain.GraphEdge{
		ID: uuid.New(), SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 0.7, OrgID: uuid.New(),
	}

	detector := ontology.NewDriftDetectorWithEdges(store.mockGraphStore,
		[]domain.GraphEdge{},            // no config edges
		[]domain.GraphEdge{trafficEdge}, // traffic edge
	)
	items, err := detector.DetectDrift(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, ontology.DriftUndeclaredDependency, items[0].DriftType)
}

func TestDetectDrift_ConfidenceDrop(t *testing.T) {
	store := newDriftTestStore()
	a, b := uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "svc-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "svc-b", domain.NodeTypeService)

	edgeID := uuid.New()
	// Config declares edge.
	configEdge := domain.GraphEdge{
		ID: edgeID, SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 1.0, OrgID: uuid.New(),
	}
	// Traffic shows same edge but with confidence below threshold.
	trafficEdge := domain.GraphEdge{
		ID: edgeID, SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 0.3, OrgID: uuid.New(),
	}

	detector := ontology.NewDriftDetectorWithEdges(store.mockGraphStore,
		[]domain.GraphEdge{configEdge},
		[]domain.GraphEdge{trafficEdge},
	)
	items, err := detector.DetectDrift(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, ontology.DriftConfidenceDrop, items[0].DriftType)
}

func TestDetectDrift_MultipleDriftTypes(t *testing.T) {
	store := newDriftTestStore()
	a, b, c, d := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	store.nodes[a] = makeNode(a, "svc-a", domain.NodeTypeService)
	store.nodes[b] = makeNode(b, "svc-b", domain.NodeTypeService)
	store.nodes[c] = makeNode(c, "svc-c", domain.NodeTypeService)
	store.nodes[d] = makeNode(d, "svc-d", domain.NodeTypeService)

	// Missing: config a->b but no traffic.
	configAB := domain.GraphEdge{
		ID: uuid.New(), SourceID: a, TargetID: b, Type: domain.EdgeTypeDependsOn,
		Confidence: 1.0,
	}
	// Undeclared: traffic c->d but no config.
	trafficCD := domain.GraphEdge{
		ID: uuid.New(), SourceID: c, TargetID: d, Type: domain.EdgeTypeDependsOn,
		Confidence: 0.7,
	}

	detector := ontology.NewDriftDetectorWithEdges(store.mockGraphStore,
		[]domain.GraphEdge{configAB},
		[]domain.GraphEdge{trafficCD},
	)
	items, err := detector.DetectDrift(context.Background())
	require.NoError(t, err)
	assert.Len(t, items, 2, "should detect both missing and undeclared drift")

	types := map[ontology.DriftType]bool{}
	for _, item := range items {
		types[item.DriftType] = true
	}
	assert.True(t, types[ontology.DriftMissingDependency])
	assert.True(t, types[ontology.DriftUndeclaredDependency])
}

// --- Shadow API Discovery Tests ---

func TestDiscoverShadowAPIs_AllDeclared(t *testing.T) {
	store := newMockGraphStore()
	routeID := uuid.New()
	store.nodes[routeID] = makeNode(routeID, "/api/users", domain.NodeTypeRoute)

	detector := ontology.NewShadowDetectorWithData(store,
		[]ontology.TrafficObservation{
			{Path: "/api/users", Method: "GET", ConsumerID: "consumer-1", Timestamp: time.Now(), Count: 10},
		},
		[]string{"/api/users"},
	)
	items, err := detector.DiscoverShadowAPIs(context.Background())
	require.NoError(t, err)
	assert.Empty(t, items, "all routes declared should return empty")
}

func TestDiscoverShadowAPIs_UndeclaredRoute(t *testing.T) {
	store := newMockGraphStore()

	detector := ontology.NewShadowDetectorWithData(store,
		[]ontology.TrafficObservation{
			{Path: "/api/internal/debug", Method: "POST", ConsumerID: "consumer-x", Timestamp: time.Now(), Count: 5},
		},
		[]string{"/api/users"}, // only /api/users is declared
	)
	items, err := detector.DiscoverShadowAPIs(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "/api/internal/debug", items[0].Path)
	assert.Equal(t, "POST", items[0].Method)
	assert.Contains(t, items[0].ObservedConsumers, "consumer-x")
	assert.Equal(t, int64(5), items[0].RequestCount)
}

func TestDiscoverShadowAPIs_MultipleConsumers(t *testing.T) {
	store := newMockGraphStore()

	now := time.Now()
	earlier := now.Add(-1 * time.Hour)
	detector := ontology.NewShadowDetectorWithData(store,
		[]ontology.TrafficObservation{
			{Path: "/api/secret", Method: "GET", ConsumerID: "consumer-a", Timestamp: earlier, Count: 3},
			{Path: "/api/secret", Method: "GET", ConsumerID: "consumer-b", Timestamp: now, Count: 7},
		},
		[]string{}, // no routes declared
	)
	items, err := detector.DiscoverShadowAPIs(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "/api/secret", items[0].Path)
	assert.Len(t, items[0].ObservedConsumers, 2)
	assert.Equal(t, int64(10), items[0].RequestCount)
	assert.Equal(t, earlier, items[0].FirstSeen, "first_seen should be the earliest observation")
}

func TestDiscoverShadowAPIs_EmptyTraffic(t *testing.T) {
	store := newMockGraphStore()

	detector := ontology.NewShadowDetectorWithData(store,
		[]ontology.TrafficObservation{},
		[]string{},
	)
	items, err := detector.DiscoverShadowAPIs(context.Background())
	require.NoError(t, err)
	assert.Empty(t, items)
}
