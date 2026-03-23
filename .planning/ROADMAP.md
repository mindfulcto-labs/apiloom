# Roadmap — Apiloom

## Milestones

- ✅ **v0.1.0–v0.5.0** — Gateway Core through Ecosystem & Compliance (shipped)
- ✅ **v0.6.0 Production-Ready Platform** — Phases 1–10 (shipped 2026-03-22)
- 🚧 **v0.7.0 The Intelligent API Operating System** — Phases 11–23 (in progress)
- 📋 **v0.8.0 The Complete API Lifecycle Ecosystem** — Phases 24+ (planned)

---

<details>
<summary>✅ v0.6.0 — Production-Ready Platform (Phases 1–10) — SHIPPED 2026-03-22</summary>

### Phase 1: Frontend Foundation
**Goal**: SPA nav, wire ALL pages to real API, empty states, sandbox data seeding.
**Requirements**: FF-01, FF-02, FF-03, FF-04, FF-05
**Plans**: 4/4 plans complete

Plans:
- [x] v06-01-01-PLAN.md — Wire all pages to real API, remove mock data, add empty states
- [x] v06-01-02-PLAN.md — Data seeding script + SPA navigation audit

### Phase 2: Search & Filter
**Goal**: Searchable audit/request logs, Cmd+K, cursor pagination.
**Requirements**: SF-01, SF-02, SF-03, SF-04
**Plans**: 2/2 plans complete

Plans:
- [x] v06-02-01-PLAN.md — Audit/request log search, filters, pagination, CSV export
- [x] v06-02-02-PLAN.md — Cmd+K command palette with entity search

### Phase 3: NL Chat Interface
**Goal**: Apiloom Brain chat panel.
**Requirements**: CH-01, CH-02, CH-03
**Plans**: 1/1 plans complete

Plans:
- [x] v06-03-01-PLAN.md — Sliding chat panel with graph/query integration

### Phase 4: Notifications
**Goal**: Notification center, announcements.
**Requirements**: NT-01, NT-02, NT-03, NT-04
**Plans**: 1/1 plans complete

Plans:
- [x] v06-04-01-PLAN.md — Bell icon, notification dropdown, announcement banner

### Phase 5: Settings UI
**Goal**: JSON + form dual view.
**Requirements**: ST-01, ST-02, ST-03
**Plans**: 1/1 plans complete

Plans:
- [x] v06-05-01-PLAN.md — Settings pages with JSON/Form toggle

### Phase 6: Persona Entry Points
**Goal**: Role-based routing, sidebar polish, missing pages.
**Requirements**: PERSONA-01, PERSONA-02, PERSONA-03
**Plans**: 2/2 plans complete

Plans:
- [x] v06-06-01-PLAN.md — Role-based entry routing + settings page
- [x] v06-06-02-PLAN.md — Sidebar polish with section grouping

### Phase 7: Visual API Canvas
**Goal**: Drag-and-drop flow builder, live pulsing topology.
**Requirements**: CANVAS-01, CANVAS-02
**Plans**: 2/2 plans complete

Plans:
- [x] v06-07-01-PLAN.md — API flow builder canvas (React Flow)
- [x] v06-07-02-PLAN.md — Live topology with RPS-pulsing nodes

### Phase 8: Security Hardening
**Goal**: Military-grade: CSP, CSRF, XSS, rate limiting, prompt injection defense.
**Requirements**: SEC-01, SEC-02, SEC-03, SEC-04, SEC-05
**Plans**: 2/2 plans complete

Plans:
- [x] v06-08-01-PLAN.md — Security headers, CSP, CSRF, sanitization
- [x] v06-08-02-PLAN.md — Rate limiting, context menu, security provider

### Phase 9: Docs & Help + Rebrand
**Goal**: Complete rebrand to Apiloom, in-app help, onboarding tour.
**Requirements**: REBRAND-01, HELP-01, HELP-02
**Plans**: 2/2 plans complete

Plans:
- [x] v06-09-01-PLAN.md — Rebrand FlexGateway to Apiloom everywhere
- [x] v06-09-02-PLAN.md — Help system + onboarding tour

### Phase 10: Testing Pyramid
**Goal**: Playwright E2E for all pages, CRUD flows, security tests.
**Requirements**: TEST-01, TEST-02, TEST-03, TEST-04
**Plans**: 2/2 plans complete

Plans:
- [x] v06-10-01-PLAN.md — Sidebar navigation + CRUD flow E2E tests
- [x] v06-10-02-PLAN.md — Security + accessibility E2E tests

</details>

---

## 🚧 v0.7.0 — The Intelligent API Operating System

**Milestone Goal:** Build the brain of the platform — ontology engine, intelligence layer, AI/agentic gateway, autonomous operations, and zero-trust security foundation.

**PRD:** PRD-v0.7.0.md
**Timeline:** 120 days

## Phases

