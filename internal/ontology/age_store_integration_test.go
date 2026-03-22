//go:build integration

package ontology

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	testPool *pgxpool.Pool
	testDSN  string
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Start AGE-enabled Postgres container.
	// apache/age provides PG16 with AGE pre-installed.
	req := testcontainers.ContainerRequest{
		Image:        "apache/age:PG16-v1.5.0-rc0",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "flexgateway_test",
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(60 * time.Second),
	}

	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		panic("starting AGE container: " + err.Error())
	}

	defer func() {
		tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = pgContainer.Terminate(tctx)
	}()

	host, err := pgContainer.Host(ctx)
	if err != nil {
		panic("getting container host: " + err.Error())
	}
	port, err := pgContainer.MappedPort(ctx, "5432")
	if err != nil {
		panic("getting container port: " + err.Error())
	}

	dsn := "postgres://test:test@" + host + ":" + port.Port() + "/flexgateway_test?sslmode=disable"
	testDSN = dsn // captured for integration tests that need a dedicated LISTEN connection

	// Create pool and verify connectivity.
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic("parsing pool config: " + err.Error())
	}
	poolCfg.MinConns = 2
	poolCfg.MaxConns = 10
	// AGE requires simple protocol — multi-statement SQL (LOAD; SET; SELECT)
	// cannot be used with the extended/prepared statement protocol.
	poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	testPool, err = pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		panic("creating pool: " + err.Error())
	}
	defer testPool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := testPool.Ping(pingCtx); err != nil {
		panic("pinging database: " + err.Error())
	}

	// Apply AGE setup (equivalent to migration 017).
	setupSQL := `
		CREATE EXTENSION IF NOT EXISTS age;
		LOAD 'age';
		SET search_path TO ag_catalog, "$user", public;
		SELECT create_graph('flexgateway_ontology');
	`
	if _, err := testPool.Exec(ctx, setupSQL); err != nil {
		panic("setting up AGE graph: " + err.Error())
	}

	// Create vertex labels.
	labels := []string{"API", "Service", "Route", "Consumer", "Team", "Org", "Model", "Agent", "Policy", "Plugin", "Gateway", "Environment", "Version"}
	for _, l := range labels {
		sql := "SELECT create_vlabel('flexgateway_ontology', '" + l + "')"
		if _, err := testPool.Exec(ctx, sql); err != nil {
			panic("creating vlabel " + l + ": " + err.Error())
		}
	}

	// Create edge labels.
	edges := []string{"owns", "subscribes_to", "depends_on", "routes_to", "applies_to", "consumes", "authorizes", "budgets", "data_flows_to"}
	for _, e := range edges {
		sql := "SELECT create_elabel('flexgateway_ontology', '" + e + "')"
		if _, err := testPool.Exec(ctx, sql); err != nil {
			panic("creating elabel " + e + ": " + err.Error())
		}
	}

	os.Exit(m.Run())
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newTestStore() *AGEStore {
	return NewAGEStore(testPool)
}

func orgCtx(orgID uuid.UUID) context.Context {
	return config.ContextWithOrg(context.Background(), orgID)
}

// ---------------------------------------------------------------------------
// Integration tests
// ---------------------------------------------------------------------------

func TestAGEStore_UpsertAndGetNode(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	node := &domain.GraphNode{
		ID:    uuid.New(),
		Type:  domain.NodeTypeRoute,
		OrgID: orgID,
		Name:  "test-route",
	}

	err := store.UpsertNode(ctx, node)
	require.NoError(t, err)

	got, err := store.GetNode(ctx, domain.NodeTypeRoute, node.ID)
	require.NoError(t, err)
	assert.Equal(t, node.ID, got.ID)
	assert.Equal(t, domain.NodeTypeRoute, got.Type)
	assert.Equal(t, "test-route", got.Name)
	assert.Equal(t, orgID, got.OrgID)
}

