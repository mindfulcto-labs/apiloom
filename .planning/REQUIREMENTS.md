# Requirements: Apiloom v0.7.0 — The Intelligent API Operating System

**Defined:** 2026-03-22
**Core Value:** The ONE platform that understands your API ecosystem — ontology-powered intelligence that detects, diagnoses, and acts.

## v0.7.0 Requirements

### Ontology Engine

- [ ] **ONT-01**: Platform stores typed object definitions (Route, Backend, Consumer, Agent, AIModel, Policy, Team, etc.) in Apache AGE graph
- [ ] **ONT-02**: Platform stores typed link definitions (owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets) with confidence scores
- [x] **ONT-03**: Ontology auto-populates from config changes via LISTEN/NOTIFY within 1 second
- [x] **ONT-04**: Ontology auto-populates from traffic patterns in 1-minute observation windows
- [x] **ONT-05**: Platform computes schema fingerprints (SHA-256) per endpoint and detects drift
- [x] **ONT-06**: Platform computes consumer behavioral profiles (endpoint frequency, time patterns)
- [x] **ONT-07**: Platform discovers relationship observations (source-destination, call count, latency) from traffic
- [x] **ONT-08**: Confidence scores on traffic-inferred edges decay over time without reinforcing observations
- [x] **ONT-09**: GraphStore interface abstracts AGE queries (escape hatch for future graph DB migration)
- [x] **ONT-10**: 3-hop graph traversals complete in under 100ms at 50K nodes
- [x] **ONT-11**: Materialized views refresh every 30 seconds for top 10 common queries
- [ ] **ONT-12**: REST API exposes ontology queries (graph traversal, search, filter by type/confidence)

### Ontology Visualization

- [ ] **VIZ-01**: User can view interactive dependency graph with typed nodes and edges
- [ ] **VIZ-02**: User can click-to-expand nodes to explore subgraphs
- [ ] **VIZ-03**: User can filter graph by object type, confidence threshold, and time range
- [ ] **VIZ-04**: User can view object detail panel showing all properties, relationships, and available actions
- [ ] **VIZ-05**: Shadow APIs (undocumented endpoints with traffic) are highlighted in the graph within 24 hours of first observation

### Intelligence Layer

- [x] **INT-01**: User can ask natural language questions via Cmd+K or chat panel and receive structured answers
- [x] **INT-02**: NL query parser classifies intent as graph query, metric query, or hybrid
- [x] **INT-03**: Deterministic Cypher generation handles 80%+ of structured queries without LLM
- [x] **INT-04**: Graph RAG synthesizes answers for ambiguous queries using LLM grounded in ontology + metrics
- [ ] **INT-05**: Impact analysis answers "what breaks if I deprecate X?" with affected consumers, services, and revenue impact
- [ ] **INT-06**: Root cause analysis answers "why is X slow?" by traversing dependency graph with causal chain construction
- [ ] **INT-07**: Cost attribution answers "what does API X cost per request?" by aggregating AI token costs through the graph
- [ ] **INT-08**: Anomaly detection computes statistical baselines (p50/p95/p99 latency, error rate, volume) per route/consumer
- [ ] **INT-09**: Platform correlates anomalies with recent config changes to suggest root cause
- [ ] **INT-10**: Proactive insights surface actionable recommendations (rate limit warnings, budget alerts, schema drift, churn signals)
- [x] **INT-11**: Semantic metric layer provides a structured catalog of all metrics with descriptions, units, dimensions
- [ ] **INT-12**: All intelligence queries complete in under 2 seconds

### Natural Language Interface

- [x] **NL-01**: Cmd+K command palette supports both entity search and natural language queries
- [x] **NL-02**: Chat panel (sliding drawer) supports conversational multi-turn investigations
- [x] **NL-03**: Intelligence results include suggested actions (with preview and undo)
- [x] **NL-04**: User can execute actions from NL interface ("set rate limit 500/min for free tier on /products")
- [x] **NL-05**: Query history and saved queries persist per user
- [x] **NL-06**: MCP server exposes 15 tools for Claude Code/Cursor/Codex integration