- [ ] **Phase 11: Ontology Core** — Apache AGE graph with typed objects, links, confidence scores, and config-sourced auto-population
- [ ] **Phase 12: Traffic-Based Population** — Auto-populate ontology from request traces, schema fingerprints, and consumer behavioral profiles
- [ ] **Phase 13: Ontology API & Visualization** — REST graph query API and interactive dependency graph with subgraph exploration
- [ ] **Phase 14: Graph RAG Core** — NL query parser, deterministic Cypher generation, semantic metric catalog, and pgvector embeddings
- [ ] **Phase 15: Intelligence Features** — Impact analysis, root cause analysis, cost attribution, anomaly detection, and proactive insights
- [ ] **Phase 16: NL Interface** — Cmd+K command palette, chat panel, MCP server (15 tools), and query history
- [ ] **Phase 17: Agent Identity & MCP Gateway** — Agent as ontology citizen, MCP protocol handler, tool-call governance, DLP pre-flight
- [ ] **Phase 18: A2A & Behavioral Governance** — A2A mediation, recursive loop detection, progressive autonomy, Denial of Wallet prevention
- [ ] **Phase 19: Self-Healing Core** — Anomaly detection engine, config-metric correlation, remediation registry, notification pipeline
- [ ] **Phase 20: Autonomous Operations** — Self-healing pipeline, golden paths, guardrail enforcement, continuous compliance
- [ ] **Phase 21: Security Foundation** — WASM sandbox, DLP/PII scanning, credential vaulting, data masking, immutable audit log
- [ ] **Phase 22: Zero Trust Infrastructure** — mTLS internal components, per-request authorization, outbound exfiltration detection, envelope encryption
- [ ] **Phase 23: Observability** — Real-time traffic graphs, distributed tracing, unified correlation, alert thresholds, latency heatmaps
- [x] **Phase 24: Platform Operations & Integrations** — CI/CD, dev docs, self-monitoring, OTel export, external tool connectors, order-to-cash automation (Complete 2026-03-23)

## Phase Details

### Phase 11: Ontology Core
**Goal**: The Apache AGE knowledge graph is live with typed objects and links, auto-populating from config changes within 1 second, with sub-100ms traversal performance
**Depends on**: Phase 10 (v0.6.0 complete)
**Requirements**: ONT-01, ONT-02, ONT-03, ONT-09, ONT-10, ONT-11
**Success Criteria** (what must be TRUE):
  1. Platform stores Route, Backend, Consumer, Agent, AIModel, Policy, and Team objects as typed nodes in the AGE graph
  2. Typed link definitions (owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets) exist with confidence scores on each edge
  3. A config mutation (new route, new consumer, policy change) triggers LISTEN/NOTIFY and the ontology reflects the change within 1 second
  4. A 3-hop graph traversal on a 50K-node graph returns results in under 100ms
  5. Materialized views for the top 10 common query patterns refresh automatically every 30 seconds
**Plans**: 3 plans

Plans:
- [ ] v07-01-01-PLAN.md — Materialized views migration (026) + MatViewRefresher 30s ticker (ONT-11)
- [ ] v07-01-02-PLAN.md — Traversal benchmarks at 50K nodes proving < 100ms (ONT-10)
- [ ] v07-01-03-PLAN.md — ONT-03 timing integration test + control plane wiring (ONT-03, ONT-09)

### Phase 12: Traffic-Based Population
**Goal**: The ontology auto-populates from live traffic — request traces, schema fingerprints, consumer behavioral profiles, and relationship observations all flow into the graph
**Depends on**: Phase 11
**Requirements**: ONT-04, ONT-05, ONT-06, ONT-07, ONT-08
**Success Criteria** (what must be TRUE):
  1. Traffic observation pipeline processes request pairs in 1-minute windows and writes source-destination edges with call count and latency to the graph
  2. SHA-256 schema fingerprints are computed per endpoint and schema drift is detected and flagged automatically
  3. Consumer behavioral profiles (endpoint frequency, time-of-day patterns) are computed and stored as node properties
  4. Confidence scores on traffic-inferred edges decay over time when no new observations reinforce them
  5. Relationship observations (source-destination, call count, latency) populate the graph from request traces without requiring config changes
**Plans**: 6 plans

Plans:
- [ ] v07-02-01-PLAN.md — Migration 026 (traffic tables) + RequestTrace + ConsumerProfile domain types (ONT-04, ONT-05, ONT-06, ONT-07, ONT-08)
- [ ] v07-02-02-PLAN.md — TraceCollector block (non-blocking channel emit) + TraceWriter bulk flush worker (ONT-04)
- [ ] v07-02-03-PLAN.md — WindowAggregator: 1-min batch processor, consumer_profiles + relationships upsert (ONT-04, ONT-06, ONT-07)
- [ ] v07-02-04-PLAN.md — SchemaFingerprintBlock + FingerprintBody (SHA-256 structural fingerprint + drift detection) (ONT-05)
- [ ] v07-02-05-PLAN.md — ConfidenceDecayer: exponential decay of stale traffic-inferred edges (ONT-08)
- [ ] v07-02-06-PLAN.md — Gateway wiring: block chain + errgroup workers + end-to-end integration tests (ONT-04 through ONT-08)

