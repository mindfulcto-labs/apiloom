---
phase: 02-authentication-security
plan: 03
subsystem: auth
tags: [apikey, bcrypt, ttlcache, errgroup, middleware]

requires:
  - phase: 02-01
    provides: "Consumer and APIKey domain types, ConfigStore with CRUD + rotation"
  - phase: 01
    provides: "Block interface, proxy middleware pattern, gateway server"
provides:
  - "APIKeyBlock implementing Block interface with bcrypt validation"
  - "ConsumerStore interface for dependency injection"
  - "TTL cache for resolved consumers"
  - "Async last-used tracking via errgroup-managed channel"
  - "Key lifecycle: validation, expiration, revocation, rotation with grace period"
affects: [rate-limiting, ai-proxy, admin-api]

tech-stack:
  added: [jellydator/ttlcache/v3]
  patterns: [buffered-channel-drain-via-errgroup, prefix-based-key-lookup, bcrypt-only-comparison]

key-files:
  created:
    - internal/block/auth/apikey/apikey.go
    - internal/block/auth/apikey/apikey_test.go
    - internal/block/auth/apikey/config.go
    - internal/block/auth/apikey/store.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "TTL cache keyed by 8-char prefix for O(1) lookup; bcrypt comparison only on cache miss"
  - "lastUsedCh buffered channel (256) with non-blocking send; dropped updates acceptable for analytics"
  - "Default 1-hour grace period for deprecated keys during rotation"
  - "ConsumerStore interface in apikey package (consumer-side) per interfaces-in-consumer rule"

patterns-established:
  - "Buffered channel + errgroup drain pattern for non-blocking async side effects"
  - "Prefix-based key lookup to avoid full table scan for bcrypt comparison"
  - "redactKey() helper for safe API key logging (last 4 chars only)"

requirements-completed: [REQ-2.2, REQ-2.3]

duration: 13min
completed: 2026-03-21
---

# Phase 2 Plan 3: API Key Authentication Block Summary

**API key auth block with bcrypt validation, TTL caching via ttlcache/v3, key rotation grace periods, and errgroup-managed async last-used tracking**

## Performance

- **Duration:** 13 min
- **Started:** 2026-03-21T12:18:10Z
- **Completed:** 2026-03-21T12:31:57Z
- **Tasks:** 2 (TDD RED + GREEN)
- **Files modified:** 6

## Accomplishments
- APIKeyBlock implementing Block interface with full key lifecycle management
- bcrypt-only validation with prefix-based lookup for performance
- TTL cache preventing repeated bcrypt + DB round trips on every request
- Async last-used tracking via buffered channel drained by errgroup goroutine
- 91.3% test coverage on apikey package (exceeds 90% target)

## Task Commits

Each task was committed atomically:

1. **Task 1: TDD RED - failing tests** - `10be682` (test)
2. **Task 2: TDD GREEN - implementation** - `9907703` (feat)

**Plan metadata:** [pending] (docs: complete plan)

## Files Created/Modified
- `internal/block/auth/apikey/store.go` - ConsumerStore interface for dependency injection
- `internal/block/auth/apikey/config.go` - APIKeyConfig with defaults (X-API-Key header, 60s TTL)
- `internal/block/auth/apikey/apikey.go` - APIKeyBlock with middleware, cache, drain goroutine, Stop()
- `internal/block/auth/apikey/apikey_test.go` - 25+ test cases covering extraction, validation, cache, rotation, security
- `go.mod` / `go.sum` - Added jellydator/ttlcache/v3

## Decisions Made
- TTL cache keyed by 8-char prefix for O(1) lookup; bcrypt runs only on cache miss
- lastUsedCh uses buffered channel (256 capacity) with non-blocking send; drops acceptable for analytics data
- Default 1-hour grace period for deprecated keys during rotation
- ConsumerStore interface defined in apikey package per interfaces-in-consumer convention
- redactKey shows only last 4 chars; keys <= 4 chars show "****"

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- API key auth block ready for integration into gateway block chain
- ConsumerStore interface ready for config.ConfigStore to satisfy via duck typing
- Rate limiting block can access consumer identity from context via auth.GetConsumer()
- Key rotation and revocation flows ready for admin API integration

## Self-Check: PASSED

- All 4 created files verified on disk
- Commit 10be682 (RED) verified in git log
- Commit 9907703 (GREEN) verified in git log

---
*Phase: 02-authentication-security*
*Completed: 2026-03-21*
