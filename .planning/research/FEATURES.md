# Feature Research

**Domain:** API gateway platform — real-time analytics, workflow automation, API testing suite
**Researched:** 2026-03-22
**Confidence:** MEDIUM (WebSearch-verified against competitor feature sets; no official source confirms every claim)

---

## Context: Subsequent Milestone Scope

This research focuses exclusively on the three NEW capability areas being added to the existing Apiloom platform (v0.6.1). The platform already has: routing, auth, rate limiting, AI gateway, compliance, marketplace, intelligence graph, SLOs, billing, webhooks, plugins, agents.

---

## Feature Landscape

### Real-Time Analytics

#### Table Stakes (Users Expect These)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Live request rate (req/s) | Every gateway shows this; missing = product feels unfinished | LOW | SSE stream from Postgres LISTEN/NOTIFY or in-memory ring buffer; Go SSE broker pattern fits existing stack |
| P50/P95/P99 latency (rolling window) | SREs require percentile latency, not averages | MEDIUM | Needs time-bucketed aggregation; use Postgres UNLOGGED table or in-process HdrHistogram |
| Error rate by status code (4xx/5xx) | Debugging entry point for every incident | LOW | Derived from existing request log inserts; aggregation query with 1-min buckets |
| Traffic volume over time (hourly/daily chart) | Trend analysis; expected in any analytics product | LOW | Already partially built as mock UI; needs real time-series endpoint |
| Per-route / per-consumer breakdown | Identifying noisy consumers or degraded routes | MEDIUM | Dimension added to aggregation; existing route/consumer FKs in request_logs make this straightforward |
| Active connections / throughput now | Ops teams want a "heartbeat" number to glance at | LOW | In-process atomic counter + SSE push; no Postgres needed |
| Geographic request origin heatmap | Common in API platforms (Kong, Tyk, Apigee all show it) | MEDIUM | Requires GeoIP lookup on client IP; MaxMind GeoLite2 (free, Apache-compatible); adds dependency |

#### Differentiators (Competitive Advantage)

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| AI cost analytics overlaid on traffic | Unique to AI-gateway platforms; correlates LLM spend with traffic spikes | MEDIUM | Token budget data already exists in DB; join with request_logs; surface in same dashboard |
| Per-agent / per-consumer budget burn rate | Real-time spend visibility for multi-tenant AI platforms | MEDIUM | Builds on existing token budget tables; adds live SSE push |
| Anomaly highlight on live chart | Proactively flags spikes without user needing to stare at dashboard | HIGH | Statistical anomaly detection (z-score on rolling window) already partially exists in v0.4.0; extend to live feed |
| Knowledge graph change velocity | Shows how fast the API ecosystem is changing — unique to graph-native platforms | HIGH | Requires counting graph mutations per time window; novel differentiator vs Kong/Tyk |
| Correlation view: latency vs error vs AI cost | Single chart showing three dimensions; surfaces "expensive AND slow" APIs | MEDIUM | Composite query; value is visualization design, not backend complexity |

#### Anti-Features (Commonly Requested, Often Problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Real-time analytics for every request at sub-100ms latency | "We want live data" | Requires dedicated time-series DB (ClickHouse, TimescaleDB); adds ops complexity; deferred in CLAUDE.md to Phase 2 | Use 1-min aggregation buckets with SSE push; perceived as "real-time" for dashboards |
| Custom dashboard builder (drag-drop widgets) | Users want personalization | High frontend complexity, low business value for v0.6.1; Grafana exists for this | Offer a fixed set of well-designed panels; allow time-range and dimension filters |
| Raw log streaming to dashboard | Seems useful for debugging | Unbounded data volume; browser cannot handle thousands of log events/sec | Provide filtered log tail (max 100 events, sampling on high-traffic routes) |

---

### Workflow Automation

