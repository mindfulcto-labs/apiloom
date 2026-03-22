---
phase: v04-01-ontology
plan: 03
type: execute
wave: 3
depends_on: [v04-01-ontology-02]
files_modified:
  - internal/ontology/populator.go
  - internal/ontology/populator_test.go
  - internal/ontology/config_sync.go
  - internal/ontology/config_sync_test.go
  - internal/config/migrations/018_graph_notify_trigger.up.sql
  - internal/config/migrations/018_graph_notify_trigger.down.sql
autonomous: true
requirements: [ONT-1.2, ONT-1.3]

must_haves:
  truths:
    - "Existing relationship observations are batch-imported into the graph on a 1-minute cadence"
    - "Config changes (route/backend/consumer CRUD) synchronously create graph nodes and edges"
    - "Traffic-inferred edges get confidence 0.5-0.9 based on observation frequency"
    - "Config-declared edges get confidence 1.0"
  artifacts:
    - path: "internal/ontology/populator.go"
      provides: "TrafficPopulator that batch-reads relationships table and upserts graph nodes/edges"
      exports: ["TrafficPopulator", "NewTrafficPopulator"]
      min_lines: 100
    - path: "internal/ontology/config_sync.go"
      provides: "ConfigSync that listens for config_changes NOTIFY and updates graph"
      exports: ["ConfigSync", "NewConfigSync"]
      min_lines: 80
    - path: "internal/config/migrations/018_graph_notify_trigger.up.sql"
      provides: "NOTIFY trigger on relationships table for graph sync"
      contains: "pg_notify"
  key_links:
    - from: "internal/ontology/populator.go"
      to: "internal/ontology/store.go"
      via: "uses GraphWriter interface"
      pattern: "GraphWriter"
    - from: "internal/ontology/config_sync.go"
      to: "internal/ontology/store.go"
      via: "uses GraphWriter interface"
      pattern: "GraphWriter"
    - from: "internal/ontology/config_sync.go"
      to: "pg_notify"
      via: "LISTEN/NOTIFY on dedicated connection"
      pattern: "pgx\\.Connect|LISTEN"
---

<objective>
Implement the two graph population mechanisms: batch import from traffic observations (1-min cadence) and synchronous config-change sync via LISTEN/NOTIFY.

Purpose: The graph is only valuable when populated. Traffic observations captured since v0.2.0 sit in the relationships table. Config changes (routes, backends, consumers) must reflect in the graph immediately. These two mechanisms keep the graph current.
Output: TrafficPopulator (batch, 1-min ticker), ConfigSync (LISTEN/NOTIFY event-driven), NOTIFY trigger migration.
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
@.planning/phases/v04-01-ontology/v04-01-ontology-02-SUMMARY.md
@internal/config/watcher.go
@internal/config/store.go
@internal/config/org_context.go
@internal/domain/config.go

<interfaces>
<!-- From Plan 01/02 -- the contracts this plan uses -->

From internal/ontology/store.go:
```go
type GraphWriter interface {
    UpsertNode(ctx context.Context, node *domain.GraphNode) error
    UpsertEdge(ctx context.Context, edge *domain.GraphEdge) error
    DeleteNode(ctx context.Context, nodeType domain.NodeType, nodeID uuid.UUID) error
}
```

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

From internal/config/watcher.go (pattern to follow for LISTEN/NOTIFY):
```go
// Watcher listens for Postgres NOTIFY events on a dedicated connection
// Uses dedicated pgx.Conn (NOT pool connection) to avoid deadlock
// Debounces notifications with configurable interval
```
</interfaces>
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Implement TrafficPopulator for batch graph population</name>
  <files>internal/ontology/populator.go, internal/ontology/populator_test.go</files>
  <behavior>
    - TrafficPopulator.Run(ctx) starts a ticker at configurable interval (default 1 min)
    - Each tick queries relationships table for rows updated since last sync
    - Each relationship row is converted to GraphNode pair + GraphEdge
    - Traffic-inferred edges get confidence based on observation count: 1-5 observations = 0.5, 6-20 = 0.7, 21+ = 0.9
    - Batch upserts nodes and edges via GraphWriter
    - Tracks last-synced timestamp to avoid re-processing
    - Logs count of synced relationships per tick
    - Graceful shutdown via context cancellation
    - Run uses errgroup, not bare goroutines
  </behavior>
  <action>
