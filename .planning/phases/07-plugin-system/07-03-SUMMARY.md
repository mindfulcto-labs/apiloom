---
phase: 07-plugin-system
plan: 03
subsystem: plugin-lifecycle
tags: [postgres, plugin-registry, rest-api, block-chain, crud, pagination]

requires:
  - phase: 07-plugin-system
    provides: "Block interface in pkg/flex and gRPC plugin adapter"
  - phase: 06-control-plane
    provides: "Control plane server, handler patterns, cursor pagination"
provides:
  - "Postgres plugins table via migration 008"
  - "PostgresStore with full CRUD and cursor pagination"
  - "Plugin Registry with factory-based Block instantiation and ordering"
  - "REST API for plugin management (7 endpoints)"
affects: [plugin-loader, grpc-plugin-host, gateway-wiring, config-reload]

tech-stack:
  added: []
  patterns: ["PluginStore interface in consumer package", "Registry factory pattern for native plugins", "gRPC placeholder block for future host"]

key-files:
  created:
    - internal/config/migrations/008_create_plugins.up.sql
    - internal/config/migrations/008_create_plugins.down.sql
    - internal/plugin/store.go
    - internal/plugin/store_test.go
    - internal/plugin/registry.go
    - internal/plugin/registry_test.go
    - internal/controlplane/handler_plugins.go
    - internal/controlplane/handler_plugins_test.go
  modified:
    - internal/controlplane/server.go
    - internal/controlplane/server_nop.go

key-decisions:
  - "PluginStore interface defined in internal/plugin (consumer) per project convention"
  - "List supports dynamic filtering by is_enabled and plugin_type via parameterized query building"
  - "gRPC plugins get placeholder pass-through block until gRPC host is wired in later plan"
  - "PATCH semantics for plugin update: config and ordering updated independently"
  - "Plugin routes registered via RegisterPluginRoutes helper matching existing handler patterns"

patterns-established:
  - "Plugin lifecycle: Register factory -> LoadFromStore -> Blocks() for block chain"
  - "Enable/disable via dedicated endpoints; takes effect on next Reload()"
  - "Ordering integer controls plugin position in block chain pipeline"

requirements-completed: [REQ-7.3]

duration: 5min
completed: 2026-03-21
---

# Phase 7 Plan 3: Plugin Lifecycle Management Summary

**Postgres-backed plugin store with in-memory registry producing ordered Block slices, and 7-endpoint REST API for plugin CRUD with enable/disable and ordering**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-21T17:30:00Z
- **Completed:** 2026-03-21T17:35:00Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- Migration 008 creates plugins table with type/target constraints, ordering, and NOTIFY trigger for hot reload
- PostgresStore implements full CRUD with cursor-based pagination and filtering by enabled/type
- Registry loads enabled plugins from store, instantiates Blocks via registered factories, sorts by ordering
- Control plane REST API exposes POST, GET (list+single), PATCH (config/ordering), DELETE, enable, disable

## Task Commits

Each task was committed atomically:

1. **Task 1: Postgres migration and plugin store** - `9790b3e` (feat)
2. **Task 2: Plugin registry and control plane API handlers** - `e246133` (feat)

## Files Created/Modified
- `internal/config/migrations/008_create_plugins.up.sql` - Plugins table with type check, target scope, ordering, NOTIFY trigger
- `internal/config/migrations/008_create_plugins.down.sql` - Drop plugins table and trigger
- `internal/plugin/store.go` - PostgresStore with CRUD, cursor pagination, dynamic filtering
- `internal/plugin/store_test.go` - Integration tests with testcontainers Postgres
- `internal/plugin/registry.go` - Registry with factory registration, store loading, ordered Block output
- `internal/plugin/registry_test.go` - Unit tests for ordering, reload, gRPC placeholder, missing factory
- `internal/controlplane/handler_plugins.go` - REST handlers for plugin CRUD with validation
- `internal/controlplane/handler_plugins_test.go` - Unit tests for all 7 endpoints with mock store
- `internal/controlplane/server.go` - Wired plugin routes into /api/v1/plugins
- `internal/controlplane/server_nop.go` - Added nopPluginStore for nil-pool testing

## Decisions Made
- PluginStore interface in internal/plugin per interfaces-in-consumer convention
- Dynamic query building for List filters using parameterized args (no string interpolation)
- gRPC plugins get a placeholder pass-through Block until gRPC plugin host is wired
- PATCH /plugins/{id} handles config and ordering updates independently
- Plugin routes use RegisterPluginRoutes helper matching existing handler wiring patterns

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Plugin store and registry ready for gateway wiring (connecting to block chain)
- Registry.Reload() available for config hot-reload integration
- REST API ready for CLI (fgctl) and dashboard consumption
- gRPC placeholder blocks in place for when gRPC plugin host is implemented

## Self-Check: PASSED

- All 10 files verified present on disk
- Commit 9790b3e verified in git log
- Commit e246133 verified in git log

---
*Phase: 07-plugin-system*
*Completed: 2026-03-21*
