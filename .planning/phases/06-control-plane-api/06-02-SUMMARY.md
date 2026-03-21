---
phase: 06-control-plane-api
plan: 02
subsystem: api
tags: [rest, crud, chi, pagination, rfc7807, bola]

requires:
  - phase: 06-control-plane-api/01
    provides: "Store with cursor pagination, DTOs with validation, error helpers"
provides:
  - "RouteHandler with full CRUD (POST/GET/PUT/DELETE)"
  - "BackendHandler with full CRUD"
  - "ConsumerHandler with CRUD + nested API key lifecycle"
  - "BOLA prevention on API key sub-resource endpoints"
  - "Interface-based store abstractions for handler testability"
affects: [06-control-plane-api/03, 06-control-plane-api/04, cmd/controlplane]

tech-stack:
  added: []
  patterns: ["handler-interface-store pattern for testable CRUD handlers", "BOLA check returning 404 instead of 403"]

key-files:
  created:
    - internal/controlplane/handler_routes.go
    - internal/controlplane/handler_backends.go
    - internal/controlplane/handler_consumers.go
    - internal/controlplane/handler_routes_test.go
    - internal/controlplane/handler_backends_test.go
    - internal/controlplane/handler_consumers_test.go
  modified:
    - internal/config/consumer_store.go

key-decisions:
  - "Handlers use interface-based stores (RouteConfigStore, RouteStore, etc.) for unit testability with mocks"
  - "BOLA prevention returns 404 (not 403) to avoid leaking resource existence"
  - "API key rotation uses 1-hour default grace period"
  - "Shared helpers (parseUUIDParam, decodeBody, extractErrType) in handler_routes.go"

patterns-established:
  - "Handler pattern: parse params, decode body, validate DTO, call store, map to response DTO, WriteJSON/WriteProblem"
  - "Mock store pattern: struct with function fields for each method, nil check returns not-implemented error"

requirements-completed: [REQ-6.1]

duration: 7min
completed: 2026-03-21
---

# Phase 06 Plan 02: CRUD Handlers Summary

**Route, backend, and consumer HTTP handlers with cursor pagination, RFC 7807 errors, and BOLA-safe API key lifecycle**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-21T16:56:14Z
- **Completed:** 2026-03-21T17:03:14Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- Route and backend handlers with full CRUD returning correct status codes (201, 200, 204)
- Consumer handler with nested API key sub-resources (create, list, rotate, revoke)
- BOLA prevention on all key operations verifying consumer ownership before access
- Input validation returning 400 with field-level detail in RFC 7807 format
- API key creation returns raw key exactly once; key_hash excluded from all responses

## Task Commits

Each task was committed atomically:

1. **Task 1: Route and Backend HTTP handlers**
   - `e4c7e72` (test: add failing tests for route and backend handlers)
   - `1fbba16` (feat: implement route and backend HTTP handlers)

2. **Task 2: Consumer and API Key HTTP handlers**
   - `14fd398` (test: add failing tests for consumer and API key handlers)
   - `f13c851` (feat: implement consumer and API key HTTP handlers)

## Files Created/Modified
- `internal/controlplane/handler_routes.go` - RouteHandler with CRUD + shared helpers (parseUUIDParam, decodeBody, extractErrType)
- `internal/controlplane/handler_routes_test.go` - Table-driven tests for all route endpoints
- `internal/controlplane/handler_backends.go` - BackendHandler with identical CRUD pattern
- `internal/controlplane/handler_backends_test.go` - Table-driven tests for all backend endpoints
- `internal/controlplane/handler_consumers.go` - ConsumerHandler with CRUD + nested API key lifecycle + BOLA check
- `internal/controlplane/handler_consumers_test.go` - Tests including BOLA prevention and key_hash exclusion
- `internal/config/consumer_store.go` - Added DeleteConsumer (soft-delete) and GetAPIKey (by ID)

## Decisions Made
- Handlers use interface-based stores for testability -- RouteConfigStore, RouteStore, BackendConfigStore, BackendStore, ConsumerConfigStore, ConsumerStore
- BOLA prevention returns 404 instead of 403 to avoid leaking resource existence per API design rules
- API key rotation hardcodes 1-hour grace period (consistent with STATE.md decision)
- Shared helpers placed in handler_routes.go since it's the first handler file created

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Added DeleteConsumer and GetAPIKey to config.ConfigStore**
- **Found during:** Task 2 (Consumer and API Key handlers)
- **Issue:** Plan references DeleteConsumer for soft-delete and GetAPIKey for BOLA ownership check, but neither existed in config.ConfigStore
- **Fix:** Added DeleteConsumer (UPDATE is_active=false) and GetAPIKey (SELECT by ID) to internal/config/consumer_store.go
- **Files modified:** internal/config/consumer_store.go
- **Verification:** Consumer handler tests pass with mock implementing both methods
- **Committed in:** f13c851

**2. [Rule 3 - Blocking] Created StatusHandler stub for package compilation**
- **Found during:** Task 2 (package compilation)
- **Issue:** Pre-existing handler_status_test.go references StatusDB, NewStatusHandler, StatusResponse types from future plan 06-04, preventing package compilation
- **Fix:** Verified handler_status.go already existed from prior 06-03 execution; no additional changes needed
- **Files modified:** None (already present)
- **Verification:** Package compiles and all tests pass

---

**Total deviations:** 2 auto-fixed (2 blocking)
**Impact on plan:** Both fixes necessary for handler implementation and compilation. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All CRUD handlers ready for router wiring in 06-04 (server setup)
- AI model and token budget handlers (06-03) can follow same pattern
- Store interfaces established for dependency injection in main.go

---
*Phase: 06-control-plane-api*
*Completed: 2026-03-21*