### AI/Agentic Gateway

- [ ] **AGT-01**: Agent is a first-class object in the ontology with identity, capabilities, budget, autonomy level
- [ ] **AGT-02**: MCP protocol handler authenticates agents (SPIFFE, JWT, or scoped API key)
- [ ] **AGT-03**: MCP gateway authorizes tool calls against per-agent policy (which agent can call which tools)
- [ ] **AGT-04**: MCP gateway enforces token budgets per agent per session
- [ ] **AGT-05**: MCP gateway inspects request content for PII/DLP violations before proxying to upstream
- [ ] **AGT-06**: MCP gateway rate limits per agent, per tool, per session
- [ ] **AGT-07**: MCP gateway tracks request depth (X-Request-Depth header) and rejects at max_call_depth
- [ ] **AGT-08**: MCP gateway inspects response content and masks sensitive data before returning to agent
- [ ] **AGT-09**: Full agent audit trail captures decision chain (who authorized, what checked, why allowed/denied, cost)
- [x] **AGT-10**: A2A protocol mediation enforces per-pair rate limits and trust policies
- [x] **AGT-11**: Recursive loop detection triggers circuit break within 3 iterations (A-B-C-A)
- [x] **AGT-12**: Denial of Wallet prevention enforces hard budget ceiling with less than 1% overshoot
- [x] **AGT-13**: Pessimistic token reservation deducts estimated tokens pre-request, refunds delta post-response
- [x] **AGT-14**: Progressive autonomy engine classifies actions by risk level (low/medium/high/critical)
- [x] **AGT-15**: Low-risk agent actions execute automatically, high-risk require human approval
- [x] **AGT-16**: Agent behavioral profiling tracks patterns from traffic and stores in ontology

### Autonomous Operations

- [x] **AO-01**: Anomaly detection engine runs continuously on latency, error rate, cost, and traffic volume
- [x] **AO-02**: Config-metric correlation engine identifies root cause by matching metric shifts to config changes
- [x] **AO-03**: Remediation action registry defines what can be automated (cert rotation, scaling, cache clear, config revert)
- [ ] **AO-04**: Self-healing pipeline executes: detect-diagnose-propose-execute/escalate-learn
- [ ] **AO-05**: Low-risk self-healing actions execute without human intervention within 60 seconds
- [ ] **AO-06**: High-risk actions present evidence and wait for human approval
- [ ] **AO-07**: Golden path templates create fully configured, secure API in under 30 seconds
- [ ] **AO-08**: Guardrail enforcement blocks deployment of APIs missing mandatory blocks (auth, rate limit)
- [ ] **AO-09**: Continuous compliance checking validates runtime configuration against governance rules
- [x] **AO-10**: Notification pipeline delivers alerts via in-app, email, Slack, and webhook channels

### Zero Trust Security

- [x] **SEC-01**: WASM sandbox (Wasmtime) executes plugins with no host memory, filesystem, or unapproved network access
- [x] **SEC-02**: DLP/PII scanning pipeline (Presidio) detects PII in requests/responses with under 50ms overhead
- [x] **SEC-03**: Data masking engine supports per-consumer, per-field masking (mask, redact, synthetic replacement)
- [x] **SEC-04**: Credential vaulting ensures agents never receive raw secrets in logs or responses
- [x] **SEC-05**: Gateway acts as credential broker (agent authenticates to gateway, gateway injects credentials to upstream)
- [x] **SEC-06**: Immutable audit log uses SHA-256 hash chain (append-only, tamper-evident)
- [x] **SEC-07**: Before/after config diffs logged on every mutation
- [x] **SEC-08**: Audit log exportable (JSON, CSV) with SIEM integration support
- [ ] **SEC-09**: mTLS between control plane and data plane components
- [ ] **SEC-10**: Per-request authorization (not session-based) for all control plane operations
- [ ] **SEC-11**: Outbound exfiltration detection identifies API keys, tokens, PII in outbound payloads
- [ ] **SEC-12**: All secrets encrypted at rest with envelope encryption (per-org KMS keys)

