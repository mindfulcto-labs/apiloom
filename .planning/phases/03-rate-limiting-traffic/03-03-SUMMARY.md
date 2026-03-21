---
phase: 03-rate-limiting-traffic
plan: 03
subsystem: ratelimit
tags: [token-bucket, x-time-rate, sharded-map, per-consumer, tier-resolution]

requires:
  - phase: 03-01
    provides: "Config, TierConfig, RouteRateLimitConfig types and validation"
  - phase: 02-01
    provides: "auth.GetConsumer context accessor and domain.Consumer type"
provides:
  - "LocalLimiterStore: sharded 256-shard token bucket store"
  - "RateLimitBlock: gateway.Block with consumer-aware keying"
  - "Tier resolution: API key override > consumer metadata plan > default"
  - "Rate limit headers on success and 429 ProblemError on deny"
  - "auth.SetAPIKey/GetAPIKey context accessors for API key in pipeline"
affects: [03-04, wiring, server-integration]

tech-stack:
  added: [golang.org/x/time/rate v0.15.0]
  patterns: [sharded-map-with-rwmutex, fnv-hash-shard-selection, consumer-context-keying]

key-files:
  created:
    - internal/block/ratelimit/limiter.go
    - internal/block/ratelimit/limiter_test.go
    - internal/block/ratelimit/block.go
    - internal/block/ratelimit/block_test.go
  modified:
    - internal/block/auth/context.go
    - go.mod
    - go.sum

key-decisions:
  - "256 shards with FNV-1a hash for limiter store distribution"
  - "GetWithOverride updates existing limiter rate/burst in place via SetLimit/SetBurst"
  - "Added SetAPIKey/GetAPIKey to auth context for rate limit override resolution"
  - "Tier lookup via consumer metadata 'plan' JSON field"
  - "Near-zero rate in tier tests to prevent token refill during burst counting"

patterns-established:
  - "Sharded limiter store: RLock fast path, Lock slow path with double-check"
  - "Rate limit key format: consumer:{uuid}:route:{path} or ip:{ip}:route:{path}"
  - "Rate limit resolution chain: API key override > tier config > global default"

requirements-completed: [REQ-3.1, REQ-3.3]

duration: 4min
completed: 2026-03-21
---

# Phase 3 Plan 3: Local Rate Limiter Summary

**Sharded token bucket rate limiter with per-consumer keying, tier-based defaults, and API key overrides using x/time/rate**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-21T13:07:23Z
- **Completed:** 2026-03-21T13:11:41Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- Sharded local limiter store (256 shards, FNV-1a) with zero sync.Map usage
- Rate limit block with consumer-aware keying (consumer ID or client IP fallback)
- Three-tier rate limit resolution: API key override > consumer metadata plan > config default
- Rate limit headers (X-RateLimit-Limit/Remaining/Reset) on successful responses
- 429 ProblemError with rate_limited type on rate limit exceeded

## Task Commits

Each task was committed atomically:

1. **Task 1: Sharded local limiter store** - `8a1ccc6` (feat)
2. **Task 2: Rate limit block with consumer-aware keying** - `4f8fc20` (feat)

_Note: Both tasks followed TDD (test-first, then implementation)_

## Files Created/Modified
- `internal/block/ratelimit/limiter.go` - Sharded 256-shard token bucket store with Get/GetWithOverride
- `internal/block/ratelimit/limiter_test.go` - Tests for concurrent access, shard distribution, rate/burst enforcement
- `internal/block/ratelimit/block.go` - RateLimitBlock implementing gateway.Block with tier resolution
- `internal/block/ratelimit/block_test.go` - Tests for keying, tiers, overrides, headers, disabled passthrough
- `internal/block/auth/context.go` - Added SetAPIKey/GetAPIKey for API key context propagation

## Decisions Made
- 256 shards with FNV-1a hash chosen for good distribution with low collision on typical consumer/IP keys
- GetWithOverride updates existing limiters in place (SetLimit/SetBurst) rather than replacing, preserving token state
- Added SetAPIKey/GetAPIKey to auth context package -- the apikey auth block currently only sets Consumer, but downstream blocks need the APIKey for RateLimitOverride. This is a prerequisite that the apikey block will need to call SetAPIKey during authentication.
- Tier lookup uses "plan" field from consumer.Metadata JSON, matching the plan's specification
- Test configs use near-zero rates (0.001 rps) to prevent token refill during synchronous burst counting loops

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Added SetAPIKey/GetAPIKey to auth context**
- **Found during:** Task 2 (Rate limit block implementation)
- **Issue:** Plan requires reading APIKey.RateLimitOverride, but auth context only stored Consumer, not APIKey
- **Fix:** Added ctxKeyAPIKey type, SetAPIKey, and GetAPIKey functions to internal/block/auth/context.go
- **Files modified:** internal/block/auth/context.go
- **Verification:** All auth tests pass, rate limit override tests pass
- **Committed in:** 4f8fc20 (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary for API key rate limit override resolution. The apikey auth block should be updated to call auth.SetAPIKey during authentication in the wiring phase.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Local rate limiter is fully functional and ready for wiring into the gateway pipeline
- The apikey auth block needs a one-line addition (`ctx = auth.SetAPIKey(ctx, apiKey)`) to propagate API key into context for rate limit override resolution
- Distributed rate limiting (Plan 04) can build on this local limiter store

---
*Phase: 03-rate-limiting-traffic*
*Completed: 2026-03-21*
