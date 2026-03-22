---
phase: v03-01-client-portal
plan: 02
subsystem: auth
tags: [api-keys, permissions, scopes, jsonb, gateway-auth, middleware]

# Dependency graph
requires:
  - phase: v03-01-client-portal
    provides: "API key CRUD and consumer model"
provides:
  - "Permissions JSONB column on api_keys table"
  - "APIKey.HasScope() with wildcard matching"
  - "Gateway auth block scope enforcement"
  - "Control plane API accepts/returns permissions on key creation"
  - "Scope format: api:{id}:{read|write|*}"
affects: [client-portal-dashboard, api-key-management-ui, gateway-routing]

# Tech tracking
tech-stack:
  added: []
  patterns: [scope-based-permissions, wildcard-scope-matching, method-to-action-mapping]

key-files:
  created:
    - internal/config/migrations/014_add_key_permissions.up.sql
    - internal/config/migrations/014_add_key_permissions.down.sql
  modified:
    - internal/domain/consumer.go
    - internal/domain/consumer_test.go
    - internal/config/consumer_store.go
    - internal/block/auth/apikey/apikey.go
    - internal/block/auth/apikey/apikey_test.go
    - internal/block/auth/context.go
    - internal/controlplane/handler_consumers.go
    - internal/controlplane/handler_consumers_test.go
    - internal/controlplane/dto.go
    - internal/controlplane/server_nop.go

key-decisions:
  - "NULL permissions = unrestricted (backward compatible), non-null array = restricted"
  - "Wildcard matching via segment comparison (api:*:read matches api:payments:read)"
  - "Key cache added alongside consumer cache so scope checks work on cache hits"
  - "Route API ID comes from context (set upstream from Lura ExtraConfig)"

patterns-established:
  - "Scope format: api:{api_id}:{read|write|*} -- three colon-separated segments"
  - "Method mapping: GET/HEAD/OPTIONS -> read, POST/PUT/PATCH/DELETE -> write"
  - "Unrestricted keys skip scope checks entirely for zero-overhead backward compat"

requirements-completed: [CP-1.3]

# Metrics
duration: 8min
completed: 2026-03-22
---

# Phase v03-01 Plan 02: API Key Permissions Summary

**Scope-based permissions on API keys with wildcard matching, gateway enforcement, and control plane API support**

## Performance

- **Duration:** 8 min
- **Started:** 2026-03-22T07:46:31Z
- **Completed:** 2026-03-22T07:54:55Z
- **Tasks:** 2
- **Files modified:** 14

## Accomplishments
- Migration 014 adds permissions JSONB column with GIN index to api_keys table
- APIKey domain model gains HasScope() with segment-based wildcard matching and IsRestricted()
- Gateway auth middleware enforces scopes against route API ID, returning 403 for restricted keys lacking required scope
- Control plane create-key endpoint accepts optional permissions array with format validation
- Full backward compatibility: unrestricted keys (NULL permissions) pass all checks

## Task Commits

Each task was committed atomically:

1. **Task 1: DB migration + domain model + store updates for key permissions** - `d352476` (feat)
2. **Task 2: Gateway auth block scope enforcement + API endpoint updates** - `a16449d` (feat)

## Files Created/Modified
- `internal/config/migrations/014_add_key_permissions.up.sql` - Adds permissions JSONB column with GIN index
- `internal/config/migrations/014_add_key_permissions.down.sql` - Rollback migration
- `internal/domain/consumer.go` - Permissions field, HasScope(), IsRestricted(), wildcard matching
- `internal/domain/consumer_test.go` - Table-driven tests for HasScope and IsRestricted
- `internal/config/consumer_store.go` - Updated all queries to include permissions column
- `internal/block/auth/context.go` - Route API ID context helpers (SetRouteAPIID/GetRouteAPIID)
- `internal/block/auth/apikey/apikey.go` - Scope enforcement, key cache, method-to-action mapping
- `internal/block/auth/apikey/apikey_test.go` - 13 scope enforcement test cases
- `internal/controlplane/dto.go` - CreateAPIKeyRequest DTO with scope validation, permissions in APIKeyResponse
- `internal/controlplane/handler_consumers.go` - Create-key endpoint accepts optional permissions
- `internal/controlplane/handler_consumers_test.go` - Updated mock for new CreateAPIKey signature
- `internal/controlplane/server_nop.go` - Updated nop store interface

## Decisions Made
- NULL permissions treated as unrestricted rather than requiring explicit wildcard -- simpler migration, no data backfill needed
- Added a separate key cache (prefix -> APIKey) so scope checks work on cache hits without re-querying the store
- Route API ID passed via context rather than extracted from Lura ExtraConfig in the auth block itself -- cleaner separation of concerns
- Key rotation copies permissions from old key to new key automatically

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Updated all callers of CreateAPIKey for new signature**
- **Found during:** Task 1
- **Issue:** Changing CreateAPIKey to accept permissions parameter broke integration tests, nop store, and mock stores
- **Fix:** Updated consumer_store_test.go, rls_isolation_test.go, server_nop.go, handler_consumers_test.go to pass nil for permissions
- **Files modified:** 4 test/mock files
- **Verification:** go build ./... passes
- **Committed in:** d352476 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary cascading update from signature change. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Permissions infrastructure is ready for dashboard UI integration
- Route API ID needs to be set from Lura ExtraConfig by the gateway router (upstream task)
- Key listing endpoint already returns permissions for UI display

## Self-Check: PASSED

All 8 key files verified present. Both task commits (d352476, a16449d) verified in git log.

---
*Phase: v03-01-client-portal*
*Completed: 2026-03-22*
