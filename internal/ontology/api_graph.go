package ontology

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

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

// SearchResult represents a single node in a search response.
type SearchResult struct {
	ID       uuid.UUID       `json:"id"`
	Type     string          `json:"type"`
	Label    string          `json:"label"`
	Metadata json.RawMessage `json:"metadata"`
}

// SearchResponse is the paginated response for search queries.
type SearchResponse struct {
	Data       []SearchResult `json:"data"`
	NextCursor string         `json:"next_cursor"`
	HasMore    bool           `json:"has_more"`
}

// NodeDetailEdge represents an edge visible from a node's detail view,
// with direction (outbound/inbound) and peer node info.
type NodeDetailEdge struct {
	Direction    string    `json:"direction"` // "outbound" | "inbound"
	Relationship string    `json:"relationship"`
	Confidence   float64   `json:"confidence"`
	PeerID       uuid.UUID `json:"peer_id"`
	PeerType     string    `json:"peer_type"`
	PeerLabel    string    `json:"peer_label"`
}

// NodeDetail is the full detail view of a node: properties, edges, and actions.
type NodeDetail struct {
	GraphNodeResponse
	Edges   []NodeDetailEdge `json:"edges"`
	Actions []string         `json:"actions"`
}

// GraphQueryService provides high-level graph query operations
// on top of the GraphStore interface.
type GraphQueryService struct {
	store          GraphStore
	shadowDetector *ShadowDetector
	driftDetector  *DriftDetector
}

// NewGraphQueryService creates a GraphQueryService wrapping the given store.
func NewGraphQueryService(store GraphStore) *GraphQueryService {
	return &GraphQueryService{
		store:         store,
		driftDetector: NewDriftDetector(store),
	}
}

// NewGraphQueryServiceWithShadow creates a GraphQueryService with shadow API detection.
func NewGraphQueryServiceWithShadow(store GraphStore, shadow *ShadowDetector) *GraphQueryService {
	return &GraphQueryService{
		store:          store,
		shadowDetector: shadow,
		driftDetector:  NewDriftDetector(store),
	}
}

// DetectDrift delegates to the embedded DriftDetector.
func (s *GraphQueryService) DetectDrift(ctx context.Context) ([]DriftItem, error) {
	return s.driftDetector.DetectDrift(ctx)
}

// DiscoverShadowAPIs delegates to the embedded ShadowDetector if available,
// otherwise returns an empty list.
func (s *GraphQueryService) DiscoverShadowAPIs(ctx context.Context) ([]ShadowAPI, error) {
	if s.shadowDetector == nil {
		return []ShadowAPI{}, nil
	}
	return s.shadowDetector.DiscoverShadowAPIs(ctx)
}

// DependencyGraph returns the dependency graph for a node up to maxDepth hops.
// The response includes the origin node plus all upstream dependencies,
// formatted for frontend visualization.
func (s *GraphQueryService) DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) (*GraphResponse, error) {
	return s.DependencyGraphFiltered(ctx, nodeID, maxDepth, nil, 0.0)
}

