---
phase: v04-01-ontology
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/domain/graph.go
  - internal/domain/graph_test.go
  - internal/ontology/store.go
  - internal/config/migrations/017_install_age_and_graph.up.sql
  - internal/config/migrations/017_install_age_and_graph.down.sql
autonomous: true
requirements: [ONT-1.1, ONT-1.4]

must_haves:
  truths:
    - "Graph domain types model all 13 node types and 9 edge types from the ontology"
    - "GraphStore interface abstracts graph operations with max 3 methods per interface"
    - "AGE extension installs and graph schema creates via migration"
  artifacts:
    - path: "internal/domain/graph.go"
      provides: "GraphNode, GraphEdge, NodeType/EdgeType enums, ImpactResult, DependencyResult"
      min_lines: 80
    - path: "internal/ontology/store.go"
      provides: "GraphStore interface definition"
      exports: ["GraphStore"]
    - path: "internal/config/migrations/017_install_age_and_graph.up.sql"
      provides: "AGE extension, graph creation, vertex/edge labels"
      contains: "CREATE EXTENSION"
  key_links:
    - from: "internal/ontology/store.go"
      to: "internal/domain/graph.go"
      via: "import domain types"
      pattern: "domain\\.Graph(Node|Edge)"
---

<objective>
Define the ontology domain model, GraphStore interface contract, and AGE database schema.

Purpose: Establish the foundation that all subsequent ontology plans build on -- domain types as the shared language, the interface as the abstraction boundary, and the migration as the persistent schema.
Output: Domain types in graph.go, GraphStore interface in ontology/store.go, AGE migration SQL.
</objective>

<execution_context>
@/Users/venkat/.claude/get-shit-done/workflows/execute-plan.md
@/Users/venkat/.claude/get-shit-done/templates/summary.md
</execution_context>

<context>
@.planning/PROJECT.md
@.planning/ROADMAP.md
@.planning/STATE.md
@.planning/phases/v04-01-ontology/01-CONTEXT.md
@internal/domain/config.go
@internal/domain/consumer.go
@internal/config/org_context.go
@internal/config/store.go

<interfaces>
<!-- Existing domain types the executor needs to understand -->

From internal/domain/config.go:
```go
type Relationship struct {
    ID             uuid.UUID       `json:"id"`
    OrganizationID uuid.UUID       `json:"organization_id"`
    SourceType     string          `json:"source_type"`
    SourceID       uuid.UUID       `json:"source_id"`
    Relationship   string          `json:"relationship"`
    TargetType     string          `json:"target_type"`
    TargetID       uuid.UUID       `json:"target_id"`
    Metadata       json.RawMessage `json:"metadata,omitempty"`
}
```

From internal/config/org_context.go:
```go
func ContextWithOrg(ctx context.Context, orgID uuid.UUID) context.Context
func OrgFromContext(ctx context.Context) (uuid.UUID, error)
func WithOrgTx(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID, fn func(tx pgx.Tx) error) error
```
</interfaces>

<age_sql_patterns>
<!-- CRITICAL: AGE uses cypher() within SELECT statements, NOT raw Cypher -->

-- Install AGE extension:
LOAD 'age';
SET search_path TO ag_catalog;
SELECT create_graph('graph_name');

-- Create vertex labels:
SELECT create_vlabel('graph_name', 'LabelName');

-- Create edge labels:
SELECT create_elabel('graph_name', 'EdgeLabel');

-- Create a node:
SELECT * FROM cypher('graph_name', $$
    CREATE (n:Route {id: 'uuid-here', name: 'my-route', org_id: 'org-uuid'})
$$) as (v agtype);

-- Create an edge:
SELECT * FROM cypher('graph_name', $$
    MATCH (a:Route {id: 'uuid-a'}), (b:Service {id: 'uuid-b'})
    CREATE (a)-[e:routes_to {confidence: 1.0}]->(b)
    RETURN e
$$) as (e agtype);

-- Multi-hop traversal:
SELECT * FROM cypher('graph_name', $$
    MATCH (start {id: 'uuid'})-[*1..3]->(affected)
    RETURN affected
$$) as (affected agtype);

