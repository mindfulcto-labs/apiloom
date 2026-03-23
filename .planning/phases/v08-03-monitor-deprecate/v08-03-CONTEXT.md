# Phase 3: Monitoring & Deprecation — Context

**Phase ID:** v08-03-monitor-deprecate
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-02-deploy-version (for sunset pipeline), v07-13-observability (for obs infra)

## Problem Statement

Current monitoring checks uptime and latency, but not correctness. An API can return 200 with a
negative price field and no alert fires. SLO tracking is an afterthought — manually configured in
Grafana with no connection to the ontology. Consumer health dashboards don't exist: consumers have
no way to see their own error rates or know they're approaching rate limits before hitting them.
The deprecation pipeline in Phase 2 sets status but sends no notifications and tracks no migration
progress.

Phase 3 closes these gaps: semantic monitoring (correctness, not just uptime), automatic SLO
management with burn rate tracking, consumer-facing health dashboards, and the full graduated
sunset notification pipeline.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Anomaly detection engine | Statistical baselines, alerts | `internal/anomaly/` |
| Alert rules + AlertEngine | Threshold-based alerts with evaluation loop | `internal/obs/` |
| Notification pipeline | InAppAlertChannel, Dispatcher | `internal/notification/` |
| SunsetStage types | Active/Deprecated/Degraded/Gone/Removed | `internal/domain/deployment.go` (Phase 2) |
| Request traces | Traffic observations stored in request_traces | `internal/obs/` |
| Consumer CRUD | Consumers with org association | `internal/controlplane/` |
| Webhook management | Webhook registry and delivery | `internal/webhook/` |
| Schema fingerprints | SHA-256 response shape tracking | `internal/block/schemafp/` |

## Gaps (What This Phase Must Close)

### MD-01: Semantic Monitoring
- Anomaly detection checks error rate and latency but not response correctness
- No "semantic invariant" engine: cannot express "prices should never be negative"
- Schema drift detection exists (schemafp) but does not emit semantic alerts
- No alert for "response body now includes field X that wasn't there before"

### MD-02: Automatic SLO Management
- SLOs can be set in the UI but burn rate tracking is not implemented
- No burn rate calculation: (error_budget_consumed / total_error_budget) per rolling window
- No SLO violation prediction based on current burn rate trend
- SLO compliance history not stored — only current state visible

### MD-03: Consumer Health Dashboards
- No consumer-facing view of their own error rates, latencies, approaching limits
- No "your error rate is 3x higher than average for this plan tier" comparison
- Consumer-specific page at `/portal/health` does not exist
- No proactive notification when consumer approaches 80% of rate limit or budget

### MD-04: Graduated Sunset Pipeline
- SunsetStage exists but stage transitions are not automated on schedule
- No notification sent to consumers on deprecation or sunset
- No migration progress tracking: who has migrated, who hasn't
- No follow-up reminder scheduler

### MD-05: Dependency Health Monitoring
- Upstream dependency health is not tracked via the ontology
- No alert when a third-party API that Apiloom depends on degrades
- No dependency health summary in the dashboard

## Key Design Decisions

- **Semantic invariants stored as JSON rules in Postgres** — each rule has {field, operator, value}: e.g., `{field: "price", op: "gte", value: 0}`. The SemanticMonitor block evaluates rules against response bodies on the hot path. Rules are small and evaluation is O(fields), not O(traffic).
- **SLO burn rate uses 1h and 6h rolling windows** — following SRE book recommendations. Short window catches rapid burns. Long window catches slow burns. Both stored as materialized view (refresh every 60s).
- **Consumer health page is in the client portal** — lives at `/portal/health`, uses consumer's JWT to scope all queries. Backend enforces org scoping: a consumer cannot see another consumer's data.
- **Sunset notifications use existing notification pipeline** — new channel type `SunsetChannel` wraps the existing Dispatcher. Emails use the existing outbound email block (if configured) or fall back to in-app only.
- **Migration progress tracked per consumer** — `sunset_migration_progress` table: (sunset_id, consumer_id, status: not_started|in_progress|migrated, last_activity_at). "Migrated" means zero calls to the deprecated route in the last 7 days.

## Phase Requirements (IDs to Reference)

- MD-01: Semantic monitoring with correctness invariants
- MD-02: Automatic SLO management with burn rate tracking
- MD-03: Consumer health dashboards
- MD-04: Graduated sunset pipeline with automated notifications
- MD-05: Dependency health monitoring

## Success Criteria

1. SemanticMonitor block evaluates JSON rules against response bodies in <5ms overhead
2. SLO burn rate calculated on 1h and 6h windows, stored, accessible via API
3. Consumer health page at /portal/health shows their error rates, latencies, approaching limits
4. Deprecated route triggers notification to all subscribed consumers within 5 minutes
5. Sunset migration progress tracked per consumer (migrated / in-progress / not-started)
6. Dependency health summary in dashboard shows upstream API health scores
