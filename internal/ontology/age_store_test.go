package ontology

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// nodeTypeToLabel mapping tests
// ---------------------------------------------------------------------------

func TestNodeTypeToLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		nt   domain.NodeType
		want string
	}{
		{domain.NodeTypeAPI, "API"},
		{domain.NodeTypeService, "Service"},
		{domain.NodeTypeRoute, "Route"},
		{domain.NodeTypeConsumer, "Consumer"},
		{domain.NodeTypeTeam, "Team"},
		{domain.NodeTypeOrg, "Org"},
		{domain.NodeTypeModel, "Model"},
		{domain.NodeTypeAgent, "Agent"},
		{domain.NodeTypePolicy, "Policy"},
		{domain.NodeTypePlugin, "Plugin"},
		{domain.NodeTypeGateway, "Gateway"},
		{domain.NodeTypeEnvironment, "Environment"},
		{domain.NodeTypeVersion, "Version"},
	}

	for _, tc := range tests {
		t.Run(string(tc.nt), func(t *testing.T) {
			t.Parallel()
			got := nodeTypeToLabel(tc.nt)
			assert.Equal(t, tc.want, got)
		})
	}
}

// ---------------------------------------------------------------------------
// Cypher query building tests
// ---------------------------------------------------------------------------

func TestBuildGetNodeCypher(t *testing.T) {
	t.Parallel()

	nodeID := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	orgID := uuid.MustParse("11111111-2222-3333-4444-555555555555")

	cypher := buildGetNodeCypher("Route", nodeID, orgID)

	assert.Contains(t, cypher, "MATCH (n:Route {entity_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'})")
	assert.Contains(t, cypher, "n.org_id = '11111111-2222-3333-4444-555555555555'")
	assert.Contains(t, cypher, "RETURN n")
}

func TestBuildUpsertNodeCypher(t *testing.T) {
	t.Parallel()

	node := &domain.GraphNode{
		ID:    uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
		Type:  domain.NodeTypeRoute,
		OrgID: uuid.MustParse("11111111-2222-3333-4444-555555555555"),
		Name:  "my-route",
	}

	cypher := buildUpsertNodeCypher("Route", node)

	assert.Contains(t, cypher, "MERGE (n:Route {entity_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'})")
	assert.Contains(t, cypher, "n.name = 'my-route'")
	assert.Contains(t, cypher, "n.org_id = '11111111-2222-3333-4444-555555555555'")
}

func TestBuildUpsertEdgeCypher(t *testing.T) {
	t.Parallel()

	edge := &domain.GraphEdge{
		ID:         uuid.MustParse("eeeeeeee-ffff-0000-1111-222222222222"),
		SourceID:   uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
		TargetID:   uuid.MustParse("ffffffff-bbbb-cccc-dddd-eeeeeeeeeeee"),
		Type:       domain.EdgeTypeRoutesTo,
		OrgID:      uuid.MustParse("11111111-2222-3333-4444-555555555555"),
		Confidence: 0.95,
	}

	cypher := buildUpsertEdgeCypher(edge)

	assert.Contains(t, cypher, "MATCH (a {entity_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'})")
	assert.Contains(t, cypher, "(b {entity_id: 'ffffffff-bbbb-cccc-dddd-eeeeeeeeeeee'})")
	assert.Contains(t, cypher, "MERGE (a)-[e:routes_to]->(b)")
	assert.Contains(t, cypher, "e.confidence = 0.95")
	assert.Contains(t, cypher, "e.org_id = '11111111-2222-3333-4444-555555555555'")
}

func TestBuildDeleteNodeCypher(t *testing.T) {
	t.Parallel()

	nodeID := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	orgID := uuid.MustParse("11111111-2222-3333-4444-555555555555")

	cypher := buildDeleteNodeCypher("Route", nodeID, orgID)

	assert.Contains(t, cypher, "MATCH (n:Route {entity_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'})")
	assert.Contains(t, cypher, "n.org_id = '11111111-2222-3333-4444-555555555555'")
	assert.Contains(t, cypher, "DETACH DELETE n")
}