-- Variable-length paths:
[*3] exactly 3 hops, [*1..3] 1-3 hops, [*] any length
</age_sql_patterns>
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Define graph domain types and GraphStore interface</name>
  <files>internal/domain/graph.go, internal/domain/graph_test.go, internal/ontology/store.go</files>
  <behavior>
    - NodeType constants cover all 13 types: API, Service, Route, Consumer, Team, Org, Model, Agent, Policy, Plugin, Gateway, Environment, Version
    - EdgeType constants cover all 9 types: owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to
    - GraphNode has fields: ID (uuid), Type (NodeType), OrgID (uuid), Name (string), Properties (json.RawMessage), CreatedAt, UpdatedAt
    - GraphEdge has fields: ID (uuid), SourceID (uuid), TargetID (uuid), Type (EdgeType), OrgID (uuid), Confidence (float64 0.0-1.0), Properties (json.RawMessage), CreatedAt, UpdatedAt
    - Confidence validation: 0.0 <= confidence <= 1.0
    - ImpactResult contains: AffectedNode (GraphNode), Path ([]GraphEdge), Depth (int)
    - DependencyResult contains: DependencyNode (GraphNode), Path ([]GraphEdge), Depth (int)
    - NodeType.String() and EdgeType.String() return lowercase snake_case
    - NodeType.Valid() and EdgeType.Valid() return true only for known types
  </behavior>
  <action>
Create `internal/domain/graph.go` with:

1. `NodeType` as a string type with constants for all 13 node types (NodeTypeAPI, NodeTypeService, NodeTypeRoute, NodeTypeConsumer, NodeTypeTeam, NodeTypeOrg, NodeTypeModel, NodeTypeAgent, NodeTypePolicy, NodeTypePlugin, NodeTypeGateway, NodeTypeEnvironment, NodeTypeVersion). Add `Valid()` method using a switch.

2. `EdgeType` as a string type with constants for all 9 edge types (EdgeTypeOwns, EdgeTypeSubscribesTo, EdgeTypeDependsOn, EdgeTypeRoutesTo, EdgeTypeAppliesTo, EdgeTypeConsumes, EdgeTypeAuthorizes, EdgeTypeBudgets, EdgeTypeDataFlowsTo). Add `Valid()` method.

3. `GraphNode` struct with ID (uuid.UUID), Type (NodeType), OrgID (uuid.UUID), Name (string), Properties (json.RawMessage), CreatedAt (time.Time), UpdatedAt (time.Time).

4. `GraphEdge` struct with ID (uuid.UUID), SourceID (uuid.UUID), TargetID (uuid.UUID), Type (EdgeType), OrgID (uuid.UUID), Confidence (float64), Properties (json.RawMessage), CreatedAt (time.Time), UpdatedAt (time.Time). Add `ValidateConfidence()` returning error if outside [0.0, 1.0].

5. `ImpactResult` struct: AffectedNode (GraphNode), Path ([]GraphEdge), Depth (int).

6. `DependencyResult` struct: DependencyNode (GraphNode), Path ([]GraphEdge), Depth (int).

Create `internal/domain/graph_test.go` with table-driven tests for Valid() methods and confidence validation.

Create `internal/ontology/store.go` with the `GraphStore` interface. Follow the project rule of max 1-3 methods per interface, use composition:

```go
// GraphReader queries the ontology graph.
type GraphReader interface {
    GetNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) (*domain.GraphNode, error)
    GetNeighbors(ctx context.Context, nodeID uuid.UUID, edgeType domain.EdgeType) ([]domain.GraphNode, error)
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
}

// GraphStore composes all graph operations. Consumers should depend on
// the narrowest sub-interface they need.
type GraphStore interface {
    GraphReader
    GraphWriter
    GraphAnalyzer
}
```
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go test ./internal/domain/ -run TestGraph -v -count=1 && go build ./internal/ontology/...</automated>
  </verify>
  <done>13 node types and 9 edge types defined with Valid() methods, GraphNode/GraphEdge/ImpactResult/DependencyResult structs exist, GraphStore composed from 3 sub-interfaces (GraphReader, GraphWriter, GraphAnalyzer), all tests pass, package compiles</done>
</task>

<task type="auto">
  <name>Task 2: Create AGE migration with graph schema</name>
  <files>internal/config/migrations/017_install_age_and_graph.up.sql, internal/config/migrations/017_install_age_and_graph.down.sql</files>
  <action>
