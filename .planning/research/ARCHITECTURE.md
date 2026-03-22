# Architecture Research

**Domain:** API Intelligence Platform — Real-Time Analytics, Workflow Automation, API Testing
**Researched:** 2026-03-22
**Confidence:** HIGH (existing codebase verified directly, patterns confirmed via official sources)

## Existing Architecture Summary

Before detailing new components, the current architecture that new features must integrate with:

```
┌──────────────────────────────────────────────────────────────────────┐
│                         CONTROL PLANE                                 │
│  REST API (chi router, /api/v1/*)                                    │
│  Handlers: routes, consumers, SLOs, anomalies, insights, webhooks,  │
│            agents, AI, compliance, marketplace, partner              │
│  Store layer: pgx/v5 pool, sqlc-generated queries                   │
│  Background: InsightEngine (rules), AnomalyDetector, WebhookEmitter │
└──────────────────────┬───────────────────────────────────────────────┘
                       │ LISTEN/NOTIFY (dedicated pgx.Conn)
┌──────────────────────▼───────────────────────────────────────────────┐
│                         POSTGRES                                      │
│  Config tables, rate limit (UNLOGGED), audit log (append-only),     │
│  anomalies, SLOs, insights, webhook endpoints/deliveries,            │
│  partners, environments, agent budgets                                │
│  Migrations: 025 files, numbered SQL up/down                         │
└──────────────────────┬───────────────────────────────────────────────┘
                       │ LISTEN/NOTIFY
┌──────────────────────▼───────────────────────────────────────────────┐
│                         DATA PLANE (Lura)                             │
│  Block Chain: Auth → RateLimit → Security → AIProxy → Transform     │
│  Block interface: Name() + Middleware() (returns proxy.Middleware)   │
│  Existing blocks: auth, ratelimit, cors, mtls, circ-breaker,        │
│                   retry, security, sizelimit, timeout, transform,    │
│                   aiproxy                                             │
│  OTel: Prometheus counters/histograms, structured logging, tracing  │
└──────────────────────────────────────────────────────────────────────┘
```

Webhook system (internal/webhook/) already emits: route.*, consumer.*, plugin.*, config.*, anomaly.*, slo.* events with HMAC-SHA256 signing and exponential retry.

InsightEngine (internal/insights/) already runs periodic rules: budget_approaching, slo_degrading, unused_route, cert_expiry, high_error_rate.

AnomalyDetector (internal/anomaly/) already detects: latency_spike, error_rate_jump, throughput_drop, cost_spike using sigma thresholds.

## New Components Required

### Overview of What Changes vs What Is New

```
┌─────────────────────────────────────────────────────────────────────┐
│  NEW: Real-Time Analytics Layer                                      │
│                                                                      │
│  ┌──────────────────┐   ┌──────────────────┐   ┌────────────────┐  │
│  │  MetricStreamer   │   │  TimeSeriesStore │   │  SSE Hub       │  │
│  │  (OTel → PG)     │   │  (UNLOGGED +     │   │  (broadcast    │  │
│  │                  │   │   time-bucketed) │   │   to clients)  │  │
│  └────────┬─────────┘   └────────┬─────────┘   └───────┬────────┘  │
│           └────────────────┬─────┘                     │            │
│                            │ NOTIFY metrics_tick        │ SSE push   │
│                            ▼                            ▼            │
│                    GET /api/v1/metrics/stream      Dashboard        │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│  NEW: Workflow Automation Layer                                       │
│                                                                      │
│  ┌──────────────────┐   ┌──────────────────┐   ┌────────────────┐  │
│  │  RulesEngine     │   │  TriggerRegistry  │   │  ActionRunner  │  │
│  │  (condition eval │   │  (webhook events  │   │  (block route, │  │
│  │   + actions)     │   │   + schedule)     │   │   alert, scale)│  │
│  └────────┬─────────┘   └────────┬─────────┘   └───────┬────────┘  │
│           └────────────────┬─────┘                     │            │
│                 Consumes existing WebhookEmitter        │            │
│                 Writes to: workflow_rules,              │            │
│                            workflow_executions tables   │            │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│  NEW: API Testing Suite                                               │
│                                                                      │
│  ┌──────────────────┐   ┌──────────────────┐   ┌────────────────┐  │
│  │  TestRunner      │   │  ScheduledProbe   │   │  AssertionEval │  │
│  │  (on-demand exec │   │  (cron-style      │   │  (status, lat, │  │
│  │   via REST)      │   │   synthetic mon.) │   │   body, schema)│  │
│  └────────┬─────────┘   └────────┬─────────┘   └───────┬────────┘  │
│           └────────────────┬─────┘                     │            │
│                     Stores: test_suites,                │            │
│                             test_runs, test_results     │            │
└─────────────────────────────────────────────────────────────────────┘
```

