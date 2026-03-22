---
phase: v06-01-frontend-foundation
plan: 01
subsystem: ui
tags: [tanstack-query, react, next.js, api-client, hooks]

requires:
  - phase: v05 ecosystem
    provides: API proxy route, control plane endpoints
provides:
  - TanStack Query hooks for audit, logs, traffic, insights
  - API client methods for audit, logs, traffic, graph, insights
  - All internal pages wired to real /api/proxy/ endpoints
  - Loading/error/empty states on every page
affects: [v06-01-02, v06-02, v06-03]

tech-stack:
  added: []
  patterns:
    - "useQuery hooks wrapping apiClient for all data fetching"
    - "Empty state with descriptive message on every page"
    - "Error state with retry button on every page"

key-files:
  created: []
  modified:
    - web/lib/api/types.ts
    - web/lib/api/client.ts
    - web/lib/api/hooks.ts
    - web/app/(internal)/audit/page.tsx
    - web/app/(internal)/logs/page.tsx
    - web/app/(internal)/logs/log-detail-sheet.tsx
    - web/app/(internal)/traffic/page.tsx
    - web/app/(internal)/dashboard/page.tsx
    - web/app/(internal)/ai-gateway/token-trend.tsx
    - web/app/(internal)/ai-gateway/cost-breakdown.tsx
    - web/app/(internal)/consumers/[id]/page.tsx
    - web/app/(internal)/routes/[id]/page.tsx
    - web/app/(internal)/routes/[id]/versions/page.tsx

key-decisions:
  - "Kept mock-catalog.ts and mock-org.ts because client portal pages still depend on them"
  - "Generalized buildUrl to accept any params object using eslint-disable for any type"
  - "Shared RequestLog type from types.ts, re-exported from log-detail-sheet for backward compat"

patterns-established:
  - "Every page: loading skeleton, error with retry, empty with descriptive message"
  - "Traffic metrics fetched via useTrafficMetrics with route_id or consumer_id params"

requirements-completed: [FF-01, FF-02, FF-03]

duration: 11min
completed: 2026-03-22
---

# Phase v06-01 Plan 01: Wire Pages to Real API Summary

**All internal pages fetch from /api/proxy/ via TanStack Query hooks with loading, error, and empty states -- zero mock data in (internal)/ pages**

## Performance

- **Duration:** 11 min
- **Started:** 2026-03-22T16:40:00Z
- **Completed:** 2026-03-22T16:51:00Z
- **Tasks:** 3
- **Files modified:** 16

## Accomplishments
- Added AuditEntry, RequestLog, TrafficMetrics, TopRoute, Insight types plus API client methods and hooks
- Rewrote 9 page components to use real API hooks, removing all inline mock data arrays and generators
- Deleted 3 unused mock store files (mock-api-versions, mock-environments, mock-webhooks)
- Every internal page now has loading skeleton, error state with retry, and empty state with helpful message

## Task Commits

Each task was committed atomically:

1. **Task 1: Add missing API client methods and hooks** - `7a12c1f` (feat)
2. **Task 2: Wire all mock-data pages to real API hooks** - `539a6c0` (feat)
3. **Task 3: Delete mock store files and fix remaining imports** - `3d6105f` (chore)

## Files Created/Modified
- `web/lib/api/types.ts` - Added AuditEntry, RequestLog, TrafficMetrics, TopRoute, Insight, GraphQuery types
- `web/lib/api/client.ts` - Added audit, logs, traffic, graph, insights client methods; generalized buildUrl
- `web/lib/api/hooks.ts` - Added useAuditLog, useRequestLogs, useTrafficMetrics, useTopRoutes, useInsights hooks
- `web/app/(internal)/audit/page.tsx` - Replaced mock data with useAuditLog hook
- `web/app/(internal)/logs/page.tsx` - Replaced mock generator and fake SSE with useRequestLogs
- `web/app/(internal)/logs/log-detail-sheet.tsx` - Shared RequestLog type from types.ts
- `web/app/(internal)/traffic/page.tsx` - Replaced MOCK_TOP_ROUTES with useTopRoutes hook
- `web/app/(internal)/dashboard/page.tsx` - Replaced 4 mock arrays with useTrafficMetrics, useTopRoutes, useAuditLog, useInsights
- `web/app/(internal)/ai-gateway/token-trend.tsx` - Replaced generateMockTokenTrend with useTrafficMetrics
- `web/app/(internal)/ai-gateway/cost-breakdown.tsx` - Replaced MOCK_COST_BY_MODEL/CONSUMER with useBillingUsage
- `web/app/(internal)/consumers/[id]/page.tsx` - Replaced mockUsageData with useTrafficMetrics({consumer_id})
- `web/app/(internal)/routes/[id]/page.tsx` - Replaced mockTraffic7d with useTrafficMetrics({route_id})
- `web/app/(internal)/routes/[id]/versions/page.tsx` - Replaced useAPIVersionStore with real hooks

## Decisions Made
- Kept mock-catalog.ts and mock-org.ts because client portal pages (outside plan scope) still depend on them. These should be replaced when the client portal is wired to real APIs.
- Used `any` type for buildUrl params to avoid TypeScript interface-to-Record incompatibility, with eslint-disable comment.
- Shared RequestLog type from types.ts into log-detail-sheet via re-export for backward compatibility.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Kept mock-catalog.ts and mock-org.ts**
- **Found during:** Task 3
- **Issue:** Plan said to delete all 5 mock files, but mock-catalog.ts and mock-org.ts are imported by 10 client portal files outside plan scope
- **Fix:** Only deleted the 3 mock files with zero imports (mock-api-versions, mock-environments, mock-webhooks)
- **Files modified:** None (avoided deletion)
- **Verification:** TypeScript compiles clean, no broken imports

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary to avoid breaking the build. The remaining 2 mock files are used by client portal pages that will be addressed in a future plan.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All internal pages ready for demo with real API data
- Pages will show empty states if backend has no data (not errors)
- Client portal pages still use mock stores (mock-catalog, mock-org) -- separate plan needed

---
*Phase: v06-01-frontend-foundation*
*Completed: 2026-03-22*
