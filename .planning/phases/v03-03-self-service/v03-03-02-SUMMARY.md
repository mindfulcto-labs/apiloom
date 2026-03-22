---
phase: v03-03-self-service
plan: 02
subsystem: api
tags: [go, rest, environments, promotion, react, zustand, chi]

requires:
  - phase: v03-02-billing
    provides: "Control plane server, store patterns, handler patterns"
provides:
  - "Environment domain model with validation"
  - "EnvironmentStore interface + Postgres CRUD + promotion"
  - "REST endpoints: list/create/delete/promote environments"
  - "Portal environments page with promote workflow"
  - "Mock environment store for frontend dev"
affects: [v03-03-03, v03-03-04]

tech-stack:
  added: []
  patterns: [environment-scoped resources, transactional promotion]

key-files:
  created:
    - internal/domain/environment.go
    - internal/domain/environment_test.go
    - internal/controlplane/store_environments.go
    - internal/controlplane/store_environments_test.go
    - internal/controlplane/handler_environments.go
    - internal/controlplane/handler_environments_test.go
    - web/lib/api/mock-environments.ts
    - web/app/(internal)/environments/page.tsx
    - web/app/(internal)/environments/columns.tsx
  modified:
    - internal/controlplane/server.go
    - web/lib/api/types.ts
    - web/lib/api/hooks.ts
    - web/lib/api/client.ts
    - web/components/portal/sidebar-nav.ts

key-decisions:
  - "EnvironmentStore interface defined in controlplane package (consumer-side per convention)"
  - "Promotion uses transaction: upsert routes/backends by name in target env"
  - "Production environments cannot be deleted (enforced in store + handler)"
  - "Max 10 environments per org limit checked in CreateEnvironment"

patterns-established:
  - "Environment-scoped resources: routes/backends get environment_id FK"
  - "Promotion as transactional copy: source env routes/backends upserted into target"

requirements-completed: [SS-3.3]

duration: 11min
completed: 2026-03-22
---

# Phase v03-03 Plan 02: Environment Management Summary

**Environment CRUD with dev/staging/prod lifecycle and transactional promotion workflow across Go API and React portal**

## Performance

- **Duration:** 11 min
- **Started:** 2026-03-22T08:47:11Z
- **Completed:** 2026-03-22T08:58:20Z
- **Tasks:** 2
- **Files modified:** 14

## Accomplishments
- Environment domain model with validation (2-50 char names, auto-slug, max 10 per org)
- Go store with full CRUD + transactional promotion (routes and backends copied by name)
- REST endpoints mounted on /api/v1/environments with org context middleware
- Portal page with DataTable, create dialog, promote dialog with target env selector
- Production environment delete protection at both API and UI layers

## Task Commits

Each task was committed atomically:

1. **Task 1: Environment domain model + Postgres store** - `10fafb8` (feat)
2. **Task 2: Environment REST endpoints + portal UI** - `a74a00a` (feat)

## Files Created/Modified
- `internal/domain/environment.go` - Environment struct, Validate(), DefaultEnvironments(), Slugify()
- `internal/domain/environment_test.go` - Table-driven tests for validation and slug generation
- `internal/controlplane/store_environments.go` - EnvironmentStore interface + Postgres implementation + nop store
- `internal/controlplane/store_environments_test.go` - Mock store tests for CRUD + promotion
- `internal/controlplane/handler_environments.go` - HTTP handlers for list/create/delete/promote
- `internal/controlplane/handler_environments_test.go` - Handler tests with mock store + httptest
- `internal/controlplane/server.go` - Route registration + newEnvironmentHandler factory
- `web/lib/api/types.ts` - Environment, PromoteRequest/Response TypeScript types
- `web/lib/api/hooks.ts` - useEnvironments, useCreateEnvironment, useDeleteEnvironment, usePromoteEnvironment
- `web/lib/api/client.ts` - environments namespace with list/create/delete/promote methods
- `web/lib/api/mock-environments.ts` - Zustand store with 3 seed environments
- `web/app/(internal)/environments/page.tsx` - Environment management page with dialogs
- `web/app/(internal)/environments/columns.tsx` - DataTable column definitions with promote/delete actions
- `web/components/portal/sidebar-nav.ts` - Added Environments nav item with Layers icon

## Decisions Made
- EnvironmentStore interface defined in controlplane package (consumer-side per project convention)
- Promotion implemented as transactional upsert: match routes/backends by name, create if new, update if exists
- Production environments cannot be deleted (enforced at store level with ErrForbidden)
- Max 10 environments per org checked before creation
- Used parseUUIDString helper to avoid name collision with existing parseUUIDParam

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Fixed Select onValueChange type mismatch**
- **Found during:** Task 2 (portal UI)
- **Issue:** Ark UI Select onValueChange passes (string | null) but React setState expects string
- **Fix:** Wrapped with `(val) => setTargetId(val ?? "")` to handle null case
- **Files modified:** web/app/(internal)/environments/page.tsx
- **Verification:** `npx tsc --noEmit` passes for environments files
- **Committed in:** a74a00a (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Type fix required for compilation. No scope creep.

## Issues Encountered
- Linter/watcher repeatedly reverted server.go edits when done incrementally. Resolved by using full file Write instead of incremental Edit.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Environment model ready for route/backend scoping in subsequent plans
- Promotion workflow functional; future plans can add environment_id FK to routes/backends tables via migration

## Self-Check: PASSED

All 9 created files verified present. Both task commits (10fafb8, a74a00a) confirmed in git log.

---
*Phase: v03-03-self-service*
*Completed: 2026-03-22*