#### Table Stakes (Users Expect These)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Alert rules: threshold triggers (error rate > X%, latency > Yms) | Every ops platform has this; without it, users must watch dashboards manually | MEDIUM | Rule evaluation loop against aggregated metrics; existing anomaly detection code is a starting point |
| Notification channels: email, Slack, webhook | Standard alert delivery; ops teams won't adopt a tool that can't page them | MEDIUM | Email via Resend (already in stack); Slack via incoming webhook; generic webhook for PagerDuty/OpsGenie |
| Auto-block consumer on budget exceeded | Direct extension of existing token budget enforcement | LOW | Budget enforcement block already exists; add "auto-suspend consumer" action to budget exceeded event |
| Alert silence / inhibit rules | Teams silence alerts during maintenance; missing this = alert fatigue complaints | MEDIUM | Simple time-window suppression rules stored in Postgres |
| Rule audit log | Who created this rule, when did it last fire | LOW | Reuse existing audit log infrastructure |

#### Differentiators (Competitive Advantage)

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Event-driven rule triggers from knowledge graph | "When shadow API detected, notify owner" — no competitor does this | HIGH | Requires graph event emitter + rule condition DSL; novel but complex |
| Auto-scale route rate limits based on traffic patterns | Adaptive limits without manual tuning | HIGH | Requires ML-free heuristics (percentile-based auto-tune); risky if wrong; P3 for this milestone |
| Chained alert escalation (email 5min -> Slack 15min -> PagerDuty 30min) | Reduces noise by escalating only unacknowledged alerts | MEDIUM | State machine per alert instance; manageable with Postgres |
| Workflow templates (pre-built runbooks) | "Block consumer + notify + create ticket" as one-click workflow | MEDIUM | Composable action sequences; differentiates from simple alert tools |

#### Anti-Features (Commonly Requested, Often Problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Full BPMN / visual workflow designer | "We want Zapier for APIs" | Massive scope; BPMN execution engine is a product in itself | Simple rule: trigger + condition + one-or-more actions; covers 90% of use cases |
| Two-way Slack integration (approve/reject from Slack) | Seems convenient | Requires Slack app OAuth, slash commands, interactive payloads; separate project | Link to Apiloom UI from Slack notification; one-click acknowledge |
| AI-generated alert rules | "Let AI decide thresholds" | Noise if thresholds are wrong; erodes user trust | Suggest thresholds based on historical percentiles; user confirms |

---

### API Testing Suite

#### Table Stakes (Users Expect These)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Send HTTP request from UI (try-it-out) | Already partially built via Scalar playground; needs to hit real gateway | LOW | Wire Scalar API playground to actual gateway URL; already scoped in PROJECT.md |
| Save and organize test collections | Postman/Bruno/Insomnia all do this; expected baseline | MEDIUM | Collections as JSON stored in Postgres per-org; hierarchical folders |
| Environment variables (dev/staging/prod base URLs) | Developers use multiple environments; hardcoded URLs are unusable | LOW | Key-value store per environment; already have env management from v0.3.0 |
| Assertions on response (status code, body field, latency) | Without assertions, it's a debugger not a test suite | MEDIUM | JSON-path assertions + status + latency threshold; evaluate in backend or browser |
| Run collection as suite, show pass/fail per test | The difference between one-off and regression testing | MEDIUM | Sequential or parallel execution engine; report stored in Postgres |
| Synthetic uptime monitor (scheduled test run) | Ops teams use monitoring to detect outages; Postman has this, Insomnia does not | MEDIUM | Cron-triggered collection run; alert on failure via webhook/notification channel |

#### Differentiators (Competitive Advantage)

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Contract testing against OpenAPI spec | Validates actual gateway behavior matches imported spec; no external tool needed | HIGH | Compare response schema to spec definition; diff stored; Specmatic/Schemathesis approach but built-in |
| Tests auto-generated from traffic replay | Capture real production requests, replay as regression suite | HIGH | Tap into existing request_logs; generate test cases from captured req/resp pairs; novel for an embedded test suite |
| Test results linked to knowledge graph | "This test failure traces to shadow API detected last week" — causal linking | HIGH | Requires graph integration; P2 for this milestone; defer to future phase |
| CI/CD integration via fgctl test run | Developers run tests from CLI in their pipeline; aligns with existing GitOps model | MEDIUM | fgctl subcommand; exits non-zero on test failures; JUnit XML output |
| Performance baseline comparison | After each deploy, compare latency distribution against prior baseline | HIGH | Requires storing p50/p95 snapshots per collection run; statistical comparison |