### Phase 13: Ontology API & Visualization
**Goal**: Operators can query the ontology via REST API and explore it through an interactive dependency graph with click-to-expand subgraphs and shadow API highlighting
**Depends on**: Phase 12
**Requirements**: ONT-12, VIZ-01, VIZ-02, VIZ-03, VIZ-04, VIZ-05
**Success Criteria** (what must be TRUE):
  1. REST API supports graph traversal, search, and filter by object type and confidence threshold
  2. User can view an interactive dependency graph with typed nodes and labeled edges
  3. User can click any node to expand its subgraph and explore connected objects
  4. User can filter the graph by object type, confidence threshold, and time range
  5. User can click any node to open a detail panel showing all properties, relationships, and available actions
  6. Shadow APIs (undocumented endpoints with observed traffic) are highlighted in the graph within 24 hours of first observation
**Plans**: 4 plans

Plans:
- [ ] v07-03-01-PLAN.md — Ontology REST API: search, node detail, type/confidence filters, wire routes into server.go
- [ ] v07-03-02-PLAN.md — Frontend: ObjectDetailPanel (Properties/Relationships/Impact tabs), confidence slider, time range filter
- [ ] v07-03-03-PLAN.md — DependencyGraph: shadow API amber highlighting, double-click subgraph expansion, filter props
- [ ] v07-03-04-PLAN.md — Integration: shadow nodes in graph response, ShadowAPI legend type, human verification

### Phase 14: Graph RAG Core
**Goal**: The intelligence pipeline can parse natural language queries, generate deterministic Cypher for 80%+ of structured queries, and synthesize answers grounded in ontology data and metrics
**Depends on**: Phase 13
**Requirements**: INT-02, INT-03, INT-04, INT-11
**Success Criteria** (what must be TRUE):
  1. NL query parser classifies an incoming query as graph query, metric query, or hybrid with measurable accuracy
  2. Deterministic Cypher generation resolves at least 80% of structured queries without calling an LLM
  3. Semantic metric catalog is defined with descriptions, units, and dimensions for all platform metrics
  4. Graph RAG pipeline synthesizes answers for ambiguous queries using an LLM grounded in ontology context and metric data
**Plans**: 3 plans

Plans:
- [ ] v07-04-01-PLAN.md — Three-way intent classifier (graph/metric/hybrid) + structured metric catalog (12 metrics)
- [ ] v07-04-02-PLAN.md — Deterministic Cypher generator (15+ patterns), GraphStore+ExecuteCypher, pgvector migration
- [ ] v07-04-03-PLAN.md — Graph RAG synthesizer + unified IntelligencePipeline + backward-compat nlquery update

### Phase 15: Intelligence Features
**Goal**: The platform can answer "what breaks if I deprecate X?", "why is X slow?", and "what does API X cost?" and proactively surface actionable insights — all within 2 seconds
**Depends on**: Phase 14
**Requirements**: INT-05, INT-06, INT-07, INT-08, INT-09, INT-10, INT-12
**Success Criteria** (what must be TRUE):
  1. Impact analysis returns all affected consumers, services, and estimated revenue impact for a given deprecation target
  2. Root cause analysis returns a causal chain (not just "latency is high") by traversing the dependency graph and correlating with metrics
  3. Cost attribution answers total cost per request for any API including downstream AI token costs aggregated through the graph
  4. Anomaly detection computes per-route and per-consumer statistical baselines (p50/p95/p99 latency, error rate, volume) and detects deviations
  5. Platform correlates detected anomalies with recent config changes and surfaces the correlation as a root cause suggestion
  6. Proactive insights pipeline generates actionable recommendations (rate limit warnings, budget alerts, schema drift, churn signals) on a scheduled basis
  7. All intelligence query responses complete in under 2 seconds
**Plans**: 6 plans

Plans:
- [ ] v07-05-01-PLAN.md — Baseline storage (migration 026), computation job, Detector integration (INT-08)
- [ ] v07-05-02-PLAN.md — Impact analysis enrichment, root cause service, cost-per-request, intelligence handler (INT-05, INT-06, INT-07)
- [ ] v07-05-03-PLAN.md — Config-anomaly correlation engine + endpoint (INT-09)
- [ ] v07-05-04-PLAN.md — Proactive insight rules: rate limit saturation, churn, schema drift, team budget (INT-10)
- [ ] v07-05-05-PLAN.md — Intelligence API surface: baselines endpoint, performance indexes, SLA tests (INT-12)
- [ ] v07-05-06-PLAN.md — Web UI: intelligence page tabs for Impact, Root Cause, Cost, Baselines (INT-05 to INT-10)

### Phase 16: NL Interface
**Goal**: Operators interact with the platform through natural language — Cmd+K for queries and actions, a chat panel for multi-turn investigation, and an MCP server for IDE integration
**Depends on**: Phase 15
**Requirements**: INT-01, NL-01, NL-02, NL-03, NL-04, NL-05, NL-06
**Success Criteria** (what must be TRUE):
  1. Cmd+K command palette accepts both entity search and natural language queries and returns structured answers
  2. Chat panel (sliding drawer) supports multi-turn conversational investigations with context preserved across turns
  3. Intelligence results include suggested actions with a preview diff and an undo path
  4. User can execute a config change from the NL interface (e.g., "set rate limit 500/min for free tier on /products") and see it applied
  5. Query history and saved queries persist per user and are accessible from the Cmd+K palette
  6. MCP server exposes 15+ named tools consumable by Claude Code, Cursor, and Codex via the MCP protocol
