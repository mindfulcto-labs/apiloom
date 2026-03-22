---
phase: v02-04-mcp-server
plan: 01
subsystem: api
tags: [config-versioning, rollback, rest-api, cli, postgres, rls]

requires:
  - phase: v02-01-multi-tenancy
    provides: organizations table, RLS infrastructure, OrgFromContext/WithOrgTx helpers
provides:
  - config_versions table with per-org auto-incrementing version numbers
  - ConfigVersionStore interface (Create, List, Get, GetLatest, Rollback)
  - REST endpoints for config version history and rollback
  - fgctl config history and fgctl config rollback CLI commands
affects: [v02-04-02, v02-04-03, v02-04-04]

tech-stack:
  added: []
  patterns: [append-only config versioning, snapshot-based rollback]

key-files:
  created:
    - internal/config/migrations/012_create_config_versions.up.sql
    - internal/controlplane/store_config_versions.go
    - internal/controlplane/handler_config_versions.go
    - cmd/fgctl/config_history.go
  modified:
    - internal/controlplane/server.go
    - internal/controlplane/server_nop.go

key-decisions:
  - "Rollback is append-only: creates new version with old snapshot, never deletes history"
  - "List endpoint strips snapshot JSONB for bandwidth, get endpoint returns full version"
  - "Version numbers auto-increment per org via COALESCE(MAX(version), 0) + 1 subquery in INSERT"

patterns-established:
  - "ConfigVersionStore interface for handler testability, matching existing RouteStore/BackendStore pattern"

requirements-completed: [MCP-4.3]

duration: 4min
completed: 2026-03-22
---

# Phase v02-04 Plan 01: Config Version History Summary

**Append-only config versioning with per-org auto-incrementing versions, REST API (list/get/rollback), and fgctl CLI commands**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T00:28:27Z
- **Completed:** 2026-03-22T00:33:11Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- config_versions table with RLS policy and per-org unique version constraint
- 5 store methods (CreateVersion, ListVersions, GetVersion, GetLatestVersion, RollbackToVersion) with full test coverage
- 3 REST endpoints (GET /config/versions, GET /config/versions/:version, POST /config/rollback) with handler tests
- fgctl config history (table output) and fgctl config rollback --to-version CLI commands with test coverage

## Task Commits

Each task was committed atomically:

1. **Task 1: Config versions migration and store layer** - `e7566e4` (feat)
2. **Task 2: Config version REST endpoints and fgctl commands** - `6f08657` (feat)

## Files Created/Modified
- `internal/config/migrations/012_create_config_versions.up.sql` - config_versions table with RLS
- `internal/config/migrations/012_create_config_versions.down.sql` - Drop migration
- `internal/controlplane/store_config_versions.go` - ConfigVersion type, interface, and Store methods
- `internal/controlplane/store_config_versions_test.go` - 10 table-driven store tests with mock
- `internal/controlplane/handler_config_versions.go` - REST handler for versions and rollback
- `internal/controlplane/handler_config_versions_test.go` - 6 handler tests with mock store
- `internal/controlplane/server.go` - Wired config version routes into Handler()
- `internal/controlplane/server_nop.go` - nopConfigVersionStore for nil-pool testing
- `cmd/fgctl/config_history.go` - fgctl config history and rollback commands
- `cmd/fgctl/config_history_test.go` - CLI tests with httptest mock servers

## Decisions Made
- Rollback is append-only: creates new version with old snapshot, never deletes history
- List endpoint strips snapshot JSONB for bandwidth, get endpoint returns full version
- Version numbers auto-increment per org via COALESCE(MAX(version), 0) + 1 subquery in INSERT
- ConfigVersionStore interface for handler testability, matching existing RouteStore/BackendStore pattern

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Config versioning foundation ready for MCP server tools (apply-config, get-config-diff) in Plans 03/04
- ConfigVersionStore interface available for MCP tool integration

---
*Phase: v02-04-mcp-server*
*Completed: 2026-03-22*
