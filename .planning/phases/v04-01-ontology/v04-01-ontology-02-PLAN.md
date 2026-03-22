---
phase: v04-01-ontology
plan: 02
type: execute
wave: 2
depends_on: [v04-01-ontology-01]
files_modified:
  - internal/ontology/age_store.go
  - internal/ontology/age_store_test.go
  - internal/ontology/age_store_integration_test.go
autonomous: true
requirements: [ONT-1.4, ONT-1.5, ONT-1.6]

must_haves:
  truths:
    - "Nodes can be created, read, and deleted via AGE cypher queries"
    - "Edges with confidence scores can be created and queried"
    - "Impact analysis returns all downstream nodes within N hops filtered by min confidence"
    - "Dependency graph returns all upstream nodes within N hops"
    - "All queries are org-scoped (org_id property on every node/edge)"
  artifacts:
    - path: "internal/ontology/age_store.go"
      provides: "AGEStore implementing GraphStore interface"
      exports: ["AGEStore", "NewAGEStore"]
      min_lines: 200
    - path: "internal/ontology/age_store_test.go"
      provides: "Unit tests for AGE query building"
      min_lines: 100
    - path: "internal/ontology/age_store_integration_test.go"
      provides: "Integration tests against real AGE instance"
      min_lines: 150
  key_links:
    - from: "internal/ontology/age_store.go"
      to: "internal/ontology/store.go"
      via: "implements GraphStore interface"
      pattern: "var _ GraphStore = .*AGEStore"
    - from: "internal/ontology/age_store.go"
      to: "internal/domain/graph.go"
      via: "uses domain types"
      pattern: "domain\\.Graph(Node|Edge)"
    - from: "internal/ontology/age_store.go"
      to: "pgxpool.Pool"
      via: "database connection"
      pattern: "pgxpool\\.Pool"
---

<objective>
Implement the AGEStore -- the AGE-backed implementation of the GraphStore interface, including impact analysis and dependency graph traversal queries.

Purpose: This is the core graph engine. All ontology reads and writes flow through AGEStore. The impact analysis and dependency queries are the primary value of the ontology -- they answer "what breaks if I change X?" and "what does X depend on?"
Output: AGEStore with full CRUD + traversal queries, unit tests for query building, integration tests against real AGE.
</objective>

<execution_context>
@/Users/venkat/.claude/get-shit-done/workflows/execute-plan.md
@/Users/venkat/.claude/get-shit-done/templates/summary.md
</execution_context>

<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/phases/v04-01-ontology/01-CONTEXT.md
@.planning/phases/v04-01-ontology/v04-01-ontology-01-SUMMARY.md
@internal/config/org_context.go
@internal/config/store.go
@internal/testutil/postgres.go

<interfaces>
<!-- From Plan 01 output -- the contracts this plan implements -->

From internal/ontology/store.go:
```go
type GraphReader interface {
    GetNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error)
    GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error)
}

type GraphWriter interface {
    UpsertNode(ctx context.Context, node *domain.GraphNode) error
    UpsertEdge(ctx context.Context, edge *domain.GraphEdge) error
    DeleteNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) error
}

type GraphAnalyzer interface {
    ImpactAnalysis(ctx context.Context, nodeID uuid.UUID, maxDepth int, minConfidence float64) ([]domain.ImpactResult, error)
    DependencyGraph(ctx context.Context, nodeID uuid.UUID, maxDepth int) ([]domain.DependencyResult, error)
}

type GraphStore interface {
    GraphReader
    GraphWriter
    GraphAnalyzer
}
```

From internal/domain/graph.go:
```go
type GraphNode struct {
    ID         uuid.UUID
    Type       NodeType
    OrgID      uuid.UUID
    Name       string
    Properties json.RawMessage
    CreatedAt  time.Time
    UpdatedAt  time.Time
}

type GraphEdge struct {
    ID         uuid.UUID
    SourceID   uuid.UUID
    TargetID   uuid.UUID
    Type       EdgeType
    OrgID      uuid.UUID
    Confidence float64
    Properties json.RawMessage
    CreatedAt  time.Time
    UpdatedAt  time.Time
}
```
</interfaces>

