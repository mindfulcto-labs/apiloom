---
phase: v02-01-multi-tenancy
plan: 02
subsystem: database
tags: [postgres, rls, multi-tenancy, pgx, transactions]

requires:
  - phase: v02-01-01
    provides: "Organization table, RLS policies, organization_id columns on all tables"
provides:
  - "Org-scoped store methods across all packages (config, controlplane, plugin, ratelimit)"
  - "SetOrgContext/OrgFromContext/WithOrgTx helpers for RLS session variable management"
  - "OrgContextMiddleware for control plane HTTP API"
  - "NOTIFY payload parsing with organization_id"
  - "RLS isolation integration test proving zero cross-tenant data leakage"
  - "flexgateway_app Postgres role for RLS enforcement"
affects: [v02-01-03, v02-01-04, v02-02, v02-03]

tech-stack:
  added: []
  patterns:
    - "WithOrgTx pattern: every DB query wrapped in transaction with SET LOCAL app.current_org"
    - "OrgFromContext/ContextWithOrg for Go context propagation of org ID"
    - "X-Organization-ID header middleware for control plane API"
    - "OrgScopedKey for rate limit key prefixing"
    - "flexgateway_app non-superuser role for RLS enforcement in tests and production"

key-files:
  created:
    - "internal/config/org_context.go"
    - "internal/config/org_context_test.go"
    - "internal/config/rls_isolation_test.go"
    - "internal/config/migrations/011_force_rls.up.sql"
    - "internal/config/migrations/011_force_rls.down.sql"
  modified:
    - "internal/config/store.go"
    - "internal/config/consumer_store.go"
    - "internal/config/watcher.go"
    - "internal/controlplane/store.go"
    - "internal/controlplane/server.go"
    - "internal/plugin/store.go"
    - "internal/block/ratelimit/store.go"

key-decisions:
  - "SET LOCAL uses string formatting for UUID (Postgres SET doesn't support $1 params) -- safe because uuid.UUID.String() has fixed format"
  - "Created flexgateway_app Postgres role because superusers bypass RLS even with FORCE ROW LEVEL SECURITY"
  - "Org context helpers kept in config package (no circular imports found), avoiding premature extraction to internal/tenant"
  - "Rate limit keys prefixed with org UUID via OrgScopedKey helper for per-org isolation"

patterns-established:
  - "WithOrgTx: standard pattern for all org-scoped DB operations -- begin tx, SET LOCAL app.current_org, execute, commit"
  - "OrgFromContext: every store method extracts org ID from Go context before querying"
  - "Non-superuser testing: RLS integration tests connect as flexgateway_app role, not the migration superuser"

requirements-completed: [MT-1.3]

duration: 18min
completed: 2026-03-21
---

# Phase v02-01 Plan 02: Org-Scoped Stores Summary

**All store methods wrapped with WithOrgTx for RLS enforcement, proven by 15-subtest isolation test across 2 organizations with zero cross-tenant leakage**

## Performance

- **Duration:** 18 min
- **Started:** 2026-03-21T22:47:12Z
- **Completed:** 2026-03-21T23:05:00Z
- **Tasks:** 3
- **Files modified:** 18

## Accomplishments
- 43 store method calls updated across 5 packages to use org-scoped transactions with SET LOCAL app.current_org
- RLS isolation test with 15 subtests proves zero cross-tenant data leakage across routes, backends, consumers, API keys
- NOTIFY payload parsing extracts organization_id, watcher injects org context into reload
- Migration 011 creates flexgateway_app role and FORCE ROW LEVEL SECURITY for proper RLS enforcement

## Task Commits

Each task was committed atomically:

1. **Task 1: Create org context helper and update config/consumer stores** - `9972ebc` (feat)
2. **Task 2: Update controlplane, ratelimit, and plugin stores** - `e6e0ea0` (feat)
3. **Task 3: RLS isolation integration test** - `123f55b` (test)