// DependencyGraphFiltered returns a filtered dependency graph.
// types filters which node types are included (nil = all).
// minConfidence excludes edges below the threshold.
func (s *GraphQueryService) DependencyGraphFiltered(ctx context.Context, nodeID uuid.UUID, maxDepth int, types []domain.NodeType, minConfidence float64) (*GraphResponse, error) {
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

	// Apply confidence filter on edges.
	if minConfidence > 0.0 {
		filtered := edges[:0]
		for _, e := range edges {
			if e.Confidence >= minConfidence {
				filtered = append(filtered, e)
			}
		}
		edges = filtered
	}

	// Apply node type filter.
	typeSet := make(map[string]struct{}, len(types))
	for _, t := range types {
		typeSet[nodeTypeToDisplay(t)] = struct{}{}
	}

	var nodes []GraphNodeResponse
	if len(typeSet) > 0 {
		// Rebuild visible node set after type filter, then re-filter edges.
		visibleIDs := make(map[uuid.UUID]struct{})
		for id, n := range nodeMap {
			if _, ok := typeSet[n.Type]; ok {
				nodes = append(nodes, n)
				visibleIDs[id] = struct{}{}
			}
		}
		// Also keep origin node regardless of type filter.
		if _, kept := visibleIDs[originNode.ID]; !kept {
			nodes = append(nodes, nodeMap[originNode.ID])
			visibleIDs[originNode.ID] = struct{}{}
		}
		// Remove edges where either endpoint was filtered out.
		kept := edges[:0]
		for _, e := range edges {
			if _, okS := visibleIDs[e.Source]; okS {
				if _, okT := visibleIDs[e.Target]; okT {
					kept = append(kept, e)
				}
			}
		}
		edges = kept
	} else {
		nodes = make([]GraphNodeResponse, 0, len(nodeMap))
		for _, n := range nodeMap {
			nodes = append(nodes, n)
		}
	}

	// Inject shadow API nodes if detector is available.
	if s.shadowDetector != nil {
		orgNode := nodeMap[originNode.ID]
		// Derive org ID from metadata if possible — shadow nodes are best-effort.
		shadows, sErr := s.shadowDetector.DiscoverShadowAPIs(ctx)
		if sErr == nil {
			// Build a quick lookup for consumer nodes.
			consumerByName := map[string]uuid.UUID{}
			for id, n := range nodeMap {
				if n.Type == "Consumer" {
					consumerByName[n.Label] = id
				}
			}
			_ = orgNode // orgNode used for its type context
			for i := range shadows {
				sh := &shadows[i]
				shadowID := generateShadowID(originNode.OrgID, sh.Path, sh.Method)
				metadata, _ := json.Marshal(map[string]any{
					"shadow":             true,
					"first_seen":         sh.FirstSeen.UTC().Format("2006-01-02T15:04:05Z07:00"),
					"request_count":      sh.RequestCount,
					"observed_consumers": sh.ObservedConsumers,
				})
				shadowNode := GraphNodeResponse{
					ID:       shadowID,
					Type:     "ShadowAPI",
					Label:    sh.Method + " " + sh.Path,
					Metadata: metadata,
				}
				nodeMap[shadowID] = shadowNode
				nodes = append(nodes, shadowNode)

				// Add edges from any matching consumer nodes.
				for _, consumerIDStr := range sh.ObservedConsumers {
					for label, consumerID := range consumerByName {
						if strings.EqualFold(label, consumerIDStr) || consumerID.String() == consumerIDStr {
							edges = append(edges, GraphEdgeResponse{
								Source:       consumerID,
								Target:       shadowID,
								Relationship: "consumes",
								Confidence:   0.8,
							})
						}
					}
				}
			}
		}
	}

	// Deduplicate edges by source+target+relationship.
	edges = deduplicateEdges(edges)

	return &GraphResponse{
		Nodes: nodes,
		Edges: edges,
	}, nil
}

