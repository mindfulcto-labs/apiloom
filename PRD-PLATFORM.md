# FlexGateway Platform: Complete Product Roadmap

**Revised: March 21, 2026 (post-review)**
**First Customer: 60 APIs, ready to pay**

---

## THE PROBLEM

Platform engineers manage their API ecosystem across 6-7 disconnected tools. When something breaks at scale, nobody can tell you why — because no single system understands the full picture.

## THE PRODUCT

FlexGateway is a unified API management platform that replaces 6 tools with 1. One place to manage, monitor, troubleshoot, and govern your entire API ecosystem — internal APIs, client-facing APIs, and partner APIs.

## THE MOAT

Every API request builds a knowledge graph. After 6 months, FlexGateway knows more about your infrastructure than you do — undocumented dependencies, real SLAs, actual cost per business capability. That compounding intelligence is the switching cost.

---

## RELEASE ROADMAP OVERVIEW

| Version | Days | Theme | Business Milestone |
|---------|------|-------|-------------------|
| **v0.2.0** | 90 | Unified Control Plane | First customer live with 60 APIs. One pane of glass replaces 6 tools. |
| **v0.3.0** | 75 | Client Portal & Billing | External developers self-service. First revenue ($99/mo). |
| **v0.4.0** | 75 | Intelligence & Agents | Ontology auto-populates. AI agent governance. Impact analysis. |
| **v0.5.0** | 90 | Ecosystem & Compliance | Partner marketplace. SOC2. Fintech-ready. CNCF sandbox. |

---

## PLATFORM ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────┐
│  ENTRY POINTS (role-based, personalized)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                      │
│  │ Internal │  │ Client   │  │ Partner  │  One app,            │
│  │ Portal   │  │ Portal   │  │ Portal   │  three views         │
│  │ (v0.2.0) │  │ (v0.3.0) │  │ (v0.5.0) │                      │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                      │
│       └──────────────┼──────────────┘                            │
│              ┌───────▼───────┐                                   │
│              │ Design System │  shadcn/ui + Radix + Tailwind    │
│              └───────┬───────┘                                   │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  INTELLIGENCE LAYER (what we BUILD — ships v0.4.0)              │
│  ┌────────────┐ ┌──────────┐ ┌───────┐ ┌─────────────────┐    │
│  │ Ontology   │ │ Graph    │ │ Cmd+K │ │ Agent           │    │
│  │ Graph      │ │ RAG      │ │Search │ │ Governance      │    │
│  │ (AGE)      │ │          │ │       │ │ (MCP/A2A)       │    │
│  └────────────┘ └──────────┘ └───────┘ └─────────────────┘    │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  COMPOSED LAYER (what we INTEGRATE — opinionated defaults)      │
│  ┌─────────┐ ┌─────────┐ ┌──────────┐ ┌────────┐ ┌─────────┐ │
│  │Zitadel  │ │OpenFGA  │ │OpenMeter │ │Scalar  │ │Fumadocs │ │
│  │(identity│ │(authz)  │ │(metering)│ │(API    │ │(docs)   │ │
│  │ multi-  │ │ RBAC,   │ │Apache2.0 │ │ docs,  │ │         │ │
│  │ tenant) │ │Zanzibar)│ │          │ │sandbox)│ │         │ │
│  └─────────┘ └─────────┘ └──────────┘ └────────┘ └─────────┘ │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  DATA PLANE (v0.1.0 — shipped)                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Gateway │ Auth │ RateLimit │ AI Proxy │ Plugins │ OTel   │   │
│  └──────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

### Composable Defaults (Not "Swap by Config")

Every composed service is an opinionated default with a documented migration path. Swapping requires adapter code, not just config — but no vendor lock-in on proprietary protocols.

