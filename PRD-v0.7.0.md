# Apiloom v0.7.0 — The Intelligent API Operating System

**Date:** March 22, 2026
**Status:** DRAFT
**Timeline:** 120 days
**Predecessor:** v0.6.0 (production-ready frontend)
**Theme:** "The platform that understands your API ecosystem and takes action."

---

## WHY THIS VERSION EXISTS

Every API management platform on the market is a dumb pipe with a dashboard. Kong routes traffic. Apigee applies policies. Tyk logs requests. None of them *understand* anything.

Ask any platform: "Why is the payment API slow?" You get dashboards. Latency charts. Log entries. You, the human, must correlate, diagnose, and fix. That takes hours. Sometimes days. Meanwhile, your consumers suffer.

Apiloom v0.7.0 makes the platform intelligent. Not "we added a chatbot" intelligent — *Palantir Foundry for APIs* intelligent. An operational ontology that models every entity and relationship in your API ecosystem. Graph RAG that reasons over it. Natural language as the primary interface. Autonomous operations that detect, diagnose, and fix issues within guardrails you set.

The gateway is the kernel (v0.1). The frontend is the shell (v0.6). This version builds the brain.

---

## WHAT WE ARE BUILDING

### The Five Capabilities

1. **Ontology Engine** — Palantir-style knowledge graph that auto-populates from traffic and config. Every API, route, consumer, agent, model, policy, and team is a typed object with relationships.

2. **Intelligence Layer** — Graph RAG + semantic metric layer. Ask questions in natural language, get answers that traverse the graph, pull metrics, and identify root causes.

3. **AI/Agentic Gateway** — First-class AI agent governance. Agents as ontology citizens with identity, budgets, tool scoping, and behavioral governance. MCP gateway. A2A mediation. The enterprise-safe way to adopt agentic AI.

4. **Autonomous Operations Engine** — Self-healing with progressive autonomy. Low-risk: automated. Medium-risk: notified. High-risk: approved. The platform earns trust over time.

5. **Zero Trust Security Foundation** — Ephemeral execution, DLP/PII scanning, credential vaulting, SPIFFE-based workload identity. Privacy by architecture, not by policy.

---

## THE PROBLEM (with evidence)

### Enterprises Cannot Safely Adopt AI

- **80%** of organizations encountered risky AI agent behaviors (Akto 2025)
- **79%** of enterprises have blind spots where agents invoke tools without security oversight
- **73%+** of production AI deployments have prompt injection vulnerabilities (OWASP)
- **$82,314** stolen in 48 hours from a single leaked Gemini API key (Feb 2026)
- **$1.6M** lost in a weekend from ungoverned MCP agents
- **40%+** of agentic AI projects will be canceled by 2027 due to inadequate controls (Gartner)
- **75%** of leaders won't let security concerns slow AI deployment — they'll deploy anyway, insecurely

Current AI gateways (LiteLLM, Portkey, Kong AI) are LLM proxies — they route, retry, and log. None provide agent identity, tool-call governance, behavioral budgets, recursive loop detection, or A2A protocol mediation. They count tokens but don't govern agents.

### Nobody Answers "Why?"

- **93%** of API teams face collaboration blockers because knowledge isn't shared (Postman 2024)
- **34%** of developers can't find existing APIs within their own organization
- Platform engineers spend **6.7 hours/week** lost to tool sprawl across 7.4 tools
- When something breaks, diagnosis is manual: check dashboards, correlate logs, guess, try a fix
- No platform models the *relationships* between APIs, services, consumers, and agents as a queryable graph

### Operations Are Human-Dependent

- **94%** of engineers dissatisfied with self-service tools (Port.io 2025)
- DevOps engineers spend **25-100% of their time** keeping toolchains running (GitLab)
- Routine operations (scaling, cert rotation, config drift correction) require human intervention
- Alert fatigue: teams get alerts but lack context to act. "CPU high" doesn't tell you what to do.
- No platform differentiates between "this needs a human" and "this can be automated safely"

---

## ONTOLOGY ENGINE

### The Palantir Model Applied to APIs

The ontology is not a database — it is an operational substrate. Every entity in the API ecosystem becomes a typed object with properties, relationships, and available actions. The ontology auto-populates from two sources: configuration changes (LISTEN/NOTIFY) and traffic patterns (1-minute observation windows).

### Object Types (Semantic Layer)

