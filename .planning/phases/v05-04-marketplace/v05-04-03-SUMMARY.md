---
phase: v05-04-marketplace
plan: 03
subsystem: payments, api, ui
tags: [stripe-connect, revenue-sharing, recharts, marketplace, payout]

requires:
  - phase: v05-04-marketplace
    provides: "Partner domain types, listing CRUD, marketplace store"
provides:
  - "Revenue sharing calculator with tiered 85/15 split"
  - "Stripe Connect payout integration via PayoutService"
  - "Revenue and payout REST endpoints under /api/v1/partners/{id}"
  - "Marketplace browse page with search, category filter, tabs"
  - "Partner revenue dashboard with earnings, tier progress, charts"
affects: [v05-04-marketplace, billing, partner-portal]

tech-stack:
  added: [stripe-connect, recharts]
  patterns: [tiered-revenue-split, stripe-transfer-client-interface]

key-files:
  created:
    - internal/marketplace/revenue.go
    - internal/marketplace/payout.go
    - internal/marketplace/revenue_test.go
    - internal/marketplace/payout_test.go
    - internal/controlplane/revenue_handler.go
    - internal/controlplane/revenue_handler_test.go
    - web/app/(partner)/marketplace/page.tsx
    - web/app/(partner)/revenue/page.tsx
    - web/components/marketplace/plugin-card.tsx
    - web/components/marketplace/listing-card.tsx
  modified:
    - internal/controlplane/server.go
    - internal/controlplane/server_nop.go
    - web/components/portal/sidebar-nav.ts

key-decisions:
  - "RevenueStore interface for lifetime earnings lookup decouples calculator from persistence"
  - "StripeTransferClient interface abstracts Stripe Connect for testability"
  - "Failed Stripe transfers saved with PayoutStatusFailed rather than returning error"

patterns-established:
  - "Tiered revenue calculation: introductory (100/0) below threshold, standard (85/15) above, mixed at boundary"
  - "PayoutService handles transfer failure gracefully by persisting failed status"

requirements-completed: [MKT-4.4, MKT-4.5]

duration: 6min
completed: 2026-03-22
---

# Phase v05-04 Plan 03: Revenue Sharing & Marketplace UI Summary

**Tiered 85/15 revenue sharing engine with $100K introductory threshold, Stripe Connect payouts, marketplace browse page, and partner revenue dashboard with recharts**

## Performance

- **Duration:** 6 min
- **Started:** 2026-03-22T12:33:49Z
- **Completed:** 2026-03-22T12:39:49Z
- **Tasks:** 2
- **Files modified:** 13

## Accomplishments
- Revenue calculator correctly applies 100/0 split below $100K lifetime, 85/15 above, with mixed boundary handling
- PayoutService creates Stripe Connect transfers via injectable StripeTransferClient interface
- Revenue handler exposes summary, transactions, and payout endpoints under partner routes
- Marketplace browse page with category sidebar, search, API/Plugin tabs, responsive grid
- Revenue dashboard with lifetime earnings, tier progress bar, monthly chart, transaction and payout tables

## Task Commits

Each task was committed atomically:

1. **Task 1: Revenue sharing engine + Stripe Connect payouts** - `a37546e` (test: RED), `75d5517` (feat: GREEN)
2. **Task 2: Marketplace browse + partner revenue dashboard UI** - `b3b3e7c` (feat)

_Note: Task 1 used TDD with RED/GREEN commits_

## Files Created/Modified
- `internal/marketplace/revenue.go` - RevenueCalculator with tiered share computation
- `internal/marketplace/revenue_test.go` - Tests for all tier scenarios including boundary
- `internal/marketplace/payout.go` - PayoutService with Stripe Connect transfer
- `internal/marketplace/payout_test.go` - Payout tests with stub Stripe client
- `internal/controlplane/revenue_handler.go` - REST endpoints for revenue/payouts
- `internal/controlplane/revenue_handler_test.go` - Handler tests with stub service
- `internal/controlplane/server.go` - Wire revenue routes under partners
- `internal/controlplane/server_nop.go` - nopRevenueService for default wiring
- `web/components/marketplace/plugin-card.tsx` - Plugin card with ratings, price badge
- `web/components/marketplace/listing-card.tsx` - API listing card with category, pricing
- `web/app/(partner)/marketplace/page.tsx` - Marketplace browse with search, filter, tabs
- `web/app/(partner)/revenue/page.tsx` - Revenue dashboard with charts and tables
- `web/components/portal/sidebar-nav.ts` - Added Marketplace and Revenue nav items

## Decisions Made
- RevenueStore interface decouples calculator from persistence, matching project testability pattern
- StripeTransferClient interface abstracts Stripe Connect transfers for unit testing without Stripe
- Failed Stripe transfers are saved with PayoutStatusFailed status rather than returning error, so payout attempts are always recorded

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Revenue sharing engine ready for production wiring with real PostgreSQL store
- Stripe Connect integration needs real API keys and connected account onboarding flow
- Marketplace UI ready for API data integration once backend is deployed

---
*Phase: v05-04-marketplace*
*Completed: 2026-03-22*