### Observability (New Relic-style)

- [ ] **OBS-01**: User can view real-time interactive traffic graphs with drill-down by route, consumer, method, status code
- [ ] **OBS-02**: User can view distributed tracing visualization with flame charts and span waterfall for any request
- [ ] **OBS-03**: User can correlate logs, traces, and metrics for a single request in one unified view
- [ ] **OBS-04**: User can set threshold alerts on any metric (latency, error rate, volume, cost) with configurable conditions
- [ ] **OBS-05**: User can view latency heatmaps (time x endpoint, color-coded by percentile)
- [ ] **OBS-06**: User can drill down from dashboard metric to specific requests to individual trace to log entries
- [ ] **OBS-07**: User can view real-time streaming metrics (SSE-powered, sub-second updates)
- [ ] **OBS-08**: User can view AI-specific observability (token usage per model, cost per provider, latency, budget burn rate)
- [ ] **OBS-09**: User can create custom dashboards with configurable metric widgets
- [ ] **OBS-10**: User can view auto-generated service map showing health, latency, and throughput per edge

### SLO/SLI & Service Management

- [ ] **SLO-01**: User can define SLOs per API route (availability target, latency p95/p99 target, error rate target)
- [ ] **SLO-02**: Platform continuously tracks SLI metrics (availability, latency percentiles, error rate, throughput) per route
- [ ] **SLO-03**: Platform computes error budget burn rate and alerts when burning too fast (1h, 6h, 24h windows)
- [ ] **SLO-04**: User can view SLO dashboard with compliance history, remaining error budget, and burn rate trend
- [ ] **SLO-05**: Platform predicts SLO violations before they happen based on burn rate trends
- [ ] **SLO-06**: SLO breach triggers built-in IncidentAgent — creates incident, notifies stakeholders, tracks resolution

### Built-In Platform Agents (LLM-Independent)

- [ ] **AGN-01**: HealthAgent monitors all routes/backends continuously, auto-failover unhealthy backends, notify owner
- [ ] **AGN-02**: BudgetAgent watches token/cost budgets, warns at 80%, throttles at 90%, blocks at 100%
- [ ] **AGN-03**: SecurityAgent detects anomalous traffic patterns (DDoS, credential stuffing), auto-blocks offending IPs
- [ ] **AGN-04**: ComplianceAgent continuously checks config against governance rules, alerts on violations
- [ ] **AGN-05**: IncidentAgent detects incidents (error + latency spike correlation), creates timeline, notifies, tracks resolution
- [ ] **AGN-06**: CostAgent analyzes spending patterns, suggests cheaper model alternatives, flags underused resources
- [ ] **AGN-07**: DeprecationAgent monitors deprecated API usage, sends graduated warnings, tracks consumer migration
- [ ] **AGN-08**: CompatibilityAgent compares new API spec against current on every deploy, blocks breaking changes unless all affected consumers are compatible
- [ ] **AGN-09**: OnboardingAgent guides new clients through setup, suggests APIs based on their profile, auto-configures common patterns

### API Lifecycle Tracking

- [ ] **LCT-01**: Every API has a lifecycle stage (draft, beta, GA, deprecated, retired) tracked in the ontology
- [ ] **LCT-02**: Stage transitions trigger automated actions (beta→GA: generate SDK, update docs; deprecated: notify consumers)
- [ ] **LCT-03**: User can view lifecycle dashboard showing all APIs by stage with transition history
- [ ] **LCT-04**: Platform enforces stage-specific policies (draft: internal only; beta: limited consumers; GA: full access)

### Migration Wizards (Migrate from Any Platform)

### Low-Code/No-Code API Studio

