---
phase: v02-01-multi-tenancy
plan: 04
subsystem: cli
tags: [yaml, declarative, gitops, cobra, diff, apply, export]

requires:
  - phase: v02-01-03
    provides: "Cobra CLI skeleton with root command, flags, and OpenAPI import"
provides:
  - "Declarative YAML config schema (GatewayManifest)"
  - "Diff engine comparing desired vs actual state"
  - "Apply engine executing create/update/delete against control plane"
  - "fgctl apply, export, and diff CLI commands"
  - "ControlPlaneClient implementing declarative.APIClient"
affects: [v02-02-portal, v02-03-operator]

tech-stack:
  added: [gopkg.in/yaml.v3]
  patterns: [declarative-config, diff-apply-pattern, json-normalized-comparison]

key-files:
  created:
    - internal/declarative/types.go
    - internal/declarative/diff.go
    - internal/declarative/apply.go
    - internal/declarative/diff_test.go
    - internal/declarative/apply_test.go
    - cmd/fgctl/client.go
    - cmd/fgctl/apply.go
    - cmd/fgctl/export.go
    - cmd/fgctl/diff.go
    - cmd/fgctl/apply_test.go
    - cmd/fgctl/export_test.go
    - cmd/fgctl/diff_test.go
  modified: []

key-decisions:
  - "APIClient interface uses name-based operations (not UUID) for declarative config management"
  - "Diff uses JSON normalization for config comparison to handle type differences across parsers"
  - "Apply executes in ordered phases: create backends, update backends, create/update routes, delete routes, delete backends"

patterns-established:
  - "Declarative config: GatewayManifest YAML schema with apiVersion/kind/metadata/spec structure"
  - "Diff-apply pattern: compute diff then execute, with dry-run support"
  - "Constructor functions (newApplyCmd) to avoid Cobra initialization cycles"

requirements-completed: [MT-1.5]

duration: 5min
completed: 2026-03-21
---

# Phase v02-01 Plan 04: Declarative Config CLI Summary

**YAML-based declarative config management with diff/apply engine and fgctl apply, export, diff commands**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T23:14:55Z
- **Completed:** 2026-03-21T23:20:43Z
- **Tasks:** 2
- **Files modified:** 12

## Accomplishments
- Declarative YAML schema (GatewayManifest) supporting routes and backends with arbitrary config
- Diff engine that correctly identifies create/update/delete by matching on name with JSON-normalized config comparison
- Apply engine that executes changes in dependency-safe order (backends before routes on create, routes before backends on delete)
- Three CLI commands: apply -f, export -o, diff -f with proper flag validation
- ControlPlaneClient implementing declarative.APIClient with pagination support
- Full TDD test coverage: YAML round-trip, diff scenarios, apply with mock client, idempotent apply, error collection

## Task Commits

Each task was committed atomically:

1. **Task 1: Declarative config types and diff/apply engine** - `f1e1973` (feat)
2. **Task 2: fgctl apply, export, and diff CLI commands** - `9201f71` (feat)

## Files Created/Modified
- `internal/declarative/types.go` - GatewayManifest YAML schema types, parse/write/marshal functions
- `internal/declarative/diff.go` - Diff engine comparing desired vs actual state by name
- `internal/declarative/apply.go` - Apply engine with APIClient interface and phased execution
- `internal/declarative/diff_test.go` - Table-driven tests for YAML round-trip and diff scenarios
- `internal/declarative/apply_test.go` - Mock API client tests for apply, idempotency, and error collection
- `cmd/fgctl/client.go` - ControlPlaneClient implementing declarative.APIClient with HTTP and pagination
- `cmd/fgctl/apply.go` - fgctl apply command with -f, --dry-run, --delete flags
- `cmd/fgctl/export.go` - fgctl export command with -o and --format flags
- `cmd/fgctl/diff.go` - fgctl diff command with exit code 0/1 for CI usage
- `cmd/fgctl/apply_test.go` - Flag validation and manifest parsing tests
- `cmd/fgctl/export_test.go` - Org flag validation and command existence tests
- `cmd/fgctl/diff_test.go` - Flag validation and command existence tests

## Decisions Made
- APIClient interface uses name-based operations rather than UUID-based, since declarative config identifies resources by name
- JSON normalization for config comparison handles type differences between YAML and JSON parsers (e.g., int vs float64)
- Apply executes in five ordered phases to respect backend-route dependency order
- Used constructor functions (newApplyCmd, newExportCmd, newDiffCmd) instead of package-level var+init to avoid Cobra initialization cycles

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Fixed Cobra initialization cycle**
- **Found during:** Task 2 (CLI commands)
- **Issue:** Package-level var with RunE referencing the command variable caused initialization cycle
- **Fix:** Changed to constructor functions (newApplyCmd etc.) that return *cobra.Command
- **Files modified:** cmd/fgctl/apply.go, cmd/fgctl/export.go, cmd/fgctl/diff.go
- **Verification:** go build ./cmd/fgctl/ succeeds
- **Committed in:** 9201f71 (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Structural fix required for Go compilation. No scope creep.

## Issues Encountered
None beyond the initialization cycle fix documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Multi-tenancy foundation phase is complete (all 4 plans done)
- Declarative config management enables GitOps workflows
- Export output feeds directly into apply for round-trip operations
- Ready for portal, operator, or next milestone phases

---
*Phase: v02-01-multi-tenancy*
*Completed: 2026-03-21*
