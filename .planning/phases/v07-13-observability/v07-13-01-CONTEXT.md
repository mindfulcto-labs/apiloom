# Phase 13: Observability — Context

**Phase:** v07-13-observability
**Version:** v0.7.0
**Date defined:** 2026-03-22
**Theme:** New Relic / Datadog quality observability built into the platform

---

## What We Are Building

New Relic-style observability that is native to Apiloom — not a Grafana dashboard bolted on the side.
Every metric, trace, log, and alert surfaces in the same portal where operators manage their APIs.
The experience is: click a spike on a latency graph → see the individual requests → open a trace → read the log entries. Zero context switching. Zero external tools required.

This phase is the **visible payoff** for the OTel and Prometheus instrumentation already wired into the gateway (v0.1.0). All the signals already exist. This phase makes them actionable for humans.

---

## Requirements

| ID | Requirement |
|----|-------------|
| OBS-01 | Real-time interactive traffic graphs with drill-down by route, consumer, method, status code |
| OBS-02 | Distributed tracing visualization — flame chart and span waterfall for any request |
| OBS-03 | Correlate logs, traces, and metrics for a single request in one unified view |
| OBS-04 | Threshold alerts on any metric (latency, error rate, volume, cost) with configurable conditions |
| OBS-05 | Latency heatmaps (time x endpoint, color-coded by percentile) |
| OBS-06 | Drill-down path: dashboard metric → specific requests → individual trace → log entries |
| OBS-07 | Real-time streaming metrics (SSE-powered, sub-second updates) |
| OBS-08 | AI-specific observability (token usage per model, cost per provider, latency, budget burn rate) |
| OBS-09 | Custom dashboards with configurable metric widgets |
| OBS-10 | Auto-generated service map showing health, latency, throughput per edge |

---

## Existing Infrastructure (Use, Do Not Replace)

### Go Backend

- `internal/observability/metrics.go` — Prometheus metrics: `flexgw_requests_total`, `flexgw_request_duration_seconds`, `flexgw_active_connections`, upstream variants
- `internal/observability/ai_metrics.go` — AI Prometheus metrics: `flexgw_llm_tokens_total`, `flexgw_llm_request_cost_dollars`, `flexgw_llm_request_duration_seconds`, `flexgw_llm_budget_utilization_ratio`
- `internal/observability/tracing.go` — OTel TracerProvider with OTLP gRPC export, W3C propagator
- `internal/observability/logging.go` — structured slog middleware
- `internal/controlplane/` — 53 handler files, chi router, RFC 7807 errors, cursor pagination
- `internal/anomaly/` — anomaly detection domain (filter, severity, status)
- `internal/domain/errors.go` — sentinel errors

### Frontend

- `web/lib/api/sse.ts` — `useSSE<T>()` hook with exponential backoff, `useTrafficStream()` with mock fallback
- `web/lib/api/types.ts` — `TrafficMetrics`, `RequestLog`, `TopRoute`, `RequestLogListParams` already defined
- `web/lib/api/hooks.ts` — `@tanstack/react-query` hooks, `apiClient`
- `web/lib/api/client.ts` — typed `apiClient` wrapper
- `web/app/(internal)/traffic/` — existing traffic page with Recharts charts (SSE-connected)
- `web/app/(internal)/logs/` — existing logs page with `log-detail-sheet.tsx`
- Recharts `^2.15.4` — already installed, used on traffic page
- `@xyflow/react` `^12.10.1` — already installed (used for service map/topology)
- `react-force-graph-2d` `^1.29.1` — already installed
- `zustand ^5.0.12` — for custom dashboard widget state
- `@tanstack/react-table ^8.21.3` — for log/request tables

---

## Locked Decisions

1. **Recharts** for all time-series, heatmaps, bar charts — already in package.json, already used
2. **@xyflow/react** for the service map — already installed and used elsewhere
3. **SSE pattern from `useSSE<T>()`** — extend, do not replace
4. **Mock fallback pattern** (3s timeout → generate mock data) — every new SSE hook follows same pattern
5. **No external observability tool** — no Grafana embed, no Datadog, no New Relic iframe
6. **Postgres only** — trace storage, alert rules, custom dashboard configs all go in Postgres
7. **chi router + RFC 7807 errors** — all new endpoints follow existing controlplane conventions
8. **sqlc for queries** — no hand-written query execution, new queries via sqlc
9. **TDD mandatory** — failing test first on all Go code

---

## Architecture Decisions for This Phase

### Trace Storage
OTel sends spans to OTLP collector. For in-platform trace retrieval (OBS-02, OBS-03, OBS-06):
- Store trace summaries in Postgres (`obs_traces` table: trace_id, root_span_id, service, duration_ms, status, timestamps)
- Store spans in `obs_spans` table (span_id, trace_id, parent_id, name, start_time, duration_ms, attributes JSONB, status)
- Postgres is sufficient for demo-scale and keeps the "no external tool" invariant
- In production, operators point OTel to Tempo/Jaeger — the platform UI can read from there too (v0.8.0)

### Alert Storage
Alert rules in `obs_alert_rules` table (metric name, condition, threshold, window, notification channel).
Alert firing state in `obs_alert_state` table.
Alert evaluation runs in a background goroutine in the controlplane (errgroup, context-cancellable).

### Custom Dashboards
Dashboard configs in `obs_dashboards` table (id, org_id, name, layout JSONB — widget type, metric query, position, size).
Widgets are rendered on the frontend from config — no server-side rendering of charts.

### Real-Time Streaming
New SSE streams needed:
- `/api/v1/obs/stream/metrics` — aggregate gateway metrics (extends existing `/traffic/stream`)
- `/api/v1/obs/stream/ai` — AI-specific token/cost stream
Both follow the existing SSE pattern: `text/event-stream`, JSON payloads, goroutine per connection in errgroup.

### Service Map
Nodes: routes, backends, consumers (from existing Postgres tables).
Edges: computed from request logs (source → destination pairs with latency/throughput aggregates).
Rendered with `@xyflow/react` (same library as intelligence topology, different data shape).

---

## Deferred

- Jaeger/Tempo integration (read traces from external store) — v0.8.0
- Slack / PagerDuty webhook alert delivery — phase 19 (notification pipeline) handles this
- SLO burn rate widgets — requires SLO definition work from anomaly phase
- Mobile-optimized dashboard — web-first is sufficient

---

## Plan Structure

| Plan | Scope | Requirements |
|------|-------|-------------|
| 13-01 | Metrics API backend + DB schema | OBS-07, OBS-01 (backend) |
| 13-02 | Trace storage backend + correlation API | OBS-02, OBS-03, OBS-06 (backend) |
| 13-03 | Alert rules backend | OBS-04 |
| 13-04 | Real-time traffic graphs UI (drill-down) | OBS-01, OBS-07 |
| 13-05 | Trace viewer + log correlation UI | OBS-02, OBS-03, OBS-06 |
| 13-06 | Latency heatmap + AI observability UI | OBS-05, OBS-08 |
| 13-07 | Alert management UI | OBS-04 |
| 13-08 | Service map UI | OBS-10 |
| 13-09 | Custom dashboard builder | OBS-09 |

Wave 1 (parallel): 13-01, 13-02, 13-03
Wave 2 (parallel): 13-04, 13-05, 13-06, 13-07, 13-08
Wave 3 (sequential): 13-09 (depends on widget patterns from 13-04, 13-06)