- [ ] **LCD-01**: Visual API designer — drag blocks from palette to compose API pipelines (auth → transform → route → respond), no YAML/code required
- [ ] **LCD-02**: Block palette with all available blocks as draggable components with config forms
- [ ] **LCD-03**: Visual endpoint builder — define path, method, parameters, response schema via form UI, auto-generates OpenAPI spec
- [ ] **LCD-04**: Live request/response preview — test API flow in real-time as you design, see data flowing through each block
- [ ] **LCD-05**: Visual debugging — trace a live request through the block chain, highlight where it fails or slows down
- [ ] **LCD-06**: Template gallery — pre-built API patterns (REST CRUD, GraphQL proxy, AI gateway, webhook relay, aggregator) as one-click starters
- [ ] **LCD-07**: One-click deploy from canvas — design on canvas → validate → deploy to gateway instantly
- [ ] **LCD-08**: Visual test builder — create API test cases by recording request/response flows, assert via UI (no code)
- [ ] **LCD-09**: Mock server from canvas — auto-generate stateful mock from visual design, shareable URL for frontend teams
- [ ] **LCD-10**: Version comparison — visual side-by-side diff between API versions showing added/removed/changed blocks
- [ ] **LCD-11**: Collaboration — multiple users can view/edit same API canvas with comments and approval workflow
- [ ] **LCD-12**: NL-to-API — describe API in natural language, platform generates full visual design on canvas

### Migration Wizards (Migrate from Any Platform)

- [ ] **MIG-01**: Import from OpenAPI spec — auto-generate routes, backends, docs from any OpenAPI 3.x spec (drag-and-drop or URL)
- [ ] **MIG-02**: Import from Kong — parse Kong declarative config (kong.yml), map services/routes/plugins/consumers to Apiloom equivalents
- [ ] **MIG-03**: Import from AWS API Gateway — parse API Gateway export (Swagger + extensions), map stages/methods/integrations
- [ ] **MIG-04**: Import from Apigee — parse API proxy bundles, map policies/target endpoints/proxy endpoints
- [ ] **MIG-05**: Import from Postman — parse Postman collections, generate routes + mock endpoints + test suites
- [ ] **MIG-06**: Import from Tyk — parse Tyk API definitions, map auth/rate limit/transform policies
- [ ] **MIG-07**: Migration wizard UI — step-by-step guided flow: upload config → preview mapping → resolve conflicts → apply → verify
- [ ] **MIG-08**: Bulk import via CLI — `apiloom import --from kong --file kong.yml` with dry-run, diff, and apply modes
- [ ] **MIG-09**: Post-migration validation — auto-test imported routes against original backends, compare responses, flag discrepancies

### Support & Ticketing (Agent-Triaged)

- [ ] **SUP-01**: Client can create support tickets from the portal with category, priority, and description
- [ ] **SUP-02**: SupportAgent auto-triages tickets — classifies category, assigns priority based on ontology context (is this a critical API? high-revenue consumer?)
- [ ] **SUP-03**: SupportAgent auto-resolves common issues — "why am I getting 429?" checks rate limits, suggests plan upgrade or config change
- [ ] **SUP-04**: SupportAgent escalates unresolvable tickets to human with full context (consumer profile, recent errors, ontology relationships, attempted auto-fixes)
- [ ] **SUP-05**: Client can view ticket status, history, and resolution in the portal
- [ ] **SUP-06**: Platform owner can view all tickets with agent triage status, resolution rate, MTTR metrics
- [ ] **SUP-07**: Knowledge base auto-populated from resolved tickets — common issues become self-service FAQ entries

### Documentation (CE + Enterprise, Separate Sites)