// SearchNodes performs a paginated search over graph nodes.
// cursor is a base64-encoded offset integer.
func (s *GraphQueryService) SearchNodes(ctx context.Context, query string, types []domain.NodeType, minConfidence float64, limit int, cursor string) (*SearchResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := 0
	if cursor != "" {
		decoded, err := base64.StdEncoding.DecodeString(cursor)
		if err == nil {
			if n, parseErr := strconv.Atoi(string(decoded)); parseErr == nil && n > 0 {
				offset = n
			}
		}
	}

	// Fetch one extra to detect if there are more results.
	nodes, err := s.store.SearchNodes(ctx, query, types, limit+1, offset)
	if err != nil {
		return nil, fmt.Errorf("searching nodes: %w", err)
	}

	hasMore := len(nodes) > limit
	if hasMore {
		nodes = nodes[:limit]
	}

	nextCursor := ""
	if hasMore {
		nextOffset := offset + limit
		nextCursor = base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(nextOffset)))
	}

	results := make([]SearchResult, 0, len(nodes))
	for i := range nodes {
		n := &nodes[i]
		metadata := n.Properties
		if metadata == nil {
			metadata = json.RawMessage(`{}`)
		}
		results = append(results, SearchResult{
			ID:       n.ID,
			Type:     nodeTypeToDisplay(n.Type),
			Label:    n.Name,
			Metadata: metadata,
		})
	}

	return &SearchResponse{
		Data:       results,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetNodeDetail returns full detail for a single node: all properties, all edges,
// and the list of available action strings for the node type.
func (s *GraphQueryService) GetNodeDetail(ctx context.Context, nodeID uuid.UUID) (*NodeDetail, error) {
	node, err := s.findNode(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	edges, err := s.store.GetAllEdges(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("getting edges for node %s: %w", nodeID, err)
	}

	// Build NodeDetailEdge list. For each edge, look up the peer node.
	detailEdges := make([]NodeDetailEdge, 0, len(edges))
	for _, e := range edges {
		direction := "outbound"
		peerID := e.TargetID
		if e.TargetID == nodeID {
			direction = "inbound"
			peerID = e.SourceID
		}

		// Try to look up peer node name and type. Best-effort (skip on error).
		peerType := ""
		peerLabel := peerID.String()
		for _, nt := range allNodeTypes() {
			peer, pErr := s.store.GetNode(ctx, nt, peerID)
			if pErr == nil {
				peerType = nodeTypeToDisplay(peer.Type)
				peerLabel = peer.Name
				break
			}
		}

		detailEdges = append(detailEdges, NodeDetailEdge{
			Direction:    direction,
			Relationship: string(e.Type),
			Confidence:   e.Confidence,
			PeerID:       peerID,
			PeerType:     peerType,
			PeerLabel:    peerLabel,
		})
	}

	return &NodeDetail{
		GraphNodeResponse: toNodeResponse(node),
		Edges:             detailEdges,
		Actions:           nodeTypeActions(node.Type),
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
	for _, nt := range allNodeTypes() {
		node, err := s.store.GetNode(ctx, nt, nodeID)
		if err == nil {
			return node, nil
		}
	}
	return nil, fmt.Errorf("node %s: %w", nodeID, domain.ErrNotFound)
}

// allNodeTypes returns all known node types for multi-type lookup.
func allNodeTypes() []domain.NodeType {
	return []domain.NodeType{
		domain.NodeTypeAPI, domain.NodeTypeService, domain.NodeTypeRoute,
		domain.NodeTypeConsumer, domain.NodeTypeTeam, domain.NodeTypeOrg,
		domain.NodeTypeModel, domain.NodeTypeAgent, domain.NodeTypePolicy,
		domain.NodeTypePlugin, domain.NodeTypeGateway, domain.NodeTypeEnvironment,
		domain.NodeTypeVersion,
	}
}

// nodeTypeActions returns available action strings for a given node type.
func nodeTypeActions(nt domain.NodeType) []string {
	switch nt {
	case domain.NodeTypeRoute:
		return []string{"deploy", "scale", "deprecate", "clone", "attach_block", "detach_block"}
	case domain.NodeTypeConsumer:
		return []string{"approve", "suspend", "rotate_key", "set_budget", "migrate"}
	case domain.NodeTypeAgent:
		return []string{"register", "suspend", "adjust_budget", "scope_tools", "kill"}
	case domain.NodeTypeService:
		return []string{"scale", "restart", "configure", "deprecate"}
	case domain.NodeTypeAPI:
		return []string{"publish", "deprecate", "clone", "export_spec"}
	case domain.NodeTypeModel:
		return []string{"set_budget", "enable", "disable", "configure"}
	case domain.NodeTypePlugin:
		return []string{"enable", "disable", "configure", "uninstall"}
	case domain.NodeTypePolicy:
		return []string{"edit", "enable", "disable", "clone"}
	case domain.NodeTypeTeam:
		return []string{"add_member", "remove_member", "edit"}
	case domain.NodeTypeOrg:
		return []string{"configure", "invite_member", "export"}
	default:
		return []string{}
	}
}

// generateShadowID derives a deterministic UUID from orgID + method + path.
func generateShadowID(orgID uuid.UUID, path, method string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceDNS, []byte(orgID.String()+":"+method+":"+path))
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