func TestBuildGetNeighborsCypher(t *testing.T) {
	t.Parallel()

	nodeID := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	orgID := uuid.MustParse("11111111-2222-3333-4444-555555555555")

	cypher := buildGetNeighborsCypher(nodeID, domain.EdgeTypeRoutesTo, orgID)

	assert.Contains(t, cypher, "{entity_id: 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'}")
	assert.Contains(t, cypher, "[:routes_to]")
	assert.Contains(t, cypher, "neighbor.org_id = '11111111-2222-3333-4444-555555555555'")
	assert.Contains(t, cypher, "RETURN neighbor")
}

// ---------------------------------------------------------------------------
// agtype parsing tests
// ---------------------------------------------------------------------------

func TestParseAgtypeNode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     string
		wantErr bool
		check   func(t *testing.T, n *domain.GraphNode)
	}{
		{
			name: "valid node",
			raw:  `{"id": 844424930131969, "label": "Route", "properties": {"entity_id": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "name": "my-route", "org_id": "11111111-2222-3333-4444-555555555555", "created_at": "2024-06-01T00:00:00Z", "updated_at": "2024-06-01T00:00:00Z"}}::vertex`,
			check: func(t *testing.T, n *domain.GraphNode) {
				t.Helper()
				assert.Equal(t, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", n.ID.String())
				assert.Equal(t, domain.NodeTypeRoute, n.Type)
				assert.Equal(t, "my-route", n.Name)
				assert.Equal(t, "11111111-2222-3333-4444-555555555555", n.OrgID.String())
			},
		},
		{
			name:    "malformed JSON",
			raw:     `not json at all`,
			wantErr: true,
		},
		{
			name:    "empty string",
			raw:     ``,
			wantErr: true,
		},
		{
			name:    "missing entity_id",
			raw:     `{"id": 1, "label": "Route", "properties": {"name": "test"}}::vertex`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			node, err := parseAgtypeNode(tc.raw)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tc.check(t, node)
		})
	}
}

func TestParseAgtypeEdge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     string
		wantErr bool
		check   func(t *testing.T, e *domain.GraphEdge)
	}{
		{
			name: "valid edge",
			raw:  `{"id": 1125899906842625, "label": "routes_to", "end_id": 844424930131970, "start_id": 844424930131969, "properties": {"edge_id": "eeeeeeee-ffff-0000-1111-222222222222", "confidence": 0.95, "org_id": "11111111-2222-3333-4444-555555555555", "source_id": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "target_id": "ffffffff-bbbb-cccc-dddd-eeeeeeeeeeee", "created_at": "2024-06-01T00:00:00Z", "updated_at": "2024-06-01T00:00:00Z"}}::edge`,
			check: func(t *testing.T, e *domain.GraphEdge) {
				t.Helper()
				assert.Equal(t, "eeeeeeee-ffff-0000-1111-222222222222", e.ID.String())
				assert.Equal(t, domain.EdgeTypeRoutesTo, e.Type)
				assert.InDelta(t, 0.95, e.Confidence, 0.001)
				assert.Equal(t, "11111111-2222-3333-4444-555555555555", e.OrgID.String())
			},
		},
		{
			name:    "malformed",
			raw:     `garbage`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			edge, err := parseAgtypeEdge(tc.raw)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tc.check(t, edge)
		})
	}
}

// ---------------------------------------------------------------------------
// Confidence validation test
// ---------------------------------------------------------------------------

func TestAGEStore_UpsertEdge_ConfidenceValidation(t *testing.T) {
	t.Parallel()

	store := NewAGEStore(nil) // nil pool; only testing validation, not DB calls

	// Test invalid confidence values are rejected before DB call.
	invalidCases := []struct {
		name       string
		confidence float64
	}{
		{"negative", -0.1},
		{"over 1.0", 1.1},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := config.ContextWithOrg(context.Background(), uuid.New())
			edge := &domain.GraphEdge{
				ID:         uuid.New(),
				SourceID:   uuid.New(),
				TargetID:   uuid.New(),
				Type:       domain.EdgeTypeRoutesTo,
				OrgID:      uuid.New(),
				Confidence: tc.confidence,
			}
			err := store.UpsertEdge(ctx, edge)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "confidence")
		})
	}

	// Test valid confidence values pass validation (tested via domain type).
	validCases := []float64{0.0, 0.5, 1.0}
	for _, c := range validCases {
		edge := &domain.GraphEdge{Confidence: c}
		assert.NoError(t, edge.ValidateConfidence(), "confidence %v should be valid", c)
	}
}

