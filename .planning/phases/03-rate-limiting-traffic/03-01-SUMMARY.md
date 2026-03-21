---
phase: 03-rate-limiting-traffic
plan: 01
subsystem: ratelimit
tags: [timeout, rate-limit, postgres, unlogged, context, middleware]

requires:
  - phase: 01-gateway-core
    provides: "Block interface, proxy middleware pattern, domain.ProblemError"
provides:
  - "TimeoutBlock implementing gateway.Block with context.WithTimeout wrapping"
  - "Rate limit Config, TierConfig, RouteRateLimitConfig types with validation"
  - "Migration 004: UNLOGGED rate_limit_counters table for distributed sliding window"
  - "WithTimeoutOverride/GetTimeoutOverride context accessors for per-route timeout"
affects: [03-02, 03-03, 03-04, server-wiring]

tech-stack:
  added: []
  patterns: ["context.WithTimeout wrapping for upstream calls", "typed context key for per-route overrides", "UNLOGGED table for ephemeral counters"]

key-files:
  created:
    - internal/block/timeout/config.go
    - internal/block/timeout/block.go
    - internal/block/timeout/block_test.go
    - internal/block/ratelimit/config.go
    - internal/config/migrations/004_create_rate_limit_counters.up.sql
    - internal/config/migrations/004_create_rate_limit_counters.down.sql
  modified: []

key-decisions:
  - "TimeoutBlock uses context.WithTimeout wrapping around nextProxy, converting DeadlineExceeded to 504 ProblemError"
  - "Per-route timeout override via typed context key (WithTimeoutOverride); server.go injection deferred to wiring"
  - "Rate limit config defaults: 10 rps, burst 20, 1m window, 250ms sync, fail-closed=true"
  - "UNLOGGED table for rate_limit_counters -- acceptable data loss on crash since counters are ephemeral"

patterns-established:
  - "context.WithTimeout block pattern: wrap nextProxy, check ctx.Err() for DeadlineExceeded"
  - "Typed context key with accessor functions for per-route overrides"
  - "Pointer fields in RouteRateLimitConfig for nil-means-inherit pattern"

requirements-completed: [REQ-3.6]

duration: 3min
completed: 2026-03-21
---

# Phase 3 Plan 1: Timeout Block and Rate Limiting Foundation Summary

**TimeoutBlock with context.WithTimeout wrapping (504 on deadline) plus rate limit config types and UNLOGGED Postgres migration for distributed counters**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-21T12:58:45Z
- **Completed:** 2026-03-21T13:01:41Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- TimeoutBlock implementing gateway.Block that wraps upstream calls with context.WithTimeout, returning 504 ProblemError on deadline exceeded
- Per-route timeout override mechanism via typed context key with accessor functions
- Rate limit Config, TierConfig, and RouteRateLimitConfig types with validation and defaults
- Postgres migration 004 creating UNLOGGED rate_limit_counters table for distributed sliding window

## Task Commits

Each task was committed atomically:

1. **Task 1: Timeout block with context.WithTimeout wrapping** - `a107ada` (test: failing tests) + `063d2da` (feat: implementation)
2. **Task 2: Rate limit config types and Postgres migration** - `533ceda` (feat)

## Files Created/Modified
- `internal/block/timeout/config.go` - TimeoutConfig with 30s default, validation (0 < t <= 5m)
- `internal/block/timeout/block.go` - TimeoutBlock implementing Block interface with context.WithTimeout
- `internal/block/timeout/block_test.go` - Table-driven tests: passthrough, 504 timeout, default, override, context propagation
- `internal/block/ratelimit/config.go` - Config, TierConfig, RouteRateLimitConfig with validation and defaults
- `internal/config/migrations/004_create_rate_limit_counters.up.sql` - UNLOGGED table with composite PK (key, window_start)
- `internal/config/migrations/004_create_rate_limit_counters.down.sql` - Drop table

## Decisions Made
- TimeoutBlock converts context.DeadlineExceeded to 504 ProblemError (not raw context error)
- Per-route timeout override uses typed context key; server.go injection is a wiring concern for later
- Rate limit defaults: 10 rps, burst 20, 1m window, 250ms sync interval, fail-closed=true per security.md
- UNLOGGED table for counters since data loss on crash is acceptable (counters rebuilt from local state)
- Pointer fields in RouteRateLimitConfig for nil-means-inherit pattern (distinguishes "not set" from zero)

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- TimeoutBlock ready for server.go wiring (just add to block chain)
- Rate limit config types ready for plans 03-02 (local limiter), 03-03 (distributed), and 03-04 (per-consumer tiers)
- Migration 004 ready for application via `make migrate-up`

---
*Phase: 03-rate-limiting-traffic*
*Completed: 2026-03-21*
