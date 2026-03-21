---
phase: 05-observability
plan: 03
subsystem: infra
tags: [grafana, prometheus, dashboards, observability, monitoring]

requires:
  - phase: 05-observability-01
    provides: "Prometheus metrics (flexgw_requests_total, flexgw_request_duration_seconds, etc.)"
provides:
  - "Three Grafana dashboard JSON files for gateway overview, AI gateway, and upstream health"
  - "Ready-to-import dashboards referencing all flexgw_* metric names"
affects: [deployment, helm-charts, operations]

tech-stack:
  added: [grafana-dashboard-json]
  patterns: [templated-datasource, prometheus-histogram-quantiles, topk-table-panels]

key-files:
  created:
    - deploy/grafana/dashboards/gateway-overview.json
    - deploy/grafana/dashboards/ai-gateway.json
    - deploy/grafana/dashboards/upstream-health.json
  modified: []

key-decisions:
  - "Templated datasource ${DS_PROMETHEUS} for portability across Grafana instances"
  - "Schema version 39 targeting Grafana 10+ compatibility"
  - "Consumer label in Top 10 Consumers panel as placeholder until auth middleware populates it"

patterns-established:
  - "Dashboard JSON structure: __inputs for datasource templating, rows for logical grouping"
  - "PromQL patterns: rate()[5m] for counters, histogram_quantile for latency percentiles"

requirements-completed: [REQ-5.4]

duration: 4min
completed: 2026-03-21
---

# Phase 5 Plan 3: Grafana Dashboards Summary

**Three pre-built Grafana dashboards (Gateway Overview, AI Gateway, Upstream Health) with 37 total panels querying all flexgw_* Prometheus metrics**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-21T16:32:11Z
- **Completed:** 2026-03-21T16:36:00Z
- **Tasks:** 2
- **Files modified:** 3

## Accomplishments
- Gateway Overview dashboard with 14 panels covering RPS, error rate, active connections, latency percentiles, traffic by route/status, and top N tables
- AI Gateway dashboard with 14 panels covering tokens/sec, cost/min, LLM latency, fallback rate, budget utilization gauge, and provider error tracking
- Upstream Health dashboard with 9 panels covering per-upstream latency, error rate, status code distribution, and a summary table

## Task Commits

Each task was committed atomically:

1. **Task 1: Gateway Overview Grafana dashboard** - `47e6df7` (feat)
2. **Task 2: AI Gateway and Upstream Health Grafana dashboards** - `4091939` (feat)

## Files Created/Modified
- `deploy/grafana/dashboards/gateway-overview.json` - 14-panel dashboard for gateway-level metrics (RPS, latency, errors, top routes)
- `deploy/grafana/dashboards/ai-gateway.json` - 14-panel dashboard for AI/LLM metrics (tokens, cost, model latency, budget)
- `deploy/grafana/dashboards/upstream-health.json` - 9-panel dashboard for upstream backend health (latency, errors, status codes)

## Decisions Made
- Used `${DS_PROMETHEUS}` templated datasource so dashboards work on import without hardcoding a Prometheus instance name
- Set schema version 39 for Grafana 10+ compatibility
- Consumer label in "Top 10 Consumers" panel left as placeholder -- will populate once auth middleware adds consumer label to metrics

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All three dashboards ready for import into any Grafana instance with a Prometheus datasource
- Helm chart ConfigMaps for auto-provisioning can be added as a follow-up if needed
- Phase 05 observability foundation complete with metrics, structured logging, and dashboards

---
*Phase: 05-observability*
*Completed: 2026-03-21*