// ---------------------------------------------------------------------------
// Node type validation test
// ---------------------------------------------------------------------------

func TestAGEStore_UpsertNode_InvalidType(t *testing.T) {
	t.Parallel()

	store := NewAGEStore(nil)
	ctx := config.ContextWithOrg(context.Background(), uuid.New())

	node := &domain.GraphNode{
		ID:    uuid.New(),
		Type:  domain.NodeType("invalid_type"),
		OrgID: uuid.New(),
		Name:  "test",
	}

	err := store.UpsertNode(ctx, node)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid node type")
}

func TestAGEStore_GetNode_InvalidType(t *testing.T) {
	t.Parallel()

	store := NewAGEStore(nil)
	ctx := config.ContextWithOrg(context.Background(), uuid.New())

	_, err := store.GetNode(ctx, domain.NodeType("bad"), uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid node type")
}

// ---------------------------------------------------------------------------
// buildWrapSQL test
// ---------------------------------------------------------------------------

func TestBuildWrapSQL(t *testing.T) {
	t.Parallel()

	sql := buildWrapSQL("flexgateway_ontology", "MATCH (n) RETURN n", "(n agtype)")
	assert.Contains(t, sql, "LOAD 'age'")
	assert.Contains(t, sql, "ag_catalog")
	assert.Contains(t, sql, "cypher('flexgateway_ontology'")
	assert.Contains(t, sql, "MATCH (n) RETURN n")
	assert.Contains(t, sql, "(n agtype)")
}

// ---------------------------------------------------------------------------
// sanitizeName test
// ---------------------------------------------------------------------------

func TestSanitizeName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"my-route", "my-route"},
		{"route with spaces", "route with spaces"},
		{"it's a route", "its a route"},
		{"route\\path", "routepath"},
		{"normal_name-123", "normal_name-123"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := sanitizeName(tc.input)
			assert.Equal(t, tc.want, got)
		})
	}
}

// ---------------------------------------------------------------------------
// parseAgtypeNode with properties field
// ---------------------------------------------------------------------------

func TestParseAgtypeNode_WithProperties(t *testing.T) {
	t.Parallel()

	raw := `{"id": 1, "label": "Service", "properties": {"entity_id": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "name": "my-svc", "org_id": "11111111-2222-3333-4444-555555555555", "created_at": "2024-06-01T00:00:00Z", "updated_at": "2024-06-01T00:00:00Z", "custom_key": "custom_val"}}::vertex`

	node, err := parseAgtypeNode(raw)
	require.NoError(t, err)
	assert.Equal(t, domain.NodeTypeService, node.Type)
	assert.Equal(t, "my-svc", node.Name)

	// Properties should contain extra fields
	var props map[string]interface{}
	err = json.Unmarshal(node.Properties, &props)
	require.NoError(t, err)
	assert.Equal(t, "custom_val", props["custom_key"])
}

// ---------------------------------------------------------------------------
// Compile-time interface check (exercises var _ pattern)
// ---------------------------------------------------------------------------

func TestAGEStore_ImplementsGraphStore(t *testing.T) {
	t.Parallel()

	// This is a compile-time check in age_store.go.
	// This test just verifies we can construct the store.
	store := NewAGEStore(nil)
	assert.NotNil(t, store)
}

// ---------------------------------------------------------------------------
// Helper: generate a node for testing with defaults
// ---------------------------------------------------------------------------

func testNode(nt domain.NodeType, name string) *domain.GraphNode {
	return &domain.GraphNode{
		ID:        uuid.New(),
		Type:      nt,
		OrgID:     uuid.New(),
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
