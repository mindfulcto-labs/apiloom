---
phase: v04-05-insights
plan: 01
subsystem: api, observability, ui
tags: [insights, notifications, proactive-monitoring, go, react, chi]

requires:
  - phase: v04-03-agent-governance
    provides: Agent budgets and MCP gateway for budget approaching checks
provides:
  - Proactive insight engine with 5 detection rules
  - REST API for insights listing, dismissal, and summary
  - REST API for notification preferences CRUD
  - InsightCard component with full and compact modes
  - Dashboard integration showing top active insights
affects: [v04-05-insights, dashboard, notification-system]

tech-stack:
  added: []
  patterns: [consumer-defined-interfaces-for-data-sources, graceful-degradation-on-missing-deps, option-pattern-for-engine-config]

key-files:
  created:
    - internal/insights/engine.go
    - internal/insights/engine_test.go
    - internal/insights/rules.go
    - internal/insights/rules_test.go
    - internal/controlplane/handler_insights.go
    - internal/controlplane/handler_insights_test.go
    - internal/controlplane/handler_notifications.go
    - internal/controlplane/handler_notifications_test.go
    - web/components/insights/insight-card.tsx
  modified:
    - web/app/(internal)/dashboard/page.tsx

key-decisions:
  - "Consumer-defined interfaces for all rule data sources (BudgetQuerier, SLOQuerier, etc.) for testability and graceful degradation"
  - "Rules return empty slice with debug log when data source unavailable (not error)"
  - "Insights persisted regardless of notification preferences; preferences only control alerting"
  - "InsightCard supports compact mode for dashboard embedding"

patterns-established:
  - "Option pattern for engine configuration (WithRules, WithInterval)"
  - "Graceful degradation: nil data source = skip rule, not error"
  - "Severity-based UI theming (info=blue, warning=amber, critical=red)"

requirements-completed: [PRO-5.1, PRO-5.2]

duration: 9min
completed: 2026-03-22
---

# Phase v04-05 Plan 01: Proactive Insights Engine Summary

**Insight engine with 5 detection rules (budget, SLO, unused routes, cert expiry, error rates), notification preferences API, and dashboard widget**

## Performance

- **Duration:** 9 min
- **Started:** 2026-03-22T11:16:12Z
- **Completed:** 2026-03-22T11:25:08Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- InsightEngine runs periodic evaluation loop with deduplication (24h window) across all orgs
- Five detection rules with configurable thresholds and graceful degradation when data sources unavailable
- REST APIs for insight listing (filtered, paginated), dismissal, severity summary, and notification preferences
- InsightCard component with full and compact modes, severity-colored theming
- Dashboard updated with top-3 active insights section and "all clear" indicator

## Task Commits

Each task was committed atomically:

1. **Task 1: Insight engine and detection rules** - `88a5916` (feat, TDD)
2. **Task 2: Notification preferences API and dashboard insight cards** - `c732039` (feat)

## Files Created/Modified
- `internal/insights/engine.go` - InsightEngine with background loop, dedup, alerting, notification pref filtering
- `internal/insights/engine_test.go` - Engine tests: run, dedup, error handling, notification prefs
- `internal/insights/rules.go` - 5 rules: BudgetApproaching, SLODegrading, UnusedRoute, CertExpiry, HighErrorRate
- `internal/insights/rules_test.go` - Table-driven tests for all 5 rules plus graceful degradation
- `internal/controlplane/handler_insights.go` - GET /insights, GET /insights/summary, POST /insights/:id/dismiss
- `internal/controlplane/handler_insights_test.go` - Handler tests with mock stores
- `internal/controlplane/handler_notifications.go` - GET/PUT /notifications/preferences
- `internal/controlplane/handler_notifications_test.go` - Preferences CRUD tests with validation
- `web/components/insights/insight-card.tsx` - InsightCard, CompactInsightCard, InsightSummaryBadge
- `web/app/(internal)/dashboard/page.tsx` - Added insights section with compact cards

## Decisions Made
- Consumer-defined interfaces for all rule data sources to allow independent deployment and testing
- Rules return empty slice (not error) when data source unavailable, with debug log
- Insights always persisted; notification preferences only control alert delivery
- InsightCard supports compact mode for dashboard embedding (icon + title + action only)

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- Pre-existing compile error in `internal/anomaly/detector.go` prevents `./internal/controlplane/...` recursive test (not caused by our changes). Direct package test `./internal/controlplane/` works fine. Logged as out-of-scope.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Insight engine ready to wire to real data sources (budget store, SLO tracker, traffic metrics, cert store)
- Notification preferences ready for integration with alerter channels
- Dashboard widget ready to connect to live API endpoints

---
*Phase: v04-05-insights*
*Completed: 2026-03-22*
