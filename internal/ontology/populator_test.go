package ontology

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// mockGraphWriter records calls for testing.
type mockGraphWriter struct {
	mu    sync.Mutex
	nodes []*domain.GraphNode
	edges []*domain.GraphEdge
	dels  []deleteCall
}

type deleteCall struct {
	nodeType domain.NodeType
	nodeID   uuid.UUID
}

func (m *mockGraphWriter) UpsertNode(_ context.Context, node *domain.GraphNode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes = append(m.nodes, node)
	return nil
}

func (m *mockGraphWriter) UpsertEdge(_ context.Context, edge *domain.GraphEdge) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.edges = append(m.edges, edge)
	return nil
}

func (m *mockGraphWriter) DeleteNode(_ context.Context, nodeType domain.NodeType, nodeID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dels = append(m.dels, deleteCall{nodeType: nodeType, nodeID: nodeID})
	return nil
}

func TestConfidenceFromCount(t *testing.T) {
	tests := []struct {
		name  string
		count int
		want  float64
	}{
		{"zero returns floor", 0, 0.5},
		{"negative returns floor", -1, 0.5},
		{"one observation", 1, 0.5},
		{"five observations", 5, 0.5},
		{"six observations", 6, 0.7},
		{"twenty observations", 20, 0.7},
		{"twenty-one observations", 21, 0.9},
		{"hundred observations", 100, 0.9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := confidenceFromCount(tt.count)
			if got != tt.want {
				t.Errorf("confidenceFromCount(%d) = %v, want %v", tt.count, got, tt.want)
			}
		})
	}
}

func TestRelationshipToGraph(t *testing.T) {
	orgID := uuid.New()
	sourceID := uuid.New()
	targetID := uuid.New()

	meta, _ := json.Marshal(map[string]interface{}{
		"observation_count": float64(10),
	})

	rel := domain.Relationship{
		ID:             uuid.New(),
		OrganizationID: orgID,
		SourceType:     "route",
		SourceID:       sourceID,
		Relationship:   "routes_to",
		TargetType:     "service",
		TargetID:       targetID,
		Metadata:       meta,
	}

	writer := &mockGraphWriter{}
	p := NewTrafficPopulator(writer, nil)

	err := p.processRelationship(context.Background(), rel)
	if err != nil {
		t.Fatalf("processRelationship: %v", err)
	}

	// Should create 2 nodes (source + target).
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if len(writer.nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(writer.nodes))
	}

	// Source node.
	src := writer.nodes[0]
	if src.ID != sourceID {
		t.Errorf("source ID = %v, want %v", src.ID, sourceID)
	}
	if src.Type != domain.NodeTypeRoute {
		t.Errorf("source type = %v, want %v", src.Type, domain.NodeTypeRoute)
	}
	if src.OrgID != orgID {
		t.Errorf("source org = %v, want %v", src.OrgID, orgID)
	}

	// Target node.
	tgt := writer.nodes[1]
	if tgt.ID != targetID {
		t.Errorf("target ID = %v, want %v", tgt.ID, targetID)
	}
	if tgt.Type != domain.NodeTypeService {
		t.Errorf("target type = %v, want %v", tgt.Type, domain.NodeTypeService)
	}

	// Edge.
	if len(writer.edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(writer.edges))
	}
	edge := writer.edges[0]
	if edge.SourceID != sourceID {
		t.Errorf("edge source = %v, want %v", edge.SourceID, sourceID)
	}
	if edge.TargetID != targetID {
		t.Errorf("edge target = %v, want %v", edge.TargetID, targetID)
	}
	if edge.Type != domain.EdgeTypeRoutesTo {
		t.Errorf("edge type = %v, want %v", edge.Type, domain.EdgeTypeRoutesTo)
	}
	if edge.Confidence != 0.7 {
		t.Errorf("edge confidence = %v, want 0.7 (10 observations)", edge.Confidence)
	}
	if edge.OrgID != orgID {
		t.Errorf("edge org = %v, want %v", edge.OrgID, orgID)
	}
}

func TestPopulatorRunCancellation(t *testing.T) {
	writer := &mockGraphWriter{}
	p := NewTrafficPopulator(writer, nil, WithPopulatorInterval(10*time.Millisecond))

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- p.Run(ctx)
	}()

	// Let it run briefly, then cancel.
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned error on cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return within 2 seconds after cancel")
	}
}

func TestRelationshipToGraphNoMetadata(t *testing.T) {
	// Relationship with no metadata should get default confidence (0.5).
	rel := domain.Relationship{
		ID:             uuid.New(),
		OrganizationID: uuid.New(),
		SourceType:     "consumer",
		SourceID:       uuid.New(),
		Relationship:   "subscribes_to",
		TargetType:     "route",
		TargetID:       uuid.New(),
	}

	writer := &mockGraphWriter{}
	p := NewTrafficPopulator(writer, nil)

	err := p.processRelationship(context.Background(), rel)
	if err != nil {
		t.Fatalf("processRelationship: %v", err)
	}

	writer.mu.Lock()
	defer writer.mu.Unlock()
	if len(writer.edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(writer.edges))
	}
	if writer.edges[0].Confidence != 0.5 {
		t.Errorf("confidence = %v, want 0.5 (no metadata)", writer.edges[0].Confidence)
	}
}