```
┌─────────────────────────────────────────────────────────────┐
│                    ONTOLOGY OBJECTS                           │
│                                                              │
│  Infrastructure          Business              Intelligence  │
│  ┌──────────────┐       ┌──────────────┐      ┌───────────┐│
│  │ Gateway      │       │ Organization │      │ Anomaly   ││
│  │ Route        │       │ Team         │      │ Incident  ││
│  │ Backend      │       │ Consumer     │      │ SLO       ││
│  │ Block        │       │ Subscription │      │ Baseline  ││
│  │ Plugin       │       │ APIProduct   │      │ Insight   ││
│  │ Environment  │       │ Plan         │      │ Alert     ││
│  │ Cluster      │       │ Invoice      │      │ RootCause ││
│  └──────────────┘       └──────────────┘      └───────────┘│
│                                                              │
│  AI/Agent                Security               Lifecycle    │
│  ┌──────────────┐       ┌──────────────┐      ┌───────────┐│
│  │ Agent        │       │ Policy       │      │ Version   ││
│  │ AIModel      │       │ Certificate  │      │ Spec      ││
│  │ MCPServer    │       │ Secret       │      │ Schema    ││
│  │ MCPTool      │       │ AuditEntry   │      │ TestSuite ││
│  │ AgentSession │       │ Compliance   │      │ Deployment││
│  │ TokenBudget  │       │ DLPRule      │      │ Sunset    ││
│  └──────────────┘       └──────────────┘      └───────────┘│
└─────────────────────────────────────────────────────────────┘
```

### Link Types (Relationships)

| Link Type | From → To | Confidence | Source |
|---|---|---|---|
| `owns` | Team → Route, Agent, APIProduct | 1.0 | Config |
| `subscribes_to` | Consumer → APIProduct | 1.0 | Config |
| `depends_on` | Route → Backend, Backend → Backend | 0.5-1.0 | Traffic-inferred |
| `routes_to` | Route → Backend | 1.0 | Config |
| `applies_to` | Block → Route | 1.0 | Config |
| `consumes` | Agent → MCPTool, Consumer → Route | 0.7-1.0 | Traffic/Config |
| `authorizes` | Policy → Consumer, Policy → Agent | 1.0 | Config |
| `budgets` | TokenBudget → Agent, TokenBudget → Team | 1.0 | Config |
| `data_flows_to` | Route → Route (via consumer) | 0.5-0.9 | Traffic-inferred |
| `version_of` | Version → Route | 1.0 | Config |
| `triggered_by` | Anomaly → ConfigChange, Incident → Anomaly | 0.6-0.9 | Correlation |
| `impacts` | Incident → Consumer, Deprecation → Consumer | 0.7-1.0 | Graph traversal |

### Action Types (Kinetic Layer)

Every object type has intrinsic actions — things you can *do* to it:

| Object | Actions |
|---|---|
| Route | Deploy, Scale, Deprecate, Clone, VersionBump, AttachBlock, DetachBlock |
| Consumer | Approve, Suspend, RotateKey, SetBudget, Migrate |
| Agent | Register, Suspend, AdjustBudget, ScopeTools, Kill |
| Backend | HealthCheck, Failover, DrainTraffic, UpdateWeight |
| Block | Enable, Disable, Configure, Upgrade |
| Incident | Acknowledge, Investigate, Remediate, Escalate, Close |
| APIProduct | Publish, Unpublish, SetPricing, GenerateSDK |
| Deployment | Promote, Rollback, CanarySplit, FullRollout |

### Auto-Population

**From configuration (immediate, confidence 1.0):**
- LISTEN/NOTIFY on every config mutation
- New route → new Route object + edges to Backend, Blocks
- New consumer → new Consumer object + edges to subscribed Routes
- Policy change → updated Policy object + edges to affected Routes

**From traffic (1-minute windows, confidence 0.5-0.9):**
- Request traces: source → destination edges with latency, volume, error rate
- Schema fingerprints: SHA-256 of request/response shapes per endpoint
- Consumer behavioral profiles: which endpoints, frequency, time patterns
- Agent call chains: full trace from human → agent → tool calls
- Cost attribution: (consumer, route, model, tokens, cost) per AI request

**From correlation (5-minute analysis, confidence 0.6-0.9):**
- Config change → metric shift = `triggered_by` edge
- Anomaly → affected consumers = `impacts` edges
- Schema drift → undocumented endpoints = shadow API discovery

### Technical Implementation

- **Apache AGE** extension on existing Postgres (no separate database)
- openCypher queries for relationship traversal
- **pgvector** for embedding-based semantic search over the ontology
- Materialized views for top 10 common queries (30s refresh)
- Target: 3-hop graph traversals under 100ms at 50K nodes
- GraphStore interface for escape hatch to dedicated graph DB at scale

### Phase Breakdown