Create migration `017_install_age_and_graph.up.sql`:

1. Install AGE extension:
```sql
CREATE EXTENSION IF NOT EXISTS age;
LOAD 'age';
SET search_path TO ag_catalog;
```

2. Create the ontology graph:
```sql
SELECT create_graph('flexgateway_ontology');
```

3. Create vertex labels for all 13 node types:
```sql
SELECT create_vlabel('flexgateway_ontology', 'API');
SELECT create_vlabel('flexgateway_ontology', 'Service');
SELECT create_vlabel('flexgateway_ontology', 'Route');
SELECT create_vlabel('flexgateway_ontology', 'Consumer');
SELECT create_vlabel('flexgateway_ontology', 'Team');
SELECT create_vlabel('flexgateway_ontology', 'Org');
SELECT create_vlabel('flexgateway_ontology', 'Model');
SELECT create_vlabel('flexgateway_ontology', 'Agent');
SELECT create_vlabel('flexgateway_ontology', 'Policy');
SELECT create_vlabel('flexgateway_ontology', 'Plugin');
SELECT create_vlabel('flexgateway_ontology', 'Gateway');
SELECT create_vlabel('flexgateway_ontology', 'Environment');
SELECT create_vlabel('flexgateway_ontology', 'Version');
```

4. Create edge labels for all 9 edge types:
```sql
SELECT create_elabel('flexgateway_ontology', 'owns');
SELECT create_elabel('flexgateway_ontology', 'subscribes_to');
SELECT create_elabel('flexgateway_ontology', 'depends_on');
SELECT create_elabel('flexgateway_ontology', 'routes_to');
SELECT create_elabel('flexgateway_ontology', 'applies_to');
SELECT create_elabel('flexgateway_ontology', 'consumes');
SELECT create_elabel('flexgateway_ontology', 'authorizes');
SELECT create_elabel('flexgateway_ontology', 'budgets');
SELECT create_elabel('flexgateway_ontology', 'data_flows_to');
```

5. Create property indexes on vertices for fast lookup by entity_id (the UUID from the relational tables) and org_id:
```sql
-- AGE stores vertex properties as agtype; create indexes on the underlying label tables
-- Each vertex label creates a table in the flexgateway_ontology schema
CREATE INDEX IF NOT EXISTS idx_api_entity_id ON flexgateway_ontology."API" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_api_org_id ON flexgateway_ontology."API" USING btree ((properties->>'org_id'));
-- Repeat for all 13 vertex labels
```

6. Create a materialized view refresh function (placeholder for top-5 query caching, 30s refresh per CONTEXT.md decision):
```sql
-- Materialized views will be added in Plan 03 once queries are implemented
```

Create `017_install_age_and_graph.down.sql`:
```sql
SELECT drop_graph('flexgateway_ontology', true);
DROP EXTENSION IF EXISTS age;
```

IMPORTANT: AGE requires `LOAD 'age'` and `SET search_path TO ag_catalog` before any AGE function calls. Include these at the top of the migration. The migration runner (golang-migrate) executes statements sequentially.
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && test -f internal/config/migrations/017_install_age_and_graph.up.sql && test -f internal/config/migrations/017_install_age_and_graph.down.sql && echo "Migration files exist"</automated>
  </verify>
  <done>Migration 017 creates AGE extension, flexgateway_ontology graph, 13 vertex labels, 9 edge labels, and property indexes. Down migration drops graph and extension cleanly.</done>
</task>

</tasks>

<verification>
- `go build ./internal/domain/... ./internal/ontology/...` compiles without errors
- `go test ./internal/domain/ -run TestGraph -v` passes all type validation tests
- Migration files 017 up/down exist with correct AGE SQL syntax
- GraphStore interface uses composition with max 3 methods per sub-interface
</verification>

<success_criteria>
- All 13 node types and 9 edge types defined as domain constants
- GraphNode, GraphEdge, ImpactResult, DependencyResult structs exist
- GraphStore composed from GraphReader (2 methods), GraphWriter (3 methods), GraphAnalyzer (2 methods)
- AGE migration installs extension, creates graph, creates all vertex and edge labels
- All Go code compiles and tests pass
</success_criteria>

<output>
After completion, create `.planning/phases/v04-01-ontology/v04-01-ontology-01-SUMMARY.md`
</output>
