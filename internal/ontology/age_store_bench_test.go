//go:build integration

package ontology

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

var (
	benchOnce    sync.Once
	benchOrgID   uuid.UUID
	benchStartID uuid.UUID // a route node with depth-3 downstream chain
	benchEndID   uuid.UUID // a service node with depth-3 upstream chain
)

// seedBenchGraph seeds a 50K node graph once for all benchmarks.
// Graph structure:
//   - 10K route nodes, each routes_to 1 service node
//   - 20K service nodes, first half depends_on second half (depth-2 service chains)
//   - 20K consumer nodes, each consumes 1 route
//
// This creates depth-3 chains: consumer -> route -> service -> service
func seedBenchGraph(b *testing.B) {
	b.Helper()
	benchOnce.Do(func() {
		benchOrgID = uuid.New()
		ctx := config.ContextWithOrg(context.Background(), benchOrgID)
		store := NewAGEStore(testPool)

		const (
			nRoutes    = 10_000
			nServices  = 20_000
			nConsumers = 20_000
		)

		// Pre-allocate ID slices for edge creation.
		routeIDs    := make([]uuid.UUID, nRoutes)
		serviceIDs  := make([]uuid.UUID, nServices)
		consumerIDs := make([]uuid.UUID, nConsumers)

		// Upsert route nodes.
		for i := 0; i < nRoutes; i++ {
			id := uuid.New()
			routeIDs[i] = id
			_ = store.UpsertNode(ctx, &domain.GraphNode{
				ID:    id,
				Type:  domain.NodeTypeRoute,
				OrgID: benchOrgID,
				Name:  fmt.Sprintf("bench-route-%d", i),
			})
		}

		// Upsert service nodes.
		for i := 0; i < nServices; i++ {
			id := uuid.New()
			serviceIDs[i] = id
			_ = store.UpsertNode(ctx, &domain.GraphNode{
				ID:    id,
				Type:  domain.NodeTypeService,
				OrgID: benchOrgID,
				Name:  fmt.Sprintf("bench-svc-%d", i),
			})
		}

		// Upsert consumer nodes.
		for i := 0; i < nConsumers; i++ {
			id := uuid.New()
			consumerIDs[i] = id
			_ = store.UpsertNode(ctx, &domain.GraphNode{
				ID:    id,
				Type:  domain.NodeTypeConsumer,
				OrgID: benchOrgID,
				Name:  fmt.Sprintf("bench-consumer-%d", i),
			})
		}

		// Create route -> service edges (routes_to).
		// Each route connects to one service, cycling through all services.
		for i, rID := range routeIDs {
			svcIdx := i % nServices
			_ = store.UpsertEdge(ctx, &domain.GraphEdge{
				ID:         uuid.New(),
				SourceID:   rID,
				TargetID:   serviceIDs[svcIdx],
				Type:       domain.EdgeTypeRoutesTo,
				OrgID:      benchOrgID,
				Confidence: 1.0,
			})
		}

		// Create service -> service edges (depends_on).
		// First half depends on second half, creating depth-2 service chains.
		for i := 0; i < nServices/2; i++ {
			_ = store.UpsertEdge(ctx, &domain.GraphEdge{
				ID:         uuid.New(),
				SourceID:   serviceIDs[i],
				TargetID:   serviceIDs[i+nServices/2],
				Type:       domain.EdgeTypeDependsOn,
				OrgID:      benchOrgID,
				Confidence: 0.9,
			})
		}

		// Create consumer -> route edges (consumes).
		// Each consumer connects to one route, cycling through all routes.
		for i, cID := range consumerIDs {
			rIdx := i % nRoutes
			_ = store.UpsertEdge(ctx, &domain.GraphEdge{
				ID:         uuid.New(),
				SourceID:   cID,
				TargetID:   routeIDs[rIdx],
				Type:       domain.EdgeTypeConsumes,
				OrgID:      benchOrgID,
				Confidence: 0.8,
			})
		}

		// benchStartID: route[0] has a depth-3 downstream chain:
		// route[0] -> serviceIDs[0] -> serviceIDs[nServices/2]
		benchStartID = routeIDs[0]

		// benchEndID: serviceIDs[nServices/2] is the leaf of service dependency chains.
		// For DependencyGraph: traversal goes upstream from this node.
		benchEndID = serviceIDs[nServices/2]
	})
}

// BenchmarkImpactAnalysis_50K measures 3-hop downstream traversal at 50K nodes.
// Requirement ONT-10: must complete in < 100ms/op.
func BenchmarkImpactAnalysis_50K(b *testing.B) {
	seedBenchGraph(b)
	store := NewAGEStore(testPool)
	ctx := config.ContextWithOrg(context.Background(), benchOrgID)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		results, err := store.ImpactAnalysis(ctx, benchStartID, 3, 0.5)
		if err != nil {
			b.Fatalf("ImpactAnalysis failed: %v", err)
		}
		if len(results) == 0 {
			b.Fatal("ImpactAnalysis returned no results — seeding may have failed")
		}
	}
}

// BenchmarkDependencyGraph_50K measures 3-hop upstream traversal at 50K nodes.
// Requirement ONT-10: must complete in < 100ms/op.
func BenchmarkDependencyGraph_50K(b *testing.B) {
	seedBenchGraph(b)
	store := NewAGEStore(testPool)
	ctx := config.ContextWithOrg(context.Background(), benchOrgID)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		results, err := store.DependencyGraph(ctx, benchEndID, 3)
		if err != nil {
			b.Fatalf("DependencyGraph failed: %v", err)
		}
		if len(results) == 0 {
			b.Fatal("DependencyGraph returned no results — seeding may have failed")
		}
	}
}

// BenchmarkGetNeighbors_50K measures 1-hop neighbor lookup at 50K nodes.
// Expected: < 10ms/op (1-hop should be significantly faster than 3-hop).
func BenchmarkGetNeighbors_50K(b *testing.B) {
	seedBenchGraph(b)
	store := NewAGEStore(testPool)
	ctx := config.ContextWithOrg(context.Background(), benchOrgID)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		neighbors, err := store.GetNeighbors(ctx, benchStartID, domain.EdgeTypeRoutesTo)
		if err != nil {
			b.Fatalf("GetNeighbors failed: %v", err)
		}
		_ = neighbors
	}
}
