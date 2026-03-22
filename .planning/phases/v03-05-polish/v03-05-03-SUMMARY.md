---
phase: v03-05-polish
plan: 03
subsystem: ui
tags: [next.js, bundle-analyzer, recharts, dynamic-imports, performance]

requires:
  - phase: v03-05-polish
    provides: "Portal pages with inline Recharts charts"
provides:
  - "Bundle analyzer tooling via pnpm run analyze"
  - "Dynamic imports for Recharts-heavy sections (ai-gateway, traffic)"
  - "optimizePackageImports for lucide-react, recharts, date-fns"
affects: []

tech-stack:
  added: ["@next/bundle-analyzer"]
  patterns: ["Dynamic import with skeleton loading for chart-heavy sections"]

key-files:
  created:
    - web/app/(internal)/ai-gateway/cost-breakdown.tsx
    - web/app/(internal)/ai-gateway/token-trend.tsx
    - web/app/(internal)/traffic/traffic-charts.tsx
  modified:
    - web/next.config.ts
    - web/package.json
    - web/app/(internal)/ai-gateway/page.tsx
    - web/app/(internal)/traffic/page.tsx

key-decisions:
  - "Extract chart sections into separate files for dynamic import rather than lazy-loading the charts component itself"
  - "Scalar API reference already dynamically imported -- no changes needed there"

patterns-established:
  - "Dynamic import pattern: extract chart-heavy sections into separate component files, import via next/dynamic with skeleton loading placeholder"

requirements-completed: [POL-5.3]

duration: 4min
completed: 2026-03-22
---

# Phase v03-05 Plan 03: Frontend Bundle Optimization Summary

**Bundle analyzer integration, optimizePackageImports for recharts/date-fns/lucide-react, and dynamic imports for chart-heavy page sections**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T09:44:20Z
- **Completed:** 2026-03-22T09:48:33Z
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- Installed @next/bundle-analyzer with `pnpm run analyze` script for bundle visualization
- Added optimizePackageImports for recharts, date-fns, and lucide-react to tree-shake heavy libraries
- Extracted cost-breakdown and token-trend chart sections from ai-gateway page into lazy-loaded components
- Extracted traffic charts (RPS, latency, errors) into a lazy-loaded component
- All dynamic imports show skeleton loading placeholders while chart code loads

## Task Commits

Each task was committed atomically:

1. **Task 1: Add bundle analyzer and configure Next.js optimizations** - `da8dcb1` (chore)
2. **Task 2: Apply dynamic imports for heavy portal pages** - `71c3f30` (feat)

## Files Created/Modified
- `web/next.config.ts` - Bundle analyzer wrapper, reactStrictMode, optimizePackageImports expanded
- `web/package.json` - Added @next/bundle-analyzer devDep, analyze script
- `web/app/(internal)/ai-gateway/cost-breakdown.tsx` - Extracted cost-by-model and cost-by-consumer bar charts
- `web/app/(internal)/ai-gateway/token-trend.tsx` - Extracted 30-day token usage trend line chart
- `web/app/(internal)/ai-gateway/page.tsx` - Replaced inline charts with dynamic imports
- `web/app/(internal)/traffic/traffic-charts.tsx` - Extracted RPS, latency, and errors charts
- `web/app/(internal)/traffic/page.tsx` - Replaced inline charts with dynamic import

## Decisions Made
- Extracted chart sections into separate files rather than lazy-loading the shared charts.tsx component, because the page-level extraction gives better code splitting (each page only loads its own chart data/config)
- Scalar API reference was already dynamically imported in the catalog detail page, so no changes were needed
- Logs, audit, and plugins pages do not use Recharts, so no dynamic import changes were needed for them

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Bundle optimization complete
- All portal pages build successfully
- Bundle analyzer available for ongoing size monitoring via `ANALYZE=true pnpm build`

---
*Phase: v03-05-polish*
*Completed: 2026-03-22*
