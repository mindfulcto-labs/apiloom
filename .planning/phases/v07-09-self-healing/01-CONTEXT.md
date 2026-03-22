# Phase 9: Self-Healing Core — Context

**Phase:** v07-09-self-healing
**Milestone:** v0.7.0 — The Intelligent API Operating System
**Requirements:** AO-01, AO-02, AO-03, AO-10
**Status:** Ready to plan
**Created:** 2026-03-22

---

## Goal

Build the detection-and-notification backbone for autonomous operations: a continuously running anomaly detection engine, a config-metric correlation engine that attributes root causes to recent config changes, a typed remediation action registry that defines what the platform can automate, and a multi-channel notification pipeline (in-app, email, Slack, webhook) that delivers alerts when anomalies occur.

This phase delivers the "detect" and "notify" halves of the self-healing loop. The "execute" half (autonomous remediation, golden paths, guardrails) is Phase 10.

---

## What Already Exists

The codebase has meaningful prior art in `internal/anomaly/` that Phase 9 builds on:

### `internal/anomaly/` — Substantial groundwork

- **`detector.go`**: `Detector` struct with `Run(ctx, handler)` loop, z-score based detection on latency/error-rate/throughput/cost. Uses `PromQuerier` interface. **Gap:** Only checks gateway-level metrics. Needs per-route/per-consumer breakdowns (AO-01).
- **`alerter.go`**: `Alerter` struct with `AlertChannel` interface. Implements `WebhookAlertChannel`, `SlackAlertChannel`, `EmailAlertChannel`. Uses `errgroup` for concurrent delivery, 15-min dedup. **Gap:** No in-app channel (persisted DB notifications). This is the primary AO-10 gap.
- **`rootcause.go`**: `RootCauseAnalyzer` traverses ontology upstream graph. **Gap:** No `ConfigCorrelator` — no logic that checks "did a config change precede this anomaly?" (AO-02).
- **`types.go`**: `Anomaly`, `RootCause`, `ChainHop`, `MetricSnapshot` structs. Clean, usable.
- **`slo.go`**: `SLODefinition`, `SLOStatus`, burn rate computation.

### `internal/webhook/` — Complete delivery infrastructure

- HMAC-SHA256 signed webhook delivery with retry, deduplication, store.
- Event types `anomaly.detected`, `anomaly.resolved`, `slo.breached` already defined.
- `WebhookAlertChannel` in `alerter.go` already wires into this.

### `internal/insights/` — Proactive insight engine

- `Engine` with pluggable `InsightRule` interface, periodic evaluation, `NotifPrefStore`.
- `NotificationPreferences` struct with channels map, mute rules, quiet hours.
- Rules: budget approach, SLO degradation, unused route, cert expiry, high error rate.

### `internal/controlplane/`

- `AnomalyHandler` (GET /api/v1/anomalies, GET /api/v1/anomalies/:id) — wired, real.
- `handler_notifications.go` — preferences CRUD wired to `insights.NotifPrefStore`.
- `handler_notifications_stub.go` — stub data for in-app notifications (GET /notifications, unread-count). **These stubs need real implementations.**
- `store_config_versions.go` — `config_versions` table with snapshot, author, description, `created_at`.

### `internal/ontology/`

- `config_sync.go` — listens to LISTEN/NOTIFY and populates ontology objects.
- `api_graph.go` — `GetUpstream` method that feeds `RootCauseAnalyzer`.

---

## What Phase 9 Must Build

### 1. Per-Route/Consumer Anomaly Detection (AO-01)

Current `detector.go` only checks gateway-aggregate metrics. Phase 9 extends it to check per-route and per-consumer breakdowns using labeled PromQL queries, so anomalies are attributed to specific routes/consumers rather than just "the gateway."

Files to extend: `internal/anomaly/detector.go`, `internal/anomaly/types.go`

New: `internal/anomaly/route_checks.go` — per-route/consumer metric check builder.

### 2. Config-Metric Correlation Engine (AO-02)

A new `Correlator` struct in `internal/anomaly/correlator.go` that:
- Queries `config_versions` for changes in the lookback window (last 30 minutes)
- Cross-references the anomaly's `DetectedAt` with config change timestamps
- Attaches a `ConfigCorrelation` to the anomaly if a config version change precedes the metric shift by < 5 minutes
- Populates `triggered_by` edges in the ontology when correlation confidence > 0.7

Migration: no new table needed — uses existing `config_versions`.

### 3. Remediation Action Registry (AO-03)

A new package `internal/remediation/` with:
- `Action` type: ID, name, description, risk level (low/medium/high/critical), target object type, parameters schema
- `Registry` struct: typed catalog of automatable actions (cert_rotation, cache_clear, config_revert, scale_up, rate_limit_adjust)
- `ActionValidator` interface: validates preconditions before an action can be registered or proposed
- REST handler: `GET /api/v1/remediation/actions` — list available actions with risk level and target types

This is the contract definition layer. Phase 10 implements the execution engine.

### 4. In-App Notification Store (AO-10)