## Component Responsibilities

### Existing Components Being Extended

| Component | Current State | Extension Needed |
|-----------|---------------|-----------------|
| `internal/observability/metrics.go` | Prometheus counters/histograms for gateway | Add time-series write path: flush bucketed metrics to Postgres every 10s |
| `internal/controlplane/server.go` | chi router, 40+ handler registrations | Register new: /metrics/stream (SSE), /workflows (CRUD), /test-suites (CRUD), /probes |
| `internal/webhook/emitter.go` | Emits 13 event types async | Wire as trigger source for workflow engine (existing channel, no new infra) |
| `internal/anomaly/types.go` | sigma-based anomaly detection | Add anomaly.detected as workflow trigger input |
| `internal/insights/engine.go` | Periodic rule evaluation | Add workflow-triggered insight rules alongside periodic ones |

### New Packages

| Package | Responsibility | Key Types |
|---------|---------------|-----------|
| `internal/analytics/` | Time-series aggregation, SSE hub, metric queries | `MetricBucket`, `SSEHub`, `StreamHandler` |
| `internal/workflow/` | Rules engine, trigger matching, action execution | `Rule`, `Trigger`, `Action`, `Executor` |
| `internal/testing/` | Test suite CRUD, test runner, assertion evaluation, synthetic probe scheduler | `TestSuite`, `TestCase`, `TestRun`, `Probe` |

## Recommended Project Structure (New Additions Only)

```
internal/
├── analytics/
│   ├── bucket.go          # MetricBucket: 10s window aggregation
│   ├── bucket_test.go
│   ├── hub.go             # SSEHub: manages client connections, broadcast
│   ├── hub_test.go
│   ├── store.go           # TimeSeriesStore: write/read bucketed metrics
│   ├── store_test.go
│   ├── handler.go         # StreamHandler: GET /metrics/stream (SSE)
│   └── handler_test.go
│
├── workflow/
│   ├── types.go           # Rule, Trigger (event|schedule), Action, Execution
│   ├── engine.go          # RulesEngine: eval conditions, dispatch actions
│   ├── engine_test.go
│   ├── trigger.go         # TriggerRegistry: subscribe to webhook emitter
│   ├── trigger_test.go
│   ├── action.go          # ActionRunner: block-route, alert, webhook, scale
│   ├── action_test.go
│   ├── store.go           # workflow_rules + workflow_executions queries
│   └── store_test.go
│
└── testing/               # "apitesting" in go package name to avoid stdlib collision
    ├── types.go           # TestSuite, TestCase, Assertion, TestRun, Probe
    ├── runner.go          # TestRunner: executes test cases against live gateway
    ├── runner_test.go
    ├── assert.go          # AssertionEval: status, latency, body, JSON schema
    ├── assert_test.go
    ├── probe.go           # SyntheticProbe: scheduled HTTP checks
    ├── probe_test.go
    ├── store.go           # CRUD for suites/runs/results
    └── store_test.go

internal/config/migrations/
├── 026_create_metric_buckets.up.sql
├── 026_create_metric_buckets.down.sql
├── 027_create_workflow_rules.up.sql
├── 027_create_workflow_rules.down.sql
├── 028_create_test_suites.up.sql
└── 028_create_test_suites.down.sql

internal/controlplane/
├── handler_analytics.go      # GET /api/v1/metrics/stream + GET /api/v1/metrics
├── handler_analytics_test.go
├── handler_workflow.go       # CRUD /api/v1/workflows
├── handler_workflow_test.go
├── handler_apitesting.go     # CRUD /api/v1/test-suites + POST /{id}/run
└── handler_apitesting_test.go
```

### Structure Rationale

- **`internal/analytics/`:** Isolated from existing observability package. OTel collects, analytics aggregates and streams. They have different concerns: OTel = tracing/metrics export; analytics = time-series queries + live push to dashboard.
- **`internal/workflow/`:** Self-contained rules engine. Consumes the existing webhook.Emitter event channel as its trigger source — no new messaging infrastructure required.
- **`internal/testing/`:** Named `testing` internally (package `apitesting`) to avoid colliding with Go's `testing` stdlib. Runner executes HTTP calls against the gateway itself, treating it as a black box.