| Block | Default | Alternative | Swap Effort |
|-------|---------|-------------|-------------|
| Identity | Zitadel (Apache 2.0) | Keycloak, Auth0 | 2-3 weeks (different tenant models) |
| Authorization | OpenFGA (Apache 2.0) | OPA, Casbin | 2-4 weeks (different paradigm) |
| Metering | OpenMeter (Apache 2.0) | Stripe Metering | 1-2 weeks |
| API Docs | Scalar (MIT) | Stoplight, Redoc | Days (same OpenAPI input) |
| Docs Site | Fumadocs (MIT) | Docusaurus, Mintlify | Days (same Markdown) |
| Graph DB | Apache AGE | FalkorDB, Neo4j | 3-4 weeks |
| PII/DLP | Presidio (MIT) | Google DLP | 1-2 weeks |

### Auth Boundary (Clear Separation)

| Layer | System | Purpose |
|-------|--------|---------|
| Data plane (gateway traffic) | JWT blocks + API key blocks (v0.1.0) | Authenticate API consumers |
| Portal (web UI) | Zitadel | Authenticate portal users (SSO, social, email) |
| Authorization (who can do what) | OpenFGA | RBAC for portal + control plane operations |
| API keys stay in Postgres | FlexGateway api_keys table | Gateway-level consumer identity |

Zitadel does NOT replace JWT/APIKey blocks. They serve different layers.

---

## v0.2.0 — UNIFIED CONTROL PLANE (90 days)

**Theme:** "One place to manage everything. Replace 6 tools with 1."
**Customer:** Platform engineer with 60 APIs.
**Revenue:** $0 (design partner, free access in exchange for feedback).

### What This Version Delivers
A platform engineer installs FlexGateway, bulk-imports 60 API routes from OpenAPI specs, and immediately has: a management dashboard, real-time traffic monitoring, request-level debugging, API docs via Scalar, and the ability to manage the gateway from Claude Code via MCP server. One URL replaces Kong Manager + Grafana + PagerDuty + Confluence + a spreadsheet + email.

### Phase 1: Multi-Tenancy Foundation (Weeks 1-3, NON-OVERLAPPING)

No other phase starts until multi-tenancy has integration tests proving isolation.

**1.1 Organizations & Teams Schema**
- Organizations table (id, name, slug, metadata, settings, billing_email, created_at)
- Teams table (id, organization_id, name, metadata)
- Members table (id, organization_id, team_id, user_id, role, created_at)
- Roles: platform_admin, org_admin, developer, viewer

**1.2 Add organization_id to All Existing Tables**
- routes, backends, consumers, api_keys, relationships, rate_limit_counters, ai_models, ai_usage_log, token_budgets, plugins
- Migration strategy: add nullable column → create default org → backfill → set NOT NULL → add indexes
- Update unique constraints: (name) → (organization_id, name) for routes, backends, consumers

**1.3 Postgres Row-Level Security**
- RLS on every tenant-scoped table
- `SET app.current_org = $org_id` in session context
- Policy: `USING (organization_id = current_setting('app.current_org')::uuid)`
- RLS test suite: create 2 orgs, verify zero cross-tenant data leakage on every query

**1.4 Update All Stores and Queries**
- ~30+ query methods across config/store.go, controlplane/store.go, consumer_store.go, ratelimit/store.go, plugin/store.go
- All LISTEN/NOTIFY payloads include organization_id
- Org-scoped notification channels (org_{id}_changes)

**1.5 Bulk Import & Declarative Config**
- `fgctl apply -f routes.yaml` — create/update routes from YAML/JSON files
- `fgctl import openapi ./specs/payments.yaml` — auto-generate routes + backends from OpenAPI spec
- `fgctl export -o routes.yaml` — dump current config for version control
- `fgctl diff` — show pending changes before apply
- Bulk import UI in portal: drag-and-drop OpenAPI spec → auto-configure routes, docs, and sandbox
- Priority: **P0** — without this, onboarding 60 APIs takes days instead of minutes

### Phase 2: Design System & Portal Shell (Weeks 3-5)

**2.1 Design Tokens & Theme**
- Dark-first, one brand accent color, high contrast
- Inter + JetBrains Mono, 4px grid
- CSS custom properties for runtime theming
- Dark/light toggle with system preference detection