Create `internal/ontology/populator.go`:

1. `TrafficPopulator` struct with fields:
   - `writer GraphWriter` (depends on narrow interface, not full GraphStore)
   - `pool *pgxpool.Pool` (to query relationships table)
   - `interval time.Duration` (default 1 minute)
   - `lastSync time.Time` (tracks watermark)
   - `logger *slog.Logger`

2. `NewTrafficPopulator(writer GraphWriter, pool *pgxpool.Pool, opts ...PopulatorOption) *TrafficPopulator`
   - `WithPopulatorInterval(d time.Duration)` option
   - `WithPopulatorLogger(l *slog.Logger)` option

3. `Run(ctx context.Context) error` method:
   - Uses `time.NewTicker(p.interval)`
   - On each tick, calls `p.syncBatch(ctx)`
   - Returns nil on context cancellation
   - Uses errgroup pattern (no bare goroutines per project rules)

4. `syncBatch(ctx context.Context) error` private method:
   - Queries: `SELECT id, organization_id, source_type, source_id, relationship, target_type, target_id, metadata FROM relationships WHERE updated_at > $1 ORDER BY updated_at` (parameterized, not fmt.Sprintf)
   - For each relationship row:
     a. Convert source_type/source_id to GraphNode (UpsertNode)
     b. Convert target_type/target_id to GraphNode (UpsertNode)
     c. Convert relationship to GraphEdge with confidence from metadata observation_count
     d. Call writer.UpsertEdge
   - Update lastSync to max(updated_at) from batch
   - Log summary: "synced N relationships" at info level

5. `confidenceFromCount(count int) float64` helper:
   - 1-5: 0.5, 6-20: 0.7, 21+: 0.9
   - 0 or negative: 0.5 (minimum floor)

Create `internal/ontology/populator_test.go`:
- Test confidenceFromCount with table-driven cases
- Test relationship-to-graph conversion logic
- Test that syncBatch respects lastSync watermark (mock GraphWriter, verify only new rows processed)
- Use mock GraphWriter (simple struct implementing the interface, recording calls)

Note: The relationships table may not have an updated_at column yet. If the existing migration (001) doesn't include it, the syncBatch query should use `id > last_seen_id` as watermark instead. Check the schema and adapt accordingly.
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go test ./internal/ontology/ -run "TestPopulator|TestConfidence" -v -count=1 -short</automated>
  </verify>
  <done>TrafficPopulator runs on 1-min cadence, reads relationships table since last watermark, converts to graph nodes/edges with confidence scoring, uses GraphWriter interface, unit tests pass for confidence calculation and conversion logic</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Implement ConfigSync for real-time graph population from config changes</name>
  <files>internal/ontology/config_sync.go, internal/ontology/config_sync_test.go, internal/config/migrations/018_graph_notify_trigger.up.sql, internal/config/migrations/018_graph_notify_trigger.down.sql</files>
  <behavior>
    - ConfigSync listens on a DEDICATED pgx.Conn (NOT pool) for config_changes channel
    - On route INSERT: creates Route node + edges to backends from route config
    - On route UPDATE: updates Route node properties
    - On route DELETE: deletes Route node (DETACH DELETE removes edges)
    - On backend INSERT/UPDATE/DELETE: same pattern for Service/Backend nodes
    - On consumer INSERT/UPDATE/DELETE: same pattern for Consumer nodes
    - Config-declared edges always get confidence = 1.0
    - Debounces notifications (100ms default, matching existing watcher pattern)
    - Graceful shutdown via context cancellation
    - Reconnects on connection loss with exponential backoff
  </behavior>
  <action>
Create migration `018_graph_notify_trigger.up.sql`:
```sql
-- Add NOTIFY trigger on relationships table for graph sync.
-- Reuses the existing notify_config_change() function from migration 001.
CREATE TRIGGER trg_relationships_notify
    AFTER INSERT OR UPDATE OR DELETE ON relationships
    FOR EACH ROW
    EXECUTE FUNCTION notify_config_change();
```