func TestAGEStore_UpsertAndGetEdge(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	// Create two nodes.
	route := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: orgID, Name: "route-a"}
	svc := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "svc-b"}

	require.NoError(t, store.UpsertNode(ctx, route))
	require.NoError(t, store.UpsertNode(ctx, svc))

	// Create edge.
	edge := &domain.GraphEdge{
		ID:         uuid.New(),
		SourceID:   route.ID,
		TargetID:   svc.ID,
		Type:       domain.EdgeTypeRoutesTo,
		OrgID:      orgID,
		Confidence: 0.95,
	}
	require.NoError(t, store.UpsertEdge(ctx, edge))

	// Verify via GetNeighbors.
	neighbors, err := store.GetNeighbors(ctx, route.ID, domain.EdgeTypeRoutesTo)
	require.NoError(t, err)
	require.Len(t, neighbors, 1)
	assert.Equal(t, svc.ID, neighbors[0].ID)
}

func TestAGEStore_GetNeighbors(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	// Create chain: A -> B -> C
	a := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: orgID, Name: "a"}
	b := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "b"}
	c := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "c"}

	require.NoError(t, store.UpsertNode(ctx, a))
	require.NoError(t, store.UpsertNode(ctx, b))
	require.NoError(t, store.UpsertNode(ctx, c))

	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: a.ID, TargetID: b.ID,
		Type: domain.EdgeTypeRoutesTo, OrgID: orgID, Confidence: 1.0,
	}))
	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: b.ID, TargetID: c.ID,
		Type: domain.EdgeTypeRoutesTo, OrgID: orgID, Confidence: 1.0,
	}))

	// Neighbors of A should be B (only direct neighbors).
	neighbors, err := store.GetNeighbors(ctx, a.ID, domain.EdgeTypeRoutesTo)
	require.NoError(t, err)
	require.Len(t, neighbors, 1)
	assert.Equal(t, b.ID, neighbors[0].ID)

	// Neighbors of B should be C.
	neighbors, err = store.GetNeighbors(ctx, b.ID, domain.EdgeTypeRoutesTo)
	require.NoError(t, err)
	require.Len(t, neighbors, 1)
	assert.Equal(t, c.ID, neighbors[0].ID)
}

func TestAGEStore_DeleteNode(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	node := &domain.GraphNode{
		ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "to-delete",
	}
	require.NoError(t, store.UpsertNode(ctx, node))

	// Verify it exists.
	got, err := store.GetNode(ctx, domain.NodeTypeService, node.ID)
	require.NoError(t, err)
	assert.Equal(t, node.ID, got.ID)

	// Delete it.
	require.NoError(t, store.DeleteNode(ctx, domain.NodeTypeService, node.ID))

	// Verify it's gone.
	_, err = store.GetNode(ctx, domain.NodeTypeService, node.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestAGEStore_ImpactAnalysis(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	// Create chain: Route -> Service -> Consumer
	route := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: orgID, Name: "impact-route"}
	svc := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "impact-svc"}
	backend := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeConsumer, OrgID: orgID, Name: "impact-backend"}

	require.NoError(t, store.UpsertNode(ctx, route))
	require.NoError(t, store.UpsertNode(ctx, svc))
	require.NoError(t, store.UpsertNode(ctx, backend))

	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: route.ID, TargetID: svc.ID,
		Type: domain.EdgeTypeRoutesTo, OrgID: orgID, Confidence: 0.9,
	}))
	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: svc.ID, TargetID: backend.ID,
		Type: domain.EdgeTypeDependsOn, OrgID: orgID, Confidence: 0.8,
	}))

	// Impact analysis from Route with depth 3.
	results, err := store.ImpactAnalysis(ctx, route.ID, 3, 0.5)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(results), 2, "should find at least Service and Consumer")

	// Verify Service is at depth 1, Consumer at depth 2.
	foundSvc := false
	foundBackend := false
	for _, r := range results {
		if r.AffectedNode.ID == svc.ID {
			foundSvc = true
			assert.Equal(t, 1, r.Depth)
		}
		if r.AffectedNode.ID == backend.ID {
			foundBackend = true
			assert.Equal(t, 2, r.Depth)
		}
	}
	assert.True(t, foundSvc, "Service should be in impact results")
	assert.True(t, foundBackend, "Consumer should be in impact results")
}

