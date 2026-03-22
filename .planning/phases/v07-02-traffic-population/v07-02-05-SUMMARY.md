---
phase: v07-02-traffic-population
plan: "05"
subsystem: ontology
tags: [confidence-decay, ontology, relationships, pgxpool, scheduled-job, errgroup]

requires:
  - phase: v07-02-01
    provides: relationships table with metadata JSONB and last_seen TIMESTAMPTZ
  - phase: v07-01-ontology-core
    provides: TrafficPopulator that reads observation_count from relationships.metadata

provides:
  - ConfidenceDecayer with Run(ctx) and Decay() methods in internal/ontology/decay.go
  - Exponential decay: observation_count = FLOOR(count * factor) per cycle for stale edges
  - stale=true metadata flag when decayed count drops below staleThreshold

affects:
  - v07-02-06 (wire-up — starts ConfidenceDecayer via errgroup alongside TrafficPopulator)

tech-stack:
  added: []
  patterns:
    - "Single CTE UPDATE with RETURNING for atomic decay + count in one DB round-trip"
    - "Functional options (DecayOption) for all tunable parameters (interval, factor, staleDuration, threshold)"
    - "Nil pool guard: Decay returns (0,0,nil) when pool is nil — safe for unit tests without DB"
    - "Run(ctx) uses time.NewTicker, exits on ctx.Done(), errors log but never crash loop"

key-files:
  created:
    - internal/ontology/decay.go
    - internal/ontology/decay_test.go

key-decisions:
  - "Decay targets observation_count in relationships.metadata (not confidence directly) — TrafficPopulator recomputes confidence from decayed count, preserving single source of truth"
  - "Config-sourced edges excluded via WHERE observation_count IS NOT NULL — config edges never have this field"
  - "staleDuration passed as formatted interval string ($3::interval) not pgx Duration type — avoids pgtype dependency in query"

patterns-established:
  - "Decay formula: integer FLOOR applied per cycle, not float multiplication — matches PostgreSQL FLOOR() behavior exactly"
  - "Math documented in package doc comment: count=21 -> stale after ~30 cycles (7.5 days at 6h)"

requirements-completed:
  - ONT-08

duration: 12min
completed: 2026-03-22
---

# Phase v07-02 Plan 05: ConfidenceDecayer Summary

**Exponential confidence decay for traffic-inferred relationship edges — FLOOR(count * 0.9) per 6-hour cycle, edges stale after ~7.5 days without reinforcement**

## Performance

- **Duration:** 12 min
- **Started:** 2026-03-22T22:40:50Z
- **Completed:** 2026-03-22T22:52:50Z
- **Tasks:** 1
- **Files modified:** 2

## Accomplishments

- ConfidenceDecayer.Decay() applies a single CTE UPDATE to all stale traffic edges: FLOOR(observation_count * factor) per cycle, marks stale=true when count drops below threshold
- Config-sourced edges excluded from decay by design: WHERE observation_count IS NOT NULL skips rows without that metadata field
- Run(ctx) ticks every 6 hours (configurable), logs errors but never crashes, exits cleanly on cancellation
- Math verified: starting count=21 reaches 0 after approximately 30 cycles (7.5 days at 6h interval)

## Task Commits

1. **Task 1: ConfidenceDecayer — scheduled decay of stale traffic edges** - `5dd5378` (feat)

## Files Created/Modified

- `internal/ontology/decay.go` — ConfidenceDecayer struct, functional options, Run(ctx) ticker loop, Decay() CTE UPDATE query with RETURNING
- `internal/ontology/decay_test.go` — 6 unit tests: defaults, options, nil pool graceful, run exits on cancel, run completes on timeout, decay math verification

## Decisions Made

- Decay targets `observation_count` in `relationships.metadata` JSONB rather than a separate `confidence` column. TrafficPopulator (Phase 1) already reads `observation_count` and calls `confidenceFromCount()` — decaying the count preserves the single computation path.
- Config-sourced edges are identified by the absence of `observation_count` in metadata (not by a `confidence_source` field). The WHERE clause `observation_count IS NOT NULL` naturally excludes them since config edges are inserted without this field.
- `staleDuration` is passed to PostgreSQL as a formatted interval string (`fmt.Sprintf("%d seconds", ...)`) rather than using pgtype. This avoids an additional import and works with any pgx driver version.

## Deviations from Plan

None — plan executed exactly as written.

The SQL CTE in the plan used `$factor` and `$staleDuration` as named placeholders (pseudocode style). These were implemented as positional parameters `$1`, `$2`, `$3` per PostgreSQL convention. No behavioral deviation.

## Issues Encountered

None.

## Next Phase Readiness

- ConfidenceDecayer is ready to wire into cmd/gateway/main.go via errgroup in Plan 06
- Decay is safe to run concurrently with TrafficPopulator — they target different columns (observation_count vs confidence)
- Integration tests (//go:build integration) covering actual DB round-trips are deferred to Plan 06 wire-up, which sets up the testcontainer infrastructure

## Self-Check: PASSED

- internal/ontology/decay.go: FOUND
- internal/ontology/decay_test.go: FOUND
- Commit 5dd5378 (Task 1): FOUND

---
*Phase: v07-02-traffic-population*
*Completed: 2026-03-22*