#### Anti-Features (Commonly Requested, Often Problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Full load testing (k6, Locust replacement) | "I want to stress test my API from the dashboard" | Load generation at scale requires distributed infrastructure; liability if misused against third-party backends | Provide simple concurrency parameter (1–10 VUs); position as smoke test, not load test |
| Browser-based JavaScript test runner (full Postman parity) | Users want to migrate Postman collections | JS sandbox execution in backend adds security risk (arbitrary code execution) | Support Postman-compatible collection import for request/env structure; evaluate assertions server-side in Go |
| WebSocket / gRPC test UI | Complete protocol coverage | WebSocket and gRPC UI testing require protocol-specific clients; separate products | REST + GraphQL coverage for v0.6.1; WebSocket/gRPC deferred |

---

## Feature Dependencies

```
Real-Time Analytics
    └──requires──> Request log ingestion pipeline (EXISTS in v0.2.0)
    └──requires──> SSE streaming endpoint (EXISTS for AI proxy; reuse pattern)
    └──requires──> Time-bucket aggregation queries (NEW — needs schema + queries)

Workflow Automation
    └──requires──> Alert evaluation engine (NEW)
    └──requires──> Notification channel config (NEW — Resend, Slack webhook)
    └──requires──> Real-Time Analytics metrics feed (same milestone, build first)
    └──enhances──> Existing anomaly detection (v0.4.0 — extend triggers)
    └──enhances──> Token budget enforcement (EXISTS — add auto-block action)

API Testing Suite
    └──requires──> Environment management (EXISTS from v0.3.0)
    └──requires──> Route/consumer config (EXISTS)
    └──requires──> Scheduler/cron for synthetic monitoring (NEW)
    └──enhances──> Existing Scalar playground (extend to save/replay)
    └──enhances──> fgctl CLI (add test run subcommand)

Workflow Automation alert channels
    └──reuses──> Webhook infrastructure (EXISTS from v0.5.0)

API Testing CI/CD integration
    └──requires──> fgctl test subcommand (NEW)
    └──reuses──> Existing fgctl OpenAPI/apply patterns
```

### Dependency Notes

- **Real-Time Analytics must land before Workflow Automation:** Alert rules evaluate against live metrics; the metrics aggregation layer must exist first.
- **API Testing Suite is independent:** Can be built in parallel with analytics/automation. Only dependency on new infra is the scheduler for synthetic monitoring.
- **Token budget auto-block is low-hanging fruit:** Budget enforcement block already exists. Auto-suspend action is a small extension, not a new system.
- **SSE broker pattern is reusable across all three areas:** Analytics streams, alert notifications, and test run progress all benefit from the same SSE fan-out pattern already used in the AI proxy block.

---

## MVP Definition

### Launch With (v0.6.1)

Real-time analytics:
- [ ] Live req/s, error rate, P95 latency via SSE — core ops visibility
- [ ] Per-route and per-consumer breakdown with time-range filter — makes analytics actionable
- [ ] AI cost burn rate on same dashboard — unique to Apiloom, ties back to AI gateway

Workflow automation:
- [ ] Threshold-based alert rules (error rate, latency, budget) — table stakes, unblocks ops teams
- [ ] Email + Slack + webhook notification channels — covers 95% of team setups
- [ ] Auto-block consumer on budget exceeded — low effort, high safety value

API testing suite:
- [ ] HTTP collection with save/organize and environment variables — parity with basic Postman usage
- [ ] Response assertions (status, body field, latency) + run as suite — makes it a test tool not a debug tool
- [ ] Synthetic uptime monitor (scheduled) — differentiates from playground, provides ongoing value
- [ ] fgctl test run — GitOps alignment, CI/CD story

### Add After Validation (v1.x)

- [ ] Contract testing against OpenAPI spec — validate after users adopt the test suite
- [ ] Traffic-replay test generation — high value but requires test suite usage first
- [ ] Chained escalation workflows — add when teams report alert fatigue
- [ ] Geographic request heatmap — add when geo-distribution is a user question

### Future Consideration (v2+)

