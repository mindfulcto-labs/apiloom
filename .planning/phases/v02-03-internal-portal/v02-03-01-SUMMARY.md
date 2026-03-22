---
phase: v02-03-internal-portal
plan: 01
subsystem: api, ui
tags: [typescript, tanstack-query, fetch, openapi, next.js, dashboard, recharts]

requires:
  - phase: v02-02-design-system
    provides: "MetricCard, LineChart, BarChart, DataTable, Card components, portal shell with QueryClientProvider"
provides:
  - "Typed API client (apiClient) for all control plane REST endpoints"
  - "TanStack Query hooks for routes, backends, consumers, keys, AI models, token budgets"
  - "ApiError class with RFC 7807 ProblemDetails parsing"
  - "Dashboard overview page with metric cards, charts, activity feed"
  - "useApiStatus convenience hook for gateway health summary"
affects: [v02-03-02, v02-03-03, v02-03-04, v02-03-05]

tech-stack:
  added: []
  patterns: ["crudResource generic helper for typed REST endpoints", "TanStack Query hooks with automatic cache invalidation on mutations", "Zustand store access in API client for auth token"]

key-files:
  created:
    - web/lib/api/types.ts
    - web/lib/api/client.ts
    - web/lib/api/hooks.ts
  modified:
    - web/app/(internal)/dashboard/page.tsx

key-decisions:
  - "API client reads Bearer token from Zustand auth store via getState() (non-reactive, per-request)"
  - "crudResource generic reduces boilerplate for 6 resource types with consistent list/get/create/update/delete"
  - "Dashboard uses mock data for traffic and activity (TODO markers for Plan 04 SSE integration)"
  - "Mutation hooks invalidate both resource and status query keys for count consistency"

patterns-established:
  - "API hook naming: use{Resource}s for lists, use{Resource}(id) for single, useCreate/Update/Delete{Resource} for mutations"
  - "Query keys: [resource-name, params] for lists, [resource-name, id] for single items"
  - "crudResource<TItem, TList, TCreate, TUpdate>(basePath) for DRY endpoint definitions"

requirements-completed: [IDP-3.1, IDP-3.2, IDP-3.3, IDP-3.4]

duration: 3min
completed: 2026-03-22
---

# Phase v02-03 Plan 01: API Client & Dashboard Summary

**Typed fetch-based API client with TanStack Query hooks for all 6 resource domains, plus dashboard overview with live metric counts, traffic charts, and activity feed**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-21T23:58:49Z
- **Completed:** 2026-03-22T00:02:07Z
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments
- TypeScript types mirroring all OpenAPI schemas (routes, backends, consumers, API keys, AI models, token budgets, pagination, errors)
- Fetch-based API client with Bearer auth, cursor pagination, and RFC 7807 error handling via ApiError class
- TanStack Query hooks for all CRUD operations across 6 resource domains with automatic cache invalidation
- Dashboard overview page with 4 metric cards (2 live from API, 2 mock), traffic/route charts, activity feed, and quick action cards

## Task Commits

Each task was committed atomically:

1. **Task 1: API types, client, and TanStack Query hooks** - `40b9843` (feat)
2. **Task 2: Dashboard overview page** - `6bfc08a` (feat)

## Files Created/Modified
- `web/lib/api/types.ts` - TypeScript types for all OpenAPI schemas (Route, Backend, Consumer, APIKey, AIModel, TokenBudget, StatusResponse, ProblemDetails, PagedResponse)
- `web/lib/api/client.ts` - Typed fetch wrapper with ApiError, Bearer auth, cursor pagination, crudResource helper
- `web/lib/api/hooks.ts` - TanStack Query hooks for all resources (useRoutes, useConsumers, useBackends, useAIModels, useTokenBudgets, useConsumerKeys, useApiStatus)
- `web/app/(internal)/dashboard/page.tsx` - Dashboard overview with MetricCards, LineChart, BarChart, activity feed, quick actions

## Decisions Made
- API client reads Bearer token from Zustand auth store via `getState()` — non-reactive, fetched fresh per request
- `crudResource` generic helper reduces boilerplate: one function generates list/get/create/update/delete for any resource type
- Dashboard shows real route/consumer/backend counts from API, with mock traffic and activity data marked with TODO comments for Plan 04 SSE integration
- Mutation hooks invalidate both the resource query key and the `["status"]` key to keep dashboard counts in sync

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Missing UpdateTokenBudgetRequest import in client.ts and hooks.ts**
- **Found during:** Task 1 (verification)
- **Issue:** `UpdateTokenBudgetRequest` was exported from types.ts but not imported in client.ts and hooks.ts, causing TS2552 errors
- **Fix:** Added the missing import to both files
- **Files modified:** web/lib/api/client.ts, web/lib/api/hooks.ts
- **Verification:** `tsc --noEmit` passes with zero errors
- **Committed in:** 40b9843 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Missing import caught by TypeScript. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- API client and hooks are ready for all subsequent portal pages (routes, consumers, AI gateway, settings)
- Dashboard will get real-time data when SSE endpoints are connected in Plan 04
- Mock traffic data has clear TODO markers for replacement

---
*Phase: v02-03-internal-portal*
*Completed: 2026-03-22*
