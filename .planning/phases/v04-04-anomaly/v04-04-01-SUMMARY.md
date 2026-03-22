---
phase: v04-04-anomaly
plan: 01
subsystem: observability
tags: [anomaly-detection, z-score, root-cause, ontology, prometheus, rest-api]

requires:
  - phase: v04-01-ontology
    provides: "Graph traversal for upstream dependency queries"
  - phase: v04-02
    provides: "PromQuerier interface and Prometheus metric infrastructure"
provides:
  - "Statistical anomaly detector (z-score based) for latency, error rate, throughput, cost"
  - "Ontology-powered root cause analysis tracing through dependency graph"
  - "REST API for querying active and historical anomalies"
  - "Background detection loop using errgroup"
affects: [v04-04-02, dashboard, alerting]

tech-stack:
  added: []
  patterns: ["z-score anomaly detection", "graph traversal root cause analysis", "cooldown deduplication"]

key-files:
  created:
    - internal/anomaly/types.go
    - internal/anomaly/detector.go
    - internal/anomaly/detector_test.go
    - internal/anomaly/rootcause.go
    - internal/anomaly/rootcause_test.go
    - internal/controlplane/handler_anomaly.go
    - internal/controlplane/handler_anomaly_test.go
  modified:
    - internal/controlplane/handler_insights.go

key-decisions:
  - "Kind/Filter/Store naming to avoid anomaly.AnomalyType stutter per revive linter"
  - "Consumer-defined PromQuerier with QueryInstant/QueryStats for anomaly detection (separate from attribution PromQuerier)"
  - "Consumer-defined GraphQuerier with GetUpstream for root cause traversal (not reusing ontology.GraphReader)"
  - "Max 10 hop traversal depth with visited set for cycle prevention"
  - "z-score thresholds: 2/3/4/5 sigma for low/medium/high/critical"

patterns-established:
  - "z-score based anomaly detection with configurable cooldown deduplication"
  - "Graph traversal root cause analysis following upstream dependencies"

requirements-completed: [ANO-4.1, ANO-4.2]

duration: 18min
completed: 2026-03-22
---

# Phase v04-04 Plan 01: Anomaly Detection Summary

**Z-score anomaly detector with ontology-powered root cause analysis and REST API for latency spikes, error rate jumps, throughput drops, and cost anomalies**

## Performance

- **Duration:** 18 min
- **Started:** 2026-03-22T11:15:39Z
- **Completed:** 2026-03-22T11:34:08Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- Statistical anomaly detector using z-score with 4 metric types (latency, errors, throughput, cost)
- Severity classification (low/medium/high/critical) mapped to 2/3/4/5 sigma thresholds
- Root cause analyzer traverses ontology graph upstream to find originating service
- REST API with severity, type, and status filters plus individual anomaly detail with full chain
- Cooldown deduplication prevents the same anomaly from re-firing within configurable window
- Background detection loop using errgroup per project concurrency rules

## Task Commits

Each task was committed atomically:

1. **Task 1: Anomaly types and statistical detector** - `0a78db9` (feat)
2. **Task 2: Root cause analysis and REST API** - `27d7bda` (feat)

_Note: TDD tasks had test-first development within each commit_

## Files Created/Modified
- `internal/anomaly/types.go` - Kind, Severity, Anomaly, RootCause, ChainHop domain types
- `internal/anomaly/detector.go` - z-score based Detector with PromQuerier interface, cooldown, errgroup Run loop
- `internal/anomaly/detector_test.go` - Tests for all 4 anomaly types, cooldown, empty metrics, zero stddev
- `internal/anomaly/rootcause.go` - RootCauseAnalyzer with GraphQuerier, upstream traversal, cycle detection
- `internal/anomaly/rootcause_test.go` - Tests for chain tracing, no upstream, cycles, throughput drops
- `internal/controlplane/handler_anomaly.go` - GET /api/v1/anomalies and GET /api/v1/anomalies/:id
- `internal/controlplane/handler_anomaly_test.go` - Handler tests with mock store, filter tests
- `internal/controlplane/handler_insights.go` - Fixed missing context import (pre-existing bug)

## Decisions Made
- Used `Kind` instead of `AnomalyType` to satisfy Go's stutter linting rule (anomaly.Kind not anomaly.AnomalyType)
- Separate `PromQuerier` in anomaly package with `QueryInstant`/`QueryStats` methods (different from attribution's PromQuerier which has `QueryLatency`/`QueryCostAggregation`)
- Separate `GraphQuerier` with simple `GetUpstream` method rather than reusing ontology.GraphReader (narrower interface)
- z-score thresholds at 2/3/4/5 sigma matching plan specification
- Max traversal depth of 10 hops with visited set for cycle detection

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Fixed missing context import in handler_insights.go**
- **Found during:** Task 2 (handler compilation)
- **Issue:** Pre-existing bug: handler_insights.go used `context.Context` in interface but did not import `context`
- **Fix:** Added `context` import (linter auto-fixed on read)
- **Files modified:** internal/controlplane/handler_insights.go
- **Verification:** Package compiles and all tests pass

**2. [Rule 1 - Bug] Renamed stuttering type names per revive linter**
- **Found during:** Task 2 (lint pass)
- **Issue:** `anomaly.AnomalyType`, `anomaly.AnomalyFilter`, `anomaly.AnomalyStore` all stutter
- **Fix:** Renamed to `Kind`, `Filter`, `Store` respectively
- **Files modified:** All anomaly package files and handler files
- **Verification:** Lint passes, all tests pass

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both fixes necessary for compilation and lint compliance. No scope creep.

## Issues Encountered
None beyond the lint-driven renames documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Anomaly detection package ready for integration with real Prometheus querier
- Root cause analysis ready for integration with ontology GraphStore adapter
- REST API ready for router registration in control plane server
- Store interface defined for Postgres persistence (v04-04-02 can implement)

---
*Phase: v04-04-anomaly*
*Completed: 2026-03-22*