- [ ] **DOC-01**: CE docs site (public) — gateway core, routing, blocks, plugin dev (Go + gRPC SDK), CLI reference, contributing guide
- [ ] **DOC-13**: CE install guides for every deployment option: Docker (one-command), Helm/K8s, AWS (ECS/EKS/EC2), GCP (GKE/Cloud Run), Azure (AKS), DigitalOcean, Hetzner, bare-metal Linux/macOS/Windows, VM (cloud-init script), docker-compose (full stack)
- [ ] **DOC-14**: CE one-line install scripts per OS: `curl | sh` for Linux/macOS, PowerShell for Windows, brew tap, apt/yum repos, snap package
- [ ] **DOC-15**: Cloud marketplace listings — AWS Marketplace (AMI + container), GCP Marketplace, Azure Marketplace with automated deployment templates (CloudFormation, Deployment Manager, ARM)
- [ ] **DOC-16**: CNCF sandbox application package — GOVERNANCE.md, CONTRIBUTING.md, SECURITY.md, ADOPTERS.md, CODE_OF_CONDUCT.md, CLA, DCO, TOC sponsor proposal, due diligence doc, presentation deck
- [ ] **DOC-17**: CNCF conformance — Kubernetes Gateway API conformance tests, OTel compatibility, Apache 2.0 license compliance, neutral governance structure documentation
- [ ] **DOC-02**: Enterprise docs site (authenticated) — ontology, intelligence, Graph RAG, NL queries, impact analysis, root cause
- [ ] **DOC-03**: Enterprise docs — agentic gateway (MCP, A2A, agent identity, governance, budgets, behavioral profiling)
- [ ] **DOC-04**: Enterprise docs — all 9 built-in platform agents with configuration and customization guides
- [ ] **DOC-05**: Enterprise docs — SLO/SLI management, autonomous ops, guardrails, golden paths
- [ ] **DOC-06**: Enterprise docs — security (DLP, WASM sandbox, credential vault, zero trust, audit log, exfiltration detection)
- [ ] **DOC-07**: Enterprise docs — observability (tracing, metrics, alerts, heatmaps, custom dashboards, OTel export)
- [ ] **DOC-08**: Enterprise docs — client portal, partner hub, marketplace, revenue sharing
- [ ] **DOC-09**: Enterprise docs — admin (multi-tenancy, RBAC, SSO, compliance frameworks, API lifecycle)
- [ ] **DOC-10**: Enterprise docs — integrations (OTel, Slack, PagerDuty, GitHub, webhooks), MCP server reference
- [ ] **DOC-11**: Enterprise docs — deployment (Helm production, multi-cluster federation, edge, air-gapped)
- [ ] **DOC-12**: Complete OpenAPI-generated API reference for all control plane endpoints

### Platform Operations (Self-Operating for Solo Founder)

- [ ] **OPS-01**: GitHub Actions CI/CD pipeline — lint, test, build, Docker push, deploy to staging on merge, deploy to prod on tag
- [ ] **OPS-02**: One-command local dev setup (docker-compose up — gateway + controlplane + postgres + web, all wired)
- [ ] **OPS-03**: Automated database migrations on startup (no manual migrate-up required)
- [ ] **OPS-04**: Health check endpoints with dependency status (Postgres, AGE, OTel, plugins) exposed at /healthz
- [ ] **OPS-05**: Platform self-monitoring — Apiloom monitors its own APIs, alerts on its own health degradation
- [ ] **OPS-06**: Automated backup and restore for Postgres (scheduled, configurable retention)
- [ ] **OPS-07**: Log aggregation with structured JSON, configurable log levels, stdout for container orchestrators
- [ ] **OPS-08**: Developer documentation site (Fumadocs) — architecture, contributing guide, API reference, plugin development, deployment guide
- [ ] **OPS-09**: Helm chart with production defaults (resource limits, HPA, PDB, ingress, TLS) — one helm install to production
- [ ] **OPS-10**: Docker multi-stage build producing distroless images (gateway <50MB, controlplane <60MB)
- [ ] **OPS-11**: Seed data script that populates realistic demo data for all personas (admin, developer, consumer, partner)
- [ ] **OPS-12**: OTel Collector export configuration UI — push logs/traces/metrics to New Relic, Datadog, Splunk, or any OTLP backend
- [ ] **OPS-13**: Support infrastructure — in-app help, searchable FAQ, community Discord/GitHub Discussions link
- [ ] **OPS-14**: Automated release pipeline — git tag triggers: build, test, Docker push, Helm chart publish, GitHub release with changelog
- [ ] **OPS-15**: Order-to-cash fully automated — signup, subscribe, API key, usage metering, invoice, payment, all self-service with zero manual intervention

### External Tool Integration (Lego Brick Connectors)