<age_sql_patterns>
<!-- CRITICAL: All AGE queries use SELECT * FROM cypher() wrapper -->

-- LOAD and search_path must be set per session/connection:
LOAD 'age';
SET search_path TO ag_catalog, "$user", public;

-- Upsert a node (MERGE = create-or-match):
SELECT * FROM cypher('flexgateway_ontology', $$
    MERGE (n:Route {entity_id: 'uuid-here'})
    SET n.name = 'my-route', n.org_id = 'org-uuid', n.updated_at = '2024-01-01T00:00:00Z'
    RETURN n
$$) as (v agtype);

-- Upsert an edge:
SELECT * FROM cypher('flexgateway_ontology', $$
    MATCH (a {entity_id: 'source-uuid'}), (b {entity_id: 'target-uuid'})
    MERGE (a)-[e:routes_to]->(b)
    SET e.confidence = 1.0, e.org_id = 'org-uuid'
    RETURN e
$$) as (e agtype);

-- Impact analysis (downstream traversal, outgoing edges):
SELECT * FROM cypher('flexgateway_ontology', $$
    MATCH p = (start {entity_id: 'uuid'})-[*1..3]->(affected)
    WHERE ALL(e IN relationships(p) WHERE e.confidence >= 0.5)
    RETURN affected, relationships(p) as path, length(p) as depth
$$) as (affected agtype, path agtype, depth agtype);

-- Dependency graph (upstream traversal, incoming edges):
SELECT * FROM cypher('flexgateway_ontology', $$
    MATCH p = (start {entity_id: 'uuid'})<-[*1..3]-(dependency)
    WHERE dependency.org_id = 'org-uuid'
    RETURN dependency, relationships(p) as path, length(p) as depth
$$) as (dependency agtype, path agtype, depth agtype);

-- Delete a node and its edges:
SELECT * FROM cypher('flexgateway_ontology', $$
    MATCH (n:Route {entity_id: 'uuid'})
    DETACH DELETE n
$$) as (v agtype);

-- NOTE: agtype results need parsing. Use ag_catalog agtype functions or
-- cast to text and parse JSON. pgx returns agtype as text.
</age_sql_patterns>
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Implement AGEStore CRUD operations</name>
  <files>internal/ontology/age_store.go, internal/ontology/age_store_test.go</files>
  <behavior>
    - NewAGEStore(pool *pgxpool.Pool) creates a store with the graph name "flexgateway_ontology"
    - UpsertNode creates or updates a vertex with correct label and properties
    - UpsertEdge creates or updates an edge between two nodes with confidence score
    - GetNode returns a node by type and entity_id, or domain.ErrNotFound
    - GetNeighbors returns nodes connected by a specific edge type
    - DeleteNode removes a node and all its edges (DETACH DELETE)
    - All operations include org_id in cypher queries for tenant isolation
    - Compile-time interface check: var _ GraphStore = (*AGEStore)(nil)
  </behavior>
  <action>
Create `internal/ontology/age_store.go`:

1. `AGEStore` struct holding `*pgxpool.Pool` and `graphName string` (default "flexgateway_ontology").

2. Helper `execCypher(ctx, pool, graphName, cypherQuery string) (pgx.Rows, error)` that wraps the AGE boilerplate:
   - Sets `search_path` to `ag_catalog, "$user", public`
   - Loads AGE extension
   - Executes `SELECT * FROM cypher($1, $2) as (result agtype)`
   - IMPORTANT: AGE's cypher() function takes the graph name and cypher query as string literals in the SQL, NOT as parameterized values. Build the SQL string with the graph name and cypher query embedded. The cypher query itself uses property matching (not SQL parameters) for values. This is safe because we control the graph name and build cypher from validated domain types (UUIDs, enum strings).