**Phase 1: Ontology Core (Weeks 1-4)**
- AGE extension setup, schema definition, migration
- Object type registry with property schemas
- Link type registry with confidence scoring
- LISTEN/NOTIFY integration for config-sourced auto-population
- GraphStore interface with AGE implementation
- Basic Cypher query API

**Phase 2: Traffic-Based Population (Weeks 3-6)**
- Request trace pair collection (1-minute windows)
- Schema fingerprint computation and drift detection
- Consumer behavioral profile aggregation
- Relationship observation pipeline
- Confidence score computation and decay

**Phase 3: Ontology API & Visualization (Weeks 5-8)**
- REST API for ontology queries (graph traversal, search, filter)
- Interactive dependency graph visualization (D3/React Flow)
- Object detail views with full property and relationship display
- Subgraph exploration (click-to-expand, filter by type/confidence)

---

## INTELLIGENCE LAYER

### Graph RAG Architecture

The intelligence layer reasons over the ontology to answer operational questions. Not a chatbot — a precision instrument that traverses the graph, pulls metrics, and produces actionable answers.

```
┌─────────────────────────────────────────────────────┐
│                 INTELLIGENCE PIPELINE                 │
│                                                       │
│  "Why is payments slow?"                              │
│         │                                             │
│  ┌──────▼──────┐                                      │
│  │ NL Parser   │  Classify: graph query vs metric     │
│  │ + Intent    │  query vs hybrid                     │
│  └──────┬──────┘                                      │
│         │                                             │
│  ┌──────▼──────┐   ┌──────────────┐                   │
│  │ Deterministic│   │ Semantic     │                   │
│  │ Cypher Gen  │   │ Metric Layer │                   │
│  │ (80% of     │   │ (structured  │                   │
│  │  queries)   │   │  catalog)    │                   │
│  └──────┬──────┘   └──────┬───────┘                   │
│         │                 │                            │
│  ┌──────▼─────────────────▼──────┐                    │
│  │ Graph Traversal + Metric Fetch │                    │
│  │ (openCypher + pgvector + SQL)  │                    │
│  └──────────────┬────────────────┘                    │
│                 │                                     │
│  ┌──────────────▼────────────────┐                    │
│  │ LLM Synthesis (20% ambiguous) │                    │
│  │ Grounded in graph + metrics   │                    │
│  └──────────────┬────────────────┘                    │
│                 │                                     │
│  ┌──────────────▼────────────────┐                    │
│  │ Structured Answer + Evidence  │                    │
│  │ + Suggested Actions           │                    │
│  └───────────────────────────────┘                    │
│                                                       │
│  ADMIN-TIME ONLY. Never on the data plane hot path.   │
│  Target: < 2 seconds for any query.                   │
└─────────────────────────────────────────────────────┘
```

### Intelligence Features

**Impact Analysis:**
- "What breaks if I deprecate /payments/v2?" → Graph traversal to find all consumers, downstream services, agent workflows that depend on it. Revenue impact from billing data. Migration complexity estimate.
- "What's the blast radius of disabling the rate limit block on /orders?" → Find all consumers, estimate traffic surge, check upstream capacity.

**Root Cause Analysis:**
- "Why is checkout slow?" → Traverse dependency graph. Pull latency metrics for each hop. Identify the fraud-detection service hitting its token budget, causing 429s, triggering retries in the checkout service, saturating the connection pool. Full causal chain, not just "latency is high."

**Cost Attribution:**
- "What does the summarization API cost per request including downstream AI calls?" → Graph traversal from route through all AI model calls, aggregate token costs per provider, include infrastructure costs.

**Anomaly Detection:**
- Automatic baseline computation per route/consumer (latency p50/p95/p99, error rate, request volume)
- Deviation detection with root cause suggestion via ontology correlation
- Config change → metric shift correlation: "Latency increased 3x after config version 47 changed the auth block timeout"

**Proactive Insights:**
- "3 consumers hitting rate limits on /products — consider increasing or segmenting by plan tier"
- "AI spend increased 300% this hour — team-ml budget is 89% consumed"
- "Schema fingerprint changed on /orders/v2 — potential undocumented breaking change"
- "Consumer X hasn't called any API in 14 days — possible churn"

**Shadow API Discovery:**
- Traffic to undocumented endpoints detected via schema fingerprinting
- "Consumer Y calls /internal/debug which isn't in any spec — classify or restrict"

### Semantic Metric Layer

All metrics are LLM-queryable through a structured catalog:

