---
phase: v02-06-docs-polish
plan: "02"
subsystem: ui
tags: [react, error-boundary, onboarding, empty-state, skeleton, next.js]

requires:
  - phase: v02-03-internal-portal
    provides: Portal layout, Card/Button/Dialog components, DataTable, API hooks
provides:
  - ErrorBoundary wrapping portal layout for crash recovery
  - ApiError component with what/why/action pattern
  - EmptyState reusable component for all list pages
  - TableSkeleton, CardGridSkeleton, DetailSkeleton loading placeholders
  - FirstRunWizard modal for empty gateway onboarding
  - OnboardingChecklist dashboard widget tracking 4 setup milestones
  - useFirstRun hook for first-run detection and checklist state
affects: [v02-06-docs-polish]

tech-stack:
  added: []
  patterns:
    - "ErrorBoundary class component wrapping layout main content"
    - "what/why/action pattern for all error display"
    - "localStorage-based onboarding state persistence"

key-files:
  created:
    - web/components/ui/error-boundary.tsx
    - web/components/ui/api-error.tsx
    - web/components/ui/empty-state.tsx
    - web/components/ui/loading-skeleton.tsx
    - web/components/portal/first-run-wizard.tsx
    - web/components/portal/onboarding-checklist.tsx
    - web/lib/hooks/use-first-run.ts
  modified:
    - web/components/portal/portal-layout.tsx
    - web/app/(internal)/dashboard/page.tsx

key-decisions:
  - "ErrorBoundary uses class component (React requirement for error boundaries)"
  - "Onboarding state persisted in localStorage (fg-onboarding-dismissed, fg-checklist-dismissed, fg-visited-traffic)"
  - "Consumer key check proxied through consumer count > 0 (no cheap way to check nested key data from list hooks)"

patterns-established:
  - "what/why/action: every error component shows what happened, why, and what to do"
  - "EmptyState pattern: icon + title + description + optional CTA button"
  - "useFirstRun hook centralizes all onboarding state for wizard and checklist"

requirements-completed: [DOC-6.2, DOC-6.3]

duration: 4min
completed: 2026-03-22
---

# Phase 6 Plan 2: Error Handling and Onboarding UX Summary

**ErrorBoundary, ApiError (what/why/action), EmptyState, loading skeletons, first-run wizard, and onboarding checklist integrated on dashboard**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T01:20:07Z
- **Completed:** 2026-03-22T01:24:37Z
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments
- ErrorBoundary wraps portal layout main content, catching React crashes with retry/reload options
- ApiError component renders structured what/why/action feedback for every HTTP status code (400-503)
- EmptyState and 3 skeleton variants (table, card grid, detail) ready for reuse across all pages
- First-run wizard guides new users through 3-step onboarding with CLI snippet and navigation links
- Onboarding checklist tracks 4 milestones (import APIs, create consumer, generate key, view traffic) with progress bar

## Task Commits

Each task was committed atomically:

1. **Task 1: Error handling components** - `1804890` (feat)
2. **Task 2: Onboarding flows** - `fb4d71c` (feat)

## Files Created/Modified
- `web/components/ui/error-boundary.tsx` - React ErrorBoundary class component with retry/reload fallback UI
- `web/components/ui/api-error.tsx` - API error display with status-aware what/why/action messaging
- `web/components/ui/empty-state.tsx` - Reusable empty state with icon, title, description, CTA
- `web/components/ui/loading-skeleton.tsx` - TableSkeleton, CardGridSkeleton, DetailSkeleton components
- `web/components/portal/portal-layout.tsx` - Wrapped main content with ErrorBoundary
- `web/lib/hooks/use-first-run.ts` - Hook managing first-run detection and checklist state via localStorage
- `web/components/portal/first-run-wizard.tsx` - Welcome dialog with 3-step onboarding flow
- `web/components/portal/onboarding-checklist.tsx` - Dashboard widget with progress bar and linked checklist
- `web/app/(internal)/dashboard/page.tsx` - Integrated FirstRunWizard and OnboardingChecklist

## Decisions Made
- ErrorBoundary uses class component (React requirement for error boundaries)
- Onboarding state persisted in localStorage with fg- prefixed keys for namespace isolation
- Consumer key creation check uses consumer count > 0 as proxy (avoids expensive nested key lookups from list hooks)

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- Pre-existing TypeScript error in web/lib/source.ts (@/.source path not configured) prevents clean tsc --noEmit. This is a fumadocs setup artifact from a prior plan. Logged to deferred-items.md. My changes compile cleanly.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- All error handling and onboarding components ready for use across the portal
- EmptyState can replace inline empty states in routes, consumers, and other list pages
- Loading skeletons can replace inline skeleton implementations

---
*Phase: v02-06-docs-polish*
*Completed: 2026-03-22*