## Architectural Patterns

### Pattern 1: SSE Hub for Live Metrics

**What:** A broadcast hub that holds a registry of connected client channels, receives metric ticks from a background aggregator, and fans out to all clients.

**When to use:** When multiple dashboard tabs need the same live feed. SSE over WebSocket because updates are server-to-client only, no client writes needed.

**Trade-offs:** SSE reconnects automatically, works through proxies, no library needed. Does not support binary. Each connection holds a goroutine — use `errgroup` and context cancellation.

**Example:**

```go
// internal/analytics/hub.go
type SSEHub struct {
    mu      sync.RWMutex
    clients map[uuid.UUID]chan MetricSnapshot
}

func (h *SSEHub) Subscribe() (uuid.UUID, <-chan MetricSnapshot, func()) {
    id := uuid.New()
    ch := make(chan MetricSnapshot, 16)
    h.mu.Lock()
    h.clients[id] = ch
    h.mu.Unlock()
    return id, ch, func() {
        h.mu.Lock()
        delete(h.clients, id)
        h.mu.Unlock()
        close(ch)
    }
}

func (h *SSEHub) Broadcast(snap MetricSnapshot) {
    h.mu.RLock()
    defer h.mu.RUnlock()
    for _, ch := range h.clients {
        select {
        case ch <- snap:
        default: // slow client, drop tick (dashboard will catch up)
        }
    }
}
```

**Handler:**

```go
// internal/controlplane/handler_analytics.go
func (h *AnalyticsHandler) stream(w http.ResponseWriter, r *http.Request) {
    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "streaming not supported", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    _, snapshots, unsub := h.hub.Subscribe()
    defer unsub()

    for {
        select {
        case <-r.Context().Done():
            return
        case snap, ok := <-snapshots:
            if !ok { return }
            data, _ := json.Marshal(snap)
            fmt.Fprintf(w, "data: %s\n\n", data)
            flusher.Flush()
        }
    }
}
```

### Pattern 2: Event-Triggered Workflow Engine

**What:** Workflow rules stored in Postgres. An engine subscribes to the webhook.Emitter's internal event channel. On each event, it queries matching active rules for the org, evaluates conditions, and dispatches actions.

**When to use:** This is the correct pattern for Apiloom because the webhook emitter already exists and fires events for all the triggers users care about (anomaly, SLO breach, route change, high error rate). No new pub/sub infrastructure needed.

**Trade-offs:** Couples workflow engine to internal event channel rather than external message broker. Acceptable for single-process control plane. If control plane ever shards, extract to Postgres NOTIFY channel.

**Example:**

```go
// internal/workflow/engine.go
type RulesEngine struct {
    store    RuleStore
    actions  ActionRunner
    orgID    uuid.UUID // per-tenant engine instance
}

func (e *RulesEngine) OnEvent(ctx context.Context, event string, payload json.RawMessage) {
    rules, err := e.store.FindByTrigger(ctx, e.orgID, event)
    if err != nil { return } // log, don't panic
    for _, rule := range rules {
        if rule.MatchesConditions(payload) {
            e.actions.Execute(ctx, rule.Actions, payload)
        }
    }
}
```

### Pattern 3: Test Runner as Black-Box HTTP Client

**What:** The API testing suite runs test cases by making HTTP requests to routes defined in the gateway, capturing response status, latency, and body, then evaluating assertions.

**When to use:** Always. The runner must never call internal Go functions — it must go through the actual HTTP stack to catch real behavior including auth blocks, rate limits, and transforms.

**Trade-offs:** Requires the gateway to be running (or a test environment URL configured per test suite). This is correct — synthetic testing against a live endpoint is the point.

**Example:**

```go
// internal/testing/runner.go
type TestRunner struct {
    client  *http.Client // timeout 30s default
    baseURL string       // gateway URL for this environment
}

func (r *TestRunner) Run(ctx context.Context, tc TestCase) TestResult {
    start := time.Now()
    req, _ := http.NewRequestWithContext(ctx, tc.Method, r.baseURL+tc.Path, tc.body())
    for k, v := range tc.Headers { req.Header.Set(k, v) }
    resp, err := r.client.Do(req)
    latency := time.Since(start)
    if err != nil {
        return TestResult{Status: "error", Error: err.Error(), LatencyMs: latency.Milliseconds()}
    }
    defer resp.Body.Close()
    body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
    return evaluateAssertions(tc.Assertions, resp, body, latency)
}
```