## Files Created/Modified
- `internal/config/org_context.go` - SetOrgContext, OrgFromContext, ContextWithOrg, WithOrgTx helpers
- `internal/config/org_context_test.go` - Integration tests for org context helpers
- `internal/config/rls_isolation_test.go` - 15-subtest RLS isolation proof with 2 organizations
- `internal/config/migrations/011_force_rls.up.sql` - FORCE RLS + flexgateway_app role creation
- `internal/config/migrations/011_force_rls.down.sql` - Rollback for FORCE RLS
- `internal/config/store.go` - All route/backend methods org-scoped with WithOrgTx
- `internal/config/consumer_store.go` - All consumer/API key methods org-scoped with WithOrgTx
- `internal/config/watcher.go` - Parses org_id from NOTIFY payload, injects into reload context
- `internal/controlplane/store.go` - All 17 paginated/CRUD methods org-scoped
- `internal/controlplane/server.go` - OrgContextMiddleware extracts X-Organization-ID header
- `internal/plugin/store.go` - All 7 CRUD methods org-scoped
- `internal/block/ratelimit/store.go` - OrgScopedKey helper, org-aware Check/flush

## Decisions Made
- SET LOCAL uses string formatting for UUID because Postgres SET doesn't support parameterized placeholders ($1) -- safe due to fixed UUID format
- Created flexgateway_app non-superuser Postgres role because superusers bypass RLS even with FORCE ROW LEVEL SECURITY
- Kept org context helpers in config package rather than extracting to internal/tenant -- no circular imports exist, simpler dependency graph
- Rate limit keys prefixed with org UUID (OrgScopedKey) rather than relying solely on RLS for the hot path

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] SET LOCAL doesn't support $1 parameterized placeholders**
- **Found during:** Task 3 (RLS isolation test)
- **Issue:** `SET LOCAL app.current_org = $1` produces syntax error in Postgres
- **Fix:** Changed to string formatting `SET LOCAL app.current_org = '%s'` with UUID string (injection-safe)
- **Files modified:** internal/config/org_context.go
- **Verification:** All integration tests pass
- **Committed in:** 123f55b (Task 3 commit)

**2. [Rule 2 - Missing Critical] Superusers bypass RLS even with FORCE ROW LEVEL SECURITY**
- **Found during:** Task 3 (RLS isolation test)
- **Issue:** Testcontainers Postgres user is a superuser, RLS policies were bypassed entirely
- **Fix:** Created migration 011 with flexgateway_app non-superuser role + FORCE RLS; test connects as app role
- **Files modified:** internal/config/migrations/011_force_rls.up.sql, internal/config/rls_isolation_test.go
- **Verification:** RLS isolation test proves filtering works (15/15 subtests pass with -race)
- **Committed in:** 123f55b (Task 3 commit)

**3. [Rule 2 - Missing Critical] Existing tests needed org context for store methods**
- **Found during:** Task 1 (store refactoring)
- **Issue:** All existing integration tests used context.Background() without org context
- **Fix:** Updated setupStore/setupConsumerStore to inject defaultOrgID, updated watcher test similarly
- **Files modified:** store_integration_test.go, consumer_store_test.go, watcher_integration_test.go, plugin/store_test.go, controlplane/server_test.go
- **Verification:** All unit tests pass, all integration tests pass
- **Committed in:** 9972ebc, e6e0ea0 (Task 1, Task 2 commits)

---

**Total deviations:** 3 auto-fixed (1 bug, 2 missing critical)
**Impact on plan:** All auto-fixes were necessary for correctness. The SET LOCAL syntax issue and superuser RLS bypass were discovered naturally during test execution. No scope creep.

## Issues Encountered
None beyond the auto-fixed deviations above.

## User Setup Required
None - no external service configuration required. Production deployments should use the flexgateway_app role (or equivalent non-superuser) for database connections.

## Next Phase Readiness
- All stores are org-scoped, ready for Plan 03 (Organization CRUD API) and Plan 04 (Control Plane Org Routing)
- The OrgContextMiddleware currently uses X-Organization-ID header; Phase 2 (Zitadel) will extract org from JWT claims
- flexgateway_app role pattern established for production database connections

---
*Phase: v02-01-multi-tenancy*
*Completed: 2026-03-21*
