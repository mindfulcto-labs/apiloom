# FlexGateway: Product Requirements Document

**Version 1.0 | March 20, 2026**
**Target Release: 90-Day MVP — June 18, 2026**

---

## 1. OVERVIEW

**Product:** FlexGateway
**Tagline:** The Operating System for APIs and AI Agents
**Category:** API Intelligence Platform

FlexGateway is an open-source, Apache 2.0-licensed API intelligence platform built in Go and targeting CNCF governance. At its core is a high-performance API gateway built on the Lura framework with a Postgres-backed configuration store. What separates it from the 100 existing gateways: a knowledge graph (ontology) that auto-builds from traffic and configuration, mapping every API, service, consumer, team, agent, policy, and dependency into a queryable intelligence layer. On top of that graph: AI-native capabilities (LLM proxy, multi-model routing, token budgets, SSE streaming) shipped from day one, not bolted on as Phase 3. Around the platform: a composable block architecture where every component beyond the routing kernel is a hot-swappable plugin implementing a defined interface contract.

### What This Is NOT

- **Not another API gateway.** The gateway is the kernel, not the product. The ontology and ecosystem are the product.
- **Not a service mesh.** FlexGateway handles north-south (API gateway) traffic. East-west traffic is handled by Istio, Linkerd, or Cilium. FlexGateway integrates with service meshes; it does not replace them.
- **Not a CDN.** FlexGateway does not cache static content at the edge. It proxies API traffic and AI model requests.
- **Not a billing engine.** FlexGateway integrates with OpenMeter and Stripe for metering and billing. It does not build billing from scratch.
- **Not a DLP engine.** FlexGateway integrates with Presidio and Google Cloud DLP via plugins. PII detection is delegated to specialists.

### Target Release

**90-Day MVP: June 18, 2026.** Solo founder build. Weeks 1-12.

### Success Criteria for MVP

| Metric | Target |
|--------|--------|
| Sustained throughput | 10,000 RPS, p99 < 50ms |
| Time to first proxied request | < 15 minutes from `helm install` |
| LLM providers supported | 3+ (OpenAI, Anthropic, Google) |
| Plugin SDK usability | Stranger builds a plugin in < 30 minutes without help |
| Early adopters | 5-10 giving active feedback |
| GitHub stars | 100+ |
| Documentation | Comprehensive docs site live |

---

## 2. PROBLEM STATEMENT

### The Market Has 100 Gateways and Zero Intelligence Platforms

Every API management solution today — Kong, Apigee, APISIX, Tyk, KrakenD, MuleSoft, AWS API Gateway — is built on the same model: a request-response pipeline with plugins. They route traffic. They apply policies. They log requests. They are plumbing.

None of them understand the API ecosystem they manage.

**Problem 1: Fragmentation.** A typical enterprise stitches together 6+ tools for API management — design (Stoplight), test (Postman), gateway (Kong), portal (ReadMe), monetization (Stripe + custom), SDK generation (Speakeasy). Six vendors, six contracts, six data models that don't share a unified view. 31% of organizations run multiple API gateways because no single one covers all needs.

**Problem 2: No Intelligence.** Ask any gateway "which consumers will be affected if I deprecate the /payments/v2 endpoint?" — it cannot answer. The data exists across separate tables with no connected model. Ask "why is the checkout service slow?" and you get a latency chart, not the answer that the downstream AI classification API hit its token budget, causing cascading retries that saturated the connection pool. That query requires a knowledge graph, not a database with foreign keys.

**Problem 3: AI Gap.** AI agents create traffic patterns — recursive tool calls, long-running streaming connections, variable-cost token requests — that break assumptions in gateways built for HTTP request-response. Kong's AI Gateway runs on a 10-year-old Lua/NGINX architecture. Azure wraps AI in XML policies. A real-world incident saw AI APIs exposed via MCP spiral to $1.6M over a single weekend. Traditional gateways lack the primitives: no token-level budgets, no agent behavioral governance, no cost circuit breakers.

### What Users Actually Say

> "Kong charges differently per geography. We found out after the bill came." — Reddit, r/devops

> "We paywalled OIDC behind Enterprise. Then RBAC. Then analytics. Then Vitals got deprecated entirely." — Kong GitHub Issues

> "Azure APIM takes 30-40 minutes to provision. I'm not joking." — Hacker News

> "We run Kong for external APIs and NGINX Ingress for internal and Envoy for gRPC and honestly I just want one thing that works." — r/kubernetes

---

## 3. TARGET USERS (Phase 1 Only)

### Primary: Kubernetes Platform Engineer at Mid-Market Company

**Profile:** Works at a Series B-D company with 50-500 engineers. Manages API routing with NGINX Ingress, custom middleware, and tribal knowledge. About to adopt a "real" API gateway. Evaluating Kong vs APISIX vs building their own.

**Job to be done:** Centrally manage authentication, rate limiting, and routing for 20-50+ microservices. Boss is asking about AI governance.

**Pain point:** Kong Enterprise costs $50K+/year for features that should be free (OIDC, RBAC, analytics). APISIX requires etcd. KrakenD has no management UI. Building a custom solution means maintaining it forever.

**How FlexGateway helps:** Single Go binary with Postgres. Auth, rate limiting, and mTLS in the free core permanently. Deploys via Helm in under 15 minutes. AI governance built in from day one. CNCF-governed — no license rug-pull risk.

**Activation metric:** First API traffic proxied through FlexGateway with at least one policy applied. Target: under 15 minutes from `helm install`.

### Secondary: AI/ML Team Lead Needing LLM Cost Controls

**Profile:** Manages a team of 3-10 AI/ML engineers consuming 5-15 LLM models across providers. Currently each engineer has their own API keys. No centralized cost visibility or budget enforcement.

**Job to be done:** Centralize LLM access, enforce per-team token budgets, get visibility into which models cost what, set up automatic failover when a provider goes down.

**Pain point:** Monthly AI API bills are unpredictable and growing. No way to see which team member or application is spending what. A runaway process can blow the budget overnight.

**How FlexGateway helps:** Single proxy endpoint for all LLM providers. Per-key and per-team token budgets with hard enforcement. Real-time cost dashboard. Automatic model failover chains. SSE streaming support that actually works.

### Tertiary: Kong/APISIX Users Frustrated with Current Solutions

**Profile:** Already running Kong OSS or APISIX in production. Hitting limitations — Kong's paywall on enterprise features, APISIX's etcd dependency, Lua plugin ecosystem friction.

**Job to be done:** Migrate to a gateway that gives them what they need without enterprise licensing fees or operational complexity.

**Pain point:** Kong removed Vitals, paywalled the GUI, and requires Lua for plugins. APISIX's community activity is declining. Both use architectures from 2015-2017.

**How FlexGateway helps:** Kong declarative config importer for migration. Go-native plugin SDK (no more Lua). Everything Kong charges for in Enterprise is free in FlexGateway core. Modern Go architecture designed for 2026 workloads including AI.

---

## 4. PRODUCT PRINCIPLES

Ten non-negotiable design constraints. Every decision is tested against them.