3. Implement all GraphReader methods:
   - `GetNode`: MATCH (n:Label {entity_id: 'uuid'}) WHERE n.org_id = 'org-uuid' RETURN n
   - `GetNeighbors`: MATCH (n {entity_id: 'uuid'})-[:edge_type]->(neighbor) WHERE neighbor.org_id = 'org-uuid' RETURN neighbor

4. Implement all GraphWriter methods:
   - `UpsertNode`: MERGE (n:Label {entity_id: 'uuid'}) SET n.name = ..., n.org_id = ...
   - `UpsertEdge`: MATCH source and target by entity_id, MERGE edge, SET confidence
   - `DeleteNode`: MATCH (n:Label {entity_id: 'uuid'}) DETACH DELETE n

5. Add compile-time check: `var _ GraphStore = (*AGEStore)(nil)`

6. Parse AGE `agtype` results: AGE returns results as agtype which pgx reads as string/text. Parse the JSON-like agtype string to extract node/edge properties. Create a helper `parseAgtypeNode(raw string) (*domain.GraphNode, error)` and `parseAgtypeEdge(raw string) (*domain.GraphEdge, error)`.

Create `internal/ontology/age_store_test.go` with unit tests for:
- Cypher query string building (verify correct labels, properties, org_id filtering)
- agtype parsing (valid node JSON, valid edge JSON, malformed input)
- Confidence validation on UpsertEdge

Note: Do NOT use fmt.Sprintf for SQL injection-prone patterns. The cypher query strings are built from validated domain types (NodeType.Valid(), EdgeType.Valid(), uuid.UUID.String()). Add explicit validation at the top of each method.
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go test ./internal/ontology/ -run TestAGEStore -v -count=1 -short</automated>
  </verify>
  <done>AGEStore implements all 7 GraphStore methods, compile-time interface check passes, unit tests pass for query building and agtype parsing, all code compiles</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Implement impact analysis and dependency graph queries</name>
  <files>internal/ontology/age_store.go, internal/ontology/age_store_test.go</files>
  <behavior>
    - ImpactAnalysis(nodeID, maxDepth=3, minConfidence=0.5) returns downstream affected nodes
    - ImpactAnalysis follows outgoing edges only (start)-[*1..N]->(affected)
    - ImpactAnalysis filters edges by confidence >= minConfidence
    - ImpactAnalysis filters by org_id from context
    - ImpactAnalysis returns results ordered by depth (closest first)
    - DependencyGraph(nodeID, maxDepth=3) returns upstream dependency nodes
    - DependencyGraph follows incoming edges only (start)<-[*1..N]-(dependency)
    - DependencyGraph filters by org_id from context
    - DependencyGraph returns results ordered by depth
    - Both return empty slice (not nil) when no results found
    - Both respect maxDepth parameter (1..10, default 3 if out of range)
  </behavior>
  <action>
Add to `internal/ontology/age_store.go`:

1. `ImpactAnalysis` method:
   - Extract org_id from context via config.OrgFromContext
   - Validate maxDepth (clamp to 1..10)
   - Build cypher query:
     ```
     MATCH p = (start {entity_id: 'UUID'})-[*1..DEPTH]->(affected)
     WHERE start.org_id = 'ORG_ID'
       AND affected.org_id = 'ORG_ID'
       AND ALL(e IN relationships(p) WHERE e.confidence >= MIN_CONF)
     RETURN DISTINCT affected, relationships(p) as edges, length(p) as depth
     ORDER BY length(p)
     ```
   - Parse agtype results into []domain.ImpactResult
   - Return empty slice if no rows

2. `DependencyGraph` method:
   - Extract org_id from context
   - Validate maxDepth (clamp to 1..10)
   - Build cypher query (reverse direction):
     ```
     MATCH p = (start {entity_id: 'UUID'})<-[*1..DEPTH]-(dependency)
     WHERE start.org_id = 'ORG_ID'
       AND dependency.org_id = 'ORG_ID'
     RETURN DISTINCT dependency, relationships(p) as edges, length(p) as depth
     ORDER BY length(p)
     ```
   - Parse agtype results into []domain.DependencyResult
   - Return empty slice if no rows