- [ ] **EXT-01**: OTel export block — configurable push to any OTLP-compatible backend (New Relic, Datadog, Grafana Cloud, Splunk, Elastic)
- [ ] **EXT-02**: Webhook delivery block — POST events to any HTTP endpoint with retry, signing, and delivery logs
- [ ] **EXT-03**: Slack notification block — alerts, anomalies, approvals delivered to Slack channels
- [ ] **EXT-04**: PagerDuty integration block — critical alerts create PagerDuty incidents
- [ ] **EXT-05**: GitHub/GitLab integration — PR comments on breaking API changes, CI status checks

## v0.8.0 Requirements (Deferred)

### API Lifecycle
- **LC-01**: AI-assisted API design from natural language intent
- **LC-02**: Spec-synchronized mock server with stateful simulation
- **LC-03**: Auto-generated contract tests from traffic patterns
- **LC-04**: Intelligent canary deployment with semantic comparison
- **LC-05**: Living documentation generated from running API
- **LC-06**: Semantic monitoring (correctness, not just uptime)
- **LC-07**: Graduated sunset pipeline with automated consumer notification
- **LC-08**: SDK generation (10+ languages, continuous, idiomatic)

### Client Portal
- **CP-01**: Self-service onboarding (signup to first call under 5 minutes)
- **CP-02**: API catalog with AI-powered search and recommendations
- **CP-03**: Consumer-specific intelligence and personalized recommendations

### Partner Hub and Marketplace
- **MKT-01**: Partner registration, API product listings, revenue sharing
- **MKT-02**: Plugin marketplace with WASM sandbox, ratings, reviews
- **MKT-03**: Stripe Connect for partner payouts (85/15 split)

### Monetization
- **MON-01**: OpenMeter and Stripe billing pipeline
- **MON-02**: Flexible pricing engine (tiered, usage-based, per-token, hybrid)

### Infrastructure
- **INF-01**: Multi-cluster federation (ClusterManager, ConfigSyncer)
- **INF-02**: Edge deployment via WASM at CDN PoPs
- **INF-03**: Terraform provider (auto-generated from OpenAPI)

### Compliance
- **GOV-01**: SOC 2 / GDPR / HIPAA / PCI DSS / EU AI Act continuous compliance
- **GOV-02**: GDPR right-to-erasure cascade via ontology

## Out of Scope