**2.2 Core Components (15)**
- Layout: Sidebar, Header, Main, SplitPane
- Navigation: NavLink, Breadcrumb, Tabs, CommandPalette (Cmd+K)
- Data: DataTable (TanStack Table), Card, Badge, StatusIndicator, MetricCard
- Input: Button, Input, Select, Form (React Hook Form)
- Feedback: Toast, Dialog, Sheet/Drawer, Skeleton
- All WCAG 2.1 AA, keyboard navigable, dark/light

**2.3 Portal Shell**
- Next.js 15 App Router with route groups: (internal), (client), (partner)
- Zitadel integration for portal auth (SSO, social, email)
- OpenFGA integration for RBAC (check permissions on every route)
- Role-based sidebar navigation
- Cmd+K command palette (search APIs, consumers, routes, commands)
- Notification center (in-app, extensible to email/Slack later)
- User profile / settings / org switcher
- State management: TanStack Query (server state) + Zustand (UI state)
- Real-time: SSE via Next.js Route Handlers for live dashboard updates

### Phase 3: Internal Developer Portal (Weeks 5-8)

**3.1 API & Route Management**
- List routes with search, filter (status, method, path), sort, cursor pagination
- Create/edit route via form with JSON schema validation
- Route detail: config, traffic stats, consumers using this route, applied policies
- Inline JSON/YAML config editor
- Bulk actions (enable/disable/delete multiple routes)

**3.2 Consumer Management**
- List consumers with search, filter (active/inactive, plan tier)
- Consumer detail: API keys (masked, last 4 chars), subscriptions, usage timeline
- Create/rotate/revoke API keys from UI
- Consumer metadata editing (plan, team, custom fields)

**3.3 Real-Time Traffic Dashboard**
- Live RPS, latency (p50/p95/p99), error rate with auto-refresh (SSE)
- Time range selector (5m, 15m, 1h, 6h, 24h, 7d, custom)
- Per-route breakdown table with sparkline charts
- Top consumers by request volume
- Error rate trend with 5xx/4xx breakdown
- Active connections gauge

**3.4 AI Gateway Dashboard**
- Token usage (input/output) by provider, model, consumer, team
- Cost tracking (USD) with time-series chart
- Budget utilization gauges per consumer/team
- Model latency comparison (bar chart)
- Fallback trigger frequency
- Provider health status indicators

**3.5 Request Log Viewer (Debugging Workbench)**
- Search by: consumer, status code, route, time range, latency threshold, trace ID
- Per-request detail: method, path, headers, request body (configurable capture), response status, response body (configurable), latency breakdown (auth → ratelimit → upstream → response)
- Trace correlation: link to distributed trace (OTel trace ID → Jaeger/Tempo if configured)
- Configurable body capture per route (off/headers-only/truncated/full)
- Regex-based PII redaction on captured bodies (v0.2.0 — Presidio in v0.4.0)
- Retention policy: configurable per org (default 7 days, max 90 days)
- Log storage: Postgres for v0.2.0 (< 10K RPS). Note: move to ClickHouse/Loki at scale.

**3.6 Audit Log**
- Every mutation logged: who, what, when, from where (IP, user agent)
- Timeline view with filtering
- Before/after config diff on changes
- Exportable (CSV, JSON)
- Retention: 90 days default, configurable