- [ ] Knowledge graph change velocity analytics — novel but requires usage data to demonstrate value
- [ ] Test results linked to knowledge graph — powerful but complex; needs graph mature first
- [ ] Auto-tune rate limits from traffic patterns — risky until platform trust is established
- [ ] Performance baseline comparison in test suite — needs baseline data accumulation period

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Live req/s + error rate + P95 via SSE | HIGH | LOW | P1 |
| Per-route/consumer analytics breakdown | HIGH | MEDIUM | P1 |
| Threshold alert rules | HIGH | MEDIUM | P1 |
| Notification channels (email/Slack/webhook) | HIGH | MEDIUM | P1 |
| HTTP test collections + assertions | HIGH | MEDIUM | P1 |
| Synthetic uptime monitor | MEDIUM | MEDIUM | P1 |
| AI cost burn rate on dashboard | HIGH | LOW | P1 |
| Auto-block consumer on budget exceeded | MEDIUM | LOW | P1 |
| fgctl test run | MEDIUM | LOW | P1 |
| Alert silence / inhibit rules | MEDIUM | LOW | P2 |
| Contract testing vs OpenAPI spec | HIGH | HIGH | P2 |
| Traffic-replay test generation | HIGH | HIGH | P2 |
| Chained alert escalation | MEDIUM | MEDIUM | P2 |
| Workflow templates / runbooks | MEDIUM | MEDIUM | P2 |
| Geographic heatmap | LOW | MEDIUM | P2 |
| Knowledge graph event triggers | HIGH | HIGH | P3 |
| Auto-tune rate limits | MEDIUM | HIGH | P3 |
| Performance baseline comparison | MEDIUM | HIGH | P3 |

---

## Competitor Feature Analysis

| Feature | Kong Konnect | Tyk Enterprise | Apigee | Apiloom Approach |
|---------|--------------|----------------|--------|------------------|
| Real-time traffic dashboard | YES — anomaly detect, interactive charts | YES — Prometheus/Datadog integration | YES — predictive analytics | Built-in SSE stream, no external dependency; AI cost overlay is unique |
| Alert rules | Via external integrations (Datadog, PagerDuty) | Via Prometheus Alertmanager | Via Google Cloud Monitoring | Native rules engine in control plane; no external monitoring required |
| Workflow automation | Limited (Kong Gateway plugins) | Limited | Apigee X Flows (request/response transforms only) | Event-driven rules with graph triggers — broader scope |
| API testing | Insomnia (separate product, Kong-owned) | Separate tooling required | Google Cloud built-in | Embedded in same UI, collection tied to real gateway routes |
| Synthetic monitoring | Via Postman/external | Via external | YES in enterprise tier | Built-in, linked to route catalog |
| Contract testing | Not built-in | Not built-in | Basic schema validation | OpenAPI-spec-driven contract testing built into test suite |
| AI cost analytics | NOT present | NOT present | NOT present | Unique: correlate traffic + LLM spend in same dashboard |

---

## Sources

- [Top 10 API Gateway Platforms 2026](https://www.digitalapi.ai/blogs/best-api-gateway)
- [Kong Advanced Analytics](https://konghq.com/products/kong-konnect/features/advanced-analytics)
- [Moesif: How to Choose API Gateway](https://www.moesif.com/blog/technical/api-gateways/How-to-Choose-The-Right-API-Gateway-For-Your-Platform-Comparison-Of-Kong-Tyk-Apigee-And-Alternatives/)
- [API7.ai: Event-Driven Architecture with API Gateway](https://api7.ai/learning-center/api-gateway-guide/api-gateway-event-driven-architecture)
- [Best API Monitoring Tools 2026](https://newsdata.io/blog/best-api-monitoring-tools/)
- [Best API Contract Testing Tools 2026](https://www.testsprite.com/use-cases/en/the-best-api-contract-testing-tools)
- [Postman vs Bruno vs Insomnia 2026](https://getathenic.com/blog/postman-vs-insomnia-vs-bruno-api-testing)
- [Go SSE at 500 Concurrent Connections](https://dev.to/brighto7700/your-next-real-time-feature-probably-doesnt-need-websockets-go-sse-at-500-concurrent-connections-39ne)
- [Go Real-Time Applications with SSE 2026](https://oneuptime.com/blog/post/2026-02-01-go-realtime-applications-sse/view)

---

*Feature research for: API gateway platform — real-time analytics, workflow automation, API testing suite*
*Researched: 2026-03-22*
