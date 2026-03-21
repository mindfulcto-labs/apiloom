---
phase: 02-authentication-security
plan: 01
subsystem: auth
tags: [bcrypt, crypto-rand, rfc7807, postgres, uuid, api-key, consumer]

requires:
  - phase: 01-gateway-core
    provides: "ConfigStore, Block interface, migrations infrastructure, testutil"
provides:
  - "Consumer and APIKey domain types"
  - "ProblemError type for RFC 7807 structured errors"
  - "Consumer context helpers (SetConsumer/GetConsumer)"
  - "Postgres migrations for consumers and api_keys tables"
  - "ConsumerStore CRUD with API key lifecycle (create/rotate/revoke)"
  - "ProblemError-aware error handler in server"
affects: [02-02, 02-03, 02-04, 03-rate-limiting]

tech-stack:
  added: [golang.org/x/crypto/bcrypt]
  patterns: [RFC 7807 ProblemError, bcrypt API key hashing, key rotation with grace period, context-based consumer identity]

key-files:
  created:
    - internal/domain/consumer.go
    - internal/domain/problem.go
    - internal/block/auth/context.go
    - internal/config/consumer_store.go
    - internal/config/migrations/002_create_consumers.up.sql
    - internal/config/migrations/003_create_api_keys.up.sql
  modified:
    - internal/gateway/server.go

key-decisions:
  - "ProblemError uses URN format urn:flexgateway:error:{type} for error type field"
  - "ProblemError title derived from http.StatusText for standard HTTP status codes"
  - "API key raw material is 32 bytes crypto/rand hex-encoded to 64-char string"
  - "Key prefix is first 8 chars of hex key for O(1) lookup before bcrypt comparison"
  - "RotateAPIKey sets deprecated_at on old key; auth block responsible for grace period enforcement"
  - "KeyHash field uses json:\"-\" tag to prevent accidental serialization"

patterns-established:
  - "ProblemError pattern: all auth/security blocks return *domain.ProblemError for structured HTTP errors"
  - "Consumer context pattern: auth blocks call SetConsumer, downstream blocks call GetConsumer"
  - "API key prefix lookup pattern: GetAPIKeysByPrefix returns candidates for bcrypt comparison"

requirements-completed: [REQ-2.2, REQ-2.3]

duration: 7min
completed: 2026-03-21
---

# Phase 2 Plan 1: Auth Foundation Summary

**Consumer/APIKey domain types, ProblemError RFC 7807 handler, ConsumerStore CRUD with bcrypt key hashing and atomic rotation**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-21T11:50:58Z
- **Completed:** 2026-03-21T11:57:36Z
- **Tasks:** 2
- **Files modified:** 17

## Accomplishments
- Consumer and APIKey domain types with proper fields, JSON tags, and nullable timestamps
- ProblemError type renders RFC 7807 JSON and integrates with server error handler
- ConsumerStore provides full CRUD for consumers and API keys including atomic rotation
- API key generation uses crypto/rand with bcrypt cost 12, raw key returned exactly once
- Postgres migrations create consumers and api_keys tables with indexes, triggers, and foreign keys
- Consumer context helpers use unexported typed key per project conventions

## Task Commits

Each task was committed atomically:

1. **Task 1: Domain types, ProblemError, consumer context helpers, and migrations** - `5c7e94f` (feat)
2. **Task 2: ConsumerStore CRUD (with key rotation) and server ProblemError handler** - `d5417ac` (feat)

## Files Created/Modified
- `internal/domain/consumer.go` - Consumer and APIKey structs
- `internal/domain/consumer_test.go` - Unit tests for domain types
- `internal/domain/problem.go` - ProblemError RFC 7807 error type
- `internal/domain/problem_test.go` - Table-driven tests for ProblemError marshal/error/status
- `internal/block/auth/context.go` - SetConsumer/GetConsumer context helpers
- `internal/block/auth/context_test.go` - Context round-trip and nil-safety tests
- `internal/config/migrations/002_create_consumers.up.sql` - consumers table with updated_at trigger
- `internal/config/migrations/002_create_consumers.down.sql` - Drop consumers table
- `internal/config/migrations/003_create_api_keys.up.sql` - api_keys table with indexes and NOTIFY trigger
- `internal/config/migrations/003_create_api_keys.down.sql` - Drop api_keys table
- `internal/config/consumer_store.go` - ConsumerStore CRUD with key rotation
- `internal/config/consumer_store_test.go` - Integration tests for all store methods
- `internal/config/store_integration_test.go` - Fixed duplicate TestMain
- `internal/gateway/server.go` - Added ProblemError handler in error path
- `internal/gateway/server_test.go` - ProblemError handler unit tests

## Decisions Made
- ProblemError uses `urn:flexgateway:error:{type}` URN format for the type field
- ProblemError title derived from `http.StatusText` for consistency with HTTP semantics
- API key is 32 bytes from crypto/rand, hex-encoded to 64-char string
- Key prefix is first 8 characters for fast prefix-based lookup before bcrypt comparison
- RotateAPIKey sets deprecated_at on old key but keeps is_active=true; auth block enforces grace period
- KeyHash field tagged `json:"-"` to prevent accidental exposure in API responses

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed duplicate TestMain in config integration tests**
- **Found during:** Task 2 (ConsumerStore integration tests)
- **Issue:** Both store_integration_test.go and watcher_integration_test.go defined TestMain, causing compilation failure
- **Fix:** Removed redundant TestMain from store_integration_test.go
- **Files modified:** internal/config/store_integration_test.go
- **Verification:** Integration tests compile and pass
- **Committed in:** d5417ac (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Pre-existing build issue fixed to unblock integration testing. No scope creep.

## Issues Encountered
None beyond the duplicate TestMain fix documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All domain types ready for JWT validation block (02-02) and API key auth block (02-03)
- ProblemError pattern established for all auth blocks to return structured errors
- ConsumerStore ready for API key authentication lookups
- Consumer context helpers ready for identity propagation through block chain

---
*Phase: 02-authentication-security*
*Completed: 2026-03-21*
