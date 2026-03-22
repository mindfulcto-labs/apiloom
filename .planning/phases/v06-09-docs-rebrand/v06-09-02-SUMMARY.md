---
phase: v06-09-docs-rebrand
plan: 02
subsystem: ui
tags: [react, help-system, onboarding, tour, context-sensitive, lucide, localstorage]

requires:
  - phase: v06-06-02
    provides: sidebar section grouping with nav items
provides:
  - contextual help panel for all 15 portal routes
  - first-time onboarding tour with spotlight overlay
  - restart tour capability from help panel
affects: [portal-layout, sidebar, internal-layout]

tech-stack:
  added: []
  patterns: [data-tour attribute targeting, SVG mask spotlight overlay, localStorage tour persistence]

key-files:
  created:
    - web/components/help/help-content.ts
    - web/components/help/help-panel.tsx
    - web/components/help/help-button.tsx
    - web/components/onboarding/tour-steps.ts
    - web/components/onboarding/onboarding-tour.tsx
  modified:
    - web/app/(internal)/layout.tsx
    - web/components/portal/sidebar.tsx

key-decisions:
  - "SVG mask for spotlight cutout instead of CSS clip-path (better cross-browser support)"
  - "localStorage persistence for tour completion (no backend needed for demo)"
  - "data-tour attributes on sidebar elements for reliable tour targeting"
  - "Restart Tour button in help panel footer for re-discoverability"

patterns-established:
  - "data-tour attribute convention for interactive tour targeting"
  - "getHelpContent() with base-path fallback for nested routes"

requirements-completed: [HELP-01, HELP-02]

duration: 3min
completed: 2026-03-22
---

# Phase v06-09 Plan 02: In-App Help & Onboarding Tour Summary

**Context-sensitive help panel on all 15 routes with floating ? button, plus 6-step spotlight onboarding tour for first-time users**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-22T17:18:24Z
- **Completed:** 2026-03-22T17:21:54Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- Help content mapped to all 15 portal routes with 2-3 practical tips each plus documentation links
- Slide-out help panel with route-aware content, Escape key dismiss, backdrop click close
- 6-step onboarding tour with SVG spotlight overlay highlighting sidebar nav, key features, and help button
- Tour persists completion in localStorage, can be restarted from help panel

## Task Commits

Each task was committed atomically:

1. **Task 1: Create help system (button + panel + content)** - `dc86866` (feat)
2. **Task 2: Create onboarding tour and wire into layout** - `56b414f` (feat)

## Files Created/Modified
- `web/components/help/help-content.ts` - Static help data for all 15 routes with fallback
- `web/components/help/help-panel.tsx` - Slide-out panel with tips, docs link, restart tour button
- `web/components/help/help-button.tsx` - Floating ? button (bottom-right, z-30)
- `web/components/onboarding/tour-steps.ts` - 6 tour steps targeting sidebar nav elements
- `web/components/onboarding/onboarding-tour.tsx` - Spotlight overlay tour with SVG mask
- `web/app/(internal)/layout.tsx` - Wired HelpButton and OnboardingTour into layout
- `web/components/portal/sidebar.tsx` - Added data-tour attributes to sidebar and nav links

## Decisions Made
- Used SVG mask for spotlight cutout instead of CSS clip-path for better cross-browser support
- localStorage for tour completion persistence -- no backend round-trip needed, suitable for demo
- data-tour attributes on sidebar elements for reliable tour step targeting (decoupled from class names)
- Restart Tour button placed in help panel footer so users can rediscover it without clearing storage manually

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Added data-tour attributes to sidebar**
- **Found during:** Task 2 (onboarding tour)
- **Issue:** Tour steps target elements via [data-tour] selectors but sidebar lacked those attributes
- **Fix:** Added data-tour="sidebar" to aside element and auto-generated data-tour="nav-{slug}" on each nav link
- **Files modified:** web/components/portal/sidebar.tsx
- **Verification:** TypeScript compiles, selectors match tour step targets
- **Committed in:** 56b414f (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Required for tour functionality. No scope creep.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Help system and onboarding tour are fully functional
- All internal pages now have contextual help accessible via floating button
- First-time users will see guided tour on dashboard visit

---
*Phase: v06-09-docs-rebrand*
*Completed: 2026-03-22*