| # | Principle | Concrete Example |
|---|-----------|-----------------|
| 1 | **Cloud-native, Kubernetes-native.** Gateway API CRDs, Helm charts, operators. But not K8s-only — Docker Compose works from day one. | The MVP ships with both a Helm chart and a `docker-compose.yml`. A user without K8s can run `docker compose up` and have a working gateway in 2 minutes. |
| 2 | **No vendor lock-in — anywhere.** Any cloud, any database, any identity provider, any observability stack. | Auth is a swappable block. Default is JWT validation; swap to Keycloak, Ory, or Auth0 via config change. No code required. |
| 3 | **Everything is a composable block.** Every component beyond the routing kernel implements a defined interface. Blocks are hot-swappable via configuration. | Rate limiting ships with a Postgres-backed implementation. To switch to Redis-backed rate limiting, change one line in the config. The `RateLimiterBlock` interface is the only constant. |
| 4 | **Microkernel architecture.** The core handles HTTP routing, middleware chain execution, config loading, plugin lifecycle. Everything else is a plugin. | The JWT auth middleware is a plugin, not a core feature. It can be disabled, replaced, or extended without touching the gateway binary. |
| 5 | **Ontology graph is the single source of truth.** Every API, service, consumer, team, policy, route, agent, and model is a node. Every relationship is an edge. | When a platform engineer creates an API via the dashboard, a node appears in the ontology. When a consumer subscribes, an edge forms. Impact analysis ("who breaks if I change this?") is a graph traversal, not a manual investigation. |
| 6 | **AI-native from day one.** The MVP ships with LLM proxy, multi-model routing, token budgets, and SSE streaming. AI is not Phase 3. | The 90-day MVP includes a unified OpenAI-compatible endpoint that routes to OpenAI, Anthropic, and Google with per-key token budget enforcement and real-time cost tracking. |
| 7 | **Production-grade reliability.** Self-healing, graceful degradation, horizontal scaling. Honest about capabilities. | Day-one target: 10K RPS sustained, p99 under 50ms. Published benchmarks with reproducible test harness. No "Netflix-scale" claims until benchmarks prove it. |
| 8 | **Apache 2.0, CNCF-governed.** No license rug-pulls. No feature gating of security fundamentals. | GOVERNANCE.md published on day one. Public commitment: auth, rate limiting, and mTLS remain in the free core permanently. This boundary is defined publicly and will not change. |
| 9 | **Go stack.** Gateway, control plane, CLI, plugin SDK, operator — all Go. One language, one toolchain, one contributor experience. | A contributor who knows Go can work on any part of the system. No Lua, no Python, no Java in the core. Dashboard is the sole exception (Next.js). |
| 10 | **Privacy-first, security by default.** Auth and rate limiting in the free core. Config payloads cryptographically signed. | Every config update pushed from control plane to data plane is signed with the control plane's private key. Data plane nodes verify signatures before applying config. Tampering is detected and rejected. |

---

## 5. ARCHITECTURE OVERVIEW

### High-Level Architecture

```
                     ┌──────────────────────────────────────────┐
                     │            CONTROL PLANE                  │
                     │                                           │
  Dashboard ────────>│  ┌──────────┐   ┌───────────────────┐    │
  (Next.js)          │  │ REST API │   │ K8s Operator      │    │
                     │  │ (Go)     │   │ (CRD watcher)     │    │
  CLI (flexctl) ────>│  └────┬─────┘   └────────┬──────────┘    │
                     │       └────────┬──────────┘               │
                     │           ┌────▼─────┐                    │
                     │           │ Postgres  │                    │
                     │           │ + AGE*    │ ← Ontology (Ph 2) │
                     │           │ + pgvec*  │ ← Semantic Cache   │
                     │           │ + Timesc* │ ← Analytics        │
                     │           └────┬─────┘                    │
                     └────────────────┼─────────────────────────┘
                              LISTEN/ │ NOTIFY
                     ┌────────────────┼─────────────────────────┐
                     │           DATA PLANE                       │
                     │   ┌────────────▼────────────────────┐     │
                     │   │     Lura-based Gateway Core      │     │
                     │   │                                  │     │
                     │   │  ┌────────┐  ┌───────┐  ┌─────┐ │     │
                     │   │  │ Router │─>│ Block │─>│Proxy│ │     │
                     │   │  │        │  │ Chain │  │     │ │     │
                     │   │  └────────┘  └───────┘  └─────┘ │     │
                     │   │                                  │     │
                     │   │  Blocks: Auth │ RateLimit │ AI   │     │
                     │   │  Proxy │ CORS │ Transform │ ...  │     │
                     │   └─────────────────────────────────┘     │
                     │                                           │
                     │   ┌─────────────────────────────────┐     │
                     │   │     OpenTelemetry Exporter       │     │
                     │   │  → Prometheus │ Grafana │ Loki   │     │
                     │   └─────────────────────────────────┘     │
                     └───────────────────────────────────────────┘

     * AGE, pgvector, TimescaleDB are Postgres extensions added progressively.
       MVP uses plain Postgres. Extensions added as features require them.
```

### Core Components and Responsibilities

| Component | Responsibility | Technology |
|-----------|---------------|------------|
| **Gateway Core (Data Plane)** | HTTP routing, middleware chain execution, backend proxying, SSE streaming | Go, Lura framework |
| **Control Plane API** | CRUD for APIs, routes, consumers, plugins. Config validation and distribution. | Go, REST + gRPC |
| **Config Store** | Stores all gateway configuration. Pushes changes via LISTEN/NOTIFY. | PostgreSQL |
| **K8s Operator** | Watches Gateway API CRDs, syncs to Postgres. | Go, Kubebuilder |
| **CLI (flexctl)** | Command-line management of APIs, routes, consumers, plugins. | Go, Cobra |
| **Dashboard** | Web UI for API management, traffic stats, consumer management. | Next.js, Tailwind, shadcn/ui |
| **AI Proxy** | LLM proxying, multi-provider routing, token counting, budget enforcement. | Go (data plane block) |
| **Observability** | OTel spans/metrics on every request. Prometheus endpoint. Grafana dashboards. | OpenTelemetry, Prometheus, Grafana |

### Plugin System: Three Tiers (Phased)

| Tier | Language | Performance | Coupling | Ships In |
|------|----------|-------------|----------|----------|
| **Native Go** | Go (compiled into binary) | Microseconds overhead | Requires Go version parity | Phase 1 (core blocks) |
| **External gRPC** | Any (Go, Python, Rust, JS) | ~1-5ms overhead | Zero version coupling | Phase 1 (community blocks) |
| **WASM** (wazero) | Any (compiled to WASM) | 2-10x native | Zero version coupling | Phase 2 |

### Ontology Graph Overview (Phase 2, Designed for in Phase 1)

The ontology is a knowledge graph that auto-populates from gateway traffic and configuration.

**What it stores:**
- **Nodes:** APIs, services, endpoints, routes, consumers, teams, organizations, AI models, agents, policies, plugins, gateways, certificates
- **Edges:** owns, subscribes_to, applies_to, routes_to, depends_on, consumes, authorizes, budgets, secures

**How it auto-populates:**
- User creates an API via dashboard/CLI/CRD --> node created
- Consumer authenticates --> consumer node created, subscription edge formed
- Traffic flows --> dependency edges materialized between services
- Policies applied --> policy edges linked to target endpoints/APIs

**Phase 1 preparation:** The relational schema uses a `relationships` table from day one (`source_type`, `source_id`, `relationship_type`, `target_type`, `target_id`). Every entity gets a UUID and `metadata` JSONB column. This ensures smooth migration to Apache AGE graph queries in Phase 2 without rewriting the data model.

### Data Plane vs Control Plane Separation

The data plane processes every API request at wire speed. It never queries the database on the hot path — configuration is loaded at startup and pushed via LISTEN/NOTIFY.

The control plane manages configuration, policy, lifecycle, and (eventually) the ontology graph. It never processes live API traffic.

**Config propagation:**
```
CRD change  → K8s Operator → Postgres → NOTIFY → Data Plane nodes
Dashboard   → REST API     → Postgres → NOTIFY → Data Plane nodes
CLI         → REST API     → Postgres → NOTIFY → Data Plane nodes
```

### K8s Integration Model

- **CRDs:** Gateway API standard (`GatewayClass`, `Gateway`, `HTTPRoute`). FlexGateway-specific CRDs for AI routing, token budgets, and plugin configuration.
- **Operator:** Built with Kubebuilder/controller-runtime. Watches CRDs, writes to Postgres, triggers NOTIFY.
- **Helm Chart:** Single `helm install flexgateway` deploys data plane + control plane + Postgres (or external Postgres connection).
- **Non-K8s:** Docker Compose with identical functionality for users without Kubernetes.

---

## 6. PHASED REQUIREMENTS

### PHASE 1: MVP (Weeks 1-12, Solo Founder)

---

#### Epic 1: Gateway Core (Weeks 1-2)

**FR-1.1: HTTP Reverse Proxy with Configurable Routing**

*As a platform engineer, I want to define API routes that proxy traffic to upstream services, so that I can centralize traffic management.*