3. Add helper `clampDepth(d int) int` that returns d clamped to [1, 10].

Add to `internal/ontology/age_store_test.go`:
- Test cypher query generation for impact analysis with various depths and confidence thresholds
- Test cypher query generation for dependency graph
- Test clampDepth edge cases (0, -1, 11, 3)
- Test result parsing for multi-hop paths
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go test ./internal/ontology/ -run "TestImpact|TestDependency|TestClamp" -v -count=1 -short</automated>
  </verify>
  <done>ImpactAnalysis traverses outgoing edges with confidence filtering, DependencyGraph traverses incoming edges, both respect maxDepth and org scoping, results ordered by depth, unit tests pass for query building and parsing</done>
</task>

<task type="auto">
  <name>Task 3: Integration tests for AGEStore against real AGE</name>
  <files>internal/ontology/age_store_integration_test.go</files>
  <action>
Create `internal/ontology/age_store_integration_test.go` with build tag `//go:build integration`.

Use the testcontainers pattern from `internal/testutil/postgres.go` but with an AGE-enabled Postgres image. Use `apache/age:PG16-v1.5.0-rc0` (or latest stable PG16 AGE image) instead of `postgres:16-alpine`.

TestMain setup:
1. Start AGE-enabled Postgres testcontainer
2. Run migrations (including 017 which installs AGE)
3. Create connection pool
4. Store pool in package-level var for test functions

Integration tests (table-driven where appropriate):

1. `TestAGEStore_UpsertAndGetNode` -- create a Route node, verify GetNode returns it with correct properties
2. `TestAGEStore_UpsertAndGetEdge` -- create two nodes and an edge, verify edge exists with correct confidence
3. `TestAGEStore_GetNeighbors` -- create a graph A->B->C, verify neighbors of A returns B
4. `TestAGEStore_DeleteNode` -- create node, delete it, verify GetNode returns ErrNotFound
5. `TestAGEStore_ImpactAnalysis` -- create chain: Route->Service->Backend, query impact from Route with depth 3, verify Service and Backend returned at depths 1 and 2
6. `TestAGEStore_ImpactAnalysis_ConfidenceFilter` -- create edges with confidence 0.3 and 0.8, filter at 0.5, verify only high-confidence path returned
7. `TestAGEStore_DependencyGraph` -- create chain: Consumer->Route->Service, query dependencies of Service, verify Route and Consumer returned
8. `TestAGEStore_OrgIsolation` -- create nodes in two different orgs, verify queries only return same-org results

Each test uses a unique org_id (uuid.New()) for isolation. Use `t.Parallel()` where safe.

IMPORTANT: The testcontainer must use an AGE image, NOT plain postgres. If apache/age images are not available on Docker Hub, use `sorrell/agensgraph` or build instructions. Check image availability first.
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go build ./internal/ontology/...</automated>
  </verify>
  <done>Integration test file compiles, covers CRUD + impact analysis + dependency graph + org isolation, uses AGE-enabled testcontainer, 8 test cases covering all GraphStore interface methods</done>
</task>

</tasks>

<verification>
- `go build ./internal/ontology/...` compiles
- `go test ./internal/ontology/ -short -v` passes unit tests
- `go test ./internal/ontology/ -tags=integration -v` passes against real AGE (when AGE container available)
- Compile-time check: `var _ GraphStore = (*AGEStore)(nil)` in age_store.go
</verification>

<success_criteria>
- AGEStore implements all 7 GraphStore methods using AGE cypher() SQL wrapper
- ImpactAnalysis performs downstream traversal with confidence filtering
- DependencyGraph performs upstream traversal
- Both queries support configurable depth (1-10) and org scoping
- Unit tests cover query building and result parsing
- Integration tests cover full round-trip against real AGE instance
- Target: <250ms for 3-hop queries (verified in integration tests with timing assertions)
</success_criteria>

<output>
After completion, create `.planning/phases/v04-01-ontology/v04-01-ontology-02-SUMMARY.md`
</output>
