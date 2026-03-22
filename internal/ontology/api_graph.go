package ontology

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// GraphNodeResponse is the API response format for a graph node,
// suitable for D3/force-graph rendering.
type GraphNodeResponse struct {
	ID       uuid.UUID       `json:"id"`
	Type     string          `json:"type"`
	Label    string          `json:"label"`
	Metadata json.RawMessage `json:"metadata"`
}

// GraphEdgeResponse is the API response format for a graph edge.
type GraphEdgeResponse struct {
	Source       uuid.UUID `json:"source"`
	Target       uuid.UUID `json:"target"`
	Relationship string    `json:"relationship"`
	Confidence   float64   `json:"confidence"`
}

// GraphResponse is the API response for dependency graph queries.
type GraphResponse struct {
	Nodes []GraphNodeResponse `json:"nodes"`
	Edges []GraphEdgeResponse `json:"edges"`
}

// ImpactItem represents a single downstream node affected by a change.
type ImpactItem struct {
	NodeID      uuid.UUID `json:"node_id"`
	NodeType    string    `json:"node_type"`
	Label       string    `json:"label"`
	ImpactScore float64   `json:"impact_score"`
	Depth       int       `json:"depth"`
}

// GraphQueryService provides high-level graph query operations
// on top of the GraphStore interface.
type GraphQueryService struct {
	store GraphStore
}

// NewGraphQueryService creates a GraphQueryService wrapping the given store.
func NewGraphQueryService(store GraphStore) *GraphQueryService {
	return &GraphQueryService{store: store}
}

// DependencyGraph returns the dependency graph for a node up to maxDepth hops.
// The response includes the origin node plus all upstream dependencies,
// formatted for frontend visualization.
func (s *GraphQueryService) DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) (*GraphResponse, error) {
	if maxDepth < 1 {
		maxDepth = 1
	}
	if maxDepth > 5 {
		maxDepth = 5
	}

	// Verify the node exists (any type).
	originNode, err := s.findNode(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	results, err := s.store.DependencyGraph(ctx, nodeID, maxDepth)
	if err != nil {
		return nil, fmt.Errorf("querying dependency graph: %w", err)
	}

	nodeMap := map[uuid.UUID]GraphNodeResponse{
		originNode.ID: toNodeResponse(originNode),
	}
	var edges []GraphEdgeResponse

	for _, dep := range results {
		if _, exists := nodeMap[dep.DependencyNode.ID]; !exists {
			nodeMap[dep.DependencyNode.ID] = toNodeResponse(&dep.DependencyNode)
		}
		for _, e := range dep.Path {
			edges = append(edges, toEdgeResponse(&e))
		}
	}

	nodes := make([]GraphNodeResponse, 0, len(nodeMap))
	for _, n := range nodeMap {
		nodes = append(nodes, n)
	}

	// Deduplicate edges by source+target+relationship.
	edges = deduplicateEdges(edges)

	return &GraphResponse{
		Nodes: nodes,
		Edges: edges,
	}, nil
}

// ImpactAnalysis returns downstream nodes affected by changes to the given node,
// with impact scores decreasing by hop distance.
func (s *GraphQueryService) ImpactAnalysis(ctx context.Context, nodeID uuid.UUID) ([]ImpactItem, error) {
	// Verify the node exists.
	if _, err := s.findNode(ctx, nodeID); err != nil {
		return nil, err
	}

	results, err := s.store.ImpactAnalysis(ctx, nodeID, 5, 0.0)
	if err != nil {
		return nil, fmt.Errorf("querying impact analysis: %w", err)
	}

	items := make([]ImpactItem, 0, len(results))
	for _, r := range results {
		score := 1.0 / float64(r.Depth)
		items = append(items, ImpactItem{
			NodeID:      r.AffectedNode.ID,
			NodeType:    string(r.AffectedNode.Type),
			Label:       r.AffectedNode.Name,
			ImpactScore: score,
			Depth:       r.Depth,
		})
	}

	return items, nil
}

// findNode looks up a node by ID, trying all known node types.
// Returns domain.ErrNotFound if the node does not exist.
func (s *GraphQueryService) findNode(ctx context.Context, nodeID uuid.UUID) (*domain.GraphNode, error) {
	nodeTypes := []domain.NodeType{
		domain.NodeTypeAPI, domain.NodeTypeService, domain.NodeTypeRoute,
		domain.NodeTypeConsumer, domain.NodeTypeTeam, domain.NodeTypeOrg,
		domain.NodeTypeModel, domain.NodeTypeAgent, domain.NodeTypePolicy,
		domain.NodeTypePlugin, domain.NodeTypeGateway, domain.NodeTypeEnvironment,
		domain.NodeTypeVersion,
	}

	for _, nt := range nodeTypes {
		node, err := s.store.GetNode(ctx, nt, nodeID)
		if err == nil {
			return node, nil
		}
	}
	return nil, fmt.Errorf("node %s: %w", nodeID, domain.ErrNotFound)
}

func toNodeResponse(n *domain.GraphNode) GraphNodeResponse {
	metadata := n.Properties
	if metadata == nil {
		metadata = json.RawMessage(`{}`)
	}
	return GraphNodeResponse{
		ID:       n.ID,
		Type:     nodeTypeToDisplay(n.Type),
		Label:    n.Name,
		Metadata: metadata,
	}
}

func toEdgeResponse(e *domain.GraphEdge) GraphEdgeResponse {
	return GraphEdgeResponse{
		Source:       e.SourceID,
		Target:       e.TargetID,
		Relationship: string(e.Type),
		Confidence:   e.Confidence,
	}
}

// nodeTypeToDisplay returns a PascalCase display string for the node type.
func nodeTypeToDisplay(nt domain.NodeType) string {
	switch nt {
	case domain.NodeTypeAPI:
		return "API"
	case domain.NodeTypeService:
		return "Service"
	case domain.NodeTypeRoute:
		return "Route"
	case domain.NodeTypeConsumer:
		return "Consumer"
	case domain.NodeTypeTeam:
		return "Team"
	case domain.NodeTypeOrg:
		return "Org"
	case domain.NodeTypeModel:
		return "Model"
	case domain.NodeTypeAgent:
		return "Agent"
	case domain.NodeTypePolicy:
		return "Policy"
	case domain.NodeTypePlugin:
		return "Plugin"
	case domain.NodeTypeGateway:
		return "Gateway"
	case domain.NodeTypeEnvironment:
		return "Environment"
	case domain.NodeTypeVersion:
		return "Version"
	default:
		return string(nt)
	}
}

// deduplicateEdges removes duplicate edges by source+target+relationship.
func deduplicateEdges(edges []GraphEdgeResponse) []GraphEdgeResponse {
	type key struct {
		source uuid.UUID
		target uuid.UUID
		rel    string
	}
	seen := make(map[key]struct{}, len(edges))
	result := make([]GraphEdgeResponse, 0, len(edges))
	for _, e := range edges {
		k := key{source: e.Source, target: e.Target, rel: e.Relationship}
		if _, exists := seen[k]; !exists {
			seen[k] = struct{}{}
			result = append(result, e)
		}
	}
	return result
}
