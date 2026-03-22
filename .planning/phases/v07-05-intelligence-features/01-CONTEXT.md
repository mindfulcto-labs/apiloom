# Phase 5: Intelligence Features — Context

**Phase:** v07-05-intelligence-features
**Milestone:** Apiloom v0.7.0 — The Intelligent API Operating System
**Requirements addressed:** INT-05, INT-06, INT-07, INT-08, INT-09, INT-10, INT-12

---

## What This Phase Builds

The intelligence layer makes the platform answer operational questions automatically. Six concrete capabilities:

1. **Impact Analysis (INT-05)** — "What breaks if I deprecate /payments/v2?" Graph traversal + revenue data → affected consumers, services, revenue estimates.
2. **Root Cause Analysis (INT-06)** — "Why is checkout slow?" Causal chain from anomaly through upstream hops, metric-backed at each hop.
3. **Cost Attribution (INT-07)** — "What does API X cost per request?" AI token costs aggregated through graph, per-consumer/model/route.
4. **Anomaly Baselines (INT-08)** — p50/p95/p99 latency, error rate, volume statistical baselines per route and consumer. Z-score detection. Stored in Postgres.
5. **Config-Anomaly Correlation (INT-09)** — Correlate metric shifts with recent config changes (config_versions table). Suggest root cause: "Latency increased 3x after version 47 changed auth block timeout."
6. **Proactive Insights (INT-10)** — Rate limit saturation warnings, budget alerts, schema drift, consumer churn signals. New insight rules on top of existing InsightEngine.
7. **Sub-2s SLA (INT-12)** — All queries must complete in under 2 seconds.

---

## What Already Exists (Do Not Re-implement)

### Go Backend — Existing and Working

**`internal/ontology/`**
- `GraphStore` interface (GraphReader + GraphWriter + GraphAnalyzer)
- `GraphQueryService` — `ImpactAnalysis(ctx, nodeID)` and `DependencyGraph(ctx, nodeID, depth)` (already implemented)
- `AttributionEngine` — `LatencyAttribution(ctx, routeID, tr)` and `CostAttribution(ctx, orgID, tr, groupBy)` (already implemented)
- `PromQuerier` interface for metric queries
- `TimeRange` type with normalization

**`internal/anomaly/`**
- `Detector` with `DetectAnomalies(ctx)` — z-score detection via PromQL (gateway-level only)
- `RootCauseAnalyzer` with `AnalyzeRootCause(ctx, anomaly)` — graph traversal for upstream anomalies
- `SLOTracker` with `Evaluate(ctx, slo)` — SLO burn rate computation
- `Anomaly`, `RootCause`, `ChainHop`, `MetricSnapshot` types
- `Kind`, `Severity`, `SeverityFromSigma()` helpers

**`internal/insights/`**
- `InsightEngine` — rule-based engine with 5-minute interval, dedup, alerting
- `InsightRule` interface — `Name() string` + `Evaluate(ctx, orgID) ([]Insight, error)`
- 5 existing rules: `BudgetApproachingRule`, `SLODegradingRule`, `UnusedRouteRule`, `CertificateExpiryRule`, `HighErrorRateRule`
- `Insight` type with all fields (ID, Type, Severity, Title, Description, Recommendation, ActionURL, NodeID, NodeType)

**`internal/controlplane/`**
- `handler_anomaly.go` — `GET /api/v1/anomalies`, `GET /api/v1/anomalies/:id`
- `handler_attribution.go` — `GET /api/v1/attribution/latency/:routeId`, `GET /api/v1/attribution/cost`
- `handler_graph.go` — `GET /api/v1/graph/dependencies/:nodeId`, `GET /api/v1/graph/impact/:nodeId`
- `handler_insights.go` — `GET /insights/`, `POST /insights/:id/dismiss`, `GET /insights/summary`

**`internal/domain/`**
- `GraphNode`, `GraphEdge`, `ImpactResult`, `DependencyResult` types
- `NodeType`, `EdgeType` constants (full set including Consumer, Route, Backend, Agent, Model)
- `EdgeType` includes `EdgeTypeSubscribesTo`, `EdgeTypeDependsOn`, `EdgeTypeRoutesTo`

### What IS Missing (Phase 5 Must Build)

1. **Per-route/consumer baselines in Postgres** — Detector only runs gateway-level checks via PromQL. No per-route statistical baselines stored in DB. INT-08 requires `route_baselines` and `consumer_baselines` tables.

2. **Config-anomaly correlation** — No code that joins anomaly timestamps against `config_versions` table. INT-09.

3. **Revenue impact in impact analysis** — `ImpactAnalysis()` returns graph nodes. No billing data attached. INT-05 asks for revenue impact.

4. **New insight rules** — Missing: `RateLimitSaturationRule`, `BudgetAlertRule` (for teams, not just agents), `SchemaDriftRule`, `ConsumerChurnRule`. INT-10.

5. **Baseline computation pipeline** — No background job computing p50/p95/p99 from raw traffic data per route/consumer. INT-08.

6. **`GET /api/v1/intelligence/impact/:nodeId` enriched endpoint** — Existing endpoint returns graph items without revenue or consumer counts. INT-05 needs enriched response.

7. **`GET /api/v1/intelligence/root-cause/:anomalyId`** — Existing anomaly handler returns an `Anomaly` but does not auto-run `RootCauseAnalyzer`. INT-06.

8. **`GET /api/v1/intelligence/baselines`** — No endpoint. INT-08.

