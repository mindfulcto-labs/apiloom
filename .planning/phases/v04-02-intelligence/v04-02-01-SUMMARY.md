---
phase: v04-02-intelligence
plan: 01
subsystem: api
tags: [graph, ontology, drift-detection, shadow-api, rest-api, chi]

requires:
  - phase: v04-01-ontology
    provides: GraphStore interface with openCypher queries, node/edge CRUD, traversal
provides:
  - GraphQueryService with DependencyGraph and ImpactAnalysis
  - REST endpoints for graph dependencies, impact, drift, shadow APIs
  - DriftDetector comparing config vs traffic edges
  - ShadowDetector finding undeclared routes from traffic
affects: [v04-02-02, v04-02-04]

tech-stack:
  added: []
  patterns: [service-layer-over-store, edge-comparison-for-drift, traffic-observation-grouping]

key-files:
  created:
    - internal/ontology/api_graph.go
    - internal/ontology/api_graph_test.go
    - internal/ontology/drift.go
    - internal/ontology/drift_test.go
    - internal/ontology/shadow.go
    - internal/ontology/shadow_test.go
    - internal/controlplane/handler_graph.go
    - internal/controlplane/handler_graph_test.go
  modified: []

key-decisions:
  - "GraphQueryService wraps GraphStore rather than adding methods to AGEStore"
  - "Impact score = 1.0/depth for simple inverse-distance weighting"
  - "DriftDetector uses pre-loaded edge sets for testability, with NewDriftDetectorWithEdges constructor"
  - "ShadowDetector uses TrafficObservation struct for grouping by path+method"

patterns-established:
  - "Service layer pattern: thin service wrapping store interface for API-specific transformations"
  - "Consumer-defined interface: GraphQueryService defined in controlplane package"
  - "Edge comparison pattern: config edges (confidence=1.0) vs traffic edges (confidence<1.0)"

requirements-completed: [INT-2.1, INT-2.5, INT-2.6]

duration: 6min
completed: 2026-03-22
---

# Phase v04-02 Plan 01: Graph Query API & Intelligence Summary

**REST graph query endpoints with dependency traversal, impact analysis, drift detection, and shadow API discovery**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T10:28:52Z
- **Completed:** 2026-03-22T10:35:09Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- DependencyGraph returns D3-consumable nodes+edges with configurable depth (1-5)
- ImpactAnalysis computes downstream impact scores as 1/depth inverse weighting
- Drift detection identifies missing, undeclared, and confidence-degraded dependencies
- Shadow API discovery groups undeclared traffic observations by path+method with consumer tracking

## Task Commits

Each task was committed atomically:

1. **Task 1: Graph query functions and REST API endpoints**
   - `17ed8da` (test: failing tests for graph query API and handlers)
   - `f914afc` (feat: implement graph query API with dependency and impact endpoints)

2. **Task 2: Drift detection and shadow API discovery**
   - `14adcee` (test: failing tests for drift detection and shadow API discovery)
   - `752beea` (feat: implement drift detection and shadow API discovery)

## Files Created/Modified
- `internal/ontology/api_graph.go` - GraphQueryService with DependencyGraph and ImpactAnalysis
- `internal/ontology/api_graph_test.go` - Table-driven tests for graph queries with mock store
- `internal/ontology/drift.go` - DriftDetector comparing config vs traffic edges
- `internal/ontology/drift_test.go` - Tests for all three drift types plus shadow API discovery
- `internal/ontology/shadow.go` - ShadowDetector finding undeclared routes from traffic
- `internal/ontology/shadow_test.go` - Placeholder (tests in drift_test.go)
- `internal/controlplane/handler_graph.go` - REST handlers for graph, drift, and shadow endpoints
- `internal/controlplane/handler_graph_test.go` - HTTP handler tests with mock service

## Decisions Made
- GraphQueryService wraps GraphStore as a separate service layer, not added to AGEStore directly, to keep the store interface focused on data access
- Impact score uses simple 1/depth inverse distance; more sophisticated scoring deferred to when real traffic data is available
- DriftDetector accepts pre-loaded edge sets via constructor for unit testing without requiring AGE/Postgres
- ShadowDetector uses TrafficObservation value type for clean grouping semantics

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Graph query API ready for frontend visualization (Plan 02)
- Drift and shadow API endpoints ready for NL query engine (Plan 04)
- Handler is not yet wired into server.go -- will be connected when GraphStore is available in the control plane dependency injection

## Self-Check: PASSED

All 8 files verified present. All 4 commits verified in git log.

---
*Phase: v04-02-intelligence*
*Completed: 2026-03-22*
