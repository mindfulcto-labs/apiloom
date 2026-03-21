---
phase: 06-control-plane-api
plan: 01
subsystem: api
tags: [rest, pagination, cursor, rfc7807, dto, pgx]

requires:
  - phase: 01-gateway-core
    provides: "domain types (RouteConfig, BackendConfig, Consumer, APIKey)"
  - phase: 04-ai-gateway
    provides: "ai_models and token_budgets DB tables"
provides:
  - "Control plane Store with CRUD + cursor-based pagination for all resources"
  - "Request/response DTOs with validation for routes, backends, consumers, AI models, token budgets"
  - "RFC 7807 error helpers (WriteProblem, ProblemFromError, WriteJSON)"
  - "AIModelRow and TokenBudgetRow DB row types"
affects: [06-02, 06-03, 06-04]

tech-stack:
  added: []
  patterns: ["cursor pagination via base64(RFC3339Nano|UUID)", "generic PagedResponse[T]", "buildPagedResponse helper with limit+1 fetch"]

key-files:
  created:
    - internal/controlplane/dto.go
    - internal/controlplane/dto_test.go
    - internal/controlplane/store.go
    - internal/controlplane/store_test.go
    - internal/controlplane/errors.go
  modified: []

key-decisions:
  - "Store wraps pgxpool.Pool directly, not ConfigStore -- control plane has its own query patterns"
  - "Cursor = base64(RFC3339Nano|UUID) with (created_at, id) composite ordering"
  - "Fetch limit+1 rows to determine has_more without separate COUNT query"
  - "AI model deletion is soft delete (is_active=false); token budget deletion is hard delete"
  - "Generic buildPagedResponse[T] helper with cursorFn callback for type-safe pagination"

patterns-established:
  - "Cursor pagination: all list endpoints use ListParams + PagedResponse[T] pattern"
  - "DTO validation: Validate() method returning field-level error messages"
  - "Error mapping: ProblemFromError maps domain sentinels to HTTP status codes"

requirements-completed: [REQ-6.1]

duration: 5min
completed: 2026-03-21
---

# Phase 6 Plan 1: Control Plane Foundation Summary

**Control plane Store with cursor-based pagination, request/response DTOs with validation, and RFC 7807 error helpers for all API resources**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T16:47:11Z
- **Completed:** 2026-03-21T16:52:30Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Full CRUD + paginated list for routes, backends, consumers, API keys, AI models, and token budgets
- Request DTOs with field-level validation for all resource types
- Cursor-based pagination using base64-encoded (created_at, id) composite key
- RFC 7807 error response helpers mapping domain errors to correct HTTP status codes

## Task Commits

Each task was committed atomically:

1. **Task 1: Control plane DTOs and error helpers** - `05d8ff0` (feat)
2. **Task 2: Control plane store with update, pagination, and AI CRUD** - `9c58840` (feat)

_TDD: tests written first, then implementation for both tasks._

## Files Created/Modified
- `internal/controlplane/dto.go` - Request/response DTOs, ListParams, PagedResponse[T], validation, domain mappers
- `internal/controlplane/dto_test.go` - Table-driven tests for all DTOs, validation, error helpers, response mappers
- `internal/controlplane/errors.go` - WriteProblem, ProblemFromError, WriteJSON helpers
- `internal/controlplane/store.go` - Store with Update/List for all resources, cursor encode/decode, AI model and token budget CRUD
- `internal/controlplane/store_test.go` - Unit tests for cursor encoding/decoding and buildPagedResponse

## Decisions Made
- Store wraps pgxpool.Pool directly rather than embedding ConfigStore, since control plane queries differ from data plane patterns
- Cursor uses base64(RFC3339Nano|UUID) format, decoded via SplitN for robustness
- Fetch limit+1 rows to derive has_more flag without a separate COUNT query
- AI model deletion is soft (is_active=false) to preserve references; token budget deletion is hard since budgets are ephemeral
- Generic buildPagedResponse[T] with cursorFn callback avoids code duplication across resource types

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Store layer ready for handler wiring in 06-02
- DTOs ready for request parsing in handler functions
- Error helpers ready for consistent error responses across all endpoints

---
*Phase: 06-control-plane-api*
*Completed: 2026-03-21*