**3.7 Plugin Management**
- List installed plugins with status (enabled/disabled)
- Enable/disable toggle with instant feedback
- Plugin config editor (JSON schema-driven form from plugin's ConfigSchema)
- Execution order drag-and-drop
- Plugin health status (for gRPC plugins)

### Phase 4: MCP Server & Platform API (Weeks 6-9)

**4.1 FlexGateway MCP Server**
The gateway itself is an MCP server — integrate with Claude Code, Codex, OpenCode, Cursor.

Tools (15):
- `list-routes` — list all routes with optional filters
- `get-route` — get full route config by ID or path
- `create-route` — create a new route
- `update-route` — update route config
- `delete-route` — delete a route
- `import-openapi` — import routes from OpenAPI spec
- `get-traffic-stats` — RPS, latency, error rate for a route or globally
- `get-request-logs` — search request logs with filters
- `list-consumers` — list consumers with usage summary
- `manage-consumer-keys` — create, rotate, revoke API keys
- `search` — search across all entities (routes, consumers, plugins)
- `get-config-diff` — what changed since a given timestamp
- `apply-config` — apply declarative YAML config
- `get-health` — gateway health + component status
- `troubleshoot` — guided debugging ("why is /payments slow?" → checks latency, upstream health, rate limits, budgets)

Auth: API key with OpenFGA permission enforcement per tool.
Budget: max operations per session (configurable, default 100).

**4.2 Webhook Event System**
Events emitted on mutations and thresholds:
- `route.created`, `route.updated`, `route.deleted`
- `consumer.created`, `consumer.key.rotated`, `consumer.key.revoked`
- `plugin.enabled`, `plugin.disabled`, `plugin.config.changed`
- `budget.threshold.reached` (80%, 90%, 100%)
- `traffic.anomaly.detected` (spike, drop, error surge)
- `config.version.changed`

Delivery: HTTP POST to configurable URLs with retry (3 attempts, exponential backoff).
Registration: via control plane API and portal UI.
Signing: HMAC-SHA256 signature on every webhook payload.

**4.3 Config Versioning**
- Every config mutation creates a version (auto-incrementing per org)
- `fgctl config history` — show change log
- `fgctl config rollback --to-version=42` — revert to any version
- Portal: config diff viewer (side-by-side before/after)

### Phase 5: Minimal Client Experience (Weeks 8-11)

**5.1 Scalar API Documentation**
- Embed Scalar for interactive API reference (one `<script>` tag per API)
- Auto-generated from OpenAPI specs in the API catalog
- "Try It" sandbox pre-filled with user's test API key
- Code examples in curl, Python, Go, JavaScript (auto-generated)

**5.2 Minimal Client Portal**
- Sign up / sign in via Zitadel (email + social login)
- Fast path: skip org creation for solo developers, auto-free-tier
- API catalog: browse published APIs with search, categories, tags
- API detail: description, health score, latency p95, subscriber count, Scalar docs embed
- Subscribe to free tier (one click, no payment required)
- Generate API key (test + production separation)
- Usage dashboard: requests, errors, latency per API per time period
- Target: < 15 minutes from sign-up to first successful API call

### Phase 6: Day 1 Data Capture Contract (Weeks 1-11, continuous)

Captured from day 1 to enable month-6 intelligence features. Not a phase — runs continuously alongside all other phases.

**6.1 Seven Data Types Captured**
1. **Request trace pairs** — source, destination API, latency, status, payload size. Stored as time-series, 7-day raw, hourly aggregates indefinitely.
2. **Schema fingerprints** — SHA-256 of request/response shape per endpoint. Detect schema drift (undocumented breaking changes).
3. **Consumer behavioral profiles** — per-consumer request distribution (which endpoints, frequency, time of day). Enables segment discovery at month 3.
4. **Latency percentile baselines** — per-route p50/p95/p99 computed weekly. Becomes the "real SLA" at month 6.
5. **Config change events** — every mutation with before/after snapshot. Correlate config changes with latency/error shifts.
6. **Cost attribution tuples** — (consumer, API, model, token_count, cost) per AI request.
7. **Relationship observations** — (source_service, destination_api, call_count, avg_latency) per 1-minute window. Feeds the ontology in v0.4.0.

**6.2 Storage Strategy**
- Raw request logs: Postgres (v0.2.0, < 10K RPS), ClickHouse (v0.5.0+)
- Aggregates: Postgres (v0.2.0), TimescaleDB continuous aggregates (v0.4.0+)
- Relationship observations: Postgres relationships table (v0.2.0), AGE graph (v0.4.0)
- Schema fingerprints: Postgres with weekly comparison job
- Retention: configurable per data type per org

### Phase 7: Documentation & Polish (Weeks 10-13)

**7.1 Fumadocs Site**
- Runs inside the Next.js app (no separate build)
- Sections: Getting Started, Architecture, API Reference, Plugin Guide, MCP Server Guide, Deployment, Configuration Reference
- Search across all docs
- Auto-generated API reference from OpenAPI spec

**7.2 Onboarding Flows**
- First-run setup wizard: connect gateway → import APIs → see dashboard
- Empty states with actionable CTAs on every page
- Guided tooltips for complex features (request log filters, config editor)
- "What's new" changelog in notification center

**7.3 Error Design**
- Every user-facing error includes: what happened, why, what to do next
- Error taxonomy: validation (400), auth (401/403), not found (404), rate limited (429), server (500)
- Link to relevant docs from error messages
- Non-blocking errors show as toast; blocking errors show as inline alert

**7.4 End-to-End Testing**
- Playwright tests for critical flows:
  - Bulk import 10 APIs from OpenAPI spec
  - Create consumer, generate key, make API call
  - View traffic dashboard with live data
  - Search via Cmd+K
  - MCP server: list routes, get traffic stats
- Multi-tenant isolation test: 2 orgs, verify zero leakage
- Performance: Lighthouse > 80, bundle < 300KB per page

**v0.2.0 Success Criteria (Testable)**
- [ ] `fgctl import openapi` imports 60 routes in < 2 minutes
- [ ] Internal portal: all features pass Playwright smoke tests
- [ ] Request log viewer: search by status code + time range returns results in < 500ms
- [ ] MCP server: 15 tools functional, tested with Claude Code
- [ ] Cmd+K search returns results across all entity types in < 300ms
- [ ] Multi-tenant RLS: 2-org isolation test passes with zero leakage
- [ ] Client portal: sign-up → free tier → API key → first call < 15 minutes (E2E test)
- [ ] First customer's 60 APIs fully managed through the platform

---

## v0.3.0 — CLIENT PORTAL & BILLING (75 days)

**Theme:** "External developers self-service. First revenue."
**Revenue:** First paying customers at $99/month.

### Phase 1: Full Client Portal (Weeks 1-4)
- Organization creation and team management
- Per-org branding (logo, accent color)
- Subscription management (upgrade/downgrade plans)
- Team-level usage breakdown
- API key permissions (restricted keys with granular scopes)
- Webhook subscription management (register endpoints, view delivery logs, test events)
- SDK generation (auto-generate client libraries from OpenAPI specs)
- Getting started guides per API (auto-generated from spec + custom content)

### Phase 2: OpenMeter Billing Integration (Weeks 3-6)
- OpenMeter deployment alongside FlexGateway
- Usage event emission from gateway (every API call → OpenMeter event)
- Durable event outbox (Postgres WAL-backed, drains to OpenMeter — never lose events)
- Subscription plans (free / $99 Pro / $499 Business / Enterprise)
- Per-consumer usage tracking and invoicing via Stripe
- Stripe Connect for future partner payouts
- Budget alerts and notifications (80%, 90%, 100% thresholds)
- Billing dashboard in client portal (current usage, invoices, forecasts)
- Cross-system consistency: outbox pattern for Zitadel+OpenFGA+OpenMeter mutations

### Phase 3: Advanced Self-Service (Weeks 4-7)
- API versioning with auto-generated migration guides
- Environment management (dev/staging/production promotion)
- Canary deployments (route X% of traffic to new version)
- Self-service troubleshooting (guided debugging with context)
- Import from Postman collections, Kong declarative config
- Terraform provider for FlexGateway (auto-generated from OpenAPI spec via Speakeasy)

### Phase 4: GitOps & Declarative (Weeks 5-8)
- Full declarative config format (YAML/JSON, version-controlled)
- `fgctl plan` — Terraform-style plan before apply
- GitOps workflow guide (ArgoCD/Flux sync from git repo)
- K8s CRDs for all platform resources
- Drift detection (alert when live config diverges from git)

**v0.3.0 Success Criteria:**
- [ ] 10+ external developers using client portal
- [ ] First $99/month payment processed via Stripe
- [ ] Usage-based billing accurate to within 1% of actual usage
- [ ] Terraform provider published
- [ ] Environment promotion workflow tested (dev → staging → prod)

---

## v0.4.0 — INTELLIGENCE & AGENTS (75 days)

**Theme:** "The platform that understands your API ecosystem."
**Revenue:** $5K+ MRR target. First fintech pipeline.

### Phase 1: Ontology Knowledge Graph (Weeks 1-4)
- Apache AGE extension on Postgres
- Node types: API, Service, Endpoint, Route, Consumer, Team, Organization, Model, Agent, Policy, Plugin, Gateway, Environment, Version
- Edge types: owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to
- Confidence scores on edges (config-declared = 1.0, traffic-inferred = 0.5-0.9)
- Auto-population from relationship observations captured since v0.2.0 (day 1 data contract)
- Auto-population from config changes (LISTEN/NOTIFY triggers)
- GraphStore interface (abstract over AGE — escape hatch documented)
- Target: < 250ms for 3-hop filtered queries at 50K nodes
- Materialized views for top 5 common queries (30s refresh)
- Batch population: 1-minute cadence from traffic (acknowledged: not real-time, acceptable for dependency discovery)

### Phase 2: Intelligence Features (Weeks 3-6)
- Impact analysis: "What breaks if I deprecate /payments/v2?" → graph traversal + affected consumers + revenue impact
- Dependency graph visualization (interactive, click-to-explore)
- Latency attribution: "Your p99 is 800ms, and 600ms is the fraud-detection hop" (graph + metrics)
- Cost attribution: "This API costs $0.47/request including downstream AI calls" (graph + cost data)
- Drift detection: "Traffic patterns changed — checkout now calls inventory before payment" (graph snapshots diff)
- Shadow API discovery: "Consumer X calls /internal/debug which isn't documented"
- Cmd+K search enhanced with ontology context
- Natural language queries (deterministic Cypher for 80%, Graph RAG for 20% ambiguous)

### Phase 3: AI Agent Governance (Weeks 4-7)
- Agent identity model (agents as first-class consumers)
- MCP gateway (FlexGateway governs agent-to-tool access)
- Behavioral budgets per agent (max tokens, max cost, max calls, max data volume per session)
- Tool access scoping (agent X can only call APIs Y and Z via OpenFGA)
- Recursive call detection (A calls B calls A → circuit break)
- Agent audit trail (full trace: human → agent chain → tool calls with cost)
- Rate limiting per agent identity

### Phase 4: Anomaly Detection & Alerting (Weeks 5-8)
- Automatic detection: traffic spike, error surge, latency degradation, cost anomaly
- Root cause suggestion via ontology ("checkout slow because payment-service hit token budget → retries → connection pool saturation")
- Alert channels: in-app, email, Slack, PagerDuty, webhook
- Alert rules: configurable thresholds per route/consumer
- SLO definition and burn rate tracking

### Phase 5: Proactive Insights (Weeks 6-9)
- Platform surfaces issues before users ask:
  - "3 consumers hitting rate limits on /products — consider increasing"
  - "AI spend increased 300% in the last hour — review budget for team-ml"
  - "Schema fingerprint changed on /orders/v2 — potential breaking change"
- Notification preferences (per-channel, per-type, digest vs immediate)

**v0.4.0 Success Criteria:**
- [ ] Ontology auto-populated from 6+ months of relationship observation data
- [ ] Impact analysis returns correct subgraph for known topology in < 250ms
- [ ] "What depends on X?" answered in < 2 seconds including visualization
- [ ] At least 3 "didn't know that" insights surfaced for first customer
- [ ] AI agents governed with budgets and audit trails
- [ ] First fintech company in pipeline (demo completed)

---

## v0.5.0 — ECOSYSTEM & COMPLIANCE (90 days)

**Theme:** "Enterprise-grade. Partner ecosystem. CNCF sandbox."
**Revenue:** $10K+ MRR. First fintech customer. CNCF application.

### Phase 1: Security Hardening (Weeks 1-4)
- Third-party penetration test ($15-25K)
- OWASP API Security Top 10 coverage
- Zero-trust agent access (per-request authorization, least privilege)
- DLP integration (Presidio for PII detection, field-level masking per consumer)
- Secret scanning in config/logs
- Immutable audit log (append-only, cryptographically chained)
- Published security audit results

### Phase 2: Compliance Framework (Weeks 3-6)
- SOC 2 Type I process (policies, controls, evidence collection)
- GDPR: data residency routing, right to erasure (ontology-powered cascade), consent management
- Compliance dashboard (SOC 2 control status, GDPR readiness)
- Encryption at rest for secrets (envelope encryption with KMS)
- Certificate transparency logging

### Phase 3: Enterprise Identity (Weeks 4-7)
- OIDC/SAML SSO for portal (via Zitadel)
- SCIM provisioning
- IP allowlisting per org
- MFA enforcement per org policy
- Session management (concurrent limits, forced logout)

### Phase 4: Partner Portal & Marketplace (Weeks 5-9)
- Partner registration and onboarding
- API product listing (partner publishes APIs on the platform)
- Plugin marketplace (browse, install, rate, purchase)
- Listing review and approval workflow
- Revenue sharing: 85% partner / 15% platform (0% on first $100K lifetime)
- Stripe Connect for partner payouts
- Partner tiers: community, certified, strategic
- Plugin security: gRPC-only for marketplace, sandboxed containers, capability-scoped

### Phase 5: Scale & Launch (Weeks 7-12)
- Multi-cluster federation (control plane manages multiple data plane clusters)
- A2A protocol support (agent-to-agent, governed by ontology)
- Agentic commerce primitives (agents subscribe and consume APIs autonomously)
- SOC 2 Type II audit started
- 100K+ RPS benchmark published
- CNCF sandbox application
- White-label portal option for partners

**v0.5.0 Success Criteria:**
- [ ] Penetration test passed, no critical findings
- [ ] SOC 2 Type I completed
- [ ] First fintech customer onboarded
- [ ] 3+ partners listing on marketplace
- [ ] 50+ organizations on platform
- [ ] $10K+ MRR
- [ ] CNCF sandbox application submitted

---

## PRICING MODEL

| Tier | Price | Target | Includes |
|------|-------|--------|---------|
| **Community** | Free | Individual developers | Gateway + 5 APIs + 3 consumers + community support |
| **Pro** | $99/org/month | Small teams (5-20 devs) | Unlimited APIs + portal + Cmd+K search + MCP server + 10 members |
| **Business** | $499/org/month | Mid-market (20-200 devs) | All Pro + billing + SSO + audit logs + priority support |
| **Enterprise** | Custom ($2K+/month) | Large orgs (200+ devs) | All Business + SLA + compliance pack + multi-cluster + dedicated support |

**Marketplace:** 15% commission on partner revenue (0% on first $100K lifetime).

---

## DAY 1 DATA CAPTURE CONTRACT

These 7 data types MUST be captured from v0.2.0 day 1. The v0.4.0 intelligence features depend on historical data that cannot be retroactively collected.

| # | Data Type | Purpose | Retention |
|---|-----------|---------|-----------|
| 1 | Request trace pairs | Dependency discovery, latency attribution | 7 days raw, hourly aggregates indefinitely |
| 2 | Schema fingerprints | Breaking change detection, shadow API discovery | Weekly snapshots, indefinite |
| 3 | Consumer behavioral profiles | Segment discovery, pricing optimization | 30-day rolling window |
| 4 | Latency percentile baselines | "Real SLA" discovery, anomaly detection | Weekly snapshots, indefinite |
| 5 | Config change events | Root cause analysis, drift detection | 90 days, indefinite for summaries |
| 6 | Cost attribution tuples | Cost per business capability | 90 days raw, monthly aggregates indefinite |
| 7 | Relationship observations | Ontology auto-population (v0.4.0) | 1-minute windows, 90 days raw |

---

## WHAT THIS IS NOT

- **Not Backstage.** Backstage takes 6-18 months to set up and requires React expertise. FlexGateway works in 15 minutes.
- **Not another CRUD dashboard.** The unified control plane is the day-1 hook. The ontology intelligence layer (v0.4.0) is the moat.
- **Not a monitoring tool.** Grafana shows charts. FlexGateway tells you WHY checkout is slow — because the downstream AI API hit its token budget, causing cascading retries.
- **Not a billing engine.** OpenMeter handles metering. Stripe handles payments. FlexGateway handles intelligence.

---

*The gateway is our kernel. The unified control plane is our product. The compounding intelligence is our moat.*
*Ship fast. Ship in waves. The first customer with 60 APIs is waiting.*