Acceptance Criteria:
- Path-based routing with wildcard support (`/api/v1/*`)
- Header-based routing (`Host`, custom headers)
- Method-based routing (GET, POST, etc.)
- Upstream load balancing (round-robin, weighted)
- Request/response header manipulation (add, remove, rewrite)
- HTTP/1.1 and HTTP/2 support
- WebSocket upgrade support

Priority: **P0** | Effort: **L** (1-2 weeks, foundational)

---

**FR-1.2: Postgres-Backed Configuration Store**

*As a platform engineer, I want gateway configuration stored in Postgres, so that I have a single dependency instead of etcd + Redis + Cassandra.*

Acceptance Criteria:
- All configuration (routes, services, consumers, plugins) persisted in Postgres
- Schema migrations handled automatically on startup
- Configuration validated before persistence (reject invalid configs)
- Connection pooling via PgBouncer or built-in pool
- Works with managed Postgres (RDS, Cloud SQL, Supabase)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-1.3: Hot-Reload Configuration Without Restart**

*As a platform engineer, I want configuration changes to take effect immediately without restarting the gateway, so that I can make changes without downtime.*

Acceptance Criteria:
- Postgres LISTEN/NOTIFY triggers config reload on data plane nodes
- Config reload completes in < 1 second
- Zero dropped requests during reload
- Graceful handling of invalid config (reject and continue with previous)
- Reload events logged with before/after diff

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-1.4: Health Checks**

*As an SRE, I want health check endpoints so that Kubernetes can manage gateway lifecycle and I can monitor deep health.*

Acceptance Criteria:
- `/healthz` — liveness probe (process is running)
- `/readyz` — readiness probe (config loaded, Postgres connected, ready for traffic)
- `/healthz/deep` — deep health (Postgres latency, upstream reachability, memory/goroutine counts)
- All endpoints return structured JSON with component-level status
- Configurable timeout for deep health checks

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-1.5: Helm Chart for K8s Deployment**

*As a platform engineer, I want to deploy FlexGateway to Kubernetes with a single Helm command, so that I can get started in minutes.*

Acceptance Criteria:
- `helm install flexgateway flexgateway/flexgateway` deploys a working gateway
- Configurable values: replicas, resource limits, Postgres connection, TLS, ingress
- Includes: data plane Deployment, control plane Deployment, Postgres StatefulSet (optional, can use external), Service, ServiceAccount, RBAC
- Docker Compose alternative for non-K8s users
- First proxied request achievable in < 15 minutes

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-1.6: Gateway API CRD Support (HTTPRoute)**

*As a platform engineer, I want to configure FlexGateway using standard Kubernetes Gateway API CRDs, so that I'm not locked into proprietary configuration.*

Acceptance Criteria:
- `GatewayClass` resource for FlexGateway
- `Gateway` resource with listener configuration
- `HTTPRoute` resource with path, header, and method matching
- CRD changes propagate to Postgres within 5 seconds
- Operator status reporting on CRD resources (accepted/rejected with reason)

Priority: **P1** | Effort: **L** (1-2 weeks)

---

**FR-1.7: CLI Tool (flexctl)**

*As a platform engineer, I want a CLI to manage FlexGateway resources, so that I can script and automate gateway operations.*

Acceptance Criteria:
- `flexctl api list|create|get|delete|update`
- `flexctl route list|create|get|delete|update`
- `flexctl consumer list|create|get|delete|update`
- `flexctl plugin list|enable|disable|configure`
- `flexctl status` — show gateway health and stats
- `flexctl config export|import` — declarative config management
- Output formats: table (default), JSON, YAML
- Connects to control plane API (configurable endpoint)
- Tab completion for bash/zsh

Priority: **P1** | Effort: **M** (3-5 days)

---

#### Epic 2: Authentication & Security (Weeks 3-4)

**FR-2.1: JWT Validation Middleware**

*As a platform engineer, I want to validate JWT tokens on API requests, so that only authenticated users can access protected endpoints.*

Acceptance Criteria:
- Validates JWT signature (RS256, ES256, HS256)
- Validates standard claims (exp, iss, aud, nbf)
- Configurable JWKS endpoint for key rotation
- Extracts claims into request headers for upstream consumption
- Returns 401 with structured error on invalid/expired tokens
- Configurable per-route (some routes public, some require JWT)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-2.2: API Key Authentication**

*As a platform engineer, I want to authenticate consumers via API keys, so that I can identify and track who is calling my APIs.*

Acceptance Criteria:
- API keys passed via header (`X-API-Key`) or query parameter (`?api_key=`)
- Keys stored as bcrypt hashes in Postgres (never plaintext)
- Key lookup cached in-memory with configurable TTL
- Consumer identity attached to request context after validation
- Returns 401 on invalid key, 403 on disabled key

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-2.3: API Key Lifecycle Management**

*As a platform engineer, I want to create, rotate, and revoke API keys, so that I can manage consumer access over time.*

Acceptance Criteria:
- Create key: generates cryptographically random key, returns full key once (stored as hash)
- Rotate key: creates new key, marks old key as deprecated with configurable grace period
- Revoke key: immediately invalidates key, returns 401 on subsequent use
- Key metadata: consumer_id, created_at, last_used_at, expires_at, rate_limit_override
- Available via REST API and CLI

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-2.4: mTLS Support**

*As a security engineer, I want mutual TLS between the gateway and upstream services, so that service-to-service communication is encrypted and authenticated.*

Acceptance Criteria:
- Gateway presents client certificate to upstream services
- Gateway validates upstream server certificates
- Configurable CA bundle per upstream service
- TLS version and cipher suite configuration
- Integration with cert-manager for automatic certificate rotation

Priority: **P1** | Effort: **M** (3-5 days)

---

**FR-2.5: CORS Configuration**

*As a frontend developer, I want CORS headers configured on my APIs, so that browser-based applications can call them.*

Acceptance Criteria:
- Configurable per-route: allowed origins, methods, headers, credentials, max-age
- Wildcard origin support with explicit opt-in
- Preflight (OPTIONS) request handling
- Defaults to restrictive (no CORS) if not configured

Priority: **P1** | Effort: **XS** (hours)

---

**FR-2.6: Request Size Limits**

*As a platform engineer, I want to limit request body sizes, so that the gateway is protected from oversized payloads.*

Acceptance Criteria:
- Global default request size limit (configurable, default 10MB)
- Per-route override (e.g., file upload routes allow larger bodies)
- Returns 413 Payload Too Large with descriptive error
- Header-based early rejection (Content-Length check before body read)

Priority: **P1** | Effort: **XS** (hours)

---

#### Epic 3: Rate Limiting & Traffic Management (Weeks 3-4)

**FR-3.1: Local Rate Limiting (Token Bucket)**

*As a platform engineer, I want to rate limit requests per consumer using a token bucket algorithm, so that no single consumer can overwhelm my APIs.*