**Plans**: 5 plans

Plans:
- [ ] v07-06-01-PLAN.md — NL API domain types + Go handler endpoints + TypeScript types (INT-01, NL-03, NL-04, NL-05)
- [ ] v07-06-02-PLAN.md — Cmd+K command palette: entity search + NL queries + action preview modal (NL-01, NL-03, NL-04)
- [ ] v07-06-03-PLAN.md — Chat panel upgrades: multi-turn threading, history, saved queries, suggested actions (INT-01, NL-02, NL-03, NL-04, NL-05)
- [ ] v07-06-04-PLAN.md — MCP intelligence tools (impact-analysis, get-insights) + HTTP transport (NL-06)
- [ ] v07-06-05-PLAN.md — Integration: intelligence page type migration + visual checkpoint (all NL requirements)

### Phase 17: Agent Identity & MCP Gateway
**Goal**: AI agents are first-class ontology citizens with verified identity, scoped tool access, enforced token budgets, DLP-inspected payloads, and a full audit trail
**Depends on**: Phase 11
**Requirements**: AGT-01, AGT-02, AGT-03, AGT-04, AGT-05, AGT-06, AGT-07, AGT-08, AGT-09
**Success Criteria** (what must be TRUE):
  1. Agent objects exist in the ontology with identity, capabilities list, token budget, autonomy level, and status fields
  2. MCP protocol handler authenticates agents via SPIFFE ID, JWT, or scoped API key — static secrets are rejected
  3. Tool-call authorization engine enforces per-agent policy (which agent can call which tools) and denies unauthorized calls
  4. Token budget enforcement deducts per-session and rejects calls when the agent budget is exhausted
  5. DLP/PII scanning inspects request content before proxying and rejects or masks PII violations
  6. Per-agent and per-tool rate limits enforce call frequency constraints
  7. X-Request-Depth header is tracked and requests exceeding max_call_depth are rejected
  8. Response content is inspected and sensitive data is masked before returning to the agent
  9. Full agent audit trail captures who authorized, what was checked, why it was allowed or denied, and the cost for every tool call
**Plans**: 5 plans

Plans:
- [ ] v07-07-01-PLAN.md — Agent domain extension (AutonomyLevel, MaxCallDepth, AllowedTools) [AGT-01]
- [ ] v07-07-02-PLAN.md — DLP scanner (Presidio) and per-agent-per-tool rate limiter [AGT-05, AGT-06]
- [ ] v07-07-03-PLAN.md — Decision-chain audit trail (DecisionChain, RecordToolCall) [AGT-09]
- [ ] v07-07-04-PLAN.md — Full 10-step enforcement pipeline wiring in server.go [AGT-04 through AGT-09]
- [ ] v07-07-05-PLAN.md — HTTP/SSE transport and gateway mount [AGT-02, AGT-03, AGT-07]

### Phase 18: A2A & Behavioral Governance
**Goal**: Agent-to-agent communication is governed with per-pair rate limits, trust verification, recursive loop detection, pessimistic budget reservation, and behavioral profiles stored in the ontology
**Depends on**: Phase 17
**Requirements**: AGT-10, AGT-11, AGT-12, AGT-13, AGT-14, AGT-15, AGT-16
**Success Criteria** (what must be TRUE):
  1. A2A protocol mediation enforces per-pair rate limits and trust policies on agent-to-agent calls
  2. Recursive loop detection triggers a circuit break within 3 iterations of a detected cycle (A→B→C→A)
  3. Denial of Wallet prevention enforces a hard budget ceiling with less than 1% overshoot on token spending
  4. Pessimistic token reservation deducts estimated tokens before a request executes and refunds the delta after the response
  5. Progressive autonomy engine classifies actions as low, medium, high, or critical risk and routes accordingly
  6. Low-risk agent actions execute automatically; high-risk actions are held and require explicit human approval
  7. Agent behavioral profiles are computed from traffic patterns and written to the ontology as node properties
**Plans**: 4 plans

Plans:
- [ ] v07-08-01-PLAN.md — A2A mediator (trust policy, per-pair rate limit, recursive loop detection, HTTP handler + Agent Card)
- [ ] v07-08-02-PLAN.md — Progressive autonomy engine (risk classifier, autonomy gate, approval store, budget ceiling hardening)
- [ ] v07-08-03-PLAN.md — Behavioral profiling pipeline + control plane REST API (approvals, A2A policies)
- [ ] v07-08-04-PLAN.md — Portal UI: approval queue, A2A policy management, behavioral profile dashboard

### Phase 19: Self-Healing Core
**Goal**: The platform continuously monitors for anomalies at route/consumer granularity, correlates them with config changes, and delivers alerts through a unified multi-channel notification pipeline
**Depends on**: Phase 15
**Requirements**: AO-01, AO-02, AO-03, AO-10
**Success Criteria** (what must be TRUE):
  1. Anomaly detector fires per-route and per-consumer alerts (not just gateway aggregates) for latency, error rate, throughput, and cost deviations
  2. Config-metric correlator attaches a ConfigCorrelation to any anomaly that follows a config change by less than 5 minutes
  3. Remediation action registry lists 5 typed automatable actions with risk levels via GET /api/v1/remediation/actions
  4. In-app notifications are backed by a real Postgres store (replacing stub data); unread count and mark-read endpoints work
  5. All four channels (in-app, email, Slack, webhook) deliver anomaly alerts through the unified Alerter with deduplication
