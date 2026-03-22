# Phase Context: v07-03 Ontology API & Visualization

**Phase:** v07-03-ontology-api-viz
**Version:** v0.7.0
**Status:** Planning
**Requirements:** ONT-12, VIZ-01, VIZ-02, VIZ-03, VIZ-04, VIZ-05

---

## What This Phase Builds

Phase 3 connects the ontology graph built in Phases 1-2 to the outside world: a REST API that clients can query, and a frontend that makes the graph explorable by humans.

The backend already has significant scaffolding:
- `internal/ontology/` — GraphStore interface (AGEStore, GraphQueryService, DriftDetector, ShadowDetector)
- `internal/controlplane/handler_graph.go` — handlers for `/api/v1/graph/*` (dependencies, impact, drift, shadow-apis)
- `web/lib/api/graph.ts` — frontend API client (fetchDependencyGraph, fetchImpactAnalysis, fetchDrift, fetchShadowAPIs)
- `web/app/(internal)/intelligence/page.tsx` — intelligence page with ForceGraph2D visualization, filter controls, impact panel

**What is missing:**
1. The graph handlers are registered but not wired into `server.go` (RegisterGraphRoutes not called)
2. The graph handler accepts only string node IDs but the frontend sends "org" as literal string (not UUID) — needs resolution
3. ONT-12 is partially implemented but lacks: search endpoint, filter by type/confidence, cursor pagination on results
4. VIZ-01/02/03: ForceGraph2D exists but does not support click-to-expand subgraph loading (VIZ-02), has no confidence slider filter (VIZ-03), no time range filter
5. VIZ-04: The ImpactPanel shows impact analysis but is not the "object detail panel" — need a full object detail view with all properties, all relationships, and available actions
6. VIZ-05: Shadow API highlighting in the graph is not implemented

## Key Constraints

- **UUID resolution**: The existing frontend uses string IDs like "org", "svc-payments" — these are not real UUIDs. Phase 3 must handle this: either the API accepts string slugs OR the graph is seeded with real UUIDs that are returned in the dependency graph response and the frontend stores/uses those UUIDs for subsequent calls.
- **go build must pass** before any task is complete
- **TDD mandatory**: failing test first, implement, refactor
- **No mock data in production code**: The existing `fetchLiveMetrics` has a TODO comment with simulated data — this is fine for now, do not remove it
- **react-force-graph-2d** is already installed and used in dependency-graph.tsx — continue using it
- **shadcn/ui** is the component library for all new UI

## Architecture Decisions

### ID Strategy
The dependency graph API returns `GraphNodeResponse` with `ID: uuid.UUID`. The frontend stores these UUIDs when a graph loads. Click-to-expand calls the API with the actual UUID of the clicked node. The "org" root node is resolved server-side: the backend creates (or looks up) an Org node for the org_id from the X-Organization-ID header and uses its UUID.

### Search API
New endpoint: `GET /api/v1/graph/search?q=payments&types=Route,Consumer&min_confidence=0.7&limit=20&cursor=...`
Returns paginated list of matching nodes with cursor-based pagination (consistent with all other API endpoints).

### Filter on Dependency Graph
Existing `GET /api/v1/graph/dependencies/{nodeId}` gains optional query params:
- `?types=Route,Consumer` — filter node types in response
- `?min_confidence=0.5` — exclude edges below threshold

### Object Detail Panel
New endpoint: `GET /api/v1/graph/nodes/{nodeId}` — returns full node with properties, all edges (not just dependency traversal), and available action types for that node type.

New frontend component: `ObjectDetailPanel` replaces `ImpactPanel` when a node is single-clicked. The ImpactPanel becomes a secondary tab within the detail panel.

### Shadow API Highlighting
Graph nodes for shadow APIs get `metadata.shadow: true, metadata.first_seen: ISO8601`. The frontend uses this to render a pulsing amber ring around shadow API nodes that are less than 24 hours old.

## Existing Code to Preserve

- `web/components/intelligence/dependency-graph.tsx` — keep, extend with shadow highlighting
- `web/components/intelligence/impact-panel.tsx` — keep, fold into ObjectDetailPanel as a tab
- `web/components/intelligence/graph-controls.tsx` — extend with confidence slider and time range filter
- `web/components/intelligence/live-topology.tsx` — out of scope for this phase
- `internal/controlplane/handler_graph.go` — extend, do not rewrite
- `internal/ontology/api_graph.go` — extend GraphQueryService with new methods

## What Phase 4 Needs From This Phase

Phase 4 (Graph RAG Core) will build NL query parsing on top of the search API created here. The search endpoint contract must be stable before Phase 4 starts.

## Files Being Created/Modified

### Backend (Go)
- `internal/controlplane/handler_graph.go` — add search handler, node detail handler, wire filters
- `internal/controlplane/handler_graph_test.go` — tests for new endpoints
- `internal/controlplane/server.go` — wire RegisterGraphRoutes into Handler()
- `internal/ontology/api_graph.go` — add SearchNodes(), GetNodeDetail() to GraphQueryService
- `internal/ontology/api_graph_test.go` — unit tests for new service methods

### Frontend (Next.js)
- `web/lib/api/graph.ts` — add searchNodes(), fetchNodeDetail() API client functions
- `web/components/intelligence/graph-controls.tsx` — add confidence slider, time range picker
- `web/components/intelligence/object-detail-panel.tsx` — new component (replaces impact panel as primary)
- `web/components/intelligence/dependency-graph.tsx` — shadow highlighting, click-to-expand subgraph
- `web/app/(internal)/intelligence/page.tsx` — wire ObjectDetailPanel, subgraph expansion

## Success Definition

A user navigating to the Intelligence page can:
1. See the full dependency graph with typed, colored nodes and labeled edges
2. Click a node to open an object detail panel showing all properties, relationships, and available actions
3. Double-click a node to expand it into its own subgraph (fetch subtree from API)
4. Filter by node type, minimum confidence threshold, and time range using the controls bar
5. See shadow API nodes (undocumented endpoints) highlighted with amber pulsing ring if observed < 24h ago