9. **`GET /api/v1/intelligence/correlations`** — No endpoint. INT-09.

10. **Web UI tabs** — Intelligence page has graph view but no Impact Analysis, Root Cause, Cost Attribution, Baselines, or Insights tabs.

---

## Dependencies This Phase Receives

### From Phase 1 (Ontology Core)
- `GraphStore` implementation backed by Apache AGE
- Node types: Route, Consumer, Backend, Agent, Model, Team, Org
- Edge types: subscribes_to, depends_on, routes_to, applies_to, consumes
- `internal/ontology/store.go` — GraphStore interface (already exists as stub)

### From Phase 2 (Traffic Population)
- Traffic-inferred edges with confidence scores in AGE graph
- Schema fingerprint data in `schema_fingerprints` table
- Consumer behavioral profiles in `consumer_profiles` table
- `request_traces` observation data

### From Phase 4 (Graph RAG Core)
- NL query pipeline (INT-02, INT-03, INT-04) — Phase 5 does NOT build NL; it builds the deterministic engines NL will call
- Semantic metric layer definitions

---

## Key Interfaces to Extend

### Impact Analysis (enrich existing)

Existing: `ImpactAnalysis(ctx, nodeID) ([]ImpactItem, error)` returns graph traversal items.

Phase 5 adds `ImpactAnalysisEngine` wrapping `GraphQueryService` with revenue enrichment:

```go
type ImpactAnalysisResult struct {
    AffectedNodes    []ImpactItem    `json:"affected_nodes"`
    ConsumerCount    int             `json:"consumer_count"`
    RevenueAtRisk    float64         `json:"revenue_at_risk_usd"`
    MigrationEffort  string          `json:"migration_effort"` // "low" | "medium" | "high"
    Recommendations  []string        `json:"recommendations"`
}
```

### Baseline Storage (new)

```sql
-- 026_create_route_baselines.up.sql
CREATE TABLE route_baselines (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    route_id        UUID NOT NULL,
    metric          TEXT NOT NULL,          -- 'p50_ms', 'p95_ms', 'p99_ms', 'error_rate', 'rps'
    p50             DOUBLE PRECISION,
    p95             DOUBLE PRECISION,
    p99             DOUBLE PRECISION,
    mean            DOUBLE PRECISION NOT NULL,
    std_dev         DOUBLE PRECISION NOT NULL,
    sample_count    INTEGER NOT NULL,
    window_hours    INTEGER NOT NULL DEFAULT 24,
    computed_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, route_id, metric, window_hours)
);

CREATE TABLE consumer_baselines (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    consumer_id     UUID NOT NULL,
    metric          TEXT NOT NULL,
    p50             DOUBLE PRECISION,
    p95             DOUBLE PRECISION,
    p99             DOUBLE PRECISION,
    mean            DOUBLE PRECISION NOT NULL,
    std_dev         DOUBLE PRECISION NOT NULL,
    sample_count    INTEGER NOT NULL,
    window_hours    INTEGER NOT NULL DEFAULT 24,
    computed_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, consumer_id, metric, window_hours)
);
```

### Config-Anomaly Correlation (new)

```go
type CorrelationResult struct {
    AnomalyID      uuid.UUID `json:"anomaly_id"`
    ConfigVersionID uuid.UUID `json:"config_version_id"`
    ConfigVersion  int       `json:"config_version"`
    Author         string    `json:"author"`
    Description    string    `json:"description"`
    ChangedAt      time.Time `json:"changed_at"`
    MetricShiftAt  time.Time `json:"metric_shift_at"`
    LagSeconds     float64   `json:"lag_seconds"`
    Confidence     float64   `json:"confidence"` // 0.0-1.0
    Evidence       string    `json:"evidence"`
}
```

---

## Architecture Constraints

- **Admin-time only.** No Phase 5 code touches the data plane hot path.
- **TDD mandatory.** Failing test first, then implement.
- **`go build ./...` must pass** after each task.
- **CGO_ENABLED=0** — no C dependencies.
- **Context + 5s timeout** on every Postgres query.
- **errgroup, not bare goroutines** in background jobs.
- **Interfaces defined in consumer package** (not provider).
- All new HTTP endpoints: RFC 7807 errors, cursor pagination, `group_by` allowlisting.

---

## Wave Structure

| Plan | Wave | Focus | Autonomous |
|------|------|-------|-----------|
| 01 | 1 | Baseline storage + computation pipeline | yes |
| 02 | 1 | Impact analysis enrichment + root cause API | yes |
| 03 | 2 | Config-anomaly correlation engine | yes |
| 04 | 2 | Proactive insight rules (rate limit, churn, schema drift) | yes |
| 05 | 3 | Intelligence REST API surface + performance SLA | yes |
| 06 | 3 | Web UI intelligence tabs | yes |

---

## Performance Target (INT-12)

All `/api/v1/intelligence/*` endpoints must respond in < 2 seconds under normal load.

Strategy:
- Baselines are pre-computed (background job, not per-request)
- Correlation query: indexed timestamp join, limited to last 100 config versions
- Impact analysis: already has AGE graph traversal; revenue join is one SQL lookup
- Postgres indexes: `(org_id, route_id)`, `(computed_at)` on baseline tables
- Test with `require.Less(t, elapsed, 2*time.Second)` in integration tests

---

*Generated: 2026-03-22*
*Phase depends on: v07-01 (Ontology Core), v07-02 (Traffic Population), v07-04 (Graph RAG Core)*
