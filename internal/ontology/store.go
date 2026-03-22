// Package ontology defines interfaces and types for the FlexGateway
// ontology knowledge graph backed by Apache AGE.
package ontology

import (
	"context"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// GraphReader queries the ontology graph.
type GraphReader interface {
	GetNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error)
	GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error)
	GetAllEdges(ctx context.Context, nodeID uuid.UUID) ([]domain.GraphEdge, error)
}

// GraphWriter mutates the ontology graph.
type GraphWriter interface {
	UpsertNode(ctx context.Context, node *domain.GraphNode) error
	UpsertEdge(ctx context.Context, edge *domain.GraphEdge) error
	DeleteNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) error
}

// GraphAnalyzer runs graph traversal queries.
type GraphAnalyzer interface {
	ImpactAnalysis(ctx context.Context, nodeID uuid.UUID, maxDepth int, minConfidence float64) ([]domain.ImpactResult, error)
	DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) ([]domain.DependencyResult, error)
	SearchNodes(ctx context.Context, query string, types []domain.NodeType, limit int, offset int) ([]domain.GraphNode, error)
}

// CypherExecutor runs raw Cypher against the graph.
// Read-only enforcement is the caller's responsibility — use validateReadOnly before executing.
// Defined in consumer package per interfaces-in-consumer rule.
type CypherExecutor interface {
	ExecuteCypher(ctx context.Context, cypher string) ([]map[string]any, error)
}

// GraphStore composes all graph operations. Consumers should depend on
// the narrowest sub-interface they need.
type GraphStore interface {
	GraphReader
	GraphWriter
	GraphAnalyzer
	CypherExecutor
}