**Plans**: 4 plans

Plans:
- [ ] v07-09-01-PLAN.md — Per-route/consumer anomaly detection: RouteProvider interface, BuildRouteChecks, extended Detector
- [ ] v07-09-02-PLAN.md — Config-metric correlator: Correlator, ConfigCorrelation type, ConfigVersionQuerier on Store
- [ ] v07-09-03-PLAN.md — Remediation action registry: 5 typed actions, risk levels, GET /api/v1/remediation/actions
- [ ] v07-09-04-PLAN.md — Notification pipeline: notifications table, Store, InAppAlertChannel, Dispatcher, real REST handlers

### Phase 20: Autonomous Operations
**Goal**: The self-healing pipeline executes end-to-end — detect, diagnose, propose, and execute or escalate — with golden path templates, mandatory guardrails, and continuous compliance checking
**Depends on**: Phase 19
**Requirements**: AO-04, AO-05, AO-06, AO-07, AO-08, AO-09
**Success Criteria** (what must be TRUE):
  1. Self-healing pipeline executes the full detect-diagnose-propose-execute/escalate-learn cycle for detected anomalies
  2. Low-risk self-healing actions execute without human intervention within 60 seconds of detection
  3. High-risk actions present evidence (anomaly data, correlation, proposed fix) and pause for human approval before executing
  4. Golden path templates create a fully configured, secure API (route + auth block + rate limit block + ontology registration) in under 30 seconds
  5. Guardrail enforcement blocks deployment of any API configuration missing mandatory blocks (auth, rate limit)
  6. Continuous compliance checking validates runtime configuration against governance rules on an ongoing basis
**Plans**: 6 plans

Plans:
- [ ] v07-10-01-PLAN.md — Migrations (026-029) + domain type contracts (healing, golden, guardrail) (AO-04, AO-05, AO-06, AO-07, AO-08, AO-09)
- [ ] v07-10-02-PLAN.md — Self-healing pipeline: state machine, auto-execution, escalation, learn step (AO-04, AO-05, AO-06)
- [ ] v07-10-03-PLAN.md — Golden path applier: template store, atomic route+block creation (AO-07)
- [ ] v07-10-04-PLAN.md — Guardrail engine + chi middleware: deployment-time enforcement (AO-08)
- [ ] v07-10-05-PLAN.md — Compliance checker: continuous runtime scanning, delta violations (AO-09)
- [ ] v07-10-06-PLAN.md — Control plane wiring: 8 REST endpoints, middleware registration, background runners (AO-04 through AO-09)

### Phase 21: Security Foundation
**Goal**: Plugins run in a WASM sandbox with no host access, all requests and responses are DLP-scanned with under 50ms overhead, agents never receive raw secrets, and every mutation is recorded in a tamper-evident audit log
**Depends on**: Phase 10 (v0.6.0 complete)
**Requirements**: SEC-01, SEC-02, SEC-03, SEC-04, SEC-05, SEC-06, SEC-07, SEC-08
**Success Criteria** (what must be TRUE):
  1. WASM sandbox (Wasmtime) executes plugins in isolation with no access to host memory, filesystem, or unapproved network destinations
  2. DLP/PII scanning pipeline detects PII in request and response payloads with under 50ms added latency
  3. Data masking engine supports per-consumer and per-field masking strategies (mask, redact, synthetic replacement)
  4. Credential vaulting ensures agents authenticate to the gateway and the gateway injects credentials to upstreams — agents never see raw secrets in logs or responses
  5. Gateway acts as credential broker: agent presents identity, gateway injects the scoped credential to the upstream call
  6. Immutable audit log uses SHA-256 hash chain (append-only, tamper-evident) for all mutations and policy decisions
  7. Before/after config diffs are captured and logged on every configuration mutation
  8. Audit log is exportable in JSON and CSV formats and integrates with SIEM systems
**Plans**: 5 plans

Plans:
- [ ] v07-11-02-PLAN.md — WASM sandbox (Wazero): CapabilitySet, Sandbox, HostFuncs, CGO_ENABLED=0 (SEC-01)
- [ ] v07-11-03-PLAN.md — DLP masking policy engine: per-consumer per-field strategies, Postgres store, block integration (SEC-02, SEC-03)
- [ ] v07-11-04-PLAN.md — Credential vault (AES-256-GCM) + CredentialBroker: four injection types (SEC-04, SEC-05)
- [ ] v07-11-05-PLAN.md — Config diff interceptor: before/after diffs with secret redaction, chi middleware (SEC-06, SEC-07)
- [ ] v07-11-06-PLAN.md — Audit export API: NDJSON + CSV streaming, chain verify endpoint, SIEM-compatible (SEC-08)
### Phase 22: Zero Trust Infrastructure
**Goal**: All internal component communication uses mTLS, every control plane operation is authorized per-request, outbound payloads are scanned for exfiltration, and all secrets are encrypted at rest with per-org envelope encryption
**Depends on**: Phase 21
**Requirements**: SEC-09, SEC-10, SEC-11, SEC-12
**Success Criteria** (what must be TRUE):
  1. mTLS is enforced between the control plane and data plane components — plaintext internal traffic is rejected
  2. Every control plane operation performs per-request authorization (not relying on session state) before executing
  3. Outbound exfiltration detection identifies API keys, tokens, and PII in outbound payloads and blocks or alerts
  4. All secrets are encrypted at rest using envelope encryption with per-org KMS keys