Acceptance Criteria:
- Token bucket algorithm with configurable rate and burst size
- Per-consumer rate limits (identified by API key, JWT claim, or IP)
- Per-route rate limits
- Returns 429 Too Many Requests with `Retry-After` header
- Rate limit headers in responses: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`
- In-memory state (fast, per-gateway-node)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-3.2: Distributed Rate Limiting (Postgres-Backed Sliding Window)**

*As a platform engineer, I want rate limits enforced consistently across all gateway nodes, so that consumers cannot bypass limits by hitting different nodes.*

Acceptance Criteria:
- Sliding window counter stored in Postgres (UNLOGGED tables for performance)
- Consistent rate limiting across all data plane nodes
- Within 5-10% accuracy (approximate is acceptable for performance)
- Local caching with periodic Postgres sync (configurable sync interval)
- Handles 12,000+ rate limit checks/second per Postgres instance
- Graceful degradation: falls back to local rate limiting if Postgres is unreachable

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-3.3: Per-Consumer Rate Limits**

*As a platform engineer, I want different rate limits for different consumers, so that paying customers get higher limits than free-tier users.*

Acceptance Criteria:
- Rate limit overrides per API key / consumer
- Rate limit tiers configurable via consumer metadata (e.g., `plan: free|growth|enterprise`)
- Tier-based defaults with per-consumer overrides
- Configurable via REST API, CLI, and CRDs

Priority: **P1** | Effort: **S** (1-2 days)

---

**FR-3.4: Circuit Breaker**

*As a platform engineer, I want the gateway to stop sending traffic to unhealthy upstream services, so that cascading failures are prevented.*

Acceptance Criteria:
- Configurable error threshold (e.g., 50% errors in 10-second window)
- Three states: closed (normal), open (blocking), half-open (testing)
- Configurable open duration before transitioning to half-open
- Returns 503 Service Unavailable when circuit is open
- Per-upstream-service circuit breaker state
- Circuit breaker state observable via health endpoint and metrics

Priority: **P1** | Effort: **S** (1-2 days)

---

**FR-3.5: Retry with Exponential Backoff**

*As a platform engineer, I want the gateway to retry failed upstream requests, so that transient errors don't become user-facing failures.*

Acceptance Criteria:
- Configurable max retries (default: 3)
- Exponential backoff with jitter
- Configurable retryable status codes (default: 502, 503, 504)
- Retry budget: max percentage of requests that can be retries (prevents retry storms)
- Non-idempotent methods (POST, PATCH) not retried by default (configurable)

Priority: **P1** | Effort: **S** (1-2 days)

---

**FR-3.6: Request Timeout Configuration**

*As a platform engineer, I want to configure request timeouts per route, so that slow upstream services don't block the gateway.*

Acceptance Criteria:
- Global default timeout (configurable, default 30 seconds)
- Per-route timeout override
- Separate timeouts: connection timeout, read timeout, write timeout
- AI/LLM routes support longer timeouts (default 120 seconds for streaming)
- Returns 504 Gateway Timeout when exceeded

Priority: **P0** | Effort: **XS** (hours)

---

#### Epic 4: AI Gateway (Weeks 5-6) — THE DIFFERENTIATOR

**FR-4.1: LLM Proxy (OpenAI-Compatible API)**

*As an AI/ML engineer, I want a single API endpoint that accepts OpenAI-format requests and routes them to any LLM provider, so that I can switch providers without changing application code.*

Acceptance Criteria:
- Exposes `/v1/chat/completions` endpoint compatible with OpenAI SDK
- Accepts standard OpenAI request format (model, messages, temperature, etc.)
- Returns standard OpenAI response format
- Provider-specific adapters translate request/response formats
- Supports function/tool calling pass-through
- Error responses include provider name and original error

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-4.2: Multi-Provider Support**

*As an AI/ML engineer, I want to route requests to multiple LLM providers through a single gateway, so that I'm not locked into one provider.*

Acceptance Criteria:
- Supported providers at MVP: OpenAI, Anthropic, Google (Gemini)
- Provider configuration: API key, base URL, model mappings
- Provider-specific request/response format translation
- Provider health tracking (latency, error rate, availability)
- Extensible: adding a new provider requires implementing a Go interface, not modifying core

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-4.3: Model Routing**

*As an AI/ML engineer, I want to route LLM requests based on configurable strategies, so that I can optimize for cost, latency, or reliability.*

Acceptance Criteria:
- Round-robin: distribute across configured models equally
- Cost-optimized: route to cheapest model that meets capability requirements
- Latency-optimized: route to lowest-latency provider based on recent metrics
- Capability-based: route based on model tags (e.g., `coding`, `creative`, `fast`)
- Weighted: distribute by configurable weight per model
- Routing strategy configurable per route/consumer

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-4.4: Model Fallback Chains**

*As an AI/ML engineer, I want automatic failover to backup models when my primary model fails, so that my application stays available during provider outages.*

Acceptance Criteria:
- Configurable ordered fallback list per route (e.g., GPT-4 -> Claude -> Gemini)
- Automatic failover on: timeout, 5xx errors, rate limit (429)
- Circuit breaker per provider prevents repeated calls to failing providers
- Fallback model name included in response headers (`X-FlexGateway-Model-Used`)
- Configurable: fail-fast (return error) vs fail-over (try next)

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-4.5: SSE Streaming for LLM Responses**

*As an AI/ML engineer, I want LLM streaming responses proxied correctly, so that my application receives tokens as they're generated.*

Acceptance Criteria:
- Proxies `text/event-stream` responses without buffering
- Streams `data:` events line-by-line as received from upstream
- Handles SSE keep-alive and reconnection
- Token counting works on streamed responses (accumulates from chunks)
- Streaming and non-streaming requests through same endpoint
- No added latency to time-to-first-token

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-4.6: Token Counting**

*As an AI/ML engineer, I want accurate token counts on every LLM request, so that I can track usage and enforce budgets.*

Acceptance Criteria:
- Pre-request token estimation (character-count ratio with provider-specific multipliers)
- Post-response reconciliation with actual token counts from provider response
- Token counts recorded: prompt_tokens, completion_tokens, total_tokens
- Token counts available in response headers: `X-FlexGateway-Tokens-Used`
- Token counts emitted as OpenTelemetry metrics
- Handles streamed responses (accumulates token counts from chunks)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-4.7: Per-Key/Per-Team Token Budget Enforcement**

*As an AI/ML team lead, I want to set token budgets per API key and per team, so that no individual or team can blow the AI budget.*

Acceptance Criteria:
- Budget configuration: max tokens per period (hour/day/month) per key or team
- Budget configuration: max cost (USD) per period per key or team
- Hard enforcement: returns 429 with budget info when exceeded
- Soft enforcement option: allow request but emit alert
- Budget status available via API and dashboard
- Budget resets at configurable period boundaries
- Optimistic pre-request check, post-response reconciliation

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-4.8: Token Cost Tracking and Attribution**

*As an AI/ML team lead, I want to see which teams and applications are spending how much on AI, so that I can optimize costs and allocate budget.*

Acceptance Criteria:
- Cost computed per request: (input_tokens x input_price) + (output_tokens x output_price)
- Model pricing table maintained in Postgres (admin-configurable)
- Cost attributed to: consumer, team, model, route
- Cost aggregated in TimescaleDB continuous aggregates
- Cost queryable via REST API (by team, by model, by time period)
- Cost visible in dashboard

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-4.9: Prompt/Response Logging**

*As an AI/ML engineer, I want to optionally log prompts and responses, so that I can debug issues and audit AI usage.*

Acceptance Criteria:
- Configurable per-route: off (default), metadata-only, full logging
- Metadata-only: timestamps, token counts, model, latency, consumer — no content
- Full logging: includes prompt and response content
- PII redaction option: configurable regex patterns applied before storage
- Logs stored in Postgres with configurable retention period
- Queryable via REST API with filtering

Priority: **P1** | Effort: **M** (3-5 days)

---

**FR-4.10: Simple Semantic Cache**

*As an AI/ML engineer, I want repeated identical or similar prompts served from cache, so that I reduce costs and latency.*

Acceptance Criteria:
- Layer 1 — Exact match: SHA-256 hash of normalized prompt + model + parameters
- Layer 2 — Semantic match: pgvector embedding similarity above configurable threshold (default 0.85)
- Cache TTL configurable per route (default 1 hour)
- Cache hit returns response with `X-FlexGateway-Cache: HIT` header
- Cache bypass via request header (`X-FlexGateway-No-Cache: true`)
- Cache statistics available via metrics endpoint

Priority: **P2** | Effort: **L** (1-2 weeks)

---

#### Epic 5: Observability (Weeks 7-8)

**FR-5.1: OpenTelemetry Spans on Every Request**

*As an SRE, I want distributed tracing on every request through the gateway, so that I can trace requests end-to-end.*

Acceptance Criteria:
- Span created for every proxied request
- Span attributes: route, upstream service, status code, latency, consumer ID
- Trace context propagation (W3C Trace Context headers)
- Configurable OTLP exporter (gRPC or HTTP)
- Child spans for: auth validation, rate limit check, upstream call, response transform
- Sampling configuration (default: always-on for < 10K RPS)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-5.2: Prometheus Metrics Endpoint**

*As an SRE, I want a Prometheus-compatible metrics endpoint, so that I can scrape gateway metrics into my existing monitoring stack.*

Acceptance Criteria:
- `/metrics` endpoint in Prometheus exposition format
- Metrics include: request count, latency histogram (p50/p95/p99), error rate, active connections, upstream latency
- Labeled by: route, method, status code, consumer
- Go runtime metrics (goroutines, memory, GC)
- Gateway-specific: config reload count, plugin execution time

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-5.3: Structured JSON Logging**

*As an SRE, I want structured JSON logs from the gateway, so that I can parse and search them in my log aggregation system.*

Acceptance Criteria:
- All logs in structured JSON format
- Log levels: debug, info, warn, error
- Request logs include: timestamp, trace_id, method, path, status, latency_ms, consumer_id, upstream
- Configurable log level (default: info)
- Configurable output (stdout, file)
- No sensitive data in logs by default (API keys, tokens redacted)

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-5.4: Pre-Built Grafana Dashboard Templates**

*As an SRE, I want ready-to-use Grafana dashboards, so that I can visualize gateway metrics without building dashboards from scratch.*

Acceptance Criteria:
- Dashboard 1: Gateway Overview (RPS, latency, error rate, top routes, top consumers)
- Dashboard 2: AI Gateway (tokens/sec, cost/request, model latency, budget utilization)
- Dashboard 3: Upstream Health (per-service latency, error rate, circuit breaker state)
- Dashboards importable via Grafana dashboard JSON
- Bundled in Helm chart as ConfigMaps
- Documented data source setup

Priority: **P1** | Effort: **M** (3-5 days)

---

**FR-5.5: Request/Response Logging (Configurable Verbosity)**

*As a platform engineer, I want to configure how much request/response detail is logged, so that I can balance debugging needs with storage costs.*

Acceptance Criteria:
- Verbosity levels: none, headers-only, headers+body (truncated), full
- Configurable per-route
- Body truncation configurable (default: 4KB)
- Sensitive headers auto-redacted (Authorization, Cookie, X-API-Key)
- Logs queryable via REST API with filtering by route, consumer, time range

Priority: **P2** | Effort: **S** (1-2 days)

---

**FR-5.6: AI-Specific Metrics**

*As an AI/ML team lead, I want dedicated metrics for AI workloads, so that I can monitor LLM performance and costs.*

Acceptance Criteria:
- Metrics: tokens_per_second, cost_per_request, model_latency_histogram, budget_utilization_percentage
- Metrics: cache_hit_rate, fallback_trigger_count, provider_error_rate
- Labeled by: model, provider, consumer, team
- Emitted as both Prometheus metrics and OTel metrics
- Included in the AI Gateway Grafana dashboard template

Priority: **P0** | Effort: **S** (1-2 days)

---

#### Epic 6: Control Plane & Dashboard (Weeks 7-8)

**FR-6.1: REST API for Managing APIs, Routes, Consumers, Plugins**

*As a platform engineer, I want a REST API to manage all gateway resources programmatically, so that I can automate gateway configuration.*

Acceptance Criteria:
- Full CRUD on: APIs, routes, services, consumers, plugins, rate limit configs, AI models
- OpenAPI 3.0 specification published
- Input validation with descriptive error messages
- Pagination on list endpoints (cursor-based)
- Filtering and sorting on list endpoints
- Authentication via API key or JWT
- API versioned (`/api/v1/...`)

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-6.2: Basic Web Dashboard**

*As a platform engineer, I want a web dashboard to view and manage gateway resources, so that I don't need the CLI for routine operations.*

Acceptance Criteria:
- API list view with search and filtering
- API detail view with routes, policies, and real-time traffic stats
- Consumer list and detail views
- Real-time traffic dashboard (RPS, latency, error rate)
- AI cost tracking dashboard (by team, by model, over time)
- Plugin enable/disable/configure
- Responsive design (usable on laptop screens)

Priority: **P1** | Effort: **L** (1-2 weeks)

---

**FR-6.3: Consumer Self-Service API Key Management**

*As an API consumer, I want to manage my own API keys, so that I can rotate keys and view my usage without contacting the platform team.*

Acceptance Criteria:
- Consumer login (via provided credentials or API key)
- View active API keys (masked, showing only last 4 characters)
- Generate new API key
- Revoke existing API key
- View personal usage statistics (requests, token usage, cost)

Priority: **P2** | Effort: **M** (3-5 days)

---

**FR-6.4: Configuration Import from Kong Declarative Config**

*As a platform engineer migrating from Kong, I want to import my existing Kong configuration, so that I can switch to FlexGateway without manually recreating everything.*

Acceptance Criteria:
- Parses Kong declarative YAML config format
- Imports: services, routes, consumers, key-auth credentials, rate-limiting configs
- Maps Kong plugin configs to FlexGateway equivalents where possible
- Generates import report: what mapped, what skipped, what needs manual review
- Available via CLI: `flexctl import kong --file kong.yml`
- Covers the 80% case — edge cases documented as known limitations

Priority: **P2** | Effort: **M** (3-5 days)

---

#### Epic 7: Plugin System (Weeks 9-10)

**FR-7.1: Plugin SDK for Go (Compile-Time Plugins)**

*As a plugin developer, I want a Go SDK to build high-performance plugins that compile into the gateway binary, so that my plugins run with minimal overhead.*

Acceptance Criteria:
- `BlockInterface` defines the contract: `OnRequest`, `OnResponse`, `Name`, `Version`, `ConfigSchema`
- Plugin receives request context with: headers, body, consumer, route metadata
- Plugin can: modify request, modify response, reject request, forward request
- Plugin configuration via JSON schema with validation
- Plugin has access to Postgres (read-only by default) for custom state
- Example: `type MyPlugin struct { flex.BaseBlock }` with method implementations

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-7.2: External Plugin Interface via gRPC**

*As a plugin developer, I want to build plugins in any language and connect them to FlexGateway via gRPC, so that I'm not limited to Go.*

Acceptance Criteria:
- Protobuf service definition for external plugins
- Gateway calls external plugin process via gRPC for each request in the plugin chain
- Plugin receives: request metadata, headers, body (configurable)
- Plugin returns: modified request/response, or reject with status code
- Plugin registration via config (gRPC address, timeout, health check)
- Latency overhead: < 5ms per external plugin call
- Example plugin implementations in Go and Python

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-7.3: Plugin Lifecycle Management**

*As a platform engineer, I want to register, enable, disable, and configure plugins, so that I can manage gateway behavior without restarts.*

Acceptance Criteria:
- Register plugin: specify name, type (native/gRPC), config, target (global/route/consumer)
- Enable/disable plugin: takes effect on next config reload (< 1 second)
- Configure plugin: update config, validated against plugin's JSON schema
- Plugin ordering: configurable execution order in the middleware chain
- Plugin status visible in dashboard and CLI

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-7.4: Three Example Plugins**

*As a plugin developer, I want reference implementations to learn from, so that I can build my own plugins quickly.*

Acceptance Criteria:
- Example 1: Custom auth plugin (validates a custom token format)
- Example 2: Response transform plugin (adds/modifies response headers and body fields)
- Example 3: Webhook notification plugin (sends POST to configurable URL on request events)
- Each example includes: full source code, tests, README, build instructions
- Each example demonstrates a different plugin capability

Priority: **P1** | Effort: **M** (3-5 days)

---

**FR-7.5: Plugin Documentation and Tutorial**

*As a plugin developer, I want a step-by-step tutorial to build my first plugin, so that I can start contributing to the ecosystem.*

Acceptance Criteria:
- "Build Your First FlexGateway Plugin in 30 Minutes" tutorial
- Covers: scaffold, implement, test, build, register, verify
- Both Go native and gRPC external plugin paths covered
- Plugin API reference documentation (all interfaces, methods, types)
- Plugin best practices guide (performance, error handling, config schema)
- Published on docs site

Priority: **P1** | Effort: **M** (3-5 days)

---

**FR-7.6: Plugin Testing Framework**

*As a plugin developer, I want a testing framework to verify my plugin works correctly, so that I can ship with confidence.*

Acceptance Criteria:
- `flex.TestContext` mock that simulates request/response pipeline
- Assertions for: request modification, response modification, rejection, forwarding
- Integration test helper: spins up a gateway instance with the plugin loaded
- Example tests in all three reference plugins
- `go test` compatible — no special test runner needed

Priority: **P1** | Effort: **M** (3-5 days)

---

#### Epic 8: Documentation & Launch (Weeks 11-12)

**FR-8.1: Comprehensive Docs Site**

*As a new user, I want comprehensive documentation, so that I can understand, deploy, and extend FlexGateway without guessing.*

Acceptance Criteria:
- Architecture overview with diagrams
- Quickstart guide (5-minute hello world)
- Full API reference (REST API, CLI, plugin SDK)
- Configuration reference (all config options documented)
- Plugin development guide
- Deployment guide (K8s + Docker Compose)
- AI Gateway guide (setup, providers, budgets, routing)
- Built with Docusaurus or similar static site generator
- Search functionality

Priority: **P0** | Effort: **L** (1-2 weeks)

---

**FR-8.2: Getting Started Tutorial (5-Minute Hello World)**

*As a first-time user, I want to proxy my first API request through FlexGateway in under 5 minutes, so that I can evaluate the product quickly.*

Acceptance Criteria:
- Copy-paste commands from README/docs
- Steps: install (Helm or Docker Compose) -> create API -> send request -> see response
- Works on: macOS (Docker Desktop), Linux, any K8s cluster
- No prerequisites beyond Docker or kubectl
- Includes verification step ("you should see...")

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-8.3: Benchmark Results**

*As a platform engineer evaluating gateways, I want published benchmark results, so that I can compare FlexGateway's performance to alternatives.*

Acceptance Criteria:
- Target: 10,000 RPS sustained, p99 < 50ms, with auth + rate limiting enabled
- Benchmark harness is open-source and reproducible
- Published results include: RPS, latency (p50/p95/p99), memory usage, CPU usage
- Tested on defined hardware (documented spec)
- Comparison table vs published Kong/KrakenD/APISIX benchmarks (factual, citing sources)

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-8.4: Governance and Community Documents**

*As a potential contributor, I want clear governance and contribution guidelines, so that I know how to participate and that the project is trustworthy.*

Acceptance Criteria:
- `GOVERNANCE.md`: decision-making process, maintainer responsibilities, project direction
- `CONTRIBUTING.md`: how to contribute (code, docs, issues), PR process, coding standards
- `CODE_OF_CONDUCT.md`: Contributor Covenant or equivalent
- Contributor ladder document (contributor -> reviewer -> maintainer)
- Public commitment: security features (auth, rate limiting, mTLS) permanently free in core

Priority: **P0** | Effort: **S** (1-2 days)

---

**FR-8.5: GitHub Repository Setup**

*As a project maintainer, I want a well-organized GitHub repository with CI/CD, issue templates, and discussions enabled, so that the project looks professional and is easy to contribute to.*

Acceptance Criteria:
- Issue templates: bug report, feature request, plugin request
- PR template with checklist
- GitHub Actions CI: lint, test, build, benchmark on every PR
- GitHub Actions CD: container image build and push on tag
- GitHub Discussions enabled (Q&A, ideas, show-and-tell)
- Branch protection on main (require CI pass, require review)
- Release workflow with changelog generation

Priority: **P0** | Effort: **M** (3-5 days)

---

**FR-8.6: Launch Blog Post**

*As a potential user, I want to understand why FlexGateway was built and what makes it different, so that I can decide if it's worth evaluating.*

Acceptance Criteria:
- Title: "Why We Built FlexGateway" (focuses on the gap, not the vision)
- Covers: the problem (fragmentation, no intelligence, AI gap), what we built, why it's free
- Honest about what works and what's coming next
- Includes architecture diagram, benchmark results, quickstart link
- Published on project blog and submitted to Hacker News
- 2,000-2,500 words

Priority: **P1** | Effort: **S** (1-2 days)

---

### PHASE 2: Ontology & Community (Months 4-6, Team of 2-3)

High-level requirements (detailed user stories deferred):

- **Ontology knowledge graph** — Apache AGE integrated into Postgres. Auto-populates from gateway traffic (APIs, services, consumers, routes, dependencies). openCypher queries for relationship traversal.
- **Dashboard search and discovery powered by ontology** — "Show me all APIs that depend on user-service." Search returns results across entity types with relationship context.
- **Impact analysis** — "Which consumers are affected if I deprecate this endpoint?" Graph traversal produces actionable impact report.
- **CNCF sandbox application** — Requires 2+ maintainers, clear differentiation document, active governance.
- **10+ community plugins** — Cultivated through plugin SDK tutorials, contributor outreach, hackathons.
- **Enhanced plugin SDK** — Improved testing framework, plugin scaffolding tool, better documentation.
- **Developer portal (basic)** — API documentation via Scalar, key self-service, usage dashboard.
- **GraphQL and gRPC proxying** — Extend data plane to proxy GraphQL queries and gRPC services.
- **WASM plugin support** — wazero runtime for running WASM plugins with zero Go version coupling.
- **MCP protocol support** — Basic Model Context Protocol support for agent-to-gateway communication.

---

### PHASE 3: Platform (Months 7-12, Team of 3-5)

High-level requirements:

- **FlexGateway Cloud** — Managed control plane SaaS. Free tier (1M requests/mo), Growth ($500/mo), Business ($2,000/mo).
- **Enterprise auth** — OIDC and SAML integration via Keycloak/Ory block. SSO/SCIM for management console.
- **Multi-tenant isolation** — Logical tenant separation with per-tenant configuration, rate limits, and analytics.
- **Advanced governance** — Approval workflows for config changes, full audit trails, API design-time linting.
- **Metering and billing integration** — OpenMeter for usage tracking, Stripe for payment processing. Not built from scratch.
- **Graph RAG for AI-powered management** — Natural language queries over the ontology. "Why is the payment API slow?" traverses dependencies and produces actionable answers. Admin-time only, never on data plane hot path.
- **Agent support** — MCP gateway with agent identity, tool access scoping, and behavioral budgets. Basic A2A protocol support.
- **RBAC for management plane** — OpenFGA integration for fine-grained relationship-based access control.
- **Security audit** — Third-party penetration test and code audit ($25K). Published results.
- **SOC2 Type I process started**.

---

### PHASE 4: Scale (Year 2, Team of 5-15)

High-level requirements:

- **Plugin marketplace** — Browse, install, rate, review. Premium plugins with 20% revenue share.
- **Multi-cluster federation** — Control plane manages multiple data plane clusters across regions.
- **Advanced security** — DLP integration (Presidio block), WAF integration, OWASP API Top 10 coverage, bot detection.
- **GDPR workflows** — Right-to-erasure cascade across all subsystems. Consent management at the API layer. Data residency controls.
- **Enterprise support program** — Premium support ($3K/mo), implementation services, migration services (Kong/Apigee).
- **CNCF incubating application submitted**.
- **SOC2 Type II completed**.
- **Advanced analytics** — Cost attribution with TimescaleDB continuous aggregates. ClickHouse integration for heavy analytical queries.
- **Policy-based data masking** — Per-consumer field-level access control. (This is NOT "data clean rooms" — it is policy-based data masking. True clean rooms with MPC and differential privacy are out of scope.)

---

### PHASE 5: Ecosystem (Year 3, Team of 15-30)

High-level requirements:

- **Full agent mesh governance** — Identity-driven MCP/A2A support. Recursive call detection. Behavioral budgets per agent. Full trace from human request through agent chain to final tool call with cost attribution at every hop.
- **Cryptographic tenant separation** — Per-tenant KMS keys for configuration and data isolation.
- **Vertical editions** — Fintech compliance pack, healthcare (HIPAA) pack — built by partners or community, not core team.
- **Partner program** — Certified partner program ($5-25K/year). SI partner revenue share on enterprise deals. Training and certification.
- **CNCF graduated** — Application submitted. Requires production use at scale, diverse maintainer base, governance maturity.
- **Visual block builder** — Drag-and-drop API pipeline composition for non-technical users.
- **FedRAMP readiness** (if government vertical materializes).
- **Series B preparation** ($25-40M).

---

## 7. NON-FUNCTIONAL REQUIREMENTS

### Performance

| Metric | MVP (Phase 1) | Phase 3 | Phase 4+ |
|--------|--------------|---------|----------|
| Throughput | 10,000 RPS sustained | 50,000 RPS | 100,000+ RPS |
| Latency (p99) | < 50ms | < 30ms | < 20ms |
| Latency overhead added per request | < 5ms | < 3ms | < 2ms |
| AI proxy time-to-first-token overhead | < 10ms | < 5ms | < 3ms |

### Availability

| Metric | MVP | Phase 3 | Phase 4+ |
|--------|-----|---------|----------|
| Gateway uptime | 99.9% | 99.95% | 99.99% |
| Control plane uptime | 99.5% | 99.9% | 99.99% |

### Resource Footprint

| Metric | Target |
|--------|--------|
| Memory per gateway instance | < 100MB (idle), < 500MB (under load) |
| Startup time | < 5 seconds (cold start to ready) |
| Config reload | < 1 second, zero dropped requests |
| Container image size | < 50MB (distroless) |

### Security

| Requirement | Phase |
|-------------|-------|
| TLS termination (HTTPS) | Phase 1 |
| mTLS to upstreams | Phase 1 |
| Config payload signing | Phase 1 |
| API key hashing (bcrypt) | Phase 1 |
| OWASP API Top 10 coverage | Phase 4 |
| Third-party security audit | Phase 3 |
| SOC2 Type II | Phase 4 |

### Compatibility

| Requirement | Version |
|-------------|---------|
| Kubernetes | 1.27+ |
| Go | 1.22+ |
| PostgreSQL | 14+ |
| Docker | 24+ |
| Helm | 3.12+ |

### Supported Protocols

| Protocol | Phase |
|----------|-------|
| HTTP/1.1 | Phase 1 |
| HTTP/2 | Phase 1 |
| WebSocket | Phase 1 |
| SSE (Server-Sent Events) | Phase 1 |
| gRPC | Phase 2 |
| GraphQL | Phase 2 |
| MCP (Model Context Protocol) | Phase 2-3 |
| A2A (Agent-to-Agent) | Phase 3 |

---

## 8. TECHNICAL DECISIONS

### Gateway Core: Lura Framework (Fork and Extend)

**Decision:** Build on the Lura framework (KrakenD's open-source engine, Apache 2.0) rather than building from scratch or wrapping Envoy.

**Rationale:**
- Mature Go proxy with router-proxy-backend pipeline architecture
- Designed to be embedded and extended
- Provides: HTTP routing, load balancing, backend aggregation, response merging, plugin architecture
- Apache 2.0 license — no encumbrance

**Modifications required:**
- Replace file-based config with Postgres-backed config + LISTEN/NOTIFY
- Add SSE/streaming support for LLM proxying
- Extend middleware chain for gRPC external plugins
- Add OpenTelemetry instrumentation
- Implement Gateway API CRD support

**Risk:** Lura may not support all needed features (e.g., SSE streaming is not native). **Mitigation:** Fork and extend. The framework is designed for this. If Lura's architecture proves too constraining, the block interface abstraction allows swapping the gateway core itself in a future phase.

### Config Store: PostgreSQL with LISTEN/NOTIFY

**Decision:** PostgreSQL as the single data store for configuration, rate limiting, analytics, and (eventually) the ontology graph.

**Rationale:**
- Eliminates etcd (APISIX), Redis (Tyk), and Cassandra (Kong) dependencies
- LISTEN/NOTIFY provides push-based config propagation with low-millisecond latency
- UNLOGGED tables handle rate limiting at 12,000+ checks/second
- TimescaleDB extension adds time-series analytics
- Apache AGE extension adds graph queries (Phase 2)
- pgvector extension adds semantic search for AI cache

**Trade-off:** Postgres becomes a single point of failure. **Mitigation:** Postgres HA (primary + replica) is well-understood. Managed Postgres (RDS, Cloud SQL) provides automated failover. Data plane caches config locally and falls back to cached state if Postgres is unreachable.

### Plugin System: Three-Tier (Go Native + gRPC + WASM)

**Decision:** Support three plugin tiers with different trade-offs.

**Rationale:**
- Go native: maximum performance for core blocks (auth, rate limiting). Microsecond overhead.
- gRPC external: language-agnostic for community blocks. 1-5ms overhead. Zero Go version coupling.
- WASM (Phase 2): sandboxed execution with near-native performance. Best balance of safety and speed.

### Graph Store: Postgres + Apache AGE (Phase 2)

**Decision:** Start with relational schema designed for graph migration. Add Apache AGE in Phase 2.

**Rationale:**
- No separate graph database to operate
- AGE adds openCypher query support to existing Postgres
- Target: 3-hop graph traversals under 100ms at 50K nodes
- Escape hatch: migrate to dedicated graph database (Neo4j, Dgraph) if AGE performance is insufficient at scale

**Phase 1 preparation:** Relational schema with `relationships` table and UUID + JSONB on all entities. Migration to AGE is an import, not a rewrite.

### Dashboard Frontend: Next.js + Tailwind + shadcn/ui

**Decision:** Next.js for the dashboard, despite the "Go stack" principle.

**Rationale:** The dashboard is the sole non-Go component. Go-based frontends (templ, htmx) would limit the contributor pool and UX quality. Next.js + Tailwind + shadcn/ui is the standard for admin dashboards in 2026, maximizing the pool of frontend contributors.

### CI/CD: GitHub Actions

**Decision:** GitHub Actions for all CI/CD.

**Rationale:** Free for open-source projects. Tight GitHub integration. Widely understood. Sufficient for Phase 1-3. Migrate to self-hosted runners if cost becomes an issue at scale.

### Testing Strategy

| Layer | Tool | Coverage Target |
|-------|------|----------------|
| Unit tests | Go standard `testing` package | Every public API contract |
| Integration tests | testcontainers-go (Postgres, gateway) | Every block interface |
| End-to-end tests | Bash/Go scripts against running gateway | Critical user flows |
| Benchmarks | `go test -bench` + custom load generator | Published results |
| Plugin tests | `flex.TestContext` mock framework | Every example plugin |

---

## 9. DEPENDENCIES & RISKS

| # | Risk | Probability | Impact | Mitigation |
|---|------|------------|--------|------------|
| 1 | **Lura framework doesn't support all needed features** (e.g., SSE streaming, custom middleware hooks) | Medium | High | Fork and extend. Lura is designed for embedding. If architecture is too constraining, the block interface allows swapping the gateway core in Phase 2. |
| 2 | **CNCF sandbox rejection** — TOC considers FlexGateway duplicative of Envoy or APISIX | Medium | High | Position as "Backstage for APIs" — higher-level platform, not another proxy. Envoy is a data plane. FlexGateway is an application-layer intelligence platform. Different abstraction layer. Prepare differentiation document. |
| 3 | **No customer validation** — ontology thesis is unproven with paying customers | High | High | Run parallel customer discovery during build. Consulting engagements (months 1-9) create pipeline for early adopter conversations. The ontology is invisible — users never interact with "a graph." They interact with better search and impact analysis. If 7/10 teams say they don't need it, pivot the UX but keep the data model. |
| 4 | **Solo founder burnout** — 90-day solo build is grueling | Medium | High | Tight scope (this PRD is the scope — nothing added). Hire by month 4-6. Consulting revenue sustains finances without savings burn. Public build-in-public accountability. |
| 5 | **Cloudflare/Kong add competitive AI features** — closing the 12-18 month window | Medium | Medium | The ontology is the moat, not AI features alone. Kong's Lua/NGINX architecture limits what they can retrofit. Cloudflare's AI Gateway is a feature, not a platform. The ecosystem (plugins + ontology + CNCF) is the defensible position. |
| 6 | **Postgres as single dependency becomes bottleneck** | Low | Medium | Postgres HA is well-understood. Managed Postgres provides automated failover. Data plane caches config locally. Rate limiting falls back to local mode. At 500+ nodes, add NATS bridge for fanout. |
| 7 | **AI boom ends or shifts** — "AI-native" positioning becomes liability | Low | High | Traditional API gateway features must stand on their own. The MVP is a complete API gateway independent of AI features. AI is a differentiator, not the entire value proposition. |
| 8 | **Hiring senior Go engineers for pre-seed startup** | High | Medium | Source from community contributors. Offer equity. Start with part-time contractors. Accept strong mid-level engineers and invest in mentoring. |

---

## 10. SUCCESS METRICS

### MVP (Day 90 — June 18, 2026)

| Metric | Target | How Measured |
|--------|--------|-------------|
| Gateway throughput | 10,000 RPS sustained, p99 < 50ms | Published benchmark with reproducible harness |
| LLM providers | 3+ (OpenAI, Anthropic, Google) with token tracking | Integration test suite |
| Plugin SDK usability | Third-party plugin buildable in < 30 minutes | Timed user test with plugin tutorial |
| Early adopters | 5-10 giving active feedback | GitHub issues, Discord/Slack, direct conversations |
| GitHub stars | 100+ | GitHub |
| Time to first request | < 15 minutes from `helm install` | Timed quickstart test |
| Documentation | Docs site live with architecture, quickstart, API reference, plugin guide | Published at docs URL |

### Month 6 (October 2026)

| Metric | Target |
|--------|--------|
| CNCF sandbox application | Submitted |
| GitHub stars | 500+ |
| Community plugins | 10+ |
| Ontology | Auto-populates from traffic, powers dashboard search |
| External contributors | 5+ |
| Community members (Discord/Slack) | 50+ |

### Month 12 (March 2027)

| Metric | Target |
|--------|--------|
| CNCF sandbox | Accepted |
| Product MRR | $5-10K |
| Design partners | 5 enterprise |
| Marketplace plugins | 20+ |
| GitHub stars | 3,000+ |
| External contributors | 50+ |

### Month 24 (March 2028)

| Metric | Target |
|--------|--------|
| CNCF incubating | Application submitted |
| Product ARR | $2M+ |
| Enterprise customers | 20+ |
| Marketplace plugins | 50+ |
| GitHub stars | 8,000+ |
| SOC2 Type II | Completed |
| Series A | Raised ($8-15M) |

### Month 36 (March 2029)

| Metric | Target |
|--------|--------|
| CNCF graduated | Application submitted |
| Product ARR | $9M+ |
| Enterprise customers | 50+ |
| Team size | 25-30 |
| GitHub stars | 15,000+ |
| Agent mesh | In production use |
| Plugin marketplace | Self-sustaining with third-party revenue |

---

## 11. OUT OF SCOPE (Phase 1)

Explicitly excluded from the 90-day MVP:

| Feature | When (if ever) | Why Not Now |
|---------|---------------|-------------|
| Ontology knowledge graph | Phase 2 (months 4-6) | Requires Apache AGE integration. Schema designed for it in Phase 1; build deferred. |
| Graph RAG intelligence | Phase 3 (months 7-12) | Requires 6+ months of ontology data to be useful. |
| Developer portal | Phase 2 (months 4-6) | Dashboard covers admin needs. External developer portal is Phase 2. |
| GDPR right-to-erasure workflows | Phase 4 (year 2) | Requires ontology to enumerate all data flows. Needs team to build properly. |
| Data clean rooms | Phase 5 (if ever) | Field-level access control is not a clean room. True clean rooms (MPC, differential privacy) are specialist work. Call it what it is: policy-based data masking. |
| SOAP support | Probably never | Legacy protocol. Wrong signal for an AI-era platform. Community plugin if demand materializes. |
| Service mesh integration | Out of scope | FlexGateway is north-south (API gateway). East-west is Istio/Linkerd/Cilium. Integrate, don't compete. |
| Built-in billing engine | Never (integrate) | Integrate with OpenMeter + Stripe. Billing is specialist work. |
| Mobile SDKs | Phase 4+ | Server-side focus first. Mobile SDKs are a Phase 4+ consideration. |
| Visual block builder | Phase 5+ | Drag-and-drop composition is a year 3+ feature. |
| WASM plugin support | Phase 2 | wazero integration deferred. gRPC external plugins cover the language-agnostic need in Phase 1. |
| GraphQL proxying | Phase 2 | HTTP/REST and AI proxy are Phase 1 priorities. |
| gRPC proxying | Phase 2 | Same rationale as GraphQL. |
| Multi-cluster federation | Phase 4 | Single-cluster focus for MVP. |
| OIDC/SAML integration | Phase 3 | JWT validation covers Phase 1. Full OIDC/SAML requires identity provider integration work. |
| Enterprise SSO for management console | Phase 3 | API key + JWT auth for management API in Phase 1. |

---

## 12. GLOSSARY

| Term | Definition |
|------|-----------|
| **Ontology** | A knowledge graph that models every entity (API, service, consumer, team, agent, policy) and relationship in the API ecosystem as typed nodes and edges. Auto-populates from gateway traffic and configuration. |
| **Block** | A plugin implementing a defined interface contract. Blocks are hot-swappable via configuration. Every component beyond the routing kernel (auth, rate limiting, AI proxy, analytics) is a block. |
| **Plugin** | Synonym for block in user-facing documentation. Used interchangeably. |
| **Control Plane** | The management layer. Handles configuration, policy, lifecycle, dashboard, CLI, and the ontology. Does not process live API traffic. |
| **Data Plane** | The traffic processing layer. Handles every API request at wire speed. Enforces policies set by the control plane. |
| **Gateway API** | The Kubernetes standard for configuring gateways and routing. Defines CRDs: `GatewayClass`, `Gateway`, `HTTPRoute`, `GRPCRoute`. Successor to Ingress. |
| **CRD** | Custom Resource Definition. A Kubernetes extension mechanism. FlexGateway uses CRDs for declarative configuration. |
| **Graph RAG** | Retrieval-Augmented Generation over a knowledge graph. An LLM queries the ontology graph to produce grounded, context-aware answers to operational questions. Admin-time only — never on the data plane hot path. |
| **SSE** | Server-Sent Events. A protocol for streaming data from server to client over HTTP. Used by LLM providers to stream token responses. |
| **MCP** | Model Context Protocol (Anthropic). A protocol for AI agents to discover and invoke tools. FlexGateway governs MCP tool access via the ontology. |
| **A2A** | Agent-to-Agent protocol (Google). A protocol for AI agents to communicate with each other. Earlier-stage than MCP. |
| **Lura** | The open-source Go framework underlying KrakenD CE. Provides the router-proxy-backend pipeline that FlexGateway's data plane is built on. Apache 2.0 licensed. |
| **Apache AGE** | A PostgreSQL extension that adds openCypher graph query support. Used for the ontology knowledge graph without requiring a separate graph database. |
| **pgvector** | A PostgreSQL extension for vector similarity search. Used for semantic caching of LLM prompts. |
| **TimescaleDB** | A PostgreSQL extension for time-series data. Used for API analytics with continuous aggregates and compression. |
| **OpenFGA** | An open-source fine-grained authorization engine implementing the Google Zanzibar model. Used for relationship-based access control on the ontology. |
| **Block Interface** | The Go interface contract that all plugins implement. Defines `OnRequest`, `OnResponse`, `Name`, `Version`, `ConfigSchema`. The interface is the only permanent thing — implementations behind it are swappable. |
| **LISTEN/NOTIFY** | A PostgreSQL feature for asynchronous event notification. Used to push configuration changes from control plane to data plane nodes. |
| **Token Budget** | A configurable limit on the number of LLM tokens or USD cost a consumer/team can use per time period. Enforced by the AI gateway block. |
| **Fallback Chain** | An ordered list of LLM models/providers to try. If the primary fails (timeout, error, rate limit), the gateway automatically routes to the next in the chain. |

---

*The gateway is our kernel. The ontology is our product. The ecosystem is our moat.*

*This PRD is the scope contract for the 90-day MVP. Phase 1 requirements are the build target. Everything else is context for where we're going — but it does not ship until its phase arrives. When in doubt, cut scope, not quality.*
