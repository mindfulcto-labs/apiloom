---
phase: 03-rate-limiting-traffic
plan: 04
subsystem: ratelimit
tags: [postgres, sliding-window, distributed, pgx-batch, unlogged-table, errgroup]

requires:
  - phase: 03-rate-limiting-traffic/03-01
    provides: "Rate limit config types and UNLOGGED migration (004)"
  - phase: 03-rate-limiting-traffic/03-03
    provides: "Local token-bucket limiter with sharded store and RateLimitBlock middleware"
provides:
  - "DistributedStore with local atomic counters + Postgres batch sync"
  - "Sliding window query for cross-node rate limit state"
  - "Fail-closed distributed rate limiting (429 when Postgres unreachable)"
  - "Periodic cleanup of stale counter rows"
affects: [03-rate-limiting-traffic, gateway-wiring, observability]

tech-stack:
  added: [pgx-batch]
  patterns: [sharded-atomic-counters, batch-upsert-sync, sliding-window-query, fail-closed-distributed]

key-files:
  created:
    - internal/block/ratelimit/store.go
    - internal/block/ratelimit/store_test.go
    - internal/block/ratelimit/store_integration_test.go
  modified:
    - internal/block/ratelimit/block.go
    - internal/block/ratelimit/block_test.go

key-decisions:
  - "Sharded map (not sync.Map) for distributed counter cache, consistent with concurrency.md"
  - "pgx.Batch for multi-key upsert in single round-trip during flush"
  - "Pending counts restored on flush failure to prevent count loss"
  - "Variadic pool parameter on NewRateLimitBlock for backward compatibility with Plan 03 callers"
  - "MaxRequests=0 disables distributed window check (local-only burst protection still active)"

patterns-established:
  - "Batch sync pattern: atomic local accumulation + periodic Postgres batch upsert"
  - "Dual-layer rate limiting: local token bucket for burst + distributed sliding window for aggregate"

requirements-completed: [REQ-3.2]

duration: 5min
completed: 2026-03-21
---

# Phase 03 Plan 04: Distributed Rate Limiting Summary

**Postgres UNLOGGED sliding window store with sharded atomic local counters, batch sync, and fail-closed behavior**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T13:14:15Z
- **Completed:** 2026-03-21T13:18:53Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- DistributedStore with 256-shard atomic counter cache and periodic Postgres batch flush via pgx.Batch
- Sliding window query sums rate_limit_counters within configurable WindowSize, adding local pending for unflushed counts
- Fail-closed: 429 returned when Postgres pool is nil or queries fail (per security.md)
- RateLimitBlock wired with dual-layer enforcement: local token bucket for per-second burst, distributed store for per-window aggregate limits
- Stale row cleanup loop (>1 hour old) running every 5 minutes

## Task Commits

Each task was committed atomically:

1. **Task 1: DistributedStore with Postgres sync loop and sliding window** - `acb3578` (test: failing tests), `c9ad95f` (feat: implementation + integration tests)
2. **Task 2: Wire distributed store into RateLimitBlock middleware** - `01e9bf4` (feat)

## Files Created/Modified
- `internal/block/ratelimit/store.go` - DistributedStore with local counter cache, Postgres sync loop, sliding window Check, cleanup
- `internal/block/ratelimit/store_test.go` - Unit tests for Increment, collectPending, concurrent safety, shard distribution, nil pool
- `internal/block/ratelimit/store_integration_test.go` - Integration tests: full sync cycle, sliding window, cleanup, flush restore, concurrent flush, cumulative flushes
- `internal/block/ratelimit/block.go` - Added distributed field, Start method, distributed Check in middleware, fail-closed handling
- `internal/block/ratelimit/block_test.go` - Tests for distributed+fail-closed validation, nil pool fail-closed behavior, Start noop

## Decisions Made
- Used variadic pool parameter (`pool ...*pgxpool.Pool`) on NewRateLimitBlock rather than changing signature, preserving backward compatibility with all existing Plan 03 callers
- Sharded counter map with per-shard RWMutex (not sync.Map) per concurrency.md, even though write contention is lower here than in the local limiter
- pgx.Batch sends all pending key upserts in a single Postgres round-trip, avoiding per-key queries
- On flush failure, pending values are atomically added back to counters -- no silent count loss
- MaxRequests check skipped when MaxRequests=0, allowing distributed store to be used for cross-node visibility without aggregate limit enforcement

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Distributed rate limiting complete; ready for gateway wiring (Start must be called with server lifecycle context)
- Integration tests validate Postgres sync; production wiring needs errgroup coordination in main.go
- All Phase 03 plans complete (config, circuit breaker/retry, local limiter, distributed store)

## Self-Check: PASSED

All 3 created files verified on disk. All 3 task commits (acb3578, c9ad95f, 01e9bf4) verified in git log.

---
*Phase: 03-rate-limiting-traffic*
*Completed: 2026-03-21*
