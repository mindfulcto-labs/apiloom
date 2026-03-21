# FlexGateway Platform: Complete Product Roadmap

**Version: v0.2.0 — v0.5.0 | March 2026**
**First Customer: 60 APIs, ready to pay**

---

## THE PROBLEM IN ONE SENTENCE

Platform engineers manage their API ecosystem across 6-7 disconnected tools, and when something breaks at 15,000 APIs, nobody can tell you why — because no single system understands the full picture.

## THE PRODUCT IN ONE SENTENCE

FlexGateway knows your API ecosystem — who calls what, what depends on what, what breaks if you change something — and gets smarter every day.

## THE MOAT IN ONE SENTENCE

Every API request builds the knowledge graph; after 6 months, FlexGateway knows more about your infrastructure than you do, and that compounding intelligence is the switching cost.

---

## PLATFORM ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────┐
│  THREE ENTRY POINTS (personalized per role)                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                      │
│  │ Internal │  │ Client   │  │ Partner  │  One app, three      │
│  │ Portal   │  │ Portal   │  │ Portal   │  role-based views    │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                      │
│       └──────────────┼──────────────┘                            │
│              ┌───────▼───────┐                                   │
│              │ Design System │  shadcn/ui + Radix + Tailwind    │
│              └───────┬───────┘                                   │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  INTELLIGENCE LAYER (what we BUILD — the differentiator)        │
│  ┌────────────┐ ┌──────────┐ ┌───────┐ ┌─────────────────┐    │
│  │ Ontology   │ │ Graph    │ │ Cmd+K │ │ AI Agent        │    │
│  │ Graph      │ │ RAG      │ │Search │ │ Governance      │    │
│  │ (AGE)      │ │          │ │       │ │ (MCP/A2A)       │    │
│  └────────────┘ └──────────┘ └───────┘ └─────────────────┘    │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  COMPOSED LAYER (what we INTEGRATE — not reinvent)              │
│  ┌─────────┐ ┌─────────┐ ┌────────┐ ┌────────┐ ┌───────────┐ │
│  │Zitadel  │ │OpenFGA  │ │ Lago   │ │Scalar  │ │ Fumadocs  │ │
│  │(identity│ │(authz)  │ │(billing│ │(API    │ │ (docs)    │ │
│  │ multi-  │ │ RBAC,   │ │metering│ │ docs,  │ │           │ │
│  │ tenant) │ │Zanzibar)│ │invoices│ │sandbox)│ │           │ │
│  └─────────┘ └─────────┘ └────────┘ └────────┘ └───────────┘ │
└──────────────────────┼──────────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────────┐
│  DATA PLANE (v0.1.0 — already shipped)                          │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Gateway │ Auth │ RateLimit │ AI Proxy │ Plugins │ OTel   │   │
│  └──────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

## COMPOSABLE LEGO-BRICK ARCHITECTURE

Every control plane component is a swappable block:

| Block | Default | Swap To | Interface |
|-------|---------|---------|-----------|
| Identity | Zitadel | Keycloak, Auth0, Ory | OIDC/OAuth2 |
| Authorization | OpenFGA | OPA, Casbin, Permit.io | Policy Decision Point |
| Billing | Lago | OpenMeter, Stripe Billing | Usage Events API |
| API Docs | Scalar | Stoplight, Redoc, Swagger | OpenAPI spec |
| Documentation | Fumadocs | Docusaurus, Mintlify | Markdown |
| Graph DB | Apache AGE | Neo4j, Memgraph, FalkorDB | Cypher/GraphQL |
| Observability | OTel+Prometheus | Datadog, New Relic | OTLP |
| Messaging | pg_notify+SSE | NATS, Kafka, Redis Streams | Event bus |

Swap any component by changing config. No code changes. Connect in minutes.

---

## RELEASE ROADMAP

### v0.2.0 — Intelligence & Portal (90 days)

**Theme:** "Show me what I didn't know about my own APIs"
**Customer:** First paying client with 60 APIs
**Goal:** Platform engineer deploys FlexGateway, connects 60 APIs, and within 24 hours sees dependency graphs, impact analysis, and insights they couldn't get from their 6 existing tools combined.

