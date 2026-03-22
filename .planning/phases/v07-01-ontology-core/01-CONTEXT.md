# Phase Context: v07-01 Ontology Core

**Created:** 2026-03-22
**Phase:** v0.7.0 Phase 1
**Status:** Planning

## What We're Building

Apache AGE-backed knowledge graph for Apiloom — the operational substrate that makes the platform intelligent. Every API, route, consumer, agent, and policy becomes a typed object with queryable relationships.

## Codebase State at Phase Start

Substantial scaffolding already exists from prior work. The gap between "scaffolded" and "shippable" is smaller than it looks but non-trivial.

### What's Already Done

**Domain types** (`internal/domain/graph.go`):
- `NodeType` enum: 13 types (API, Service, Route, Consumer, Team, Org, Model, Agent, Policy, Plugin, Gateway, Environment, Version)
- `EdgeType` enum: 9 types (owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to)
- `GraphNode`, `GraphEdge`, `ImpactResult`, `DependencyResult` structs
- All unit tests passing

**GraphStore interface** (`internal/ontology/store.go`):
- `GraphReader`: GetNode, GetNeighbors
- `GraphWriter`: UpsertNode, UpsertEdge, DeleteNode
- `GraphAnalyzer`: ImpactAnalysis, DependencyGraph
- `GraphStore` composed from all three

**AGEStore implementation** (`internal/ontology/age_store.go`):
- Full implementation of all 7 interface methods
- Cypher query builders (all parameterized via sanitize helpers)
- agtype parsing for vertices, edges, and edge lists
- Org isolation via org_id filtering in all queries
- `var _ GraphStore = (*AGEStore)(nil)` compile-time check

**Config sync** (`internal/ontology/config_sync.go`):
- Dedicated pgx.Conn (NOT pool) for LISTEN/NOTIFY — correct pattern
- 100ms debounce to coalesce rapid changes
- Handles INSERT/UPDATE → UpsertNode, DELETE → DeleteNode
- Handles relationships table → UpsertEdge with confidence 1.0
- Exponential backoff with crypto/rand jitter on reconnect

**Migration 017** (`internal/config/migrations/017_install_age_and_graph.up.sql`):
- Installs AGE extension
- Creates `flexgateway_ontology` graph
- Creates 13 vertex labels, 9 edge labels
- Gracefully skips if AGE not available (standard Postgres image)

**Integration test harness** (`internal/ontology/age_store_integration_test.go`):
- Uses `apache/age:PG16-v1.5.0-rc0` container
- Full setup: AGE extension, graph creation, labels
- Tests: UpsertNode, UpsertEdge, GetNeighbors, DeleteNode, ImpactAnalysis, DependencyGraph, OrgIsolation
- All passing when run with `-tags=integration`

**Other files** (scaffolded, Phase 2+):
- `populator.go` — traffic batch sync (Phase 2)
- `shadow.go`, `drift.go` — shadow API/drift detection (Phase 2)
- `attribution.go`, `nlquery.go` — intelligence features (Phase 4+)

### What's Missing for Phase 1 Acceptance

**ONT-11: Materialized views (30s refresh)** — Migration 018 only has a NOTIFY trigger on the relationships table. No materialized views exist. No 30s refresh mechanism exists.

**ONT-10: Performance benchmarks** — No benchmark files in `internal/ontology/`. The 100ms / 50K nodes target is stated but not validated.

**ONT-03: Timing proof** — ConfigSync code exists but there's no test proving the <1s guarantee. The integration tests don't measure timing.

**End-to-end wiring** — ConfigSync and TrafficPopulator exist but are not wired into any binary startup path. They exist as standalone components.

## Key Decisions

| Decision | Rationale |
|----------|-----------|
| Apache AGE on existing Postgres | No separate graph DB — same instance, same migrations, same backup story |
| Materialized views for top-10 queries | 30s staleness acceptable for admin-time intelligence; avoids graph traversal on every page load |
| LISTEN channel reuse | ConfigSync reuses `config_changes` channel already fired by existing triggers |
| GraphStore interface | Escape hatch to dedicated graph DB if AGE doesn't scale to multi-million nodes |
| apache/age:PG16 container | Integration tests need real AGE — standard postgres:16-alpine won't have it |

## Naming

The project is rebranded as Apiloom, but the Go module is still `github.com/flexgateway/flexgateway`. Do NOT rename the module — it's a large refactor deferred to v0.8.0.

## Files This Phase Touches

- `internal/config/migrations/026_materialized_views.up.sql` (new)
- `internal/config/migrations/026_materialized_views.down.sql` (new)
- `internal/ontology/matview.go` (new) — 30s refresh ticker
- `internal/ontology/matview_test.go` (new) — unit tests for refresh logic
- `internal/ontology/age_store_bench_test.go` (new) — traversal benchmarks
- `internal/ontology/config_sync_integration_test.go` (new) — timing proof for ONT-03
- `internal/ontology/age_store.go` — add ExecuteCypher method for nlquery.go
- Possibly: `cmd/controlplane/main.go` — wire ConfigSync into startup

## Performance Context

AGE uses PostgreSQL's native executor. At 50K nodes the graph fits entirely in shared_buffers (default 128MB). A 3-hop traversal in openCypher translates to a recursive CTE — PostgreSQL is very good at these with proper indexing. The AGE vertex and edge tables have internal btree indexes on graphid. The 100ms target is achievable without custom indexing if the graph fits in memory.

If benchmarks show we're over 100ms, the fix is adding a GIN index on entity_id properties — something to do in the benchmark task if needed.
