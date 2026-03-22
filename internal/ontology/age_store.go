package ontology

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Compile-time interface check.
var _ GraphStore = (*AGEStore)(nil)

const defaultGraphName = "flexgateway_ontology"

// AGEStore is the Apache AGE-backed implementation of GraphStore.
type AGEStore struct {
	pool      *pgxpool.Pool
	graphName string
}

// NewAGEStore creates a new AGEStore with the given connection pool.
func NewAGEStore(pool *pgxpool.Pool) *AGEStore {
	return &AGEStore{
		pool:      pool,
		graphName: defaultGraphName,
	}
}

// ageSetupSQL runs the AGE session setup on a connection.
// Must be called once per acquired connection before issuing Cypher queries.
const ageSetupSQL = `LOAD 'age'; SET search_path TO ag_catalog, "$user", public;`

// queryWithAGE acquires a connection from the pool, runs the AGE session setup,
// and then executes the given SELECT SQL (which must be a single Cypher SELECT).
// The caller receives pgx.Rows and is responsible for closing them.
//
// Why not multi-statement SQL: pgx simple-protocol multi-statement queries return
// results from only the first statement. AGE requires LOAD + SET search_path before
// each Cypher SELECT, so we split them into separate Exec + Query calls on the same
// connection to ensure the search_path is in effect when the SELECT runs.
func (s *AGEStore) queryWithAGE(ctx context.Context, selectSQL string) (pgx.Rows, func(), error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("acquiring connection: %w", err)
	}

	// Set up AGE environment on this connection.
	if _, err := conn.Exec(ctx, ageSetupSQL); err != nil {
		conn.Release()
		return nil, nil, fmt.Errorf("setting up AGE session: %w", err)
	}

	// Run the Cypher SELECT (single statement, so extended protocol works fine).
	rows, err := conn.Query(ctx, selectSQL)
	if err != nil {
		conn.Release()
		return nil, nil, fmt.Errorf("executing AGE query: %w", err)
	}

	release := func() {
		rows.Close()
		conn.Release()
	}
	return rows, release, nil
}

// execWithAGE acquires a connection from the pool, runs the AGE session setup,
// and then executes the given command SQL (INSERT, MERGE, DELETE).
func (s *AGEStore) execWithAGE(ctx context.Context, commandSQL string) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquiring connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, ageSetupSQL); err != nil {
		return fmt.Errorf("setting up AGE session: %w", err)
	}

	if _, err := conn.Exec(ctx, commandSQL); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// GraphReader
// ---------------------------------------------------------------------------

// GetNode returns a node by type and entity ID, scoped to the org in context.
func (s *AGEStore) GetNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error) {
	if !nodeType.Valid() {
		return nil, fmt.Errorf("invalid node type %q", nodeType)
	}

	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	label := nodeTypeToLabel(nodeType)
	cypher := buildGetNodeCypher(label, nodeID, orgID)
	sql := buildWrapSQL(s.graphName, cypher, "(n agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying node: %w", err)
	}
	defer release()

	var raw string
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("querying node: %w", err)
		}
		return nil, fmt.Errorf("getting node %s/%s: %w", nodeType, nodeID, domain.ErrNotFound)
	}
	if err := rows.Scan(&raw); err != nil {
		return nil, fmt.Errorf("scanning node: %w", err)
	}

	node, err := parseAgtypeNode(raw)
	if err != nil {
		return nil, fmt.Errorf("parsing node result: %w", err)
	}
	return node, nil
}

// GetNeighbors returns nodes connected to nodeID by the given edge type.
func (s *AGEStore) GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error) {
	if !edgeType.Valid() {
		return nil, fmt.Errorf("invalid edge type %q", edgeType)
	}

	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	cypher := buildGetNeighborsCypher(nodeID, edgeType, orgID)
	sql := buildWrapSQL(s.graphName, cypher, "(neighbor agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying neighbors: %w", err)
	}
	defer release()

	var result []domain.GraphNode
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scanning neighbor row: %w", err)
		}
		node, err := parseAgtypeNode(raw)
		if err != nil {
			return nil, fmt.Errorf("parsing neighbor: %w", err)
		}
		result = append(result, *node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating neighbors: %w", err)
	}

	if result == nil {
		result = []domain.GraphNode{}
	}
	return result, nil
}