**Plans**: 4 plans

Plans:
- [ ] v07-12-01-PLAN.md — mTLS transport package + SPIFFE URI SAN validation scaffolding (SEC-09)
- [ ] v07-12-02-PLAN.md — Per-request Authorizer interface, StubAuthorizer, OpenFGAAuthorizer, PerRequestAuthzMiddleware (SEC-10)
- [ ] v07-12-03-PLAN.md — ExfiltrationBlock scanning outbound responses for secrets and PII (SEC-11)
- [ ] v07-12-04-PLAN.md — Per-org KEK registry, SecretsStore, migrations 026+027 (SEC-12)

### Phase 23: Observability
**Goal**: Operators have a New Relic-style observability suite: real-time traffic graphs, distributed traces, unified log-trace-metric correlation, alert thresholds, latency heatmaps, streaming metrics, AI-specific dashboards, custom widgets, and auto-generated service maps
**Depends on**: Phase 11
**Requirements**: OBS-01, OBS-02, OBS-03, OBS-04, OBS-05, OBS-06, OBS-07, OBS-08, OBS-09, OBS-10
**Success Criteria** (what must be TRUE):
  1. User can view real-time interactive traffic graphs with drill-down by route, consumer, HTTP method, and status code
  2. User can view distributed tracing with flame charts and span waterfall for any individual request
  3. User can correlate logs, traces, and metrics for a single request in one unified view
  4. User can set threshold alerts on any metric (latency, error rate, volume, cost) with configurable conditions
  5. User can view latency heatmaps (time x endpoint, color-coded by percentile) and drill down from a heatmap cell to specific requests to individual trace entries
  6. User can view sub-second streaming metrics (SSE-powered) and AI-specific dashboards showing token usage per model, cost per provider, and budget burn rate
  7. User can create custom dashboards with configurable metric widgets and view an auto-generated service map showing health, latency, and throughput per edge
**Plans**: 9 plans

Plans:
- [ ] v07-13-01-PLAN.md — Metrics API backend: obs schema, MetricsStore, SSE StreamBroker (OBS-01, OBS-07)
- [ ] v07-13-02-PLAN.md — Trace storage backend: TraceStore, span waterfall API, request correlation (OBS-02, OBS-03, OBS-06)
- [ ] v07-13-03-PLAN.md — Alert rules backend: AlertEngine evaluation loop, CRUD API (OBS-04)
- [ ] v07-13-04-PLAN.md — Traffic page drill-down: group-by, window selector, obs-types.ts, obs-hooks.ts (OBS-01, OBS-07)
- [ ] v07-13-05-PLAN.md — Trace viewer + request context page + log integration (OBS-02, OBS-03, OBS-06)
- [ ] v07-13-06-PLAN.md — Latency heatmap page + AI observability page (OBS-05, OBS-08)
- [ ] v07-13-07-PLAN.md — Alert management UI: list with firing state, create form (OBS-04)
- [ ] v07-13-08-PLAN.md — Service map page with @xyflow/react, health coloring (OBS-10)
- [ ] v07-13-09-PLAN.md — Custom dashboard builder: widget registry, 6 widget types, persistence (OBS-09)

---

## Progress

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|----------------|--------|-----------|
| 1. Frontend Foundation | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 2. Search & Filter | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 3. NL Chat Interface | v0.6.0 | 1/1 | Complete | 2026-03-22 |
| 4. Notifications | v0.6.0 | 1/1 | Complete | 2026-03-22 |
| 5. Settings UI | v0.6.0 | 1/1 | Complete | 2026-03-22 |
| 6. Persona Entry Points | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 7. Visual API Canvas | 4/4 | Complete   | 2026-03-22 | 2026-03-22 |
| 8. Security Hardening | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 9. Docs & Help + Rebrand | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 10. Testing Pyramid | v0.6.0 | 2/2 | Complete | 2026-03-22 |
| 11. Ontology Core | v0.7.0 | 0/TBD | Not started | - |
| 12. Traffic-Based Population | v0.7.0 | 0/6 | Planned | - |
| 13. Ontology API & Visualization | v0.7.0 | 0/TBD | Not started | - |
| 14. Graph RAG Core | v0.7.0 | 0/TBD | Not started | - |
| 15. Intelligence Features | v0.7.0 | 0/6 | Planned | - |
| 16. NL Interface | v0.7.0 | 0/5 | Planned | - |
| 17. Agent Identity & MCP Gateway | v0.7.0 | 0/TBD | Not started | - |
| 18. A2A & Behavioral Governance | v0.7.0 | 4/4 | Complete | 2026-03-23 |
| 19. Self-Healing Core | v0.7.0 | 0/4 | Planned 2026-03-22 | - |
| 20. Autonomous Operations | v0.7.0 | 0/6 | In progress | - |
| 21. Security Foundation | v0.7.0 | 0/5 | Planned | - |
| 22. Zero Trust Infrastructure | v0.7.0 | 0/4 | Planned | - |
| 23. Observability | v0.7.0 | 0/9 | Planned 2026-03-22 | - |

