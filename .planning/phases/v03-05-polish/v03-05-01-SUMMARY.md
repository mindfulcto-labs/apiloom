---
phase: v03-05-polish
plan: 01
subsystem: ui
tags: [tanstack-query, react, billing, webhooks, api-client]

requires:
  - phase: v03-02-04
    provides: "Billing dashboard UI with mock data and billing types"
  - phase: v03-01-03
    provides: "Webhook subscription management UI with mock Zustand store"
provides:
  - "TanStack Query hooks for all billing endpoints (plans, subscription, usage, alerts, checkout, portal)"
  - "TanStack Query hooks for all webhook endpoints (list, get, create, delete, deliveries)"
  - "Billing and webhook pages wired to real control plane API"
affects: [v03-05-02, v03-05-03]

tech-stack:
  added: []
  patterns: ["TanStack Query hooks for billing and webhook API resources following existing route/consumer hook pattern"]

key-files:
  created: []
  modified:
    - web/lib/api/client.ts
    - web/lib/api/hooks.ts
    - web/lib/api/billing.ts
    - web/lib/api/types.ts
    - web/app/(client)/billing/page.tsx
    - web/app/(client)/billing/plans-section.tsx
    - web/app/(client)/webhooks/page.tsx
    - web/app/(client)/webhooks/[id]/page.tsx

key-decisions:
  - "Moved WEBHOOK_EVENT_TYPES constant from mock-webhooks.ts to types.ts for clean separation"
  - "Disabled Send Test Event button with title tooltip (backend endpoint not yet available)"
  - "Used mutation callbacks (onSuccess/onError) with toast for checkout and webhook CRUD"

patterns-established:
  - "Billing hooks follow same query key naming as existing hooks: ['billing', 'plans'], ['billing', 'subscription']"
  - "Webhook hooks use ['webhooks', params] / ['webhooks', id] pattern consistent with routes/consumers"

requirements-completed: [POL-5.1]

duration: 7min
completed: 2026-03-22
---

# Phase v03-05 Plan 01: Wire Billing & Webhooks to Real API Summary

**Billing and webhook pages wired from mock stores to TanStack Query hooks hitting /api/v1/billing/* and /api/v1/webhooks/* control plane endpoints**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-22T09:34:29Z
- **Completed:** 2026-03-22T09:41:23Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- Added billing and webhooks sections to apiClient with all CRUD methods
- Created 11 TanStack Query hooks covering all billing and webhook operations
- Replaced useEffect+setState fetch pattern in billing page with query hooks
- Replaced Zustand useWebhookStore with query hooks and mutations in webhook pages
- All pages show loading spinners and error states when API is unreachable

## Task Commits

Each task was committed atomically:

1. **Task 1: Add billing and webhook methods to API client and create TanStack Query hooks** - `9006261` (feat)
2. **Task 2: Wire billing and webhook pages to real API hooks** - `a88ff2c` (feat)

## Files Created/Modified
- `web/lib/api/client.ts` - Added billing and webhooks sections to apiClient
- `web/lib/api/hooks.ts` - Added 11 TanStack Query hooks for billing and webhook resources
- `web/lib/api/billing.ts` - Stripped all mock data and delay functions
- `web/lib/api/types.ts` - Added WEBHOOK_EVENT_TYPES constant (moved from mock-webhooks)
- `web/app/(client)/billing/page.tsx` - Replaced useEffect fetch with useBillingPlans/Subscription/Usage/Alerts hooks
- `web/app/(client)/billing/plans-section.tsx` - Replaced createCheckout with useCreateCheckout mutation
- `web/app/(client)/webhooks/page.tsx` - Replaced useWebhookStore with useWebhookEndpoints/Create/Delete hooks
- `web/app/(client)/webhooks/[id]/page.tsx` - Replaced useWebhookStore with useWebhookEndpoint/useWebhookDeliveries

## Decisions Made
- Moved WEBHOOK_EVENT_TYPES from mock-webhooks.ts to types.ts rather than creating a new constants file, since it belongs with the webhook type definitions
- Disabled Send Test Event button in webhook detail page since no backend endpoint exists for test event delivery yet
- Used mutation onSuccess/onError callbacks with sonner toast for user feedback on checkout and webhook CRUD operations
- Used PagedResponse.data field (not .items) to match the actual PagedResponse<T> type definition

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed PagedResponse field name**
- **Found during:** Task 2 (Wire webhook pages)
- **Issue:** Used `.items` to access paged response data but PagedResponse<T> uses `.data` field
- **Fix:** Changed `data?.items ?? []` to `data?.data ?? []` in both webhook pages
- **Files modified:** web/app/(client)/webhooks/page.tsx, web/app/(client)/webhooks/[id]/page.tsx
- **Verification:** TypeScript compiles, build succeeds
- **Committed in:** a88ff2c (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Trivial type fix. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Billing and webhook pages are wired to real API, ready for integration testing (v03-05-02)
- mock-webhooks.ts Zustand store remains in codebase but is no longer imported by any page component
- billing.ts mock data removed; file retained as empty placeholder

---
*Phase: v03-05-polish*
*Completed: 2026-03-22*