#### Phase 1: Multi-Tenancy Foundation (Weeks 1-2)
- Add `organization_id` to all v0.1.0 tables (routes, backends, consumers, api_keys, rate_limit_counters, ai_models, ai_usage_log, token_budgets, plugins)
- Postgres Row-Level Security for tenant isolation
- Default organization for existing deployments (backward compatible)
- Organizations table with metadata, billing info, settings
- Teams table (org -> teams -> members hierarchy)
- Update all stores and queries for org-scoping

#### Phase 2: Ontology Knowledge Graph (Weeks 2-5)
- Apache AGE extension on Postgres
- Node types: API, Service, Endpoint, Route, Consumer, Team, Organization, Model, Agent, Policy, Plugin, Gateway
- Edge types: owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets
- Auto-population from gateway traffic (batched, 1-minute cadence — NOT per-request)
- Auto-population from config changes (LISTEN/NOTIFY triggers)
- Impact analysis: "What breaks if I deprecate /payments/v2?" → graph traversal
- Dependency graph: "What does checkout-service depend on?" → visualization
- GraphStore interface (abstract over AGE — escape hatch to Neo4j if needed)
- openCypher queries for relationship traversal
- Target: < 250ms for 3-hop filtered queries at 50K nodes
- Materialized views for top 5 common queries (30s refresh)

#### Phase 3: Design System & Portal Shell (Weeks 3-6)
- shadcn/ui + Radix + Tailwind CSS, dark-first
- 15 core components: Sidebar, DataTable, Chart, CommandPalette, Badge, StatusIndicator, Form, Dialog, Sheet, Toast, Card, Tabs, Breadcrumb, CodeBlock, JSONViewer
- Portal shell: authenticated layout, role-based sidebar, Cmd+K command palette
- Inter + JetBrains Mono fonts, 4px grid, one accent color
- < 100KB shell, < 300KB functional pages
- Zitadel integration for identity (multi-tenant native, SSO, social login)
- OpenFGA integration for RBAC (organization → team → role permissions)
- Three role-based views: internal (platform engineer), client (API consumer), partner (API seller)
- One app, one URL, context switcher for users in multiple roles

#### Phase 4: Internal Developer Portal (Weeks 5-8)
- API & route management (list, create, edit, delete with search/filter/sort)
- Consumer management (list, detail, API keys, usage stats)
- Real-time traffic dashboard (RPS, latency p50/p95/p99, error rate, auto-refresh)
- AI gateway dashboard (token usage, cost by team/model, budget utilization)
- Ontology-powered search (Cmd+K across APIs, consumers, routes, plugins)
- Dependency graph visualization (interactive, click-to-explore)
- Impact analysis panel (select entity → see affected graph)
- Request log viewer (per-request inspection with headers, body, trace ID, latency breakdown)
- Config diff viewer (before/after on config changes)
- Audit log timeline (who changed what, when, from where)
- Plugin management (enable/disable/configure, execution order)

