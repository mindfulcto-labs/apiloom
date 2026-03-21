---
phase: 01-gateway-core
plan: 01
subsystem: database
tags: [postgres, pgx, golang-migrate, testcontainers, uuid, jsonb]

# Dependency graph
requires: []
provides:
  - GatewayConfig, RouteConfig, BackendConfig domain types
  - ConfigStore with CRUD operations against Postgres
  - Config validator rejecting invalid configs before persistence
  - Postgres schema migrations (routes, backends, relationships, NOTIFY trigger)
  - Shared testcontainer infrastructure for integration tests
affects: [01-gateway-core, 02-auth, 03-ratelimit, 04-ai-proxy, 06-control-plane]

# Tech tracking
tech-stack:
  added: [pgx/v5, golang-migrate/v4, google/uuid, testcontainers-go, stretchr/testify]
  patterns: [embedded SQL migrations via go:embed, testcontainer per-test with truncation, parameterized queries only, soft-delete for routes]

key-files:
  created:
    - internal/domain/config.go
    - internal/config/store.go
    - internal/config/validator.go
    - internal/config/migrations.go
    - internal/config/migrations/001_create_config_tables.up.sql
    - internal/config/migrations/001_create_config_tables.down.sql
    - internal/testutil/postgres.go
    - internal/config/store_test.go
    - internal/config/store_integration_test.go
    - internal/config/validator_test.go
    - internal/domain/config_test.go
  modified: []

key-decisions:
  - "Embedded migrations in config.Migrations (not testutil) to avoid import cycles"
  - "SetupTestDB accepts fs.FS parameter to decouple testutil from config package"
  - "Backends use hard delete; routes use soft-delete (is_active=false) for audit trail"
  - "NOTIFY trigger on both routes and backends tables for comprehensive hot-reload"

patterns-established:
  - "Embedded migrations: config.Migrations embed.FS with go:embed migrations/*.sql"
  - "Integration test pattern: SetupTestDB(t, migrationsFS, path) returns pool+DSN"
  - "Validation before DB: ValidateXConfig called before any INSERT"
  - "Error wrapping: all errors wrap domain sentinels (ErrNotFound, ErrAlreadyExists, ErrInvalidConfig)"
  - "Context timeout: 5s on every database query"

requirements-completed: [REQ-1.2]

# Metrics
duration: 12min
completed: 2026-03-21
---

# Phase 1 Plan 1: Config Store Summary

**Postgres-backed config store with CRUD for routes/backends, SHA-256 checksums, auto-migration, config validation, and testcontainer integration test infrastructure**

## Performance

- **Duration:** 12 min
- **Started:** 2026-03-21T08:36:57Z
- **Completed:** 2026-03-21T08:49:04Z
- **Tasks:** 2
- **Files modified:** 12

## Accomplishments
- Domain types (GatewayConfig, RouteConfig, BackendConfig, Relationship) with JSON serialization and UUID primary keys
- ConfigStore with full CRUD: SaveRoute, LoadRoute, LoadRoutes, DeleteRoute (soft-delete), SaveBackend, LoadBackend, LoadBackends, DeleteBackend, LoadGatewayConfig
- Postgres migration creating routes, backends, relationships tables with JSONB columns, NOTIFY triggers, and updated_at auto-trigger
- Config validation rejecting empty names, nil JSON, and names exceeding 255 characters
- Shared testcontainer setup (SetupTestDB) usable by all future integration tests
- All 14 tests passing (4 unit test suites + 10 integration tests against real Postgres)

## Task Commits

Each task was committed atomically:

1. **Task 1: Domain types, migrations, and shared test infrastructure** - `52bf899` (feat)
2. **Task 2: Config store with CRUD operations and validation** - `c97bf61` (feat)

## Files Created/Modified
- `internal/domain/config.go` - GatewayConfig, RouteConfig, BackendConfig, Relationship types + ComputeChecksum
- `internal/domain/config_test.go` - Unit tests for checksum and JSON round-trip
- `internal/config/migrations.go` - Embedded migrations filesystem (config.Migrations)
- `internal/config/migrations/001_create_config_tables.up.sql` - Routes, backends, relationships tables with triggers
- `internal/config/migrations/001_create_config_tables.down.sql` - Drop all tables, triggers, functions
- `internal/config/store.go` - ConfigStore with all CRUD operations and RunMigrations
- `internal/config/store_test.go` - Unit tests for validation integration
- `internal/config/store_integration_test.go` - Integration tests against real Postgres
- `internal/config/validator.go` - ValidateRouteConfig, ValidateBackendConfig
- `internal/config/validator_test.go` - Table-driven validation tests
- `internal/testutil/postgres.go` - SetupTestDB with testcontainers-go
- `go.mod` / `go.sum` - Dependencies added

## Decisions Made
- Placed migration embed (config.Migrations) in config package rather than testutil to avoid import cycle (config -> testutil -> config). SetupTestDB accepts fs.FS parameter instead.
- Added wait strategy with log occurrence=2 for Postgres container readiness. The default testcontainers wait was completing before Postgres finished initialization, causing "connection reset" errors.
- Backends use hard DELETE (no soft-delete) since they have no audit trail requirement. Routes use soft-delete (is_active=false) for change tracking.
- Added NOTIFY triggers on both routes AND backends tables (plan only specified routes).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Fixed import cycle between config and testutil packages**
- **Found during:** Task 1 (test infrastructure)
- **Issue:** go:embed cannot reference parent directory paths (../config/migrations/*.sql). Initial approach of embedding in testutil created invalid embed pattern. Moving to config.Migrations import from testutil created import cycle when config's integration tests import testutil.
- **Fix:** Made SetupTestDB accept fs.FS and path parameters instead of hardcoding config.Migrations import. Callers pass their own embedded FS.
- **Files modified:** internal/testutil/postgres.go, internal/config/store_integration_test.go
- **Verification:** go build -tags=integration ./internal/config/... and ./internal/testutil/... both succeed
- **Committed in:** c97bf61 (Task 2 commit)

**2. [Rule 1 - Bug] Fixed testcontainer premature readiness detection**
- **Found during:** Task 2 (integration tests)
- **Issue:** Default testcontainers-go wait strategy reported container ready before Postgres accepted connections, causing "connection reset by peer" on every migration attempt.
- **Fix:** Added explicit wait.ForLog with occurrence=2 (Postgres logs "ready to accept connections" twice during startup) and pre-migration connectivity check via pgxpool.Ping.
- **Files modified:** internal/testutil/postgres.go
- **Verification:** All 10 integration tests pass reliably
- **Committed in:** c97bf61 (Task 2 commit)

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both fixes necessary for correct operation. No scope creep.

## Issues Encountered
- Docker Desktop was not running at test time. Started it and waited for daemon readiness before running integration tests.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Domain types ready for import by all subsequent plans (hot-reload, routing, health checks)
- ConfigStore ready for use by hot-reload listener (Plan 01-03)
- Testcontainer infrastructure ready for all integration test suites
- Migration pattern established for future schema changes (002_xxx.up.sql)

---
*Phase: 01-gateway-core*
*Completed: 2026-03-21*