## Data Flow

### Real-Time Analytics Flow

```
Data Plane (Lura)
    │  OTel counters/histograms (existing)
    ▼
Prometheus scrape (existing) ─── also ──►
    │
    ▼
MetricAggregator (background goroutine in control plane)
    │  every 10 seconds: SELECT sum/avg/p95 from recent request_logs
    │  or: flush OTel delta metrics to metric_buckets table
    ▼
Postgres metric_buckets (UNLOGGED, partitioned by time)
    │
    │ Postgres NOTIFY "metrics_tick" (piggybacked on write)
    ▼
SSEHub.Broadcast(snapshot)
    │  fan-out to all subscribed clients
    ▼
GET /api/v1/metrics/stream (text/event-stream)
    │
    ▼
Next.js dashboard (EventSource API)
```

Note: Use UNLOGGED tables for metric_buckets (same pattern as rate limit tables). Acceptable data loss on crash. Append only, never updated. Purge data older than 30 days via pg_cron or a cleanup goroutine.

### Workflow Automation Flow

```
Any event source:
  - webhook.Emitter fires anomaly.detected, slo.breached, etc.
  - Scheduled trigger (cron expression evaluated by TriggerRegistry)
    │
    ▼
TriggerRegistry.OnEvent(orgID, eventType, payload)
    │  queries workflow_rules WHERE org_id = $1 AND trigger_event = $2 AND active = true
    ▼
RulesEngine.EvaluateConditions(rule, payload)
    │  JSONPath condition matching (e.g., severity == "critical")
    ▼
ActionRunner.Execute(actions, context)
    │  Supported actions (initial):
    │    - alert: POST to Slack/PagerDuty webhook URL
    │    - block_route: PATCH /api/v1/routes/{id} active=false
    │    - create_insight: insert into insights table
    │    - emit_webhook: trigger registered customer webhook
    ▼
workflow_executions row written (rule_id, triggered_by, actions_taken, status)
    │
    ▼
Audit log entry written (existing audit package)
```

### API Testing Flow

```
User action (dashboard or fgctl):
  POST /api/v1/test-suites/{id}/run
    │
    ▼
TestRunner.RunSuite(ctx, suite, env)
    │  iterates test cases sequentially (or parallel with errgroup)
    │  makes real HTTP calls to gateway URL for environment
    ▼
AssertionEval.Evaluate(assertions, response)
    │  checks: status_code, latency_ms < N, body_contains, json_schema
    ▼
TestRun + []TestResult rows written to Postgres
    │
    ▼
GET /api/v1/test-suites/{id}/runs/{run_id} returns results

Scheduled (synthetic monitoring):
  SyntheticProbe runs on cron schedule (stored per test suite)
    │  uses same TestRunner under the hood
    │  on failure: fires webhook.Emitter → workflow engine trigger
    ▼
  webhook.Emitter.Emit("probe.failed", orgID, payload)
```

## Integration Points

### Existing Components Consumed (No Modification Needed)

| Existing Component | How New Feature Uses It |
|-------------------|------------------------|
| `webhook.Emitter` | Workflow engine subscribes to its internal event channel as trigger source |
| `webhook.KnownEvents` | Add new events: `probe.failed`, `workflow.executed` |
| `anomaly.Anomaly` | Workflow trigger payload type for `anomaly.detected` events |
| `anomaly.SLOStatus` | Workflow trigger for `slo.breached` events |
| `insights.Insight` | Workflow `create_insight` action writes to this store |
| `config.ConfigStore` | Test runner reads route/environment config to determine target URL |
| `audit.Log` | Workflow executions write audit entries via existing audit package |
| `observability.Metrics` | Analytics layer reads Prometheus registry or uses existing metric values |

### Existing Components Requiring Modification

| Component | Modification | Why |
|-----------|-------------|-----|
| `controlplane/server.go` | Register 3 new handler groups | Analytics SSE, workflow CRUD, test suite CRUD |
| `webhook/types.go` | Add `probe.failed`, `workflow.executed` to KnownEvents | New event types for workflow triggers |
| `config/migrations/` | Add migrations 026-028 | New tables for metric_buckets, workflow_rules, test_suites |
| `cmd/controlplane/main.go` | Wire new engines into startup/shutdown | Analytics aggregator goroutine, workflow trigger registry, synthetic probe scheduler |

