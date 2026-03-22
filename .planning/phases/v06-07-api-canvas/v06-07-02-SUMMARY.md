---
phase: v06-07-api-canvas
plan: 02
subsystem: ui
tags: [react-force-graph-2d, canvas-animation, live-metrics, topology, intelligence]

# Dependency graph
requires:
  - phase: v06-07-api-canvas
    provides: dependency graph component and graph API
provides:
  - Live topology view with pulsing RPS nodes
  - fetchLiveMetrics API for per-node traffic simulation
  - Fullscreen graph mode with Escape exit
  - Graph/Live view toggle on intelligence page
affects: [v06-07-api-canvas, intelligence-page]

# Tech tracking
tech-stack:
  added: []
  patterns: [canvas-animation-loop, metrics-polling, segmented-view-toggle, fullscreen-overlay]

key-files:
  created:
    - web/components/intelligence/live-topology.tsx
    - web/components/intelligence/topology-node.tsx
  modified:
    - web/lib/api/graph.ts
    - web/app/(internal)/intelligence/page.tsx
    - web/components/intelligence/graph-controls.tsx

key-decisions:
  - "Canvas-based pulsing via requestAnimationFrame throttled to ~30fps for smooth animation without perf hit"
  - "Segmented control instead of Tabs component for compact view toggle"
  - "Metrics polling at 5s interval with jittered mock data to simulate realistic traffic variation"

patterns-established:
  - "Canvas painter pattern: separate paintTopologyNode function for testable node rendering"
  - "Fullscreen overlay: fixed position z-50 with Escape key handler"

requirements-completed: [CANVAS-02]

# Metrics
duration: 4min
completed: 2026-03-22
---

# Phase v06-07 Plan 02: Live API Topology Summary

**Live topology with canvas-animated pulsing nodes scaled by RPS, health-colored by error rate, with 5s auto-refresh and fullscreen mode**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-22T17:11:43Z
- **Completed:** 2026-03-22T17:16:00Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Topology nodes pulse proportionally to RPS (8-24px radius, faster pulse at higher traffic)
- Health ring colors: green (<1% errors), yellow (1-3%), red (>3%)
- Live/Graph segmented view toggle defaulting to Live mode
- Fullscreen toggle with Escape key to exit
- 5-second polling with jittered mock metrics data

## Task Commits

Each task was committed atomically:

1. **Task 1: Add RPS data to graph API and create pulsing topology nodes** - `e04ad83` (feat)
2. **Task 2: Wire live topology into Intelligence page** - `74ff758` (feat)

## Files Created/Modified
- `web/components/intelligence/topology-node.tsx` - Canvas painter with health colors, RPS scaling, pulse animation
- `web/components/intelligence/live-topology.tsx` - Force-graph wrapper with 5s metrics polling, live indicator
- `web/lib/api/graph.ts` - Added fetchLiveMetrics mock API with per-node jitter
- `web/app/(internal)/intelligence/page.tsx` - Live/Graph toggle, fullscreen mode, conditional depth slider
- `web/components/intelligence/graph-controls.tsx` - Added hideDepth prop

## Decisions Made
- Used canvas-based animation (requestAnimationFrame throttled to ~30fps) rather than CSS animations since force-graph-2d already uses canvas
- Built custom segmented control rather than Tabs component for a more compact UI in the controls bar
- Mock metrics use deterministic hash with random jitter to simulate realistic traffic variance across refreshes

## Deviations from Plan
None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Live topology is fully functional with mock data
- Ready for real backend metrics integration when API endpoint is available

---
*Phase: v06-07-api-canvas*
*Completed: 2026-03-22*