```yaml
metrics:
  - name: api_request_latency_p99
    description: "99th percentile latency for API requests"
    unit: milliseconds
    dimensions: [route, consumer, method, status_code]
    aggregations: [avg, max, min, percentile]

  - name: ai_token_cost
    description: "Cost of AI tokens consumed"
    unit: usd
    dimensions: [model, provider, consumer, team, route]
    aggregations: [sum, avg, max]

  - name: consumer_error_rate
    description: "Error rate per consumer per route"
    unit: percentage
    dimensions: [consumer, route, error_type]
    aggregations: [avg, max, trend]
```

Natural language maps to metric queries: "What's our AI cost this month?" → `SUM(ai_token_cost) WHERE time > month_start GROUP BY team`

### Phase Breakdown

**Phase 4: Graph RAG Core (Weeks 6-9)**
- NL query parser with intent classification
- Deterministic Cypher generation for structured queries
- Semantic metric catalog definition
- pgvector embeddings for ontology objects
- Query execution pipeline (Cypher + SQL + vector search)

**Phase 5: Intelligence Features (Weeks 8-12)**
- Impact analysis engine (graph traversal + metric aggregation)
- Root cause analysis (causal chain construction from ontology + metrics)
- Cost attribution (graph-based cost rollup)
- Anomaly detection (statistical baselines + ontology correlation)
- Proactive insight generation (scheduled analysis pipeline)

**Phase 6: NL Interface (Weeks 10-14)**
- Cmd+K command palette with ontology-powered search
- Chat panel (sliding drawer) with conversational query interface
- Suggested actions from intelligence results
- Query history and saved queries
- MCP server integration (15 tools for Claude Code/Cursor/Codex)

---

## AI / AGENTIC GATEWAY

### Why This Is the Key Differentiator

Enterprises want to adopt AI. They're scared to. 80% have already encountered risky agent behaviors. The platform that makes AI adoption safe wins the market.

Current options:
- **LiteLLM**: Python, CVEs, no governance, 2K rps ceiling
- **Portkey**: SaaS-only, application-scoped, $5K+/month enterprise
- **Kong AI Gateway**: Treats LLM calls as opaque HTTP, no agent awareness
- **Cloudflare AI Gateway**: No governance, no RBAC, no budgets

None of them treat AI agents as first-class citizens. None provide agent identity, tool-call governance, behavioral budgets, or recursive loop detection. They are proxies, not gateways.

### Agent Identity Model

Agents are first-class objects in the ontology:

```
Agent {
  id: UUID
  name: string
  owner: Team
  identity: SPIFFE ID | JWT | API Key
  capabilities: [MCPTool]
  budget: TokenBudget
  autonomy_level: low | medium | high
  max_call_depth: int
  allowed_routes: [Route]
  behavioral_profile: computed from traffic
  status: active | suspended | terminated
}
```

### MCP Gateway

Apiloom governs MCP tool access. When an AI agent calls a tool via MCP, the gateway:

1. **Authenticates** the agent (SPIFFE, JWT, or scoped API key — not static secrets)
2. **Authorizes** the tool call against policy (does this agent have access to this tool?)
3. **Checks budget** (tokens remaining, cost ceiling, call count)
4. **Inspects content** (DLP scan on request, PII detection, prompt injection check)
5. **Rate limits** (per agent, per tool, per session)
6. **Tracks depth** (X-Request-Depth header, reject if exceeding max_call_depth)
7. **Proxies** to the upstream tool/API
8. **Inspects response** (DLP scan, sensitive data masking)
9. **Logs** the full decision chain (who, what, why, cost, latency)
10. **Updates ontology** (agent → tool edge, behavioral profile, cost attribution)

### A2A Protocol Mediation