### Phase 24: Platform Operations & Integrations
**Goal**: The platform is self-operating with zero manual toil — CI/CD is fully automated, local dev is one command, backups are scheduled, the docs site is complete, Helm is production-grade, and Lego-brick integrations (OTel export, webhooks, Slack, PagerDuty, GitHub) snap in through config
**Depends on**: Phases 21, 23 (security + observability foundation)
**Requirements**: OPS-01, OPS-02, OPS-03, OPS-04, OPS-05, OPS-06, OPS-07, OPS-08, OPS-09, OPS-10, OPS-11, OPS-12, OPS-13, OPS-14, OPS-15, EXT-01, EXT-02, EXT-03, EXT-04, EXT-05
**Success Criteria** (what must be TRUE):
  1. `make dev` starts all 5 services (postgres, gateway, controlplane, portal, otel-collector) and seeds demo data
  2. CI runs web lint/typecheck/build + benchmark regression gate + staging deploy on every merge to main
  3. Release pipeline auto-generates changelog from conventional commits on git tag
  4. /healthz returns real dependency status (postgres, AGE, plugins) — 200 healthy, 503 down
  5. Control plane applies pending migrations on startup with no manual intervention
  6. Helm chart includes HPA (2-10 replicas), Ingress with TLS, backup CronJob, liveness/readiness probes
  7. Docs site has 10 pages including contributing, plugin dev, deployment, FAQ, Scalar API reference
  8. OTel export config UI lets user connect to New Relic/Datadog/Grafana Cloud in under 60 seconds
  9. All 4 integration blocks (otel-export, webhook, slack, pagerduty) registered and passing tests
  10. GitHub integration posts PR comments on breaking API changes detected by oasdiff
**Plans**: 8 plans

Plans:
- [x] v07-14-01-PLAN.md — CI/CD extension (web checks, staging deploy, benchmark gate) + docker-compose OTel collector + .env.example + make dev
- [x] v07-14-02-PLAN.md — Auto-migrate on startup + real /healthz dependency probes + SIGHUP log reload + Helm backup CronJob
- [x] v07-14-03-PLAN.md — Docs site (contributing, plugin-dev, deployment, FAQ) + Scalar API reference embed + in-app help widget
- [x] v07-14-04-PLAN.md — Helm HPA + Ingress templates + complete seed data script (all personas, all route types)
- [x] v07-14-05-PLAN.md — OTel export block (async OTLP push) + Webhook delivery block (HMAC-signed, retry, delivery log)
- [x] v07-14-06-PLAN.md — Slack notification block (threshold alerts, flood control) + PagerDuty Events API v2 block
- [x] v07-14-07-PLAN.md — OTel collector export config REST API + UI (provider presets) + platform self-monitoring
- [x] v07-14-08-PLAN.md — GitHub webhook receiver (oasdiff breaking changes, PR comments) + integrations settings UI + signup page

| 24. Platform Operations & Integrations | v0.7.0 | 8/8 | Complete | 2026-03-23 |

---

## 📋 v0.8.0 — The Complete API Lifecycle Ecosystem

**Milestone Goal:** Every stage of the API lifecycle — design, mock, test, deploy, document,
monitor, deprecate, monetize — intelligent by default across three ecosystems: Internal (build),
Client (consume), Partner (sell).

**PRD:** PRD-v0.8.0.md
**Timeline:** 150 days

## Phases

- [ ] **Phase 25: Full API Lifecycle Core** — AI-assisted design, spec-synced mocks, auto-generated contract tests, breaking-change detection, living docs
- [ ] **Phase 26: Deploy & Version Intelligence** — Ontology-aware deployment, intelligent canary, GitOps CLI, graduated sunset, environment promotion
- [ ] **Phase 27: Monitoring & Deprecation** — Semantic monitoring, SLO burn rate, consumer health dashboards, sunset notification pipeline
- [ ] **Phase 28: Client Portal** — API catalog with AI search, self-service onboarding, real consumer dashboard, team RBAC, webhooks
- [ ] **Phase 29: Monetization Engine** — OpenMeter metering, Stripe billing, pricing engine, self-service checkout, revenue intelligence
- [ ] **Phase 30: Partner Hub & Marketplace** — Partner registration, API product marketplace, plugin marketplace with WASM, Stripe Connect
- [ ] **Phase 31: SDK & Developer Experience** — 4-language SDK generation, AI polish, registry publishing, SDK telemetry, playground improvements

## Phase Details