Create `018_graph_notify_trigger.down.sql`:
```sql
DROP TRIGGER IF EXISTS trg_relationships_notify ON relationships;
```

Create `internal/ontology/config_sync.go`:

1. `ConfigSync` struct with fields:
   - `writer GraphWriter`
   - `connString string` (for dedicated connection, per project rules -- NOT pool)
   - `pool *pgxpool.Pool` (to read full entity on change)
   - `logger *slog.Logger`
   - `debounceInterval time.Duration` (default 100ms, matches existing watcher)

2. `NewConfigSync(writer GraphWriter, connString string, pool *pgxpool.Pool, opts ...ConfigSyncOption) *ConfigSync`

3. `Run(ctx context.Context) error`:
   - Creates dedicated `pgx.Connect(ctx, connString)` -- NOT from pool (deadlock risk, see CLAUDE.md)
   - `conn.Exec(ctx, "LISTEN config_changes")`
   - Loop: `conn.WaitForNotification(ctx)` -> parse payload -> debounce -> handle
   - On connection error: exponential backoff reconnect (crypto/rand for jitter, not math/rand per project rules)
   - On context cancellation: close conn, return nil

4. `handleNotification(ctx context.Context, payload string) error`:
   - Parse JSON payload: `{"table": "routes|backends|consumers|relationships", "action": "INSERT|UPDATE|DELETE", "id": "uuid"}`
   - For routes: read full route from pool, create Route GraphNode, extract backend refs from config JSON, create routes_to edges with confidence 1.0
   - For backends: create Service GraphNode
   - For consumers: create Consumer GraphNode, create subscribes_to edges to routes
   - For relationships: read the relationship row, create corresponding edge
   - For DELETE actions: call writer.DeleteNode
   - org_id: extracted from the entity read from the pool (each table has organization_id)

5. Follow the existing watcher.go pattern for debouncing and reconnect logic.

Create `internal/ontology/config_sync_test.go`:
- Test payload parsing for each table/action combination
- Test that INSERT creates nodes with confidence 1.0
- Test that DELETE calls DeleteNode
- Test debounce coalescing (two rapid notifications produce one handler call)
- Use mock GraphWriter
  </action>
  <verify>
    <automated>cd /Users/venkat/venkat-code/flex-gateway && go test ./internal/ontology/ -run "TestConfigSync" -v -count=1 -short && test -f internal/config/migrations/018_graph_notify_trigger.up.sql</automated>
  </verify>
  <done>ConfigSync listens on dedicated connection for config_changes, creates graph nodes/edges with confidence 1.0 for config-declared relationships, handles INSERT/UPDATE/DELETE for routes/backends/consumers/relationships, debounces notifications, reconnects with backoff, migration 018 adds NOTIFY trigger on relationships table</done>
</task>

</tasks>

<verification>
- `go build ./internal/ontology/...` compiles
- `go test ./internal/ontology/ -short -v` passes all unit tests
- Migration 018 up/down files exist
- TrafficPopulator uses GraphWriter (narrow interface), not full GraphStore
- ConfigSync uses dedicated pgx.Conn, not pool connection
- No bare goroutines (errgroup or WaitGroup only)
- No math/rand (crypto/rand for jitter)
- No fmt.Sprintf for SQL (parameterized queries for relationships table reads)
</verification>

<success_criteria>
- TrafficPopulator batch-imports relationship observations on 1-min cadence with confidence scoring (0.5/0.7/0.9 based on observation count)
- ConfigSync creates graph nodes/edges in real-time from config_changes NOTIFY with confidence 1.0
- Both use GraphWriter interface (not concrete AGEStore)
- Dedicated connection for LISTEN (not pool)
- Graceful shutdown, reconnect with backoff
- All unit tests pass
</success_criteria>

<output>
After completion, create `.planning/phases/v04-01-ontology/v04-01-ontology-03-SUMMARY.md`
</output>
