---
phase: v03-03-self-service
plan: 04
subsystem: api
tags: [versioning, canary, semver, diff-engine, gateway-block]

requires:
  - phase: v03-03-02
    provides: Environment model and store for route scoping
provides:
  - APIVersion domain type with semver validation and config snapshots
  - ConfigDiff engine for structured JSON comparison
  - Breaking change detection and migration note generation
  - CanaryConfig domain type for weight-based traffic splitting
  - APIVersionStore and Postgres implementation
  - REST endpoints for version CRUD and canary management
  - CanaryBlock gateway middleware (Block interface) with crypto/rand routing
  - Version history UI with diff viewer and canary slider
affects: [v03-03-self-service, gateway-blocks, route-management]

tech-stack:
  added: [crypto/rand for canary routing]
  patterns: [Block interface for canary middleware, recursive JSON diff, semver validation regex]

key-files:
  created:
    - internal/domain/api_version.go
    - internal/domain/api_version_test.go
    - internal/controlplane/store_api_versions.go
    - internal/controlplane/store_api_versions_test.go
    - internal/controlplane/handler_api_versions.go
    - internal/controlplane/handler_api_versions_test.go
    - internal/gateway/canary.go
    - internal/gateway/canary_test.go
    - web/lib/api/mock-api-versions.ts
    - web/app/(internal)/routes/[id]/versions/page.tsx
  modified:
    - internal/controlplane/server.go
    - web/lib/api/types.ts
    - web/lib/api/hooks.ts
    - web/lib/api/client.ts

key-decisions:
  - "Renamed Store methods to ListAPIVersions/CreateAPIVersion/GetAPIVersion to avoid collision with existing ConfigVersionStore"
  - "CanaryBlock fails open (non-security feature) -- routes to primary on config/version lookup errors"
  - "crypto/rand for canary weight selection per security rules (never math/rand)"
  - "Version create endpoint accepts config in request body rather than reading from route store for handler testability"

patterns-established:
  - "Recursive JSON diff with prefix-based key paths for nested config comparison"
  - "CanaryBlock as Block interface implementation following UsageBlock pattern"
  - "Weight distribution test over 1000 iterations with InDelta assertion for statistical validation"

requirements-completed: [SS-3.4, SS-3.5]

duration: 13min
completed: 2026-03-22
---

# Phase v03-03 Plan 04: API Versioning + Canary Routing Summary

**Semver-tagged API versions with recursive JSON diff engine, auto-generated migration notes, and weight-based canary routing via Block interface**

## Performance

- **Duration:** 13 min
- **Started:** 2026-03-22T09:05:26Z
- **Completed:** 2026-03-22T09:18:13Z
- **Tasks:** 2
- **Files modified:** 14

## Accomplishments
- APIVersion domain model validates semver tags and snapshots route configs
- DiffConfigs recursively compares JSON configs, detecting added/removed/changed fields including nested paths
- Breaking change detection (removed fields, type changes) with auto-generated migration notes
- CanaryBlock implements the Block interface for weight-based traffic splitting using crypto/rand
- Version history page with color-coded diff viewer, migration notes, and interactive canary weight slider
- Full test coverage: domain validation, handler endpoints with mock stores, canary weight distribution (1000 iterations)

## Task Commits

Each task was committed atomically:

1. **Task 1: API version domain model + store + diff engine** - `8520923` (feat)
2. **Task 2: Version endpoints + canary middleware + version history UI** - `0a9cafb` (feat)

## Files Created/Modified
- `internal/domain/api_version.go` - APIVersion, CanaryConfig types, DiffConfigs, IsBreakingChange, GenerateMigrationNotes
- `internal/domain/api_version_test.go` - Table-driven tests for validation, diff, breaking detection, migration notes
- `internal/controlplane/store_api_versions.go` - APIVersionStore interface + Postgres impl + nop store
- `internal/controlplane/store_api_versions_test.go` - Mock store + interface verification tests
- `internal/controlplane/handler_api_versions.go` - List/create versions, diff endpoint, canary CRUD
- `internal/controlplane/handler_api_versions_test.go` - Handler tests with mock stores
- `internal/controlplane/server.go` - Registered version/canary routes under /routes/{id}
- `internal/gateway/canary.go` - CanaryBlock with Block interface, crypto/rand weight routing
- `internal/gateway/canary_test.go` - Passthrough, weight distribution, edge cases
- `web/lib/api/types.ts` - APIVersion, ConfigDiff, CanaryConfig, DiffResponse types
- `web/lib/api/hooks.ts` - useRouteVersions, useCreateVersion, useVersionDiff, canary hooks
- `web/lib/api/client.ts` - versions and canary API client methods
- `web/lib/api/mock-api-versions.ts` - Zustand mock store with 3 seed versions
- `web/app/(internal)/routes/[id]/versions/page.tsx` - Version history with diff viewer and canary slider

## Decisions Made
- Renamed Store methods to `ListAPIVersions`/`CreateAPIVersion`/`GetAPIVersion` to avoid name collision with existing `ConfigVersionStore` which uses `ListVersions`/`CreateVersion`/`GetVersion`
- CanaryBlock fails open on errors (routes to primary) because canary is a deployment feature, not a security feature
- Used `crypto/rand` for canary weight selection per security rules
- Version create endpoint accepts config snapshot in request body for handler testability without route store dependency

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Renamed store methods to avoid ConfigVersionStore collision**
- **Found during:** Task 1 (Store implementation)
- **Issue:** Existing `store_config_versions.go` already defines `CreateVersion`, `ListVersions`, `GetVersion` on `*Store` receiver
- **Fix:** Renamed to `CreateAPIVersion`, `ListAPIVersions`, `GetAPIVersion` to avoid method redeclaration
- **Files modified:** `internal/controlplane/store_api_versions.go`, `store_api_versions_test.go`
- **Verification:** `go build ./...` passes clean
- **Committed in:** 8520923 (Task 1 commit)

**2. [Rule 3 - Blocking] Removed RouteConfigStore dependency from handler**
- **Found during:** Task 2 (Handler implementation)
- **Issue:** Plan referenced `RouteConfigStore.GetRoute()` which doesn't exist; existing `RouteConfigStore` has `SaveRoute`/`LoadRoute`/`DeleteRoute`
- **Fix:** Handler accepts config snapshot in request body instead of reading from route store
- **Files modified:** `internal/controlplane/handler_api_versions.go`
- **Verification:** Handler tests pass, TypeScript compile clean
- **Committed in:** 0a9cafb (Task 2 commit)

---

**Total deviations:** 2 auto-fixed (2 blocking)
**Impact on plan:** Both were necessary interface adaptations to fit existing codebase. No scope creep.

## Issues Encountered
None beyond the deviations noted above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Version history and canary routing complete
- Canary config persisted in DB via upsert pattern
- Frontend version page functional with mock data, ready for real API integration
- CanaryBlock ready to be added to gateway block chain when deploying canary features

---
*Phase: v03-03-self-service*
*Completed: 2026-03-22*