When Agent A calls Agent B:
- Per-pair rate limiting
- Trust verification (both agents authenticated, authorized to communicate)
- Budget enforcement (deduct from caller's budget)
- Recursive loop detection (A → B → C → A = circuit break)
- Full trace: human → Agent A → Agent B → tool calls, with cost at every hop

### Behavioral Governance

Progressive autonomy for agents:

| Risk Level | Agent Action | Governance |
|---|---|---|
| Low | Read-only API calls, search queries | Automated, logged |
| Medium | Data mutations, state changes | Budget check + rate limit |
| High | Financial transactions, data deletion | Human approval required |
| Critical | Cross-system mutations, bulk operations | Multi-party approval |

### Denial of Wallet Prevention

- **Pessimistic token reservation**: Deduct estimated tokens pre-request, refund delta post-response
- **Per-request cost ceiling**: Maximum cost per individual LLM call
- **Session budget**: Maximum total cost per agent session
- **Team/org budget**: Hard ceiling with kill switch at 80%/90%/100% thresholds
- **Anomaly detection**: Flag unusual spending patterns (3x baseline triggers alert)

### Phase Breakdown

**Phase 7: Agent Identity & MCP Gateway (Weeks 10-14)**
- Agent object type in ontology with identity, capabilities, budget
- MCP protocol handler with auth, rate limiting, depth tracking
- Tool-call policy engine (which agent can call which tools)
- Content inspection pipeline (DLP/PII pre-flight scanning)
- Agent session management with budget enforcement

**Phase 8: A2A & Behavioral Governance (Weeks 12-16)**
- A2A protocol mediation with per-pair policies
- Recursive loop detection and circuit breaking
- Progressive autonomy engine (risk-stratified governance)
- Denial of Wallet prevention (pessimistic reservation + ceilings)
- Agent behavioral profiling (traffic-based, stored in ontology)
- Full audit trail: human → agent chain → tool calls with cost

---

## AUTONOMOUS OPERATIONS ENGINE

### The CNCF Four Pillars Applied to APIs

**Golden Paths:** Pre-approved, compliant API configurations. "New REST API" creates the route, applies default blocks (auth, rate limit, CORS), registers in ontology, generates docs — one action.

**Guardrails:** Hard stops. Cannot deploy an API without auth block. Cannot expose PII without DLP block. Cannot exceed budget ceiling. Enforced at the platform level, not by convention.

**Safety Nets:** Automatic detection and recovery. Circuit breaker trips → traffic shifted → alert sent → root cause analysis runs → remediation suggested or executed.

**Manual Review:** High-risk actions require human approval. Deprecating a production API. Changing auth policy. Deleting consumer data. The platform proposes, the human decides.

### Progressive Autonomy

| Risk Level | Example | Platform Action | Human Role |
|---|---|---|---|
| **Low** | Certificate rotation, config drift correction, scaling up | Fully automated | Audited post-hoc |
| **Medium** | Rate limit adjustment, canary rollback, budget reallocation | Automated + notification | Review within SLA |
| **High** | Block policy change, API deprecation, consumer suspension | Proposed with evidence | Explicit approval required |
| **Critical** | Auth system change, data deletion, cross-cluster config | Blocked without approval | Multi-party approval |

### Self-Healing Pipeline

```
Detect (metrics/ontology) → Diagnose (graph traversal) → Propose (action + evidence)
    → Execute (if low/medium risk) OR → Notify (if high risk) → Learn (update baselines)
```

1. **Detect:** Anomaly detection on latency, error rate, cost, traffic volume
2. **Correlate:** Match anomaly to recent config changes, deployment events, upstream health via ontology
3. **Diagnose:** Traverse dependency graph for root cause. "Auth block latency is 500ms because JWKS cache expired and upstream JWKS endpoint is returning 503"
4. **Propose:** Generate remediation: "Switch to cached JWKS for 1 hour, alert auth team about JWKS endpoint health"
5. **Execute or Escalate:** Low-risk → auto-execute. High-risk → human approval with full context.
6. **Learn:** Update baselines, correlations, and confidence scores in the ontology

### Phase Breakdown

**Phase 9: Self-Healing Core (Weeks 14-17)**
- Anomaly detection engine (statistical baselines per route/consumer)
- Config-metric correlation engine
- Remediation action registry (what can be automated)
- Progressive autonomy framework (risk scoring per action)
- Notification pipeline (in-app, email, Slack, webhook)

**Phase 10: Autonomous Operations (Weeks 16-20)**
- Self-healing pipeline (detect → diagnose → propose → execute)
- Golden path templates (new API, new consumer, new agent)
- Guardrail enforcement (mandatory blocks, budget limits)
- Continuous compliance checking (runtime, not just design-time)
- Operational learning loop (baseline updates, confidence tuning)

---

## SLO/SLI & SERVICE MANAGEMENT

### SLO Definition and Tracking

Every API route can have SLOs defined:
- Availability target (e.g., 99.9%)
- Latency target (e.g., p95 < 200ms, p99 < 500ms)
- Error rate target (e.g., < 0.1%)

SLI metrics are computed continuously from traffic data — not sampled, not approximated. The ontology stores SLO definitions as properties on Route objects. Compliance is computed per 1h/6h/24h/7d/30d windows.

### Error Budget and Burn Rate

- Error budget = 1 - SLO target (e.g., 99.9% availability = 0.1% error budget = 43.2 minutes/month)
- Burn rate tracked in real-time: how fast are you consuming your error budget?
- Multi-window alerting: 1h burn rate > 14x = page immediately; 6h burn rate > 6x = ticket
- Predictive: "At current burn rate, you will exhaust your error budget in 3 days"

### SLO Dashboard

- All routes with SLO compliance percentage, remaining budget, burn rate trend
- Historical compliance chart (30/60/90 day view)
- Breach timeline correlated with config changes and incidents

### Built-In IncidentAgent

When SLO breach is detected:
1. Create incident with timeline
2. Correlate with recent config changes via ontology
3. Notify stakeholders (in-app, Slack, PagerDuty)
4. Track resolution (MTTR, root cause, remediation applied)

---

## BUILT-IN PLATFORM AGENTS (LLM-Independent)

### The Intelligence Without LLMs

These agents are Go code + ontology queries + rule engine. No external API key required. They work on-prem, air-gapped, offline. LLM integration is an optional enhancement, not a dependency.

| Agent | Purpose | Trigger | Action |
|---|---|---|---|
| **HealthAgent** | Monitor route/backend health | 30s continuous check | Auto-failover, notify owner |
| **BudgetAgent** | Track token/cost budgets | Every metered request | Warn 80%, throttle 90%, block 100% |
| **SecurityAgent** | Detect anomalous traffic | Pattern analysis | Auto-block IPs, create security incident |
| **ComplianceAgent** | Check governance rules | Config change + scheduled | Alert on violations, block non-compliant deploys |
| **IncidentAgent** | Detect and manage incidents | Error + latency correlation | Create incident, notify, track resolution |
| **CostAgent** | Optimize spending | Daily analysis | Suggest cheaper models, flag waste |
| **DeprecationAgent** | Manage API sunset | Scheduled + on traffic | Graduated warnings, migration tracking |
| **CompatibilityAgent** | Prevent breaking changes | On every deploy | Compare specs, check consumer compatibility, auto-rollback |
| **OnboardingAgent** | Guide new clients | On signup/first login | Suggest APIs, auto-configure, personalized setup |
| **SupportAgent** | Triage & resolve tickets | On ticket creation | Auto-classify, auto-resolve common issues, escalate with context |

Each agent is a Go struct implementing a simple interface:
```go
type PlatformAgent interface {
    Name() string
    Run(ctx context.Context) error  // long-running, cancellable
    Status() AgentStatus
}
```

Agents run as goroutines in the controlplane's errgroup. They query the ontology, check rules, take actions, and log decisions. All deterministic. All auditable.

---

## API LIFECYCLE TRACKING

Every API in the ontology has a lifecycle stage:

```
Draft → Beta → GA → Deprecated → Retired
```

Stage transitions trigger automated actions:
- **Draft → Beta**: Enable for selected consumers only, generate beta docs
- **Beta → GA**: Full access, generate SDK, publish to catalog, notify subscribers
- **GA → Deprecated**: Send Sunset headers, notify consumers, start migration tracking
- **Deprecated → Retired**: Return 410 Gone, remove from catalog, archive config

The ontology tracks lifecycle stage as a property on Route objects. The DeprecationAgent monitors transitions and enforces timelines.

### Lifecycle Dashboard

- All APIs grouped by stage with transition history
- Consumer migration progress for deprecated APIs
- Stage-specific policy enforcement status

---

## ZERO TRUST SECURITY FOUNDATION

### Privacy by Architecture

Every operation runs in a controlled, auditable context. Data is processed and erased. Secrets never leave the vault. Identity is cryptographic, not string-based.

### Ephemeral Execution

- **Plugin operations**: WASM sandbox (Component Model). No host memory access. No filesystem. No network except whitelisted. Erased after execution.
- **DLP scanning**: Content inspection in ephemeral context. Request/response data never persisted outside audit log.
- **Agent sessions**: Each agent session runs with scoped credentials. Session data erased on completion.
- **Test/sandbox execution**: API testing in ephemeral environments. Full isolation, torn down after.

### Credential Vaulting

- Agents never see raw API keys, tokens, or secrets
- Gateway acts as credential broker: agent authenticates to gateway, gateway injects credentials to upstream
- Short-lived, scoped tokens (not long-lived API keys)
- Automatic rotation on configurable schedule or anomaly detection
- All secrets encrypted at rest with envelope encryption (per-org KMS keys)

### DLP / PII Protection

- Pre-flight content inspection on all requests (before they reach upstream)
- Post-flight response scanning (before data returns to consumer)
- PII detection: Presidio integration for 20+ PII categories, 12 languages
- Data masking: per-consumer, per-field configurable (mask, redact, synthetic replacement)
- Outbound data exfiltration prevention: detect API keys, tokens, PII in outbound payloads

### SPIFFE-Based Workload Identity (Future-Ready)

- SPIFFE IDs for gateway instances, plugins, agents
- Short-lived X.509 SVIDs, auto-rotated before expiry
- mTLS between all internal components
- Migration path from API keys to SPIFFE identity

### Immutable Audit Log

- Every mutation, every policy decision, every agent action logged
- SHA-256 hash chain (append-only, tamper-evident)
- Before/after config diffs on every change
- Full agent decision trails: who authorized, what was checked, why it was allowed/denied
- Exportable: JSON, CSV, SIEM integration (Splunk, Elastic, Datadog)

### Phase Breakdown

**Phase 11: Security Foundation (Weeks 14-18)**
- WASM sandbox for plugin execution (Wasmtime runtime)
- DLP/PII scanning pipeline (Presidio integration)
- Credential vaulting with gateway-as-broker pattern
- Data masking engine (per-consumer, per-field)
- Immutable audit log with hash chain

**Phase 12: Zero Trust Infrastructure (Weeks 17-20)**
- SPIFFE identity scaffolding (ready for SPIRE integration)
- mTLS between control plane and data plane
- Per-request authorization (not session-based)
- Ephemeral execution contexts for all plugin/agent operations
- Outbound exfiltration detection

---

## NATURAL LANGUAGE INTERFACE

### Cmd+K Command Palette

The primary interaction model for the platform. Type intent, get results or actions.

**Query examples:**
- `show me all routes owned by team-payments` → ontology query
- `why is /checkout slow` → root cause analysis via intelligence layer
- `what breaks if I deprecate /users/v1` → impact analysis
- `show AI spend this week by team` → semantic metric query
- `list all consumers hitting rate limits` → metric + ontology query

**Action examples:**
- `deploy payments-api v3 to staging` → deployment action with preview
- `set rate limit 500/min for free tier on /products` → config change with diff
- `rotate API key for consumer acme-corp` → credential rotation
- `suspend agent data-scraper-bot` → agent governance action
- `create new REST API for inventory management` → golden path template

### Chat Panel

Conversational interface for complex, multi-turn investigations:

```
User: Why did our error rate spike at 3 PM?
Apiloom: Error rate on /payments/process increased from 0.2% to 15.4%
at 14:57 UTC. Root cause: config version 89 changed the auth block
timeout from 10s to 1s. The upstream identity provider (auth0.com)
has p95 latency of 2.3s, causing timeout failures.

Suggested fix: Revert auth block timeout to 10s (config version 88).
[Apply Fix] [Show Affected Consumers] [View Config Diff]
```

### MCP Server

Apiloom exposes itself as an MCP server — integrate with Claude Code, Cursor, Codex, OpenCode:

**15 tools:**
1. `list-routes` — list routes with optional filters
2. `get-route` — full route config + ontology context
3. `create-route` — create route (golden path)
4. `update-route` — update config with diff preview
5. `import-openapi` — import routes from OpenAPI spec
6. `get-traffic-stats` — RPS, latency, error rate per route/globally
7. `get-request-logs` — search logs with filters
8. `list-consumers` — consumers with usage summary
9. `manage-keys` — create, rotate, revoke API keys
10. `search` — ontology-powered search across all entities
11. `impact-analysis` — "what breaks if I change X?"
12. `troubleshoot` — guided debugging ("why is X slow?")
13. `get-health` — gateway + component health status
14. `apply-config` — declarative YAML config apply
15. `get-insights` — proactive recommendations

### Phase Breakdown

(Included in Phase 6: NL Interface above)

---

## THREE ECOSYSTEM VIEWS

The same ontology powers every persona's experience. One platform, three views, personalized by role.

### Internal Console (Platform Engineers, SREs, Developers)
- Full ontology explorer with graph visualization
- Real-time traffic dashboard with drill-down
- Anomaly detection with root cause analysis
- Deployment management with canary/blue-green
- Block chain configuration and debugging
- Agent governance dashboard
- Cmd+K and chat for everything

### Client Portal (External Developers, API Consumers)
- API catalog with search, categories, health scores
- Interactive docs (Scalar) with "Try It" sandbox
- Self-service API key management (test + production)
- Usage dashboard (their requests, their errors, their latency)
- Budget/rate limit visibility (how much of my allocation am I using?)
- Webhook management
- Getting started guides per API (AI-generated from spec + traffic patterns)

### Partner Hub (ISVs, Plugin Developers, API Sellers)
- Partner registration and onboarding
- API product listing management
- Plugin marketplace (browse, install, rate, purchase)
- Revenue dashboard (earnings, payouts, analytics)
- Plugin development documentation and SDK
- Certification program tracking
- Co-branded documentation

---

## SUCCESS CRITERIA (Testable)

### Ontology
- [ ] Auto-populates from config changes within 1 second
- [ ] Auto-populates from traffic within 1-minute windows
- [ ] 3-hop graph traversal returns results in < 100ms at 50K nodes
- [ ] Shadow API detection identifies undocumented endpoints within 24 hours of first traffic

### Intelligence
- [ ] "Why is X slow?" returns accurate root cause in < 2 seconds for known topologies
- [ ] Impact analysis correctly identifies all affected consumers for a given deprecation
- [ ] Cost attribution accurate to within 5% of actual measured costs
- [ ] Proactive insights generate at least 3 "didn't know that" findings for test deployment

### AI/Agentic Gateway
- [ ] MCP gateway handles auth, rate limiting, and budget enforcement for agent tool calls
- [ ] Recursive loop detection triggers circuit break within 3 iterations
- [ ] Denial of Wallet prevention enforces hard ceiling with < 1% overshoot
- [ ] Agent audit trail captures full decision chain from human to final tool call
- [ ] A2A mediation enforces per-pair rate limits and trust policies

### Autonomous Operations
- [ ] Low-risk self-healing actions execute without human intervention within 60 seconds
- [ ] High-risk actions present evidence and wait for human approval
- [ ] Config-metric correlation correctly identifies root cause > 80% of the time
- [ ] Golden path creates a fully configured, secure API in < 30 seconds

### Security
- [ ] WASM sandbox prevents plugin access to host memory, filesystem, and unapproved network
- [ ] DLP scanning detects PII in requests/responses with < 50ms overhead
- [ ] Credential vaulting ensures agents never receive raw secrets in logs or responses
- [ ] Audit log hash chain validates integrity (append-only, tamper-evident)

---

## TECHNICAL ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────┐
│  PERSONA INTERFACES                                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ Console  │  │ Portal   │  │ Partner  │  │ Agent    │   │
│  │(Internal)│  │(Client)  │  │ Hub      │  │ Studio   │   │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘   │
│       └──────────────┼──────────────┼──────────────┘        │
│              ┌───────▼───────┐                               │
│              │ NL Interface  │  Cmd+K / Chat / MCP Server   │
│              └───────┬───────┘                               │
└──────────────────────┼──────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────┐
│  INTELLIGENCE LAYER                                          │
│  ┌────────────┐ ┌──────────┐ ┌───────────┐ ┌─────────────┐ │
│  │ Ontology   │ │ Graph    │ │ Autonomous│ │ Semantic    │ │
│  │ Engine     │ │ RAG      │ │ Ops       │ │ Metrics     │ │
│  │ (AGE)      │ │          │ │ Engine    │ │             │ │
│  └────────────┘ └──────────┘ └───────────┘ └─────────────┘ │
└──────────────────────┼──────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────┐
│  SECURITY & GOVERNANCE                                       │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐ │
│  │ WASM     │ │ DLP/PII  │ │ Zero     │ │ Immutable      │ │
│  │ Sandbox  │ │ Scanner  │ │ Trust    │ │ Audit Log      │ │
│  └──────────┘ └──────────┘ └──────────┘ └────────────────┘ │
└──────────────────────┼──────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────┐
│  AI / AGENT MESH                                             │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐ │
│  │ MCP      │ │ A2A      │ │ Agent    │ │ Behavioral     │ │
│  │ Gateway  │ │ Mediator │ │ Identity │ │ Governance     │ │
│  └──────────┘ └──────────┘ └──────────┘ └────────────────┘ │
└──────────────────────┼──────────────────────────────────────┘
                       │
┌──────────────────────┼──────────────────────────────────────┐
│  CONTROL PLANE                                               │
│  ┌──────────────────┐ ┌────────────────┐ ┌────────────────┐ │
│  │ REST/gRPC API    │ │ Config Store   │ │ K8s Operator   │ │
│  │                  │ │ (Postgres)     │ │                │ │
│  └──────────────────┘ └────────────────┘ └────────────────┘ │
└──────────────────────┼──────────────────────────────────────┘
                       │ LISTEN/NOTIFY
┌──────────────────────┼──────────────────────────────────────┐
│  DATA PLANE (Gateway Kernel — v0.1)                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Router │ Block Chain │ Proxy │ SSE │ OTel │ Plugins  │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

---

## WHAT THIS VERSION DOES NOT INCLUDE

These are v0.8.0 scope:

- Full API lifecycle management (design → test → deploy → deprecate)
- API and plugin marketplace with revenue sharing
- Full billing/monetization engine (OpenMeter + Stripe)
- SDK generation pipeline
- Multi-cluster federation
- Terraform provider
- WASM block tier for community plugins
- Full compliance engine (SOC 2 audit, GDPR workflows)
- Edge deployment (WASM at CDN PoPs)

---

*The gateway is the kernel. The ontology is the nervous system. Intelligence flows through every operation. The platform that understands your API ecosystem wins.*
