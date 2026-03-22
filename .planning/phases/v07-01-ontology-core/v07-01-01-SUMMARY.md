---
phase: v07-01-ontology-core
plan: "01"
subsystem: database
tags: [postgres, age, graph, materialized-views, ontology, pgx]

# Dependency graph
requires:
  - phase: v07-01-ontology-core
    provides: "AGE graph schema (migration 017), graph LISTEN/NOTIFY trigger (018)"
provides:
  - "10 materialized views (ont_mv_ prefix) for top ontology graph query patterns"
  - "MatViewRefresher struct with 30s ticker and graceful shutdown"
  - "ViewNames() introspection function"
affects:
  - v07-01-ontology-core (subsequent plans can use views for fast reads)
  - any plan querying graph neighbor lists, impact scores, route-to-backend maps

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "AGE-availability guard: all AGE DDL wrapped in DO $$ IF EXISTS (pg_available_extensions WHERE name = 'age') pattern"
    - "nil-pool no-op: refreshers accept nil pool and skip silently (safe for test environments)"
    - "non-fatal refresh: view refresh errors are logged but not fatal — stale views better than none"
    - "CONCURRENTLY refresh: reads never blocked during view refresh"

key-files:
  created:
    - internal/config/migrations/026_materialized_views.up.sql
    - internal/config/migrations/026_materialized_views.down.sql
    - internal/ontology/matview.go
    - internal/ontology/matview_test.go
  modified: []

key-decisions:
  - "Refresh errors are non-fatal: log and continue rather than stopping the ticker loop"
  - "25s timeout per refresh cycle to ensure completion within 30s interval"
  - "REFRESH MATERIALIZED VIEW CONCURRENTLY used for all views to allow concurrent reads"
  - "View names use ont_mv_ prefix to avoid conflicts with future regular views"
  - "Node degree view refreshed before high_confidence_edges (dependency order)"

patterns-established:
  - "MatViewOption: functional options pattern for MatViewRefresher configuration"
  - "AGE graceful skip: every AGE migration must use the DO $$ IF EXISTS (pg_available_extensions) guard"

requirements-completed: [ONT-11]

# Metrics
duration: 2min
completed: 2026-03-22
---

# Phase v07-01 Plan 01: Materialized Views Infrastructure Summary

**10 AGE-backed materialized views (ont_mv_ prefix) with 30s ticker refresh via MatViewRefresher, gracefully skipped when AGE unavailable**

## Performance

- **Duration:** 2 min
- **Started:** 2026-03-22T21:41:47Z
- **Completed:** 2026-03-22T21:43:59Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments
- Migration 026 creates 10 materialized views covering top graph query patterns (route-backend, consumer-routes, team ownership, agent tools, policy targets, budget-agent, node degrees, high-confidence edges, org node counts, direct dependencies)
- AGE availability guard ensures migration skips gracefully on standard postgres:16-alpine (matches migration 017 pattern)
- MatViewRefresher.Run() runs 30s ticker, refreshes all views with CONCURRENTLY, stops cleanly on ctx cancel
- 8 indexes added to views for fast org_id, entity_id, source/target lookups
- All 5 unit tests pass with -race flag in under 200ms

## Task Commits

Each task was committed atomically:

1. **Task 1: Materialized views migration (026)** - `c0a41a9` (feat)
2. **Task 2: MatViewRefresher - 30s refresh ticker** - `1e9a65c` (feat)

**Plan metadata:** (docs commit to follow)

## Files Created/Modified
- `internal/config/migrations/026_materialized_views.up.sql` - DDL for 10 materialized views + 8 indexes, AGE-guarded
- `internal/config/migrations/026_materialized_views.down.sql` - Drops all 10 views with IF EXISTS
- `internal/ontology/matview.go` - MatViewRefresher, WithMatViewInterval option, ViewNames() introspection
- `internal/ontology/matview_test.go` - 5 unit tests covering count, prefix, nil pool no-op, ctx cancel, default interval

## Decisions Made
- Refresh errors are non-fatal: the ticker loop logs and continues rather than stopping. Stale views are better than no views for admin-time intelligence queries.
- 25-second timeout per refresh batch ensures completion within the 30s interval window.
- REFRESH MATERIALIZED VIEW CONCURRENTLY used everywhere so reads are never blocked during refresh.
- Node degree view (ont_mv_node_degrees) appears before ont_mv_high_confidence_edges in the refresh order because impact queries depend on degree data being fresh first.

## Deviations from Plan

None - plan executed exactly as written.

One note: the plan's test code used `assert.HasPrefix` which does not exist in testify. The note in the plan itself flagged this and provided the correct alternative (`assert.True(t, strings.HasPrefix(...))`). The correct form was used in implementation.

## Issues Encountered
None.

## User Setup Required
None - no external service configuration required. Views are created by running `make migrate-up` on an AGE-enabled Postgres instance.

## Next Phase Readiness
- Materialized view infrastructure is ready for use by subsequent ontology plans
- MatViewRefresher needs to be wired into the control plane's errgroup (caller's responsibility per design)
- Views will be empty until first refresh fires (30s after MatViewRefresher.Run() starts) — queries should handle empty result sets gracefully

---
*Phase: v07-01-ontology-core*
*Completed: 2026-03-22*

## Self-Check: PASSED

- FOUND: internal/config/migrations/026_materialized_views.up.sql
- FOUND: internal/config/migrations/026_materialized_views.down.sql
- FOUND: internal/ontology/matview.go
- FOUND: internal/ontology/matview_test.go
- FOUND: commit c0a41a9 (migration 026)
- FOUND: commit 1e9a65c (MatViewRefresher)
