---
phase: 06-control-plane-api
plan: 04
subsystem: api
tags: [chi, openapi, graceful-shutdown, errgroup, rest-api]

requires:
  - phase: 06-control-plane-api/02
    provides: CRUD handlers for routes, backends
  - phase: 06-control-plane-api/03
    provides: CRUD handlers for consumers, AI models, token budgets, status
provides:
  - Control plane binary with chi router mounting all handlers under /api/v1/
  - Graceful shutdown with errgroup and SIGTERM/SIGINT handling
  - OpenAPI 3.0 spec documenting all ~30 endpoints
  - poolStatusDB for health check endpoint
  - Nop store implementations for handler testing without database
affects: [07-cli, 08-testing]

tech-stack:
  added: []
  patterns: [chi-router-wiring, errgroup-lifecycle, nop-store-testing]

key-files:
  created:
    - internal/controlplane/server.go
    - internal/controlplane/server_nop.go
    - internal/controlplane/server_test.go
    - api/openapi/v1.yaml
  modified:
    - cmd/controlplane/main.go

key-decisions:
  - "NewServer accepts pool+version+startTime; creates configStore and cpStore internally"
  - "Nop store implementations return empty lists for GET, errors for mutations -- allows httptest without DB"
  - "poolStatusDB uses hardcoded table-name switch to prevent SQL injection in CountActive"
  - "Control plane uses FLEXCP_DSN (fallback FLEXGW_DSN) and FLEXCP_ADDR (default :8081)"

patterns-established:
  - "Server struct pattern: NewServer creates all handlers, Handler() returns chi mux"
  - "Nop store pattern: interface implementations that return safe defaults for testing"

requirements-completed: [REQ-6.1]

duration: 5min
completed: 2026-03-21
---

# Phase 6 Plan 4: Server Wiring & OpenAPI Spec Summary

**Control plane binary fully wired with chi router, all 5 handler groups mounted under /api/v1/, graceful shutdown via errgroup, and 1346-line OpenAPI 3.0 spec**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T17:07:18Z
- **Completed:** 2026-03-21T17:12:27Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Control plane binary compiles and starts with Postgres, migrations, and all REST handlers
- Chi middleware stack: RequestID, RealIP, Logger, Recoverer, Timeout(30s)
- Graceful shutdown on SIGTERM/SIGINT with 3s K8s propagation wait + 10s drain
- OpenAPI 3.0.3 spec covering routes, backends, consumers, API keys, AI models, token budgets, and status

## Task Commits

Each task was committed atomically:

1. **Task 1: Control plane server and binary wiring (RED)** - `9fd0639` (test)
2. **Task 1: Control plane server and binary wiring (GREEN)** - `7ff832c` (feat)
3. **Task 2: OpenAPI 3.0 specification** - `fb81e3f` (feat)

## Files Created/Modified
- `internal/controlplane/server.go` - Server struct with NewServer and Handler() wiring all handlers into chi router
- `internal/controlplane/server_nop.go` - Nop store implementations and poolStatusDB for testing without database
- `internal/controlplane/server_test.go` - Tests verifying all route groups are mounted and respond correctly
- `cmd/controlplane/main.go` - Full binary entry point with Postgres pool, migrations, graceful shutdown
- `api/openapi/v1.yaml` - OpenAPI 3.0.3 spec documenting all control plane endpoints

## Decisions Made
- NewServer creates configStore and cpStore internally from pool, keeping constructor simple
- Nop stores return empty PagedResponse for list endpoints, errors for mutations -- allows handler testing via httptest without any database
- poolStatusDB uses a switch on table name rather than string interpolation to prevent SQL injection
- Binary reads FLEXCP_DSN with fallback to FLEXGW_DSN for backward compatibility

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Phase 6 (Control Plane API) is fully complete: store, handlers, DTOs, status, server wiring, and OpenAPI spec
- All endpoints documented and compilable; ready for CLI (Phase 7) or integration testing (Phase 8)

---
*Phase: 06-control-plane-api*
*Completed: 2026-03-21*