### New External Dependencies

None required. All three features can be built with:
- Go standard library (`net/http`, `text/template` for alert messages)
- Existing `pgx/v5` for new tables
- Existing `chi` router for new endpoints
- Optional: `robfig/cron` for cron expression parsing in workflow schedules (MIT license, single small dependency)

## Database Schema (New Tables)

### metric_buckets (UNLOGGED)

```sql
CREATE UNLOGGED TABLE metric_buckets (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    bucket_time timestamptz NOT NULL,  -- truncated to 10s
    route_id    uuid REFERENCES routes(id) ON DELETE SET NULL,
    requests    bigint NOT NULL DEFAULT 0,
    errors      bigint NOT NULL DEFAULT 0,
    p50_ms      float8,
    p95_ms      float8,
    p99_ms      float8,
    tokens_in   bigint DEFAULT 0,
    tokens_out  bigint DEFAULT 0
);
CREATE INDEX ON metric_buckets (org_id, bucket_time DESC);
```

### workflow_rules

```sql
CREATE TABLE workflow_rules (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            text NOT NULL,
    trigger_type    text NOT NULL CHECK (trigger_type IN ('event', 'schedule')),
    trigger_event   text,           -- e.g. "anomaly.detected"
    trigger_cron    text,           -- e.g. "0 * * * *"
    conditions      jsonb NOT NULL DEFAULT '[]',
    actions         jsonb NOT NULL DEFAULT '[]',
    active          boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON workflow_rules (org_id, trigger_event) WHERE active = true;
```

### workflow_executions

```sql
CREATE TABLE workflow_executions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_id     uuid NOT NULL REFERENCES workflow_rules(id) ON DELETE CASCADE,
    org_id      uuid NOT NULL,
    triggered_by text NOT NULL,     -- event name or "schedule"
    input       jsonb,
    actions_taken jsonb,
    status      text NOT NULL CHECK (status IN ('success', 'partial', 'failed')),
    executed_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON workflow_executions (org_id, executed_at DESC);
```

### test_suites + test_cases + test_runs + test_results

```sql
CREATE TABLE test_suites (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            text NOT NULL,
    environment_id  uuid REFERENCES environments(id) ON DELETE SET NULL,
    probe_enabled   boolean NOT NULL DEFAULT false,
    probe_cron      text,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE test_cases (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    suite_id    uuid NOT NULL REFERENCES test_suites(id) ON DELETE CASCADE,
    name        text NOT NULL,
    method      text NOT NULL,
    path        text NOT NULL,
    headers     jsonb NOT NULL DEFAULT '{}',
    body        text,
    assertions  jsonb NOT NULL DEFAULT '[]',
    position    int NOT NULL DEFAULT 0
);

CREATE TABLE test_runs (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    suite_id    uuid NOT NULL REFERENCES test_suites(id) ON DELETE CASCADE,
    org_id      uuid NOT NULL,
    triggered_by text NOT NULL,  -- "manual", "probe", "ci"
    status      text NOT NULL CHECK (status IN ('running', 'passed', 'failed', 'error')),
    started_at  timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz
);

CREATE TABLE test_results (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id      uuid NOT NULL REFERENCES test_runs(id) ON DELETE CASCADE,
    case_id     uuid NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    status      text NOT NULL CHECK (status IN ('passed', 'failed', 'error')),
    status_code int,
    latency_ms  bigint,
    assertions_passed int,
    assertions_failed int,
    failure_detail text,
    executed_at timestamptz NOT NULL DEFAULT now()
);
```

## Scaling Considerations

| Scale | Architecture Adjustment |
|-------|------------------------|
| 0-1k orgs | Single control plane process, all three features embedded, metric_buckets UNLOGGED table |
| 1k-10k orgs | SSEHub becomes bottleneck: move metric_buckets flush to async worker pool; add connection limit per org (max 10 SSE connections per org) |
| 10k+ orgs | Analytics needs dedicated worker process; consider extracting SSEHub to Redis pub/sub if multi-region; workflow engine needs deduplication to prevent thundering herd on shared events |

### Scaling Priorities