The biggest gap. The stub in `handler_notifications_stub.go` returns hardcoded demo data. Phase 9 replaces it with:
- Migration: `notifications` table (id, org_id, type, title, body, severity, is_read, metadata JSONB, created_at)
- `internal/notification/` package: `Store`, `Notification` type, `Dispatcher` that fans out to in-app + channels
- `InAppAlertChannel` in alerter.go (or a separate channel) that writes to the `notifications` table
- REST handler replacement: real `GET /notifications`, `POST /notifications/:id/read`, `GET /notifications/unread-count`

Email and Slack channels already exist in `alerter.go`. This plan wires them through the `Dispatcher` so all channels go through one pipeline with preference filtering.

---

## Dependencies

- **Phase 1 (Ontology Core)**: `internal/ontology/api_graph.go` provides `GetUpstream` used by `RootCauseAnalyzer`. Must be complete before AO-02 correlation can attach `triggered_by` edges.
- **Phase 5 (Intelligence Features)**: Anomaly detection baselines (per-route/consumer statistical baselines). Phase 9 extends the detector; Phase 5 established the baseline computation pattern.
- **`config_versions` table**: Present since v0.6.0 via `store_config_versions.go`. No new migration needed for the correlation engine.
- **`internal/webhook/` emitter**: Already wired; webhook alert channel exists.
- **`internal/insights/engine.go`**: `NotificationPreferences` and `NotifPrefStore` — reused by Phase 9 notification dispatcher.

---

## Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| Extend `anomaly.Detector` rather than replace | Per-route checks are additive; gateway-level checks still needed |
| `Correlator` queries `config_versions` directly | No new table; `config_versions` already tracks all mutations with timestamps |
| `notifications` table in Postgres | Consistent with platform's PostgreSQL-only constraint; enables cursor pagination |
| `InAppAlertChannel` implements `AlertChannel` interface | Plugs into existing `Alerter` fan-out without structural change |
| Remediation registry is read-only in Phase 9 | Phase 10 adds execution engine; registry defines contracts first |
| No Redis, no separate message bus | Platform constraint: PostgreSQL only |

---

## Wave Structure

```
Wave 1 (parallel):
  Plan 01 — Per-Route Anomaly Detection Engine (extends detector, adds route/consumer checks)
  Plan 02 — Config-Metric Correlation Engine (Correlator, ConfigCorrelation, triggered_by edges)

Wave 2 (parallel, after Wave 1):
  Plan 03 — Remediation Action Registry (new package, REST endpoint, risk-stratified catalog)
  Plan 04 — Notification Pipeline: In-App Store + Dispatcher (replaces stub, all channels unified)
```

Plans 01 and 02 are independent — detector extension and correlator touch different files. Plans 03 and 04 are independent of each other but both benefit from the anomaly types defined in Wave 1.

---

## Interfaces Available to Executors

From `internal/anomaly/detector.go`:
```go
type PromQuerier interface {
    QueryInstant(ctx context.Context, query string) (float64, error)
    QueryStats(ctx context.Context, query string, window time.Duration) (*MetricSnapshot, error)
}

type DetectorConfig struct {
    Interval time.Duration // default 30s
    Cooldown time.Duration // default 5min
}

func NewDetector(prom PromQuerier, cfg DetectorConfig) *Detector
func (d *Detector) Run(ctx context.Context, handler func([]Anomaly)) error
func (d *Detector) DetectAnomalies(ctx context.Context) ([]Anomaly, error)
```

From `internal/anomaly/alerter.go`:
```go
type AlertChannel interface {
    Send(ctx context.Context, alert AlertPayload) error
    Type() string
}

type AlertPayload struct {
    AnomalyID    uuid.UUID
    Type         Kind
    Severity     Severity
    Service      string
    Description  string
    RootCause    string
    DetectedAt   time.Time
    DashboardURL string
}

func NewAlerter(channels ...AlertChannel) *Alerter
func (a *Alerter) Send(ctx context.Context, payload AlertPayload) error
```

From `internal/anomaly/types.go`:
```go
type Kind string  // KindLatencySpike, KindErrorRateJump, KindThroughputDrop, KindCostSpike
type Severity string  // SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical
type Anomaly struct { ID, Type, Severity, NodeID, NodeType, NodeLabel, CurrentVal, BaselineVal, Sigma, DetectedAt, ResolvedAt, RootCause }
```

From `internal/controlplane/store_config_versions.go`:
```go
type ConfigVersion struct {
    ID             uuid.UUID
    OrganizationID uuid.UUID
    Version        int
    Snapshot       json.RawMessage
    Author         string
    Description    string
    CreatedAt      time.Time
}
```

From `internal/insights/engine.go`:
```go
type NotificationPreferences struct {
    Channels     map[string]bool
    InsightTypes map[string]bool
    MuteRules    []MuteRule
    QuietHours   *QuietHoursConfig
}
```

---

## Success Criteria for Phase 9

- Anomaly detector fires on per-route latency/error/throughput/cost deviations, not just gateway-level
- Config-metric correlator attaches `ConfigCorrelation` when a config change precedes an anomaly by < 5 minutes
- Remediation action registry lists 5+ typed actions with risk levels via REST API
- In-app notifications replace stub data: real Postgres-backed store, unread count, mark-read endpoint
- All 4 channels (in-app, email, Slack, webhook) deliver anomaly alerts through unified `Alerter`
- `go test ./internal/anomaly/... ./internal/remediation/... ./internal/notification/... -race` passes