| Feature | Reason |
|---------|--------|
| Service mesh (L4) | Apiloom governs L7 API traffic, complements meshes |
| CDN / content delivery | Edge deployment is for policy enforcement, not content |
| Custom billing engine | OpenMeter + Stripe handle metering/payments (v0.8.0) |
| Mobile app | Web-first, responsive design |
| Video/media processing | Not an API management concern |
| Custom LLM training | Use existing models via providers, not train new ones |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| ONT-01 | Phase 11: Ontology Core | Pending |
| ONT-02 | Phase 11: Ontology Core | Pending |
| ONT-03 | Phase 11: Ontology Core | Complete |
| ONT-09 | Phase 11: Ontology Core | Complete |
| ONT-10 | Phase 11: Ontology Core | Complete |
| ONT-11 | Phase 11: Ontology Core | Complete |
| ONT-04 | Phase 12: Traffic-Based Population | Complete |
| ONT-05 | Phase 12: Traffic-Based Population | Complete |
| ONT-06 | Phase 12: Traffic-Based Population | Complete |
| ONT-07 | Phase 12: Traffic-Based Population | Complete |
| ONT-08 | Phase 12: Traffic-Based Population | Complete |
| ONT-12 | Phase 13: Ontology API & Visualization | Pending |
| VIZ-01 | Phase 13: Ontology API & Visualization | Pending |
| VIZ-02 | Phase 13: Ontology API & Visualization | Pending |
| VIZ-03 | Phase 13: Ontology API & Visualization | Pending |
| VIZ-04 | Phase 13: Ontology API & Visualization | Pending |
| VIZ-05 | Phase 13: Ontology API & Visualization | Pending |
| INT-02 | Phase 14: Graph RAG Core | Complete |
| INT-03 | Phase 14: Graph RAG Core | Complete |
| INT-04 | Phase 14: Graph RAG Core | Complete |
| INT-11 | Phase 14: Graph RAG Core | Complete |
| INT-05 | Phase 15: Intelligence Features | Pending |
| INT-06 | Phase 15: Intelligence Features | Pending |
| INT-07 | Phase 15: Intelligence Features | Pending |
| INT-08 | Phase 15: Intelligence Features | Pending |
| INT-09 | Phase 15: Intelligence Features | Pending |
| INT-10 | Phase 15: Intelligence Features | Pending |
| INT-12 | Phase 15: Intelligence Features | Pending |
| INT-01 | Phase 16: NL Interface | Complete |
| NL-01 | Phase 16: NL Interface | Complete |
| NL-02 | Phase 16: NL Interface | Complete |
| NL-03 | Phase 16: NL Interface | Complete |
| NL-04 | Phase 16: NL Interface | Complete |
| NL-05 | Phase 16: NL Interface | Complete |
| NL-06 | Phase 16: NL Interface | Complete |
| AGT-01 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-02 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-03 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-04 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-05 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-06 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-07 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-08 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-09 | Phase 17: Agent Identity & MCP Gateway | Pending |
| AGT-10 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-11 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-12 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-13 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-14 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-15 | Phase 18: A2A & Behavioral Governance | Complete |
| AGT-16 | Phase 18: A2A & Behavioral Governance | Complete |
| AO-01 | Phase 19: Self-Healing Core | Complete |
| AO-02 | Phase 19: Self-Healing Core | Complete |
| AO-03 | Phase 19: Self-Healing Core | Complete |
| AO-10 | Phase 19: Self-Healing Core | Complete |
| AO-04 | Phase 20: Autonomous Operations | Pending |
| AO-05 | Phase 20: Autonomous Operations | Pending |
| AO-06 | Phase 20: Autonomous Operations | Pending |
| AO-07 | Phase 20: Autonomous Operations | Pending |
| AO-08 | Phase 20: Autonomous Operations | Pending |
| AO-09 | Phase 20: Autonomous Operations | Pending |
| SEC-01 | Phase 21: Security Foundation | Complete |
| SEC-02 | Phase 21: Security Foundation | Complete |
| SEC-03 | Phase 21: Security Foundation | Complete |
| SEC-04 | Phase 21: Security Foundation | Complete |
| SEC-05 | Phase 21: Security Foundation | Complete |
| SEC-06 | Phase 21: Security Foundation | Complete |
| SEC-07 | Phase 21: Security Foundation | Complete |
| SEC-08 | Phase 21: Security Foundation | Complete |
| SEC-09 | Phase 22: Zero Trust Infrastructure | Pending |
| SEC-10 | Phase 22: Zero Trust Infrastructure | Pending |
| SEC-11 | Phase 22: Zero Trust Infrastructure | Pending |
| SEC-12 | Phase 22: Zero Trust Infrastructure | Pending |
| OBS-01 | Phase 23: Observability | Pending |
| OBS-02 | Phase 23: Observability | Pending |
| OBS-03 | Phase 23: Observability | Pending |
| OBS-04 | Phase 23: Observability | Pending |
| OBS-05 | Phase 23: Observability | Pending |
| OBS-06 | Phase 23: Observability | Pending |
| OBS-07 | Phase 23: Observability | Pending |
| OBS-08 | Phase 23: Observability | Pending |
| OBS-09 | Phase 23: Observability | Pending |
| OBS-10 | Phase 23: Observability | Pending |