1. **First bottleneck (analytics):** SSE connections each hold a goroutine. At 10k concurrent dashboard tabs = 10k goroutines. Mitigation: enforce SSE connection limit per org, heartbeat + disconnect idle clients after 5 minutes of no dashboard activity.

2. **Second bottleneck (workflow):** Event fan-out. If 1000 orgs each have 50 active rules and a single `anomaly.detected` fires for all of them, that is 50k condition evaluations synchronously. Mitigation: evaluate rules in a worker pool with `errgroup`, process per-org in parallel.

3. **Third bottleneck (testing):** Probe scheduler at scale. 10k suites with 5-minute probes = 2000 probe runs per minute. Mitigation: move probe scheduler to dedicated goroutine pool with work queue (buffered channel), not per-probe goroutine.

## Anti-Patterns

### Anti-Pattern 1: Polling for Live Metrics

**What people do:** Frontend calls `GET /api/v1/metrics` every 2 seconds with setInterval.

**Why it's wrong:** 100 dashboard tabs = 50 req/s of identical queries hitting Postgres. Latency is 2s minimum. Wakes up DB on every poll even when nothing changed.

**Do this instead:** One SSE connection per dashboard session. Server pushes metric ticks every 10 seconds. Zero polling. Reconnects automatically via EventSource API.

### Anti-Pattern 2: Writing Metrics to the Same Pool Connection Used for Config

**What people do:** Add metric flush to the existing `pgxpool.Pool` alongside config queries.

**Why it's wrong:** Metric writes are high-frequency (every 10s) and will saturate pool connections, blocking config queries which are latency-sensitive for hot reload.

**Do this instead:** Use a separate smaller pool (min 2, max 5) for analytics writes. Or use a dedicated `pgx.Conn` for the metric flush goroutine.

### Anti-Pattern 3: Workflow Actions Calling Control Plane REST API Internally

**What people do:** `block_route` action calls `POST http://localhost:8080/api/v1/routes/{id}` to itself.

**Why it's wrong:** HTTP loopback introduces latency, auth overhead, retry complexity, and creates a circular dependency. Crashes if port changes.

**Do this instead:** `ActionRunner` injects the control plane `*Store` directly and calls `store.UpdateRouteActive(ctx, routeID, false)`. Actions are internal callers, not external clients.

### Anti-Pattern 4: Test Runner Sharing the Production pgxpool

**What people do:** Test runner reads route config from the production `ConfigStore` to resolve environment URLs.

**Why it's wrong:** This is fine for config reads. It becomes wrong if anyone adds test fixtures or test data writes to the production store. Keep test runner as read-only consumer of config.

**Do this instead:** Test runner accepts `baseURL string` at construction time, populated from `environments` table lookup in the handler layer. Runner itself has zero database access.

### Anti-Pattern 5: Storing Metric Timeseries in Logged Tables

**What people do:** Create a normal (WAL-logged) table for metric_buckets to avoid data loss.

**Why it's wrong:** 100 routes × 6 metrics × 8640 writes/day = 5.1M rows/day WAL amplification for metrics that are only used for dashboards. Kills write performance.

**Do this instead:** UNLOGGED tables for metric_buckets. Accept that a crash loses the current 10s window. Prometheus still has the authoritative metric history for forensics.

## Sources

- Existing codebase: `internal/webhook/`, `internal/anomaly/`, `internal/insights/`, `internal/observability/` — direct inspection
- Go SSE patterns: [Real-Time Dashboards with Go and PostgreSQL (Mar 2026)](https://medium.com/@josesomojola/real-time-dashboards-with-go-and-postgresql-without-polling-7841b481a339)
- PostgreSQL UNLOGGED tables: established pattern in this codebase (rate limit counters already use UNLOGGED)
- Workflow engine pattern: [luno/workflow — type-safe event-driven workflow in Go](https://github.com/luno/workflow) — adapted for simpler inline execution without external state machine
- API contract testing: [pact-go](https://github.com/pact-foundation/pact-go) considered and rejected — overkill; black-box HTTP assertions are sufficient for synthetic monitoring use case
- Grafana synthetic monitoring agent: [grafana/synthetic-monitoring-agent](https://github.com/grafana/synthetic-monitoring-agent) — reference for probe scheduler architecture

---
*Architecture research for: Apiloom — Real-Time Analytics, Workflow Automation, API Testing*
*Researched: 2026-03-22*
