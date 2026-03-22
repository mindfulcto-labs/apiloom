---
phase: v06-01-frontend-foundation
plan: 02
subsystem: ui
tags: [seed-data, spa-navigation, nextjs-link, demo, control-plane-api]

# Dependency graph
requires:
  - phase: v06-01-frontend-foundation
    provides: "Portal layout, sidebar, API client, proxy route"
provides:
  - "Demo data seeding script (10 routes, 5 backends, 5 consumers, 3 keys, 3 AI models, 2 budgets)"
  - "Verified SPA navigation across all portal pages"
affects: [v06-01-frontend-foundation, demo-readiness]

# Tech tracking
tech-stack:
  added: [tsx]
  patterns: [idempotent-seed-script, direct-control-plane-api-calls]

key-files:
  created:
    - web/scripts/seed-demo-data.ts
  modified:
    - web/package.json

key-decisions:
  - "Seed script calls control plane API directly (not Next.js proxy) since it runs outside the browser"
  - "window.location.href for Stripe checkout/portal URLs is correct (external redirect, not internal navigation)"

patterns-established:
  - "Seed scripts live in web/scripts/ and use tsx for execution"
  - "Idempotent seeding: 409 Conflict treated as skip, not error"

requirements-completed: [FF-04, FF-05, FF-01]

# Metrics
duration: 2min
completed: 2026-03-22
---

# Phase v06-01 Plan 02: Demo Data Seeding & SPA Navigation Summary

**Idempotent seed script populating 10 routes, 5 backends, 5 consumers, 3 API keys, 3 AI models, 2 token budgets via control plane REST API; SPA navigation audit confirmed clean**

## Performance

- **Duration:** 2 min
- **Started:** 2026-03-22T16:39:51Z
- **Completed:** 2026-03-22T16:42:09Z
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments
- Created comprehensive seed script that populates the control plane with realistic demo data in correct dependency order
- Confirmed all sidebar navigation uses Next.js Link component (SPA transitions, no full page reloads)
- Confirmed router.push used for programmatic internal navigation (command palette, detail page redirects)
- Verified only external URLs (Stripe checkout/portal) use window.location.href

## Task Commits

Each task was committed atomically:

1. **Task 1: Create data seeding script** - `a90e57e` (feat)
2. **Task 2: Audit and fix all navigation for SPA behavior** - no changes needed (navigation already SPA-compliant)

## Files Created/Modified
- `web/scripts/seed-demo-data.ts` - Seed script creating routes, backends, consumers, API keys, AI models, token budgets
- `web/package.json` - Added seed and seed:sandbox npm scripts

## Decisions Made
- Seed script targets control plane directly at http://localhost:18081/api/v1 (configurable via CONTROL_PLANE_URL env var) since it runs as a CLI tool, not in the browser
- Used the default org ID 00000000-0000-0000-0000-000000000001 matching the proxy route default
- The two window.location.href assignments in billing (Stripe checkout URL, Stripe portal URL) are external redirects and correctly use window.location instead of router.push

## Deviations from Plan

None - plan executed exactly as written. Navigation audit found zero issues requiring fixes.

## Issues Encountered
None

## User Setup Required

None - no external service configuration required. Run `cd web && npm run seed` after starting the control plane to populate demo data.

## Next Phase Readiness
- Demo data can be seeded with a single command
- All internal navigation is SPA-ready with no full page reloads
- Ready for client demo

---
*Phase: v06-01-frontend-foundation*
*Completed: 2026-03-22*