// GetAllEdges returns all edges where nodeID is the source or the target.
func (s *AGEStore) GetAllEdges(ctx context.Context, nodeID uuid.UUID) ([]domain.GraphEdge, error) {
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	cypher := fmt.Sprintf(
		"MATCH (a)-[e]->(b) WHERE (a.entity_id = '%s' OR b.entity_id = '%s') AND e.org_id = '%s' RETURN e",
		nodeID.String(), nodeID.String(), orgID.String(),
	)
	sql := buildWrapSQL(s.graphName, cypher, "(e agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying all edges: %w", err)
	}
	defer release()

	var result []domain.GraphEdge
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scanning edge row: %w", err)
		}
		edge, err := parseAgtypeEdge(raw)
		if err != nil {
			return nil, fmt.Errorf("parsing edge: %w", err)
		}
		result = append(result, *edge)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating edges: %w", err)
	}

	if result == nil {
		result = []domain.GraphEdge{}
	}
	return result, nil
}

// SearchNodes returns graph nodes whose name contains the query string (case-insensitive).
// Optionally filters by node types. Uses offset-based pagination internally.
func (s *AGEStore) SearchNodes(ctx context.Context, query string, types []domain.NodeType, limit int, offset int) ([]domain.GraphNode, error) {
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	cypher := buildSearchNodesCypher(query, types, orgID, limit, offset)
	sql := buildWrapSQL(s.graphName, cypher, "(n agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying search nodes: %w", err)
	}
	defer release()

	var result []domain.GraphNode
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scanning search node row: %w", err)
		}
		node, err := parseAgtypeNode(raw)
		if err != nil {
			return nil, fmt.Errorf("parsing search node: %w", err)
		}
		result = append(result, *node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating search results: %w", err)
	}

	if result == nil {
		result = []domain.GraphNode{}
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// GraphWriter
// ---------------------------------------------------------------------------

// UpsertNode creates or updates a node in the graph.
func (s *AGEStore) UpsertNode(ctx context.Context, node *domain.GraphNode) error {
	if !node.Type.Valid() {
		return fmt.Errorf("invalid node type %q", node.Type)
	}

	label := nodeTypeToLabel(node.Type)
	cypher := buildUpsertNodeCypher(label, node)
	sql := buildWrapSQL(s.graphName, cypher, "(n agtype)")

	if err := s.execWithAGE(ctx, sql); err != nil {
		return fmt.Errorf("upserting node: %w", err)
	}
	return nil
}

// UpsertEdge creates or updates an edge between two nodes.
func (s *AGEStore) UpsertEdge(ctx context.Context, edge *domain.GraphEdge) error {
	if err := edge.ValidateConfidence(); err != nil {
		return fmt.Errorf("validating edge: %w", err)
	}
	if !edge.Type.Valid() {
		return fmt.Errorf("invalid edge type %q", edge.Type)
	}

	cypher := buildUpsertEdgeCypher(edge)
	sql := buildWrapSQL(s.graphName, cypher, "(e agtype)")

	if err := s.execWithAGE(ctx, sql); err != nil {
		return fmt.Errorf("upserting edge: %w", err)
	}
	return nil
}

// DeleteNode removes a node and all its edges from the graph.
func (s *AGEStore) DeleteNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) error {
	if !nodeType.Valid() {
		return fmt.Errorf("invalid node type %q", nodeType)
	}

	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return fmt.Errorf("getting org from context: %w", err)
	}

	label := nodeTypeToLabel(nodeType)
	cypher := buildDeleteNodeCypher(label, nodeID, orgID)
	sql := buildWrapSQL(s.graphName, cypher, "(n agtype)")

	if err := s.execWithAGE(ctx, sql); err != nil {
		return fmt.Errorf("deleting node: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// GraphAnalyzer (stubs -- implemented in Task 2)
// ---------------------------------------------------------------------------

// ImpactAnalysis returns downstream affected nodes within maxDepth hops,
// filtering edges by minConfidence.
func (s *AGEStore) ImpactAnalysis(ctx context.Context, nodeID uuid.UUID, maxDepth int, minConfidence float64) ([]domain.ImpactResult, error) {
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	depth := clampDepth(maxDepth)
	cypher := buildImpactAnalysisCypher(nodeID, orgID, depth, minConfidence)
	sql := buildWrapSQL(s.graphName, cypher, "(affected agtype, edges agtype, depth agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying impact analysis: %w", err)
	}
	defer release()

	var results []domain.ImpactResult
	for rows.Next() {
		var rawNode, rawEdges, rawDepth string
		if err := rows.Scan(&rawNode, &rawEdges, &rawDepth); err != nil {
			return nil, fmt.Errorf("scanning impact row: %w", err)
		}
		node, err := parseAgtypeNode(rawNode)
		if err != nil {
			return nil, fmt.Errorf("parsing impact node: %w", err)
		}
		edges, err := parseAgtypeEdgeList(rawEdges)
		if err != nil {
			return nil, fmt.Errorf("parsing impact edges: %w", err)
		}
		d, err := parseAgtypeInt(rawDepth)
		if err != nil {
			return nil, fmt.Errorf("parsing impact depth: %w", err)
		}
		// AGE v1.5 does not support ALL() path predicates, so confidence
		// filtering is applied here: skip paths where any edge is below threshold.
		if minConfidence > 0 && !pathMeetsConfidence(edges, minConfidence) {
			continue
		}
		results = append(results, domain.ImpactResult{
			AffectedNode: *node,
			Path:         edges,
			Depth:        d,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating impact results: %w", err)
	}

	if results == nil {
		results = []domain.ImpactResult{}
	}
	return results, nil
}

// DependencyGraph returns upstream dependency nodes within maxDepth hops.
func (s *AGEStore) DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) ([]domain.DependencyResult, error) {
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting org from context: %w", err)
	}

	depth := clampDepth(maxDepth)
	cypher := buildDependencyGraphCypher(nodeID, orgID, depth)
	sql := buildWrapSQL(s.graphName, cypher, "(dependency agtype, edges agtype, depth agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("querying dependency graph: %w", err)
	}
	defer release()

	var results []domain.DependencyResult
	for rows.Next() {
		var rawNode, rawEdges, rawDepth string
		if err := rows.Scan(&rawNode, &rawEdges, &rawDepth); err != nil {
			return nil, fmt.Errorf("scanning dependency row: %w", err)
		}
		node, err := parseAgtypeNode(rawNode)
		if err != nil {
			return nil, fmt.Errorf("parsing dependency node: %w", err)
		}
		edges, err := parseAgtypeEdgeList(rawEdges)
		if err != nil {
			return nil, fmt.Errorf("parsing dependency edges: %w", err)
		}
		d, err := parseAgtypeInt(rawDepth)
		if err != nil {
			return nil, fmt.Errorf("parsing dependency depth: %w", err)
		}
		results = append(results, domain.DependencyResult{
			DependencyNode: *node,
			Path:           edges,
			Depth:          d,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating dependency results: %w", err)
	}

	if results == nil {
		results = []domain.DependencyResult{}
	}
	return results, nil
}

// ---------------------------------------------------------------------------
// CypherExecutor
// ---------------------------------------------------------------------------

// ExecuteCypher executes a raw Cypher SELECT query against the graph and
// returns the results as a slice of maps.
//
// IMPORTANT: Callers must call validateReadOnly before passing Cypher here.
// ExecuteCypher does not call validateReadOnly itself — it trusts the caller
// (DeterministicCypherGenerator and NLQueryEngine both validate before calling).
//
// Each row is returned as a map[string]any where the key is the column alias
// from the Cypher RETURN clause and the value is the raw agtype string.
func (s *AGEStore) ExecuteCypher(ctx context.Context, cypher string) ([]map[string]any, error) {
	// Safety net: reject write operations.
	if err := validateReadOnly(cypher); err != nil {
		return nil, fmt.Errorf("ExecuteCypher: %w", err)
	}

	// Wrap in AGE boilerplate. Use a generic result column.
	sql := buildWrapSQL(s.graphName, cypher, "(result agtype)")

	rows, release, err := s.queryWithAGE(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("executing cypher: %w", err)
	}
	defer release()

	var results []map[string]any
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scanning cypher result: %w", err)
		}
		results = append(results, map[string]any{"result": raw})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating cypher results: %w", err)
	}

	if results == nil {
		results = []map[string]any{}
	}
	return results, nil
}

// ---------------------------------------------------------------------------
// Cypher query builders
// ---------------------------------------------------------------------------

// buildWrapSQL wraps a Cypher query in the AGE SELECT boilerplate.
// It does NOT include LOAD 'age' or SET search_path — those are run separately
// by queryWithAGE / execWithAGE before this SQL is executed on the same connection.
func buildWrapSQL(graphName, cypher, returnCols string) string {
	return fmt.Sprintf(
		`SELECT * FROM cypher('%s', $$ %s $$) as %s;`,
		graphName, cypher, returnCols,
	)
}

func buildGetNodeCypher(label string, nodeID, orgID uuid.UUID) string {
	return fmt.Sprintf(
		"MATCH (n:%s {entity_id: '%s'}) WHERE n.org_id = '%s' RETURN n",
		label, nodeID.String(), orgID.String(),
	)
}

func buildGetNeighborsCypher(nodeID uuid.UUID, edgeType domain.EdgeType, orgID uuid.UUID) string {
	return fmt.Sprintf(
		"MATCH (n {entity_id: '%s'})-[:%s]->(neighbor) WHERE neighbor.org_id = '%s' RETURN neighbor",
		nodeID.String(), edgeType.String(), orgID.String(),
	)
}

func buildUpsertNodeCypher(label string, node *domain.GraphNode) string {
	now := time.Now().UTC().Format(time.RFC3339)
	name := sanitizeName(node.Name)

	propsJSON := "{}"
	if len(node.Properties) > 0 {
		propsJSON = string(node.Properties)
	}

	return fmt.Sprintf(
		"MERGE (n:%s {entity_id: '%s'}) SET n.name = '%s', n.org_id = '%s', n.properties = '%s', n.updated_at = '%s', n.created_at = coalesce(n.created_at, '%s') RETURN n",
		label,
		node.ID.String(),
		name,
		node.OrgID.String(),
		sanitizeCypherString(propsJSON),
		now, now,
	)
}

func buildUpsertEdgeCypher(edge *domain.GraphEdge) string {
	now := time.Now().UTC().Format(time.RFC3339)

	return fmt.Sprintf(
		"MATCH (a {entity_id: '%s'}), (b {entity_id: '%s'}) MERGE (a)-[e:%s]->(b) SET e.edge_id = '%s', e.confidence = %g, e.org_id = '%s', e.source_id = '%s', e.target_id = '%s', e.updated_at = '%s', e.created_at = coalesce(e.created_at, '%s') RETURN e",
		edge.SourceID.String(),
		edge.TargetID.String(),
		edge.Type.String(),
		edge.ID.String(),
		edge.Confidence,
		edge.OrgID.String(),
		edge.SourceID.String(),
		edge.TargetID.String(),
		now, now,
	)
}

func buildDeleteNodeCypher(label string, nodeID, orgID uuid.UUID) string {
	return fmt.Sprintf(
		"MATCH (n:%s {entity_id: '%s'}) WHERE n.org_id = '%s' DETACH DELETE n",
		label, nodeID.String(), orgID.String(),
	)
}

// buildSearchNodesCypher builds the Cypher query for full-text node search.
// Filters by org scope and optional node types. Case-insensitive name match.
// AGE does not support parameterized queries in Cypher so values are inlined safely.
func buildSearchNodesCypher(query string, types []domain.NodeType, orgID uuid.UUID, limit, offset int) string {
	orgFilter := fmt.Sprintf("n.org_id = '%s'", orgID.String())

	nameFilter := ""
	if query != "" {
		// toLower is a standard Cypher function available in AGE.
		safe := sanitizeName(query)
		nameFilter = fmt.Sprintf(" AND toLower(n.name) CONTAINS toLower('%s')", safe)
	}

	// Build MATCH clause: if type filters are provided, match one of the labels.
	// AGE supports multi-label with OR using separate MATCH clauses unioned together.
	// Simpler: match any node (:) and add a label-based WHERE filter.
	// AGE label() function returns the label string.
	labelFilter := ""
	if len(types) > 0 {
		labels := make([]string, 0, len(types))
		for _, t := range types {
			labels = append(labels, fmt.Sprintf("label(n) = '%s'", nodeTypeToLabel(t)))
		}
		labelFilter = " AND (" + strings.Join(labels, " OR ") + ")"
	}

	return fmt.Sprintf(
		"MATCH (n) WHERE %s%s%s RETURN n ORDER BY n.name SKIP %d LIMIT %d",
		orgFilter, nameFilter, labelFilter, offset, limit,
	)
}

// ---------------------------------------------------------------------------
// Traversal query builders
// ---------------------------------------------------------------------------

// buildImpactAnalysisCypher builds the Cypher query for downstream impact traversal.
// AGE v1.5 does not support ALL() or relationships() path predicates.
// Confidence filtering by minConfidence is performed in Go after fetching results
// (see filterByMinConfidence). The cypher only filters by org scope and depth.
// toInteger() wraps size(e) so the depth column is returned as an agtype integer.
func buildImpactAnalysisCypher(nodeID, orgID uuid.UUID, maxDepth int, _ float64) string {
	return fmt.Sprintf(
		"MATCH (start {entity_id: '%s'})-[e*1..%d]->(affected) WHERE start.org_id = '%s' AND affected.org_id = '%s' RETURN DISTINCT affected, e, toInteger(size(e)) as depth ORDER BY depth",
		nodeID.String(), maxDepth, orgID.String(), orgID.String(),
	)
}

// buildDependencyGraphCypher builds the Cypher query for upstream dependency traversal.
// AGE v1.5: variable-length edge list `e`, toInteger(size(e)) for agtype-compatible depth.
func buildDependencyGraphCypher(nodeID, orgID uuid.UUID, maxDepth int) string {
	return fmt.Sprintf(
		"MATCH (start {entity_id: '%s'})<-[e*1..%d]-(dependency) WHERE start.org_id = '%s' AND dependency.org_id = '%s' RETURN DISTINCT dependency, e, toInteger(size(e)) as depth ORDER BY depth",
		nodeID.String(), maxDepth, orgID.String(), orgID.String(),
	)
}

// ---------------------------------------------------------------------------
// Label mapping
// ---------------------------------------------------------------------------

// nodeTypeToLabel converts a domain.NodeType to the AGE vertex label (PascalCase).
// The migration creates labels in PascalCase (e.g., "API", "Service").
func nodeTypeToLabel(nt domain.NodeType) string {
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

// ---------------------------------------------------------------------------
// Depth clamping
// ---------------------------------------------------------------------------

// clampDepth ensures depth is within [1, 10].
func clampDepth(d int) int {
	if d < 1 {
		return 1
	}
	if d > 10 {
		return 10
	}
	return d
}

// ---------------------------------------------------------------------------
// agtype parsing
// ---------------------------------------------------------------------------

// agtypeVertex is the JSON structure AGE returns for vertex results.
type agtypeVertex struct {
	ID         int64                  `json:"id"`
	Label      string                 `json:"label"`
	Properties map[string]interface{} `json:"properties"`
}

// agtypeEdgeRaw is the JSON structure AGE returns for edge results.
type agtypeEdgeRaw struct {
	ID         int64                  `json:"id"`
	Label      string                 `json:"label"`
	StartID    int64                  `json:"start_id"`
	EndID      int64                  `json:"end_id"`
	Properties map[string]interface{} `json:"properties"`
}

// parseAgtypeNode parses an agtype vertex string into a domain.GraphNode.
// AGE returns vertices as JSON with a ::vertex suffix.
func parseAgtypeNode(raw string) (*domain.GraphNode, error) {
	if raw == "" {
		return nil, fmt.Errorf("empty agtype string")
	}

	// Strip the ::vertex suffix if present.
	jsonStr := strings.TrimSuffix(raw, "::vertex")

	var v agtypeVertex
	if err := json.Unmarshal([]byte(jsonStr), &v); err != nil {
		return nil, fmt.Errorf("unmarshaling agtype vertex: %w", err)
	}

	entityIDStr, ok := v.Properties["entity_id"].(string)
	if !ok || entityIDStr == "" {
		return nil, fmt.Errorf("missing entity_id in vertex properties")
	}

	entityID, err := uuid.Parse(entityIDStr)
	if err != nil {
		return nil, fmt.Errorf("parsing entity_id: %w", err)
	}

	orgIDStr, _ := v.Properties["org_id"].(string)
	orgID, _ := uuid.Parse(orgIDStr)

	name, _ := v.Properties["name"].(string)

	createdAt := parseTimeProp(v.Properties, "created_at")
	updatedAt := parseTimeProp(v.Properties, "updated_at")

	// Build remaining properties (exclude known fields).
	extraProps := buildExtraProperties(v.Properties,
		"entity_id", "org_id", "name", "created_at", "updated_at", "properties",
	)

	return &domain.GraphNode{
		ID:         entityID,
		Type:       labelToNodeType(v.Label),
		OrgID:      orgID,
		Name:       name,
		Properties: extraProps,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}, nil
}

// parseAgtypeEdge parses an agtype edge string into a domain.GraphEdge.
func parseAgtypeEdge(raw string) (*domain.GraphEdge, error) {
	if raw == "" {
		return nil, fmt.Errorf("empty agtype string")
	}

	jsonStr := strings.TrimSuffix(raw, "::edge")

	var e agtypeEdgeRaw
	if err := json.Unmarshal([]byte(jsonStr), &e); err != nil {
		return nil, fmt.Errorf("unmarshaling agtype edge: %w", err)
	}

	edgeIDStr, _ := e.Properties["edge_id"].(string)
	edgeID, err := uuid.Parse(edgeIDStr)
	if err != nil {
		// Fall back to generating a new UUID if edge_id is missing.
		edgeID = uuid.New()
	}

	orgIDStr, _ := e.Properties["org_id"].(string)
	orgID, _ := uuid.Parse(orgIDStr)

	sourceIDStr, _ := e.Properties["source_id"].(string)
	sourceID, _ := uuid.Parse(sourceIDStr)

	targetIDStr, _ := e.Properties["target_id"].(string)
	targetID, _ := uuid.Parse(targetIDStr)

	confidence := 0.0
	if c, ok := e.Properties["confidence"].(float64); ok {
		confidence = c
	}

	createdAt := parseTimeProp(e.Properties, "created_at")
	updatedAt := parseTimeProp(e.Properties, "updated_at")

	return &domain.GraphEdge{
		ID:         edgeID,
		SourceID:   sourceID,
		TargetID:   targetID,
		Type:       domain.EdgeType(e.Label),
		OrgID:      orgID,
		Confidence: confidence,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}, nil
}

// parseAgtypeEdgeList parses an agtype list of edges (returned by relationships(p)).
func parseAgtypeEdgeList(raw string) ([]domain.GraphEdge, error) {
	if raw == "" {
		return []domain.GraphEdge{}, nil
	}

	// AGE returns edge lists as JSON arrays with ::edge suffixes on each element.
	// Strip the outer type annotation if present.
	cleaned := raw
	// The list comes as [edge1, edge2, ...] where each edge may have ::edge suffix.
	// We parse as a JSON array of raw messages.
	var rawEdges []json.RawMessage
	if err := json.Unmarshal([]byte(cleaned), &rawEdges); err != nil {
		// If it fails, the edges might be in AGE's list format.
		// Try stripping ::edge suffixes and re-parsing.
		cleaned = strings.ReplaceAll(cleaned, "::edge", "")
		if err2 := json.Unmarshal([]byte(cleaned), &rawEdges); err2 != nil {
			return nil, fmt.Errorf("unmarshaling edge list: %w", err2)
		}
	}

	edges := make([]domain.GraphEdge, 0, len(rawEdges))
	for _, re := range rawEdges {
		edge, err := parseAgtypeEdge(string(re))
		if err != nil {
			return nil, fmt.Errorf("parsing edge in list: %w", err)
		}
		edges = append(edges, *edge)
	}
	return edges, nil
}

// parseAgtypeInt parses an agtype integer value.
func parseAgtypeInt(raw string) (int, error) {
	// AGE returns integers as plain numbers or as JSON numbers.
	raw = strings.TrimSpace(raw)
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil {
		return 0, fmt.Errorf("parsing agtype int %q: %w", raw, err)
	}
	return n, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// labelToNodeType converts an AGE vertex label back to a domain.NodeType.
func labelToNodeType(label string) domain.NodeType {
	switch label {
	case "API":
		return domain.NodeTypeAPI
	case "Service":
		return domain.NodeTypeService
	case "Route":
		return domain.NodeTypeRoute
	case "Consumer":
		return domain.NodeTypeConsumer
	case "Team":
		return domain.NodeTypeTeam
	case "Org":
		return domain.NodeTypeOrg
	case "Model":
		return domain.NodeTypeModel
	case "Agent":
		return domain.NodeTypeAgent
	case "Policy":
		return domain.NodeTypePolicy
	case "Plugin":
		return domain.NodeTypePlugin
	case "Gateway":
		return domain.NodeTypeGateway
	case "Environment":
		return domain.NodeTypeEnvironment
	case "Version":
		return domain.NodeTypeVersion
	default:
		return domain.NodeType(strings.ToLower(label))
	}
}

// parseTimeProp parses a time string from a properties map.
func parseTimeProp(props map[string]interface{}, key string) time.Time {
	s, ok := props[key].(string)
	if !ok {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// buildExtraProperties builds a JSON properties field from a map,
// excluding the specified known keys.
func buildExtraProperties(props map[string]interface{}, exclude ...string) json.RawMessage {
	excludeSet := make(map[string]struct{}, len(exclude))
	for _, k := range exclude {
		excludeSet[k] = struct{}{}
	}

	extra := make(map[string]interface{})
	for k, v := range props {
		if _, excluded := excludeSet[k]; !excluded {
			extra[k] = v
		}
	}

	if len(extra) == 0 {
		return nil
	}

	b, err := json.Marshal(extra)
	if err != nil {
		return nil
	}
	return b
}

// sanitizeName removes characters that could break cypher string literals.
// Only single quotes and backslashes are dangerous in cypher string contexts.
func sanitizeName(s string) string {
	s = strings.ReplaceAll(s, "'", "")
	s = strings.ReplaceAll(s, "\\", "")
	return s
}

// sanitizeCypherString escapes a string for embedding in a cypher property value.
func sanitizeCypherString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "'", "\\'")
	return s
}

// pathMeetsConfidence returns true if every edge in the path has confidence >= min.
// Used to post-filter ImpactAnalysis results because AGE v1.5 does not support
// ALL() path predicates in Cypher.
func pathMeetsConfidence(edges []domain.GraphEdge, min float64) bool {
	for _, e := range edges {
		if e.Confidence < min {
			return false
		}
	}
	return true
}
