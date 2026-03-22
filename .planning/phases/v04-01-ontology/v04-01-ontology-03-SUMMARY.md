---
phase: v04-01-ontology
plan: 03
subsystem: database
tags: [postgres, listen-notify, graph, apache-age, pgx, errgroup]

# Dependency graph
requires:
  - phase: v04-01-ontology-02
    provides: AGEStore implementation of GraphWriter for node/edge upsert/delete
provides:
  - TrafficPopulator batch-imports relationship observations into graph on 1-min cadence
  - ConfigSync real-time graph sync from config_changes LISTEN/NOTIFY
  - Migration 018 adds NOTIFY trigger on relationships table
  - Confidence scoring for traffic-inferred edges (0.5/0.7/0.9)
affects: [v04-02-agents, v04-03-anomaly-detection]

# Tech tracking
tech-stack:
  added: []
  patterns: [debouncer-per-package, id-watermark-for-tables-without-updated_at, allowlist-table-sanitization]

key-files:
  created:
    - internal/ontology/populator.go
    - internal/ontology/populator_test.go
    - internal/ontology/config_sync.go
    - internal/ontology/config_sync_test.go
    - internal/ontology/debouncer.go
    - internal/config/migrations/018_graph_notify_trigger.up.sql
    - internal/config/migrations/018_graph_notify_trigger.down.sql
  modified: []

key-decisions:
  - "Used id > last_seen_id watermark for TrafficPopulator because relationships table lacks updated_at column"
  - "Created local debouncer in ontology package rather than importing from config to avoid circular dependency"
  - "Config-declared edges always get confidence 1.0; traffic-inferred edges get 0.5/0.7/0.9 based on observation count"

patterns-established:
  - "ID-based watermark: When table lacks updated_at, use UUID ordering as sync cursor"
  - "Package-local debouncer: Copy small utility rather than creating cross-package dependency"

requirements-completed: [ONT-1.2, ONT-1.3]

# Metrics
duration: 5min
completed: 2026-03-22
---

# Phase v04-01-ontology Plan 03: Graph Population Summary

**TrafficPopulator batch-imports relationship observations on 1-min cadence with confidence scoring, ConfigSync provides real-time graph updates via LISTEN/NOTIFY on dedicated connection**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-22T10:20:14Z
- **Completed:** 2026-03-22T10:24:56Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- TrafficPopulator reads relationships table since last watermark, converts to graph nodes/edges with tiered confidence (0.5/0.7/0.9 by observation count)
- ConfigSync listens on dedicated pgx.Conn for config_changes, creates graph nodes with confidence 1.0 for routes/backends/consumers
- Migration 018 adds NOTIFY trigger on relationships table reusing existing notify_config_change() function
- Both components use GraphWriter interface (narrow dependency), not full GraphStore

## Task Commits

Each task was committed atomically:

1. **Task 1: Implement TrafficPopulator for batch graph population** - `94141f2` (feat) [TDD: RED+GREEN]
2. **Task 2: Implement ConfigSync for real-time graph population** - `f3d2171` (feat) [TDD: RED+GREEN]

## Files Created/Modified
- `internal/ontology/populator.go` - TrafficPopulator: batch reads relationships, upserts graph nodes/edges with confidence scoring
- `internal/ontology/populator_test.go` - Tests for confidence calculation, relationship conversion, cancellation
- `internal/ontology/config_sync.go` - ConfigSync: LISTEN/NOTIFY handler, debounced notification processing, reconnect with backoff
- `internal/ontology/config_sync_test.go` - Tests for payload parsing, INSERT/UPDATE/DELETE handling, debounce coalescing
- `internal/ontology/debouncer.go` - Package-local debouncer (mirrors config/watcher.go pattern)
- `internal/config/migrations/018_graph_notify_trigger.up.sql` - NOTIFY trigger on relationships table
- `internal/config/migrations/018_graph_notify_trigger.down.sql` - Drop trigger

## Decisions Made
- Used `id > last_seen_id` watermark instead of `updated_at > timestamp` because the relationships table has no updated_at column. UUID ordering provides a reliable cursor.
- Created a local debouncer in the ontology package rather than exporting from config/watcher.go. The debouncer is small (40 lines) and avoids a circular dependency between ontology and config packages.
- Table name in readEntityName uses allowlist validation (sanitizeTableName) rather than parameterization, since Postgres does not support parameterized table names. The allowlist restricts to known tables only.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Created package-local debouncer**
- **Found during:** Task 2 (ConfigSync implementation)
- **Issue:** Plan referenced debouncer from config/watcher.go but it is unexported (lowercase) and importing it would risk circular dependency
- **Fix:** Created internal/ontology/debouncer.go mirroring the same pattern (40 lines)
- **Files modified:** internal/ontology/debouncer.go
- **Verification:** All tests pass, build succeeds
- **Committed in:** f3d2171 (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Minimal -- small utility duplication to avoid package dependency issues. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Ontology graph schema (Plan 01), AGEStore implementation (Plan 02), and graph population (Plan 03) are all complete
- The graph can now be populated from both historical traffic observations and real-time config changes
- Ready for agent framework (v04-02) and anomaly detection (v04-03) phases that will query the populated graph

## Self-Check: PASSED

All 7 files verified on disk. Both task commits (94141f2, f3d2171) verified in git log.

---
*Phase: v04-01-ontology*
*Completed: 2026-03-22*