func TestAGEStore_ImpactAnalysis_ConfidenceFilter(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	// Create: A -[0.8]-> B -[0.3]-> C
	a := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: orgID, Name: "conf-a"}
	b := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "conf-b"}
	c := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "conf-c"}

	require.NoError(t, store.UpsertNode(ctx, a))
	require.NoError(t, store.UpsertNode(ctx, b))
	require.NoError(t, store.UpsertNode(ctx, c))

	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: a.ID, TargetID: b.ID,
		Type: domain.EdgeTypeRoutesTo, OrgID: orgID, Confidence: 0.8,
	}))
	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: b.ID, TargetID: c.ID,
		Type: domain.EdgeTypeRoutesTo, OrgID: orgID, Confidence: 0.3,
	}))

	// With minConfidence=0.5, only B should be reachable (the path to C has a 0.3 edge).
	results, err := store.ImpactAnalysis(ctx, a.ID, 3, 0.5)
	require.NoError(t, err)

	// B should appear but C should not (ALL edges in path must pass confidence check).
	foundB := false
	foundC := false
	for _, r := range results {
		if r.AffectedNode.ID == b.ID {
			foundB = true
		}
		if r.AffectedNode.ID == c.ID {
			foundC = true
		}
	}
	assert.True(t, foundB, "B should be reachable (edge confidence 0.8 >= 0.5)")
	assert.False(t, foundC, "C should NOT be reachable (path contains edge with confidence 0.3)")
}

func TestAGEStore_DependencyGraph(t *testing.T) {
	store := newTestStore()
	orgID := uuid.New()
	ctx := orgCtx(orgID)

	// Create chain: Consumer -> Route -> Service (all edges point forward).
	// Dependencies of Service = Route and Consumer.
	consumer := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeConsumer, OrgID: orgID, Name: "dep-consumer"}
	route := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: orgID, Name: "dep-route"}
	svc := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeService, OrgID: orgID, Name: "dep-svc"}

	require.NoError(t, store.UpsertNode(ctx, consumer))
	require.NoError(t, store.UpsertNode(ctx, route))
	require.NoError(t, store.UpsertNode(ctx, svc))

	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: consumer.ID, TargetID: route.ID,
		Type: domain.EdgeTypeDependsOn, OrgID: orgID, Confidence: 1.0,
	}))
	require.NoError(t, store.UpsertEdge(ctx, &domain.GraphEdge{
		ID: uuid.New(), SourceID: route.ID, TargetID: svc.ID,
		Type: domain.EdgeTypeDependsOn, OrgID: orgID, Confidence: 1.0,
	}))

	// Dependency graph of Service (upstream traversal).
	results, err := store.DependencyGraph(ctx, svc.ID, 3)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(results), 2)

	foundRoute := false
	foundConsumer := false
	for _, r := range results {
		if r.DependencyNode.ID == route.ID {
			foundRoute = true
			assert.Equal(t, 1, r.Depth)
		}
		if r.DependencyNode.ID == consumer.ID {
			foundConsumer = true
			assert.Equal(t, 2, r.Depth)
		}
	}
	assert.True(t, foundRoute, "Route should be a dependency of Service")
	assert.True(t, foundConsumer, "Consumer should be a dependency of Service")
}

func TestAGEStore_OrgIsolation(t *testing.T) {
	store := newTestStore()

	org1 := uuid.New()
	org2 := uuid.New()

	ctx1 := orgCtx(org1)
	ctx2 := orgCtx(org2)

	// Create same-named nodes in different orgs.
	node1 := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: org1, Name: "shared-name"}
	node2 := &domain.GraphNode{ID: uuid.New(), Type: domain.NodeTypeRoute, OrgID: org2, Name: "shared-name"}

	require.NoError(t, store.UpsertNode(ctx1, node1))
	require.NoError(t, store.UpsertNode(ctx2, node2))

	// Org1 should see only its node.
	got1, err := store.GetNode(ctx1, domain.NodeTypeRoute, node1.ID)
	require.NoError(t, err)
	assert.Equal(t, org1, got1.OrgID)

	// Org2 should see only its node.
	got2, err := store.GetNode(ctx2, domain.NodeTypeRoute, node2.ID)
	require.NoError(t, err)
	assert.Equal(t, org2, got2.OrgID)

	// Org1 should NOT see org2's node.
	_, err = store.GetNode(ctx1, domain.NodeTypeRoute, node2.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Org2 should NOT see org1's node.
	_, err = store.GetNode(ctx2, domain.NodeTypeRoute, node1.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
