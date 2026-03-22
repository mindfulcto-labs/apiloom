---
phase: v03-02-billing
plan: 04
subsystem: billing
tags: [billing, usage, alerts, forecast, react, go, stripe]

# Dependency graph
requires:
  - phase: v03-02-billing
    provides: PlanStore, StripeClient, billing REST endpoints, domain types
provides:
  - UsageQuerier for current period usage and daily breakdown queries
  - AlertChecker with 80/90/100% threshold budget alerts and duplicate suppression
  - CostForecast for end-of-period usage projection
  - Billing dashboard page with plan cards, usage meters, forecast, and alerts
  - GET /api/v1/billing/usage and GET /api/v1/billing/alerts endpoints
affects: [v03-02-billing, v03-03-dashboard]

# Tech tracking
tech-stack:
  added: []
  patterns: [interface-based usage/alert dependencies, mock API module for frontend, color-coded progress bars]

key-files:
  created:
    - internal/billing/usage_query.go
    - internal/billing/usage_query_test.go
    - internal/billing/alerts.go
    - internal/billing/alerts_test.go
    - web/lib/api/billing.ts
    - web/app/(client)/billing/page.tsx
    - web/app/(client)/billing/plans-section.tsx
    - web/app/(client)/billing/usage-section.tsx
  modified:
    - internal/controlplane/handler_billing.go
    - internal/controlplane/handler_billing_test.go
    - web/lib/api/types.ts

key-decisions:
  - "Pure function CostForecast (not method) for easy testing without DB"
  - "CheckWithValues + FilterNewAlerts as pure functions for unit-testable threshold logic"
  - "SetUsageQuerier/SetAlertChecker setter pattern keeps NewBillingHandler backward compatible"
  - "Mock billing API module follows same pattern as mock-catalog.ts for frontend dev"

patterns-established:
  - "Pure function extraction: complex calculations as package-level functions for testability"
  - "Optional handler dependencies via setters: new services added without changing constructor signature"

requirements-completed: [BIL-2.6, BIL-2.7]

# Metrics
duration: 7min
completed: 2026-03-22
---

# Phase v03-02 Plan 04: Billing Dashboard & Budget Alerts Summary

**Usage query service with cost forecasting, budget alert checker at 80/90/100% thresholds, and billing dashboard with plan cards, usage progress bars, and daily charts**

## Performance

- **Duration:** 7 min
- **Started:** 2026-03-22T08:26:06Z
- **Completed:** 2026-03-22T08:33:40Z
- **Tasks:** 2
- **Files modified:** 11

## Accomplishments
- UsageQuerier with CurrentPeriodUsage, DailyBreakdown, and CostForecast for usage projection
- AlertChecker with Check (fires at 80/90/100% of plan limit) and duplicate suppression via budget_alerts table
- Billing dashboard page with current plan card, usage progress bar (green/amber/red), daily chart, forecast, and alerts
- Plan comparison grid with 4 plans, subscribe/upgrade/downgrade actions, Stripe Checkout integration

## Task Commits

Each task was committed atomically:

1. **Task 1: Usage query service and budget alerts backend** - `1eb6d04` (feat)
2. **Task 2: Billing dashboard UI** - `588f3fd` (feat)

_Note: Task 1 was TDD — pure function tests written alongside implementation._

## Files Created/Modified
- `internal/billing/usage_query.go` - UsageQuerier with CurrentPeriodUsage, DailyBreakdown, CostForecast
- `internal/billing/usage_query_test.go` - 5 forecast tests covering halfway, exceed, within-limit, zero-limit, period-end
- `internal/billing/alerts.go` - AlertChecker with Check, GetAlerts, CheckWithValues, FilterNewAlerts
- `internal/billing/alerts_test.go` - 8 tests covering threshold logic, duplicate suppression, edge cases
- `internal/controlplane/handler_billing.go` - Added HandleGetUsage, HandleGetAlerts with BillingUsageQuerier/BillingAlertChecker interfaces
- `internal/controlplane/handler_billing_test.go` - 4 handler tests for usage/alerts endpoints
- `web/lib/api/types.ts` - BillingPlan, BillingSubscription, BillingUsage, BudgetAlert types
- `web/lib/api/billing.ts` - Mock billing API with 4 plans, usage data, forecast, alerts
- `web/app/(client)/billing/page.tsx` - Billing dashboard page with plan and usage sections
- `web/app/(client)/billing/plans-section.tsx` - Plan comparison grid with upgrade/downgrade/subscribe
- `web/app/(client)/billing/usage-section.tsx` - Usage progress bar, daily chart, forecast, budget alerts

## Decisions Made
- Made CostForecast a package-level pure function rather than a method — enables testing without any database or struct setup
- Extracted CheckWithValues and FilterNewAlerts as pure functions for the core threshold and dedup logic, keeping the DB-dependent Check method thin
- Used setter methods (SetUsageQuerier, SetAlertChecker) instead of changing NewBillingHandler constructor signature — backward compatible with existing tests and wiring
- Frontend mock billing module generates daily breakdown with randomized data, matching the pattern established by mock-catalog.ts

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed Button asChild prop not available**
- **Found during:** Task 2 (PlansSection component)
- **Issue:** Button component in this project does not support the asChild prop (not using Radix Slot)
- **Fix:** Replaced `<Button asChild>` with a plain `<a>` tag styled to match button appearance
- **Files modified:** web/app/(client)/billing/plans-section.tsx
- **Verification:** Next.js build passes without TypeScript errors
- **Committed in:** 588f3fd (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Minor styling adjustment. No scope creep.

## Issues Encountered
- Pre-existing drain_test.go references undefined NewDrainWorker/DrainConfig — out of scope, does not affect billing package tests. Tests run successfully by targeting specific test functions.

## User Setup Required
None - no external service configuration required. Mock data used for frontend development.

## Next Phase Readiness
- Billing dashboard complete with mock data, ready for API integration when backend is deployed
- Budget alert checker ready for production — needs billing_outbox and budget_alerts tables (migration from Plan 01)
- Usage and alerts endpoints wired into existing billing handler routes

---
*Phase: v03-02-billing*
*Completed: 2026-03-22*