| SLO-01 | Phase 23: Observability | Pending |
| SLO-02 | Phase 23: Observability | Pending |
| SLO-03 | Phase 23: Observability | Pending |
| SLO-04 | Phase 23: Observability | Pending |
| SLO-05 | Phase 23: Observability | Pending |
| SLO-06 | Phase 20: Autonomous Operations | Pending |
| AGN-01 | Phase 20: Autonomous Operations | Pending |
| AGN-02 | Phase 20: Autonomous Operations | Pending |
| AGN-03 | Phase 20: Autonomous Operations | Pending |
| AGN-04 | Phase 20: Autonomous Operations | Pending |
| AGN-05 | Phase 20: Autonomous Operations | Pending |
| AGN-06 | Phase 20: Autonomous Operations | Pending |
| AGN-07 | Phase 20: Autonomous Operations | Pending |
| LCT-01 | Phase 20: Autonomous Operations | Pending |
| LCT-02 | Phase 20: Autonomous Operations | Pending |
| LCT-03 | Phase 23: Observability | Pending |
| LCT-04 | Phase 20: Autonomous Operations | Pending |
| AGN-08 | Phase 20: Autonomous Operations | Pending |
| AGN-09 | Phase 20: Autonomous Operations | Pending |
| DOC-01 | Phase 24: Platform Ops | Pending |
| DOC-02 | Phase 24: Platform Ops | Pending |
| DOC-03 | Phase 24: Platform Ops | Pending |
| DOC-04 | Phase 24: Platform Ops | Pending |
| DOC-05 | Phase 24: Platform Ops | Pending |
| DOC-06 | Phase 24: Platform Ops | Pending |
| DOC-07 | Phase 24: Platform Ops | Pending |
| DOC-08 | Phase 24: Platform Ops | Pending |
| DOC-09 | Phase 24: Platform Ops | Pending |
| DOC-10 | Phase 24: Platform Ops | Pending |
| DOC-11 | Phase 24: Platform Ops | Pending |
| DOC-12 | Phase 24: Platform Ops | Pending |
| DOC-13 | Phase 24: Platform Ops | Pending |
| DOC-14 | Phase 24: Platform Ops | Pending |
| DOC-15 | Phase 24: Platform Ops | Pending |
| DOC-16 | Phase 24: Platform Ops | Pending |
| DOC-17 | Phase 24: Platform Ops | Pending |
| SUP-01 | Phase 24: Platform Ops | Pending |
| SUP-02 | Phase 24: Platform Ops | Pending |
| SUP-03 | Phase 24: Platform Ops | Pending |
| SUP-04 | Phase 24: Platform Ops | Pending |
| SUP-05 | Phase 24: Platform Ops | Pending |
| SUP-06 | Phase 24: Platform Ops | Pending |
| SUP-07 | Phase 24: Platform Ops | Pending |
| LCD-01 | Phase 24: Platform Ops | Pending |
| LCD-02 | Phase 24: Platform Ops | Pending |
| LCD-03 | Phase 24: Platform Ops | Pending |
| LCD-04 | Phase 24: Platform Ops | Pending |
| LCD-05 | Phase 24: Platform Ops | Pending |
| LCD-06 | Phase 24: Platform Ops | Pending |
| LCD-07 | Phase 24: Platform Ops | Pending |
| LCD-08 | Phase 24: Platform Ops | Pending |
| LCD-09 | Phase 24: Platform Ops | Pending |
| LCD-10 | Phase 24: Platform Ops | Pending |
| LCD-11 | Phase 24: Platform Ops | Pending |
| LCD-12 | Phase 24: Platform Ops | Pending |
| MIG-01 | Phase 24: Platform Ops | Pending |
| MIG-02 | Phase 24: Platform Ops | Pending |
| MIG-03 | Phase 24: Platform Ops | Pending |
| MIG-04 | Phase 24: Platform Ops | Pending |
| MIG-05 | Phase 24: Platform Ops | Pending |
| MIG-06 | Phase 24: Platform Ops | Pending |
| MIG-07 | Phase 24: Platform Ops | Pending |
| MIG-08 | Phase 24: Platform Ops | Pending |
| MIG-09 | Phase 24: Platform Ops | Pending |

**Coverage:**
- v0.7.0 requirements: 139 total
- Mapped to phases: 139
- Unmapped: 0

---
*Requirements defined: 2026-03-22*
*Last updated: 2026-03-22 after adding SLO/SLI, built-in agents, lifecycle tracking*
