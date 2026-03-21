---
phase: v02-01-multi-tenancy
plan: 03
subsystem: cli
tags: [cobra, openapi, kin-openapi, cli, importer]

# Dependency graph
requires:
  - phase: v02-01-02
    provides: "Org-scoped config stores and control plane API endpoints"
provides:
  - "Cobra CLI framework with persistent --api-url and --org flags"
  - "OpenAPI 3.x parser generating RouteSpec and BackendSpec"
  - "fgctl import openapi command with dry-run mode"
affects: [v02-01-04]

# Tech tracking
tech-stack:
  added: [github.com/spf13/cobra, github.com/getkin/kin-openapi]
  patterns: [cobra-subcommand-tree, openapi-to-lura-config-mapping]

key-files:
  created:
    - cmd/fgctl/root.go
    - cmd/fgctl/version.go
    - cmd/fgctl/import.go
    - cmd/fgctl/import_test.go
    - internal/importer/openapi.go
    - internal/importer/openapi_test.go
    - testdata/petstore.yaml
  modified:
    - cmd/fgctl/main.go
    - go.mod
    - go.sum

key-decisions:
  - "kin-openapi library for OpenAPI parsing (supports 3.0 and 3.1, well-maintained)"
  - "Route config uses Lura-compatible JSON structure (endpoint, method, backend host array)"
  - "Backend names derived from server URL hostname, route names from operationId or method+path"
  - "Swagger 2.x rejected with migration link rather than silent failure"

patterns-established:
  - "Cobra subcommand pattern: rootCmd -> importCmd -> importOpenapiCmd"
  - "Importer package is pure (no HTTP calls) -- CLI handles API interaction"
  - "X-Organization-ID header for org-scoped control plane requests"

requirements-completed: [MT-1.4]

# Metrics
duration: 4min
completed: 2026-03-21
---

# Phase v02-01 Plan 03: fgctl CLI & OpenAPI Import Summary

**Cobra CLI framework with OpenAPI 3.x import command using kin-openapi, generating Lura-compatible route and backend configs**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-21T23:08:45Z
- **Completed:** 2026-03-21T23:12:46Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- OpenAPI 3.x parser that converts specs into FlexGateway RouteSpec and BackendSpec slices
- Cobra-based CLI with persistent --api-url and --org flags, version subcommand, and import openapi subcommand
- Dry-run mode that previews routes and backends without API calls
- Idempotent import: 409 Conflict responses logged as warnings and skipped

## Task Commits

Each task was committed atomically:

1. **Task 1: OpenAPI parser (RED)** - `bf45b55` (test)
2. **Task 1: OpenAPI parser (GREEN)** - `65f8b27` (feat)
3. **Task 2: Cobra CLI and import command** - `c330b6e` (feat)

## Files Created/Modified
- `internal/importer/openapi.go` - OpenAPI 3.x parser producing RouteSpec/BackendSpec
- `internal/importer/openapi_test.go` - 10 unit tests covering parse, naming, errors
- `cmd/fgctl/root.go` - Cobra root command with persistent flags
- `cmd/fgctl/version.go` - Version subcommand
- `cmd/fgctl/import.go` - Import openapi subcommand with dry-run and prefix flags
- `cmd/fgctl/import_test.go` - 6 tests for command tree, org requirement, dry-run
- `cmd/fgctl/main.go` - Replaced stub with Cobra entrypoint
- `testdata/petstore.yaml` - Sample petstore spec for verification

## Decisions Made
- Used kin-openapi (github.com/getkin/kin-openapi) for spec parsing -- supports both OpenAPI 3.0 and 3.1, handles validation
- Route config JSON matches Lura endpoint structure (endpoint, method, backend host array, url_pattern)
- Backend names sanitized from server URL hostname (e.g., "api.example.com" becomes "api-example-com")
- Swagger 2.x specs rejected with a helpful error pointing to converter.swagger.io
- Importer package kept pure (no HTTP) -- CLI layer handles all API interaction

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed test specs missing path parameter definitions**
- **Found during:** Task 1 (GREEN phase)
- **Issue:** Test OpenAPI specs with path params like `/users/{id}` lacked parameter definitions, causing kin-openapi validation to reject them
- **Fix:** Added proper parameter definitions (name, in, required, schema) to multiPathSpec and noOperationIDSpec test fixtures
- **Files modified:** internal/importer/openapi_test.go
- **Verification:** All 10 tests pass
- **Committed in:** 65f8b27 (GREEN commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Test fixture correction only, no scope change.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Cobra CLI framework established for Plan 04's declarative commands (fgctl apply, fgctl get)
- OpenAPI importer ready for customer API onboarding (60 APIs)
- Import command posts to control plane API endpoints established in Plan 02

---
*Phase: v02-01-multi-tenancy*
*Completed: 2026-03-21*
