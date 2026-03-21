---
phase: v02-01-multi-tenancy
plan: 01
subsystem: database
tags: [postgres, rls, multi-tenancy, migrations, domain-types]

requires:
  - phase: v01-gateway-core
    provides: "Existing tables (routes, backends, consumers, api_keys, rate_limit_counters, ai_models, ai_usage_log, token_budgets, plugins, relationships)"
provides:
  - "organizations, teams, members tables"
  - "organization_id column on all existing tables"
  - "RLS policies enforcing tenant isolation via app.current_org"
  - "Organization, Team, Member domain types with role validation"
  - "Default organization for backward compatibility"
affects: [v02-01-02, v02-01-03, v02-01-04]

tech-stack:
  added: []
  patterns: ["RLS via current_setting('app.current_org')::uuid", "nullable -> backfill -> NOT NULL migration pattern", "org-scoped unique constraints"]

key-files:
  created:
    - "internal/config/migrations/009_create_organizations.up.sql"
    - "internal/config/migrations/009_create_organizations.down.sql"
    - "internal/config/migrations/010_add_org_id_and_rls.up.sql"
    - "internal/config/migrations/010_add_org_id_and_rls.down.sql"
    - "internal/domain/organization.go"
    - "internal/domain/organization_test.go"
  modified:
    - "internal/domain/config.go"
    - "internal/domain/consumer.go"

key-decisions:
  - "rate_limit_counters skips FK constraint since it is UNLOGGED (WAL overhead not worth it)"
  - "Default org uses well-known UUID 00000000-0000-0000-0000-000000000001 for deterministic backfill"

patterns-established:
  - "Tenant isolation: RLS policy pattern using app.current_org session variable on every table"
  - "Migration ordering: add nullable column, backfill, set NOT NULL, add FK"
  - "Scoped uniqueness: unique constraints include organization_id prefix"

requirements-completed: [MT-1.1, MT-1.2]

duration: 3min
completed: 2026-03-21
---

# Phase v02-01 Plan 01: Multi-Tenancy Schema Summary

**Postgres multi-tenancy schema with organizations/teams/members tables, organization_id on all 10 existing tables, and RLS policies using app.current_org session variable**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-21T22:41:24Z
- **Completed:** 2026-03-21T22:44:35Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- Organizations, teams, and members tables with proper FK cascades and check constraints
- organization_id added to all 10 existing tables with backward-compatible default org backfill
- RLS policies on every tenant-scoped table enforcing isolation via session variable
- Unique constraints updated from (name) to (organization_id, name) for proper tenant scoping
- Organization, Team, Member domain types with role constants and validation
- notify_config_change function updated to include organization_id in payloads

## Task Commits

Each task was committed atomically:

1. **Task 1: Create organizations schema migration and domain types** - `c357905` (feat)
2. **Task 2: Add organization_id to all existing tables with RLS** - `709f886` (feat)

_Task 1 followed TDD: tests written first (RED), then implementation (GREEN)._

## Files Created/Modified
- `internal/config/migrations/009_create_organizations.up.sql` - Organizations, teams, members tables
- `internal/config/migrations/009_create_organizations.down.sql` - Reverse migration for 009
- `internal/config/migrations/010_add_org_id_and_rls.up.sql` - org_id columns, backfill, RLS, constraint updates
- `internal/config/migrations/010_add_org_id_and_rls.down.sql` - Reverse migration for 010
- `internal/domain/organization.go` - Organization, Team, Member types, role constants, ValidateRole
- `internal/domain/organization_test.go` - Tests for struct fields, role constants, role validation
- `internal/domain/config.go` - Added OrganizationID to RouteConfig, BackendConfig, Relationship
- `internal/domain/consumer.go` - Added OrganizationID to Consumer, APIKey

## Decisions Made
- rate_limit_counters is UNLOGGED, so FK constraint was intentionally skipped to avoid WAL overhead. RLS still enforces isolation.
- Default organization uses a well-known UUID (00000000-0000-0000-0000-000000000001) so all subsequent migrations and seeds can reference it deterministically.

## Deviations from Plan

None - plan executed exactly as written.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Schema foundation is in place for all org-scoped store queries (Plan 02)
- Domain types have OrganizationID fields; store layer Scan() calls will need updating
- Existing Go code outside domain package will not compile until stores are updated (expected, documented in plan)

## Self-Check: PASSED

All 6 created files verified present. Both task commits (c357905, 709f886) verified in git log.

---
*Phase: v02-01-multi-tenancy*
*Completed: 2026-03-21*
