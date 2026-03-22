---
phase: v07-02-traffic-population
plan: "01"
subsystem: database
tags: [postgres, migrations, domain-types, traffic-observation, uuid]

# Dependency graph
requires:
  - phase: v07-01-ontology-core
    provides: GraphEdge/GraphNode domain types, AGEStore, relationships table referenced by populator
provides:
  - migration 027 creating request_traces, schema_fingerprints, consumer_profiles, relationships tables
  - RequestTrace domain type with IsError() and Validate()
  - ConsumerProfile domain type with IncrementHour(), Merge(), and Validate()
affects:
  - v07-02-02 (TraceCollector block — writes to request_traces, uses RequestTrace)
  - v07-02-03 (WindowAggregator — reads request_traces, writes consumer_profiles and relationships)
  - v07-02-04 (SchemaFingerprintBlock — writes to schema_fingerprints)
  - v07-02-05 (ConfidenceDecayer — depends on relationships table)
  - v07-02-06 (Wire + Integration — uses all tables and domain types)

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "BIGSERIAL primary key for high-throughput append-only tables (request_traces) — enables watermark-based batch reads"
    - "No FK constraints on hot-path tables — avoid lock contention, store UUIDs as references"
    - "CREATE TABLE IF NOT EXISTS for relationships — safe to run after Phase 1 may have created a stub"
    - "ARRAY_FILL(0, ARRAY[24]) for hourly_buckets — 24-element INT array initialized to zero"
    - "Partial index WHERE processed = FALSE on request_traces — efficient pending-row scans"

key-files:
  created:
    - internal/config/migrations/027_create_traffic_tables.up.sql
    - internal/config/migrations/027_create_traffic_tables.down.sql
    - internal/domain/trace.go
    - internal/domain/consumer_profile.go
    - internal/domain/trace_test.go
    - internal/domain/consumer_profile_test.go
  modified: []

key-decisions:
  - "Migration numbered 027 (not 026 as planned) — 026 was already taken by materialized_views migration"
  - "relationships table uses organization_id (not org_id) column name to match existing populator.go query exactly"
  - "ConsumerProfile.HourlyBuckets is [24]int (fixed-size Go array) rather than slice — avoids nil handling, maps cleanly to Postgres INT[]"
  - "ConsumerProfile.Merge() recalculates weighted-average latency before incrementing RequestCount — order matters for correctness"

patterns-established:
  - "Domain type Validate() checks only identity/required fields (UUIDs), not business logic"
  - "IncrementHour panics on out-of-range: [0,23] is a programming error, not a runtime error"
  - "TDD cycle: write test file first, confirm build fails, implement, confirm tests pass"

requirements-completed: [ONT-04, ONT-05, ONT-06, ONT-07, ONT-08]

# Metrics
duration: 4min
completed: 2026-03-22
---

# Phase v07-02 Plan 01: Traffic Population DB + Domain Types Summary

**Migration 027 creating four traffic observation tables and RequestTrace/ConsumerProfile domain types with full test coverage**

## Performance

- **Duration:** ~4 min
- **Started:** 2026-03-22T22:17:19Z
- **Completed:** 2026-03-22T22:24:03Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments

- Created migration 027 with request_traces (BIGSERIAL), schema_fingerprints, consumer_profiles, and relationships tables with correct indexes and constraints
- Implemented RequestTrace domain type with IsError() and Validate() methods
- Implemented ConsumerProfile domain type with IncrementHour(), Merge() (weighted average latency), and Validate() methods
- Full TDD cycle: failing tests written first, implementation makes them pass, all tests pass with -race
- CGO_ENABLED=0 go build ./... passes cleanly

## Task Commits

Each task was committed atomically:

1. **Task 1: Migration 027 — traffic observation tables** - `72b5128` (feat)
2. **Task 2: RequestTrace and ConsumerProfile domain types with tests** - `ce73c53` (feat)

**Plan metadata:** (docs commit — see below)

## Files Created/Modified

- `internal/config/migrations/027_create_traffic_tables.up.sql` - Four tables: request_traces, schema_fingerprints, consumer_profiles, relationships
- `internal/config/migrations/027_create_traffic_tables.down.sql` - Clean rollback dropping all four tables
- `internal/domain/trace.go` - RequestTrace struct with IsError() and Validate()
- `internal/domain/consumer_profile.go` - ConsumerProfile struct with IncrementHour(), Merge(), Validate()
- `internal/domain/trace_test.go` - Table-driven tests for RequestTrace (10 IsError cases, 5 Validate cases)
- `internal/domain/consumer_profile_test.go` - Table-driven tests for ConsumerProfile (IncrementHour panic/no-panic, Merge weighted avg, Validate)

## Decisions Made

- Migration 027 instead of 026 (as planned) because 026 is already taken by the materialized_views migration from Phase 1
- relationships table column named `organization_id` (not `org_id`) to match the existing populator.go query that reads `SELECT organization_id FROM relationships`
- ConsumerProfile.HourlyBuckets uses fixed-size `[24]int` Go array rather than `[]int` slice — avoids nil checks, maps directly to Postgres INT[]
- ConsumerProfile.Merge() computes weighted average latency BEFORE incrementing RequestCount (order matters for correctness)
- IncrementHour panics on out-of-range hour rather than returning error — hour out of [0,23] is a programming error

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Deviation] Migration number changed from 026 to 027**
- **Found during:** Task 1 (creating migration files)
- **Issue:** Plan specified migration 026 but 026 already exists (026_materialized_views.up.sql from Phase 1)
- **Fix:** Used next available number 027
- **Files modified:** internal/config/migrations/027_create_traffic_tables.up.sql, .down.sql
- **Verification:** No migration numbering conflict
- **Committed in:** 72b5128 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (numbering conflict)
**Impact on plan:** Functionally identical — migration number is cosmetic. All required tables and indexes created as specified.

## Issues Encountered

- golangci-lint not in PATH on this machine; used go vet as substitute — no issues found
- Migration could not be run (no Postgres available locally); SQL verified syntactically correct against plan spec

## Next Phase Readiness

- Plan 02 (TraceCollector block) can start immediately — request_traces table schema defined, RequestTrace domain type exported
- Plan 03 (WindowAggregator) can reference consumer_profiles and relationships tables
- Plan 04 (SchemaFingerprintBlock) can reference schema_fingerprints table
- No blockers

---
*Phase: v07-02-traffic-population*
*Completed: 2026-03-22*