### Phase 25: Full API Lifecycle Core
**Goal**: Design, mock, test, detect breaking changes, and generate living docs — all from one spec, auto-triggered, no manual tool-switching
**Depends on**: Phase 24 (v0.7.0 complete)
**Requirements**: LC-01, LC-02, LC-03, LC-04, LC-05
**Plans**: 4 plans

Plans:
- [ ] v08-01-01-PLAN.md — AI spec generator: OrgPatternScanner, Generator LLM backend, POST /api/v1/design/generate
- [ ] v08-01-02-PLAN.md — Spec-synchronized mock server with stateful sessions, LISTEN auto-reload
- [ ] v08-01-03-PLAN.md — Auto-generated contract tests from traffic + breaking-change consumer impact API
- [ ] v08-01-04-PLAN.md — Living docs pipeline (traffic coverage annotation) + Design Assistant + Mock Manager frontend

### Phase 26: Deploy & Version Intelligence
**Goal**: Every deployment is annotated with consumer impact, canary analysis is semantic, config is GitOps-native
**Depends on**: Phase 25
**Requirements**: DV-01, DV-02, DV-03, DV-04, DV-05
**Plans**: 3 plans

Plans:
- [ ] v08-02-01-PLAN.md — Route versioning migration + ImpactAnalyzer + deprecation handler + Sunset header middleware
- [ ] v08-02-02-PLAN.md — CanaryBlock with semantic comparison, auto-rollback, analysis API
- [ ] v08-02-03-PLAN.md — GitOps CLI (apiloom plan/apply/diff) + Planner dry-run + DriftDetector + environments

### Phase 27: Monitoring & Deprecation
**Goal**: Semantic monitoring catches correctness regressions, SLO burn rates predict violations, sunset pipeline automates consumer migration
**Depends on**: Phase 26
**Requirements**: MD-01, MD-02, MD-03, MD-04, MD-05
**Plans**: 2 plans

Plans:
- [ ] v08-03-01-PLAN.md — SemanticMonitorBlock (correctness rules) + SLOTracker (burn rate 1h/6h) + SLO management API
- [ ] v08-03-02-PLAN.md — SunsetPipeline + Scheduler + migration tracking + consumer health dashboard + dependency health

### Phase 28: Client Portal
**Goal**: External developer can sign up, browse the API catalog, get a key, and make their first call in < 5 minutes
**Depends on**: Phase 27
**Requirements**: CP-01, CP-02, CP-03, CP-04, CP-05
**Plans**: 2 plans

Plans:
- [ ] v08-04-01-PLAN.md — Portal signup/login JWT + API catalog with AI search + Scalar embed
- [ ] v08-04-02-PLAN.md — Real consumer dashboard + team management (OpenFGA) + webhook test + SDK placeholder pages

### Phase 29: Monetization Engine
**Goal**: Every gateway request emits a durable billing event. Self-service plan upgrade via Stripe Checkout completes in < 60 seconds.
**Depends on**: Phase 28
**Requirements**: MON-01, MON-02, MON-03, MON-04, MON-05
**Plans**: 2 plans

Plans:
- [ ] v08-05-01-PLAN.md — MeteringBlock outbox + OpenMeter client + model pricing engine
- [ ] v08-05-02-PLAN.md — Stripe subscriptions + pricing engine + self-service checkout + real revenue dashboard

### Phase 30: Partner Hub & Marketplace
**Goal**: Partners earn revenue from API products and plugins. WASM sandbox prevents host access. Stripe Connect transfers 85% revenue monthly.
**Depends on**: Phase 29
**Requirements**: PM-01, PM-02, PM-03, PM-04, PM-05
**Plans**: 2 plans

Plans:
- [ ] v08-06-01-PLAN.md — Partner registration + API product submission + approval + proxy route auto-creation
- [ ] v08-06-02-PLAN.md — Plugin marketplace (WASM scan + install) + Stripe Connect payouts + partner analytics

### Phase 31: SDK & Developer Experience
**Goal**: POST /api/v1/sdks/generate produces idiomatic 4-language SDK. Spec changes auto-trigger regeneration. SDK telemetry flows back to platform.
**Depends on**: Phase 25 (spec generation), Phase 28 (consumer portal)
**Requirements**: SDK-01, SDK-02, SDK-03, SDK-04, SDK-05
**Plans**: 2 plans

Plans:
- [ ] v08-07-01-PLAN.md — Language generators (Python/TypeScript/Go/Java) + AI polish + LISTEN auto-trigger
- [ ] v08-07-02-PLAN.md — Registry publishing (npm/PyPI/GitHub) + SDK telemetry ingest + real SDK download page + personalized playground

## Progress

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|----------------|--------|-----------|
| 25. Full API Lifecycle Core | v0.8.0 | 0/4 | Planned | - |
| 26. Deploy & Version Intelligence | v0.8.0 | 0/3 | Planned | - |
| 27. Monitoring & Deprecation | v0.8.0 | 0/2 | Planned | - |
| 28. Client Portal | v0.8.0 | 0/2 | Planned | - |
| 29. Monetization Engine | v0.8.0 | 0/2 | Planned | - |
| 30. Partner Hub & Marketplace | v0.8.0 | 0/2 | Planned | - |
| 31. SDK & Developer Experience | v0.8.0 | 0/2 | Planned | - |