#### Phase 5: External Client Portal (Weeks 7-10)
- Developer registration (Zitadel — email, social login, SSO for enterprise clients)
- Organization creation and team management
- API catalog (browse, search, filter by category/tag/provider)
- API detail page (description, endpoints, pricing tiers, health score, latency p95, subscriber count)
- Scalar integration for interactive API documentation
- API sandbox ("Try It" from Scalar — pre-filled with user's test key)
- Code examples (curl, Python, Go, JavaScript — auto-generated from OpenAPI spec)
- Subscription to API plans (free, growth, enterprise tiers)
- API key management (test/production separation, rotation, revocation)
- Usage analytics (requests, errors, latency — per API, per key, per time period)
- Getting started wizard (sign up → subscribe → first call in < 5 minutes)

#### Phase 6: Platform API & MCP Server (Weeks 8-11)
- FlexGateway MCP server for coding agents (Claude, Codex, OpenCode)
  - Tools: list-routes, create-route, get-traffic-stats, analyze-impact, search-apis, manage-consumers
  - Auth via API key with OpenFGA permission enforcement
  - Budget enforcement (max operations per session)
- Declarative config CLI: `fgctl apply -f routes.yaml`, `fgctl export`, `fgctl diff`
- Webhook event system (api.created, consumer.subscribed, key.rotated, budget.exceeded, anomaly.detected)
- Audit log API (who, what, when, where — every mutation logged)
- Config versioning (track every change, rollback to any version)

#### Phase 7: Lago Billing Integration (Weeks 9-12)
- Lago self-hosted deployment alongside FlexGateway
- Usage event emission from gateway (every API call → Lago event)
- Subscription plans (free tier, usage-based, flat rate) managed in Lago
- Per-consumer invoicing
- Revenue attribution (which APIs, which consumers, which teams generate revenue)
- Budget alerts and notifications
- Billing dashboard in client portal (current usage, invoices, forecasts)

#### Phase 8: Polish & Ship (Weeks 11-13)
- End-to-end testing (Playwright for critical flows)
- Performance optimization (bundle analysis, SSR, code splitting)
- Security review (OWASP Top 10 for web, multi-tenant isolation testing)
- Documentation (Fumadocs — internal + external user guides)
- Onboarding flows (guided setup, empty states, tooltips)
- Error design (every error: what happened, why, what to do)
- Ship to first customer

**v0.2.0 Success Criteria:**
- First customer live with 60 APIs on the platform
- Impact analysis working ("what breaks if I change X?")
- 3 platform engineers using internal portal daily
- 5 external developers using client portal
- MCP server working with Claude Code
- < 5 minutes from sign-up to first API call (client portal)

---

### v0.3.0 — Partner Ecosystem & Agent Governance (75 days)

**Theme:** "Your APIs + partner APIs + AI agents = one platform"
**Goal:** Partners can list APIs, clients get a unified catalog, AI agents are governed.

#### Phase 1: Partner Portal & Marketplace (Weeks 1-4)
- Partner registration and onboarding flow
- API product listing (partner publishes their API on the platform)
- Listing review and approval workflow
- Pricing configuration per API (free tier, usage-based, flat rate)
- Partner dashboard (installs, usage, revenue, analytics)
- Unified API catalog (platform APIs + partner APIs in one catalog)
- Revenue sharing engine (configurable split — default 85/15 partner/platform)
- 0% commission on first $100K lifetime revenue (seed the ecosystem, Shopify model)
- Stripe Connect integration for partner payouts
- Partner tiers: community (self-service), certified (reviewed), strategic (co-marketed)

#### Phase 2: Plugin Marketplace (Weeks 3-6)
- Plugin browsing (category, search, ratings, install count)
- Plugin detail page (description, screenshots, config, reviews)
- One-click install for free plugins
- Purchase flow for premium plugins (Lago billing)
- Publisher dashboard (installs, revenue, ratings)
- Plugin security: marketplace plugins are gRPC-only, sandboxed containers, capability-scoped
- Plugin review process (automated security scan + manual review for certified)

#### Phase 3: AI Agent Governance (Weeks 4-8)
- Agent identity model (agents as first-class consumers with identity, not just API keys)
- MCP gateway (FlexGateway as the MCP server that agents connect to)
- A2A protocol support (agent-to-agent communication governed by the ontology)
- Behavioral budgets per agent (max tokens, max cost, max calls per session, max data volume)
- Tool access scoping (agent X can only call APIs Y and Z)
- Recursive call detection (agent A calls B calls A → circuit break)
- Agent audit trail (full trace from human request → agent chain → tool calls with cost attribution)
- Human-in-the-loop checkpoints (configurable approval gates for sensitive operations)
- Rate limiting per agent identity
- Prompt injection detection on API parameters (regex + ML-based)

#### Phase 4: Advanced Self-Service (Weeks 6-9)
- API onboarding wizard (upload OpenAPI spec → auto-configure routes, docs, sandbox)
- Bulk import (OpenAPI specs, Postman collections, Kong declarative config)
- Environment management (dev/staging/production with promotion workflow)
- API versioning with migration guides (auto-generated diff between versions)
- Canary deployments (route X% of traffic to new version)
- Self-service troubleshooting (guided debugging with ontology context)

#### Phase 5: GitOps & Declarative (Weeks 7-10)
- Full declarative config format (YAML/JSON, version-controlled)
- `fgctl apply`, `fgctl plan` (Terraform-style plan before apply)
- GitOps workflow (ArgoCD/Flux sync from git repo)
- K8s CRD support for all platform resources (not just gateway routes)
- Drift detection (alert when live config diverges from git)

**v0.3.0 Success Criteria:**
- 3+ partners listing APIs on the marketplace
- AI agents accessing APIs with governed budgets
- MCP gateway handling 100+ agent sessions/day
- GitOps workflow working for at least 1 customer
- First marketplace revenue generated
- 10+ external developers on the platform

---

### v0.4.0 — Compliance, Security & Fintech Ready (75 days)

**Theme:** "Enterprise-grade security that fintech firms trust"
**Goal:** Pass a real security audit. Land the first fintech customer.

#### Phase 1: Security Hardening (Weeks 1-4)
- Third-party penetration test ($15-25K) — auth, API proxy, multi-tenant isolation
- OWASP API Security Top 10 coverage (automated + manual)
- Zero-trust agent access (per-request authorization, least privilege)
- Agent identity verification (OAuth2 client credentials, mTLS, SPIFFE/SPIRE)
- DLP integration (Presidio for PII detection, field-level masking per consumer)
- Response filtering based on consumer permissions (field-level access control)
- Secret scanning in config/logs (prevent accidental exposure)
- Vulnerability disclosure program (security@flexgateway.io)

#### Phase 2: Compliance Framework (Weeks 3-6)
- SOC 2 Type I process started (policies, controls, evidence collection)
- GDPR compliance features:
  - Data residency routing (EU data stays in EU region)
  - Right to erasure (cascade delete across all subsystems via ontology traversal)
  - Consent management at API layer
  - Data processing agreement templates
- Audit log retention policies (configurable per org, default 90 days)
- Encryption at rest for secrets in Postgres (envelope encryption with KMS support)
- Certificate transparency logging

#### Phase 3: Enterprise Identity (Weeks 4-7)
- OIDC/SAML SSO for portal login (via Zitadel)
- SCIM provisioning (auto-sync users from corporate directory)
- IP allowlisting per organization
- Session management (concurrent session limits, forced logout)
- MFA enforcement per org policy

#### Phase 4: Fintech Pack (Weeks 5-8)
- PCI DSS guidance document (what FlexGateway handles vs what customer handles)
- Request/response encryption for sensitive payloads (beyond TLS — field-level)
- Immutable audit log (append-only, cryptographically chained)
- Break-glass access procedures (emergency admin access with full audit)
- Compliance dashboard (SOC 2 control status, GDPR readiness score)
- Published security audit results (after pen test)

#### Phase 5: Advanced Observability (Weeks 6-9)
- Anomaly detection (traffic spike, error surge, latency degradation — auto-detected)
- Root cause analysis via ontology ("checkout slow because payment-service hit token budget → cascading retries → connection pool saturation")
- SLO definition and burn rate alerts
- Custom alerting rules (in-app, email, Slack, PagerDuty, webhook)
- Cost anomaly detection ("AI spend increased 300% in the last hour")

**v0.4.0 Success Criteria:**
- Penetration test passed with no critical findings
- SOC 2 Type I process in progress
- GDPR compliance features operational
- First fintech customer onboarded
- Zero data leaks across tenants (verified by isolation tests)
- Published security audit results

---

### v0.5.0 — Scale, Intelligence & Ecosystem Flywheel (90 days)

**Theme:** "The platform that thinks for you"
**Goal:** AI-native features that make FlexGateway indispensable. Ecosystem flywheel turning.

#### Phase 1: Advanced AI Intelligence (Weeks 1-4)
- Natural language API management ("create a rate limit of 100/min for free tier on /orders")
- AI-assisted API design (describe API in words → generate OpenAPI spec + routes + docs)
- Predictive cost forecasting ("at current rate, AI budget depletes in 3 days")
- Cost optimization suggestions ("model X is 40% cheaper with similar quality for this use case")
- Self-healing APIs (auto-deploy circuit breaker when error rate spikes, auto-scale when traffic surges)
- Proactive insights (platform surfaces issues before users ask — "3 consumers are hitting rate limits on /products, consider increasing the limit")

#### Phase 2: Multi-Cluster Federation (Weeks 3-6)
- Control plane manages multiple data plane clusters across regions
- Cross-cluster ontology (unified knowledge graph across all clusters)
- Region-aware routing (route to nearest/compliant cluster)
- Federated search across clusters
- Global rate limiting across clusters
- Config sync across clusters (single source of truth)

#### Phase 3: Advanced Marketplace (Weeks 4-7)
- Plugin certification program with levels (bronze, silver, gold)
- Automated security scanning for submitted plugins
- Plugin analytics (performance impact, error rate, adoption trends)
- Partner co-marketing tools (case studies, badges, featured listings)
- White-label portal (partners can offer FlexGateway-powered portals to their customers)
- Revenue analytics (platform economics dashboard)

#### Phase 4: Agentic Commerce & MCP Hub (Weeks 5-8)
- MCP Hub (centralized catalog of all APIs as MCP tools for AI agents)
- Agent-to-agent routing (A2A protocol — agents discover and call other agents through the gateway)
- Agentic commerce primitives (agents can subscribe, pay, and consume APIs autonomously)
- Agent behavioral analytics (which agents call what, cost per agent, quality scores)
- Token optimization (route to cheapest model that meets quality threshold per agent)
- Agent SLAs (guaranteed response time, uptime for agent-consumed APIs)

#### Phase 5: SOC 2 Type II & Scale (Weeks 6-10)
- SOC 2 Type II audit completed
- 100K+ RPS benchmark published
- Multi-region deployment reference architecture
- Disaster recovery playbook (RTO < 1 hour, RPO < 5 minutes)
- Performance profiling toolkit (pprof integration, load test harness)
- Capacity planning tools (predict infrastructure needs based on growth)

**v0.5.0 Success Criteria:**
- SOC 2 Type II completed
- 50+ organizations on the platform
- 500+ APIs managed
- 20+ marketplace plugins/APIs
- AI features saving platform engineers measurable hours/week
- MCP Hub with 50+ agent-ready APIs
- $10K+ MRR
- CNCF sandbox application submitted

---

## PRICING MODEL

| Tier | Price | Includes |
|------|-------|---------|
| **Community** | Free forever | Gateway + 3 APIs + 2 consumers + community support |
| **Pro** | $99/org/month | Unlimited APIs + portal + ontology + 10 team members |
| **Business** | $499/org/month | All Pro + billing + marketplace + SSO + priority support |
| **Enterprise** | Custom ($2K+/month) | All Business + SLA + dedicated support + compliance pack + multi-cluster |

**Marketplace economics:**
- Platform commission: 15% on partner API revenue
- 0% on first $100K lifetime (Shopify model — seed the ecosystem)
- Plugin revenue: 80% to developer, 20% to platform

---

## TECHNOLOGY DECISIONS

### Build vs. Compose

| Capability | Decision | Why |
|-----------|----------|-----|
| Ontology graph | **BUILD** (AGE) | Core differentiator. No existing tool does ontology-powered API intelligence. |
| Graph RAG | **BUILD** | Novel capability. Deterministic Cypher for 80%, RAG for 20% ambiguous queries. |
| AI agent governance | **BUILD** | MCP/A2A gateway is a new category. First-mover advantage. |
| Block/plugin architecture | **BUILT** (v0.1.0) | Already shipped. Extend for marketplace. |
| Portal UI | **BUILD** (shadcn) | Design system is the UX differentiator. But on OSS primitives. |
| Identity | **COMPOSE** (Zitadel) | Multi-tenant native. Apache 2.0. Don't build auth. |
| Authorization | **COMPOSE** (OpenFGA) | CNCF Incubating. Zanzibar model maps to ontology. |
| Billing | **COMPOSE** (Lago) | Self-hosted. Usage metering + invoicing. Don't build billing. |
| API docs | **COMPOSE** (Scalar) | MIT. Embed with one script tag. Don't build docs renderer. |
| Platform docs | **COMPOSE** (Fumadocs) | Runs inside Next.js. MIT. |
| PII/DLP | **COMPOSE** (Presidio) | Microsoft open-source. Don't build PII detection. |

### Stack Summary (Additions to v0.1.0)

| Component | Technology | License |
|-----------|-----------|---------|
| Frontend | Next.js 15 + shadcn/ui + Radix + Tailwind | MIT |
| Command palette | cmdk | MIT |
| Data tables | TanStack Table | MIT |
| Charts | Recharts (or uPlot if too heavy) | MIT |
| Identity | Zitadel | Apache 2.0 |
| Authorization | OpenFGA | Apache 2.0 |
| Billing | Lago (self-hosted) | AGPL (self-hosted OK) |
| API documentation | Scalar | MIT |
| Platform docs | Fumadocs | MIT |
| Graph database | Apache AGE (Postgres extension) | Apache 2.0 |
| Search | Postgres FTS + pg_trgm + pgvector | PostgreSQL |
| PII detection | Microsoft Presidio | MIT |
| State management | TanStack Query + Zustand | MIT |
| Real-time | SSE (Server-Sent Events via Next.js) | N/A |
| MCP server | Go (custom, using MCP SDK) | Apache 2.0 |

---

## NON-FUNCTIONAL REQUIREMENTS (All Versions)

### Performance
| Metric | v0.2.0 | v0.3.0 | v0.5.0 |
|--------|--------|--------|--------|
| Portal FCP | < 1.5s | < 1.2s | < 1s |
| Functional page load | < 300KB | < 250KB | < 200KB |
| DataTable (1K rows) | < 300ms | < 200ms | < 150ms |
| Ontology 3-hop query | < 250ms | < 150ms | < 100ms |
| Search results | < 500ms | < 300ms | < 200ms |
| Gateway throughput | 10K RPS | 50K RPS | 100K+ RPS |

### Security
| Requirement | Version |
|-------------|---------|
| Multi-tenant RLS isolation | v0.2.0 |
| OWASP Top 10 (web + API) | v0.2.0 |
| Penetration test | v0.4.0 |
| SOC 2 Type I | v0.4.0 |
| SOC 2 Type II | v0.5.0 |
| GDPR compliance | v0.4.0 |
| DLP/PII masking | v0.4.0 |
| Zero-trust agent access | v0.4.0 |

### Composability
- Every integrated component swappable via config
- No vendor lock-in on any composed service
- Platform runs fully self-hosted (no mandatory cloud dependencies)
- Cloud-agnostic: AWS, GCP, Azure, bare metal
- Technology-agnostic: works with any backend language/framework behind the APIs

---

## WHAT THIS IS NOT

- **Not Backstage.** Backstage is a framework you build on for 6-18 months. FlexGateway is a product that works in 15 minutes.
- **Not another API gateway.** The gateway is the kernel (v0.1.0). The intelligence layer is the product.
- **Not a monitoring tool.** Grafana shows you charts. FlexGateway tells you WHY your checkout is slow — because the downstream AI classification API hit its token budget, causing cascading retries that saturated the connection pool. That answer requires a knowledge graph, not a dashboard.
- **Not a billing engine.** Lago handles billing. FlexGateway handles intelligence.
- **Not an AI chatbot bolted onto a dashboard.** The AI is the substrate — the ontology is designed from day one to ground all intelligence in structured, connected data.

---

## END STATE VISION (18 months)

A platform engineer at a 200-person company types `helm install flexgateway` and has:

1. **Hour 1:** Gateway proxying 60 APIs with auth, rate limiting, and AI proxy running.
2. **Day 1:** Ontology has auto-built a dependency graph from traffic. Impact analysis works. "What breaks if I change X?" is answerable.
3. **Week 1:** External developers are self-servicing through the client portal. Subscriptions, keys, docs, sandbox — zero human intervention.
4. **Month 1:** AI agents are accessing APIs through the MCP gateway with governed budgets. Partners have listed 3 plugins on the marketplace.
5. **Month 6:** The ontology has 6 months of traffic intelligence. The platform surfaces insights the team didn't know: undocumented dependencies, shadow APIs, real (not documented) SLAs, actual cost per business capability.
6. **Month 12:** Nobody can leave. The compounding intelligence is the switching cost. Kong can offer a cheaper gateway, but they can't offer 12 months of institutional knowledge about your API ecosystem.

---

*The gateway is our kernel. The ontology is our product. The ecosystem is our moat.*
*Ship fast. Ship in waves. The first customer with 60 APIs is waiting.*
