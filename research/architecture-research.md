# FlexGateway Architecture Research

**Date:** 2026-03-20
**Purpose:** Technical architecture patterns for building FlexGateway -- a complete operating system for APIs and AI Agents. Built on Go, database-agnostic, Kubernetes-native, CNCF-targeted. Composition platform with Lego-block plugin architecture, Palantir-style ontology graph, Graph RAG for AI-native intelligence, and Netflix-grade self-healing.

**Core Design Principles (Non-Negotiable):**
- Cloud-native, Kubernetes-native
- No vendor lock-in, platform agnostic, database agnostic
- Framework agnostic (works with any language/framework)
- Everything is a composable, hot-swappable block (Lego architecture)
- Microkernel design: thin core, everything else is a plugin
- Ontology graph is the single source of truth
- AI-native: Graph RAG, personalized, context-aware
- Netflix-grade: self-healing, millions of RPS, 99.99% uptime

---

## 1. Gateway Architecture Patterns

### 1.1 Deployment Models

**Reverse Proxy (North-South)**
The gateway sits at the edge, handling external client traffic into the cluster. This is the traditional API gateway model used by Kong, KrakenD, APISIX, and Tyk. Best for: external API management, rate limiting, auth, developer portals.

**Sidecar (East-West)**
A proxy instance runs alongside each service (Envoy in Istio, Linkerd's proxy). Intercepts all inbound/outbound traffic for a single service. Best for: mTLS, service-to-service auth, circuit breaking, distributed tracing. The industry is moving away from per-pod sidecars toward "ambient" mesh (Istio ambient mode uses a node-level ztunnel proxy instead).

**Service Mesh**
A coordinated set of sidecar/ambient proxies managed by a central control plane. Handles east-west traffic concerns: mTLS, retry, timeout, observability. Istio, Linkerd, and Cilium are the main players.

**FlexGateway positioning:** Primarily a reverse proxy / API gateway (north-south), but with Istio/service-mesh compatibility for organizations that also need east-west. The Gateway API (K8s standard) is converging both models under a single API.

### 1.2 Stateless vs Stateful Gateway Design

**Stateless (KrakenD model):**
- No database dependency at runtime
- Configuration baked into the binary or loaded from file at startup
- Horizontal scaling is trivial -- every node is identical
- Drawback: configuration changes require reload/restart; no runtime state sharing

**Stateful (Kong/APISIX model):**
- Gateway nodes connect to a datastore (Postgres for Kong, etcd for APISIX)
- Runtime state includes rate limit counters, session data, config updates
- Config changes propagate live without restart
- Drawback: datastore becomes a dependency and potential SPOF

**FlexGateway approach:** Hybrid. The data plane should be as stateless as possible (config loaded from Postgres at startup + pushed via change notifications). Rate limiting state can be Postgres-backed with local caching. This gets the operational simplicity of stateless with the flexibility of live config updates.

### 1.3 Data Plane vs Control Plane Separation

This is the foundational architectural pattern. Every serious gateway separates these:

**Control Plane** -- the brain:
- API lifecycle management (create, version, deprecate, retire)
- Configuration authoring and distribution
- Policy management (auth, rate limits, transformations)
- Developer portal, dashboard, CLI
- Does NOT process live traffic

**Data Plane** -- the muscle:
- Processes every API request/response
- Enforces policies set by control plane
- Handles routing, load balancing, auth validation, rate limiting
- Must be extremely fast and horizontally scalable

**Communication patterns between them:**

| Pattern | Used By | Latency | Complexity |
|---------|---------|---------|------------|
| Push (event-driven) | APISIX (etcd watch) | Milliseconds | Medium |
| Pull (polling) | Kong (DB poll) | 5-10 seconds | Low |
| Pull (xDS gRPC) | Envoy/Istio | Milliseconds | High |
| File reload | KrakenD | Manual/CI-driven | Low |

**FlexGateway approach:** Push-based using Postgres LISTEN/NOTIFY. Control plane writes config to Postgres, fires NOTIFY. Data plane nodes subscribe, pull new config. Latency: low milliseconds. No etcd dependency.

### 1.4 Plugin/Middleware Chain Architecture

The request lifecycle in API gateways follows a pipeline:

```
Client Request
    → Router (match endpoint, extract params)
        → Pre-request middlewares (auth, rate limit, transform)
            → Proxy/Backend (fan-out to upstream services)
        → Post-response middlewares (transform, cache, log)
    → Client Response
```

**KrakenD/Lura Framework Architecture (the fork base):**

Lura is the Go library underlying KrakenD CE. It defines three layers:

1. **Router Layer** (gin-based HTTP server): Binds endpoints from config, converts HTTP requests to internal proxy requests, converts proxy responses back to HTTP responses.

2. **Proxy Layer** (the core): Defines two key interfaces:
   - `Proxy`: function that converts `(context, request) → response`
   - `Middleware`: function that accepts proxies and returns a wrapped proxy

   Middlewares stack to form the processing pipeline. Built-in middlewares include:
   - **Balancing middleware**: host selection strategy
   - **Concurrent middleware**: sends parallel requests, returns first success
   - **Merging middleware**: fork-and-join across multiple backends, merges responses

3. **Backend/Transport Layer**: Actual HTTP calls to upstream services.

Composition: `routerFactory := gin.DefaultFactory(proxy.DefaultFactory(logger), logger)`

KrakenD stacks middlewares during a "building" phase at startup: oauth2, http-cache, martian, pubsub, amqp, CEL, Lua, rate-limit, circuit-breaker, metrics, opencensus.

**Plugin types in KrakenD:**
- HTTP server plugins (modify the HTTP server itself)
- HTTP client plugins (modify outbound calls to backends)
- Request/response modifier plugins (data transformation)
- Lua scripts (interpreted, no recompilation needed)
- Go plugins (.so shared objects -- same Go version required)

### 1.5 How Major Gateways Are Architected

| Gateway | Language | Data Store | Plugin System | Architecture |
|---------|----------|------------|--------------|-------------|
| **Kong** | Lua/Go | Postgres or dbless | Lua + Go PDK | Nginx + OpenResty, DB-backed control plane |
| **APISIX** | Lua | etcd | Lua + WASM + External plugins | Nginx + LuaJIT, etcd watch for config |
| **KrakenD** | Go | None (stateless) | Go plugins + Lua | Lura framework, config-driven, no DB |
| **Envoy** | C++ | None (xDS-driven) | WASM + Lua + ext_proc | xDS protocol for config, proxy-wasm for plugins |
| **Tyk** | Go | Redis | Go + JS + gRPC | Requires only Redis, hybrid deployment |
| **Traefik** | Go | None (provider-driven) | Go middleware + WASM | File/K8s/Docker providers, automatic discovery |

---

## 2. Core Components Needed

### 2.1 API Gateway (Data Plane)

**What:** Reverse proxy handling request routing, load balancing, protocol translation (REST, gRPC, GraphQL, WebSocket), request/response transformation, and middleware execution.

**How to build:** Fork KrakenD CE (Apache 2.0). KrakenD CE is built on the Lura framework, which provides the router-proxy-backend pipeline. The fork gives you:
- Mature HTTP routing and load balancing
- Backend aggregation and response merging
- Plugin architecture (Go + Lua)
- Configuration-driven behavior
- High performance (Go, stateless)

**What to modify in the fork:**
- Replace file-based config loading with Postgres-backed config
- Add LISTEN/NOTIFY subscription for live config updates
- Extend the middleware chain to support WASM plugins (via wazero)
- Add SSE/streaming support for LLM proxying
- Add OpenTelemetry instrumentation
- Implement Gateway API (K8s) CRD support

**OSS to leverage:**
- KrakenD CE / Lura framework (Apache 2.0) -- the core
- net/http and gorilla/mux or chi for additional routing
- google.golang.org/grpc for gRPC proxying
- nhooyr.io/websocket for WebSocket support

### 2.2 Control Plane

**What:** API lifecycle management, configuration authoring/validation/distribution, policy management, service discovery, health monitoring.

**How to build:** Custom Go service exposing both REST and gRPC APIs. Stores all configuration in Postgres. Pushes config changes to data plane via Postgres NOTIFY or gRPC streaming.

**Architecture options:**

1. **Standalone control plane** (like Gravitee, Tyk Dashboard): Separate service, REST/gRPC API, web dashboard. Best for: non-K8s environments, multi-cloud.

2. **K8s-native control plane** (like Istio, APISIX Ingress Controller): CRDs ARE the API, kubectl is the CLI, K8s RBAC is the auth. Best for: K8s-native shops.

3. **Hybrid** (recommended for FlexGateway): K8s CRDs for infra teams + web dashboard + CLI for API product teams. An operator watches CRDs, writes to Postgres, data plane reads from Postgres. Non-K8s users interact through dashboard/CLI directly to the API.

**Config propagation flow:**
```
CRD → Operator → Postgres → NOTIFY → Data Plane
Dashboard/CLI → API → Postgres → NOTIFY → Data Plane
```

**OSS to leverage:**
- Kubebuilder / controller-runtime for the K8s operator
- K8s Gateway API CRDs (HTTPRoute, GRPCRoute, TCPRoute, Gateway, GatewayClass)
- cert-manager for automatic TLS
- External Secrets Operator for secret management

### 2.3 Developer Portal

**What:** API documentation, interactive API explorer, key management, onboarding flows, SDK downloads, usage dashboards.

**How to build:** This is a frontend-heavy component. Two strategies:

**Option A: Build a custom portal** using Next.js + Tailwind + shadcn/ui. Embeds Scalar or Redoc for API docs rendering. Advantages: full control, cohesive UX. Disadvantages: significant frontend work.

**Option B: Integrate with Backstage.** Backstage provides the plugin framework, catalog, and search infrastructure. Build FlexGateway-specific plugins for Backstage that surface API docs, key management, analytics. Advantages: ecosystem, extensibility. Disadvantages: TypeScript dependency, Backstage learning curve.

**Recommendation:** Option A for the external-facing developer portal (it needs to be polished and branded), with Backstage integration as an optional plugin for internal developer platforms.

**OSS to leverage:**
- Scalar (MIT) -- best-in-class OpenAPI documentation renderer
- Redoc (MIT) -- alternative OpenAPI renderer
- openapi-generator or Speakeasy for SDK generation pipeline
- Docusaurus for static documentation sites

### 2.4 Analytics Engine

**What:** Real-time metrics (requests/sec, latency, error rates), historical analysis, AI-specific metrics (token usage, cost, model performance), usage metering for billing.

**How to build:** Two-tier approach:
1. **Real-time path:** Gateway emits OpenTelemetry spans/metrics. OTel Collector aggregates and routes to Prometheus (metrics) and Loki (logs).
2. **Historical/analytical path:** Usage events written to Postgres (TimescaleDB extension) for time-series analytics. Continuous aggregates for dashboards. Export to ClickHouse for heavy analytical queries if Postgres reaches scale limits.

**OSS to leverage:**
- OpenTelemetry (CNCF graduated) -- instrumentation, collection, export
- Prometheus (CNCF graduated) -- metrics storage and alerting
- Grafana (Apache 2.0) -- dashboards and visualization
- TimescaleDB (Apache 2.0 community edition) -- time-series in Postgres
- Loki -- log aggregation
- OpenMeter (Apache 2.0, Go-based) -- usage metering with Stripe integration

### 2.5 Admin Dashboard

**What:** API management UI for creating/managing APIs, viewing analytics, managing users/teams, configuring policies, managing plugins.

**How to build:** Next.js + TypeScript + Tailwind + shadcn/ui. Communicates with the control plane via REST/gRPC APIs. Real-time updates via WebSocket/SSE.

**Key screens:**
- API overview (list, create, version)
- API detail (routes, policies, analytics)
- Analytics dashboard (embeds Grafana panels or custom charts)
- User/team management (backed by OpenFGA)
- Plugin marketplace (browse, install, configure)
- AI gateway management (models, budgets, guardrails)

### 2.6 Plugin System

**See Section 8 (Backstage-Style Plugin Architecture)** for the full design.

### 2.7 Auth System

**What:** JWT validation, OAuth2 flows, API key management, mTLS, RBAC/ABAC.

**How to build:** The auth system spans both the gateway level (validating tokens on every request) and the management level (who can manage which APIs). See Section 9 (Authorization Architecture) for the full design.

**Summary:**
- Gateway-level: JWT/OAuth2 validation as a data plane middleware, API key lookup from Postgres
- Identity: Delegate to Keycloak or Ory Kratos/Hydra (via plugin)
- Authorization: OpenFGA for fine-grained RBAC/ReBAC, OPA for policy decisions
- All auth components are plugins -- swappable

### 2.8 Rate Limiter

**What:** Distributed rate limiting with support for traditional (requests/second) and AI-specific (tokens/minute, cost/day) quotas.

**How to build:** Postgres-native distributed rate limiting. See Section 4.1 for the Postgres approach.

**Algorithms:**
- Sliding window counter for request-based limits
- Token bucket for burst-friendly limits
- Leaky bucket for smooth traffic shaping

**AI-specific rate limiting:**
- Token-based limits (input tokens, output tokens, total tokens per window)
- Cost-based limits (dollars per day/month per team/user)
- Provisional estimation: estimate tokens before LLM call, reconcile after response
- First-request optimistic: allow first request in a window even if over limit, enforce from second onward

---

## 3. AI-Specific Architecture

### 3.1 LLM Proxy Architecture

The LLM proxy is a specialized reverse proxy that understands AI provider protocols:

**Streaming SSE handling:**
- LLM APIs return `content-type: text/event-stream`
- Gateway must proxy these without buffering (stream chunks as they arrive)
- Go implementation: use `http.Flusher` interface, stream `data:` events line by line
- Must handle SSE-specific concerns: keep-alive, reconnection, event IDs

**Multi-provider routing:**
- Each provider gets a URL prefix (`/openai/v1/*`, `/anthropic/v1/*`, `/gemini/v1/*`)
- Or: unified OpenAI-compatible endpoint that translates to any provider
- Provider adapters handle protocol differences (request/response format mapping)
- Reference implementation: Instawork/llm-proxy (Go, Apache 2.0)

**Function/tool calling:**
- Gateway must understand and forward tool call messages
- Optionally validate tool schemas before forwarding
- Log tool usage for observability

**OSS to leverage:**
- Portkey AI gateway (MIT, but TypeScript -- use as reference architecture)
- Instawork/llm-proxy (Go, MIT) -- lightweight Go LLM proxy
- LiteLLM (MIT, Python) -- 100+ provider support, use as reference for provider adapters

### 3.2 Semantic Caching Layer

**Architecture:** Two-layer caching strategy:

**Layer 1 -- Exact match:** Hash the prompt + model + parameters. Store response in Postgres with TTL. Fast lookup, no embedding overhead.

**Layer 2 -- Semantic match:** Generate embedding for the prompt using a lightweight model. Store in Postgres with pgvector. On new request, compute embedding, search for similar prompts above a configurable threshold (default 0.8 cosine similarity).

**Implementation with Postgres + pgvector:**
```
Table: semantic_cache
- id: UUID
- prompt_hash: TEXT (SHA-256 of normalized prompt)
- prompt_embedding: vector(384) (using a small model like all-MiniLM-L6-v2)
- model: TEXT
- parameters_hash: TEXT
- response: JSONB
- token_count: INTEGER
- created_at: TIMESTAMPTZ
- expires_at: TIMESTAMPTZ
- hit_count: INTEGER

Indexes:
- B-tree on prompt_hash (exact match)
- HNSW on prompt_embedding using pgvectorscale (semantic match)
- B-tree on expires_at (TTL cleanup)
```

**pgvector + pgvectorscale performance:** 28x lower p95 latency than Pinecone at 99% recall. Uses DiskANN algorithm. This is fast enough for gateway-level caching.

### 3.3 Token Counting and Budget Enforcement

**Pre-request estimation:**
- Extract text content from request body
- Apply per-provider token estimation (character-count ratios with provider-specific multipliers)
- For OpenAI: ~4 characters per token for English
- For exact counts: use tiktoken-go for OpenAI models

**Post-response reconciliation:**
- Read actual token counts from response headers (`X-LLM-Input-Tokens`) or response body (`usage.prompt_tokens`, `usage.completion_tokens`)
- Update running totals in Postgres
- Reconcile against pre-request estimates

**Budget enforcement:**
```
Table: token_budgets
- org_id: UUID
- team_id: UUID (nullable)
- user_id: UUID (nullable)
- model_pattern: TEXT (e.g., "gpt-4*", "claude-*")
- period: INTERVAL
- max_tokens: BIGINT
- max_cost_cents: BIGINT
- current_tokens: BIGINT
- current_cost_cents: BIGINT
- period_start: TIMESTAMPTZ

Check flow:
1. Estimate tokens for incoming request
2. Check budget: current_tokens + estimated <= max_tokens
3. If over: return 429 with Retry-After and budget info headers
4. If under: allow request, optimistically increment counter
5. After response: reconcile with actual token count
```

### 3.4 Prompt Template Engine

**What:** Managed prompt templates with versioning, variable interpolation, A/B testing.

**How to build:**
- Store templates in Postgres with version history
- Go `text/template` for variable interpolation
- Support Jinja2-compatible syntax for familiarity
- A/B testing: assign template variants based on request metadata

**Schema:**
```
Table: prompt_templates
- id: UUID
- name: TEXT
- version: INTEGER
- template_body: TEXT
- variables: JSONB (schema for expected variables)
- model_hint: TEXT
- created_by: UUID
- created_at: TIMESTAMPTZ
- is_active: BOOLEAN
```

### 3.5 Guardrails Pipeline

**Architecture:** Synchronous filter chain that runs before and after LLM calls:

```
Request → Input Guardrails → LLM Provider → Output Guardrails → Response
```

**Input guardrails (pre-request):**
- PII detection and masking
- Prompt injection detection
- Content policy enforcement (block prohibited topics)
- Schema validation (ensure required fields)

**Output guardrails (post-response):**
- Hallucination detection (factual grounding checks)
- Toxicity/safety filtering
- JSON schema validation (for structured outputs)
- Custom business rules

**OSS to integrate (as plugins):**
- Guardrails AI (Apache 2.0) -- Python-based, integrate via gRPC sidecar
- NeMo Guardrails (Apache 2.0) -- NVIDIA's guardrails framework
- Custom Go-native guardrails for low-latency checks (regex, keyword lists, schema validation)

### 3.6 Model Routing Engine

**Routing strategies:**

1. **Priority-based fallback:** Try primary model, fall back to secondary on failure/timeout
2. **Cost-optimized:** Route to cheapest model that meets capability requirements
3. **Latency-optimized:** Route to lowest-latency provider based on recent metrics
4. **Load-balanced:** Distribute across providers by weight
5. **Capability-based:** Route based on task type (coding → Claude, creative → GPT-4, fast → Gemini Flash)

**Implementation:**
- CEL (Common Expression Language) based routing rules evaluated at request time
- Real-time provider health tracking (latency p50/p95/p99, error rate, availability)
- Automatic failover with circuit breaker per provider

### 3.7 Cost Attribution System

**What:** Track and attribute AI costs to organizations, teams, users, and applications.

**Implementation:**
- Each request tagged with org_id, team_id, user_id, app_id
- Token counts and model pricing used to compute cost per request
- Costs aggregated in TimescaleDB continuous aggregates
- Pricing table maintained per model per provider (updated via admin API)
- Integration with OpenMeter for usage-based billing

---

## 4. Database Architecture (Database-Agnostic, Postgres as Default)

**Critical design principle:** FlexGateway is database-agnostic. Storage is a swappable block. The following patterns use Postgres as the default/reference implementation, but the StorageBlock interface abstracts away the specific database.

### 4.1 Postgres for Rate Limiting (Replacing Redis)

**Yes, Postgres can replace Redis for rate limiting.** Production implementations handle 12,000+ requests/second.

**Sliding window implementation:**

```sql
CREATE UNLOGGED TABLE rate_limits (
    key TEXT NOT NULL,
    window_start TIMESTAMPTZ NOT NULL,
    count INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (key, window_start)
);

-- Increment counter (upsert)
INSERT INTO rate_limits (key, window_start, count)
VALUES ($1, date_trunc('minute', now()), 1)
ON CONFLICT (key, window_start)
DO UPDATE SET count = rate_limits.count + 1;

-- Check limit (sliding window)
SELECT COALESCE(SUM(count), 0) as total
FROM rate_limits
WHERE key = $1
  AND window_start > now() - interval '1 minute';
```

**Performance characteristics:**
- Redis SET: 0.05ms vs Postgres UNLOGGED INSERT: 0.08ms
- Redis pub/sub: 1-2ms vs Postgres LISTEN/NOTIFY: 2-5ms
- Redis BRPOP: 0.1ms vs Postgres SKIP LOCKED: 0.3ms

**Key techniques:**
- **UNLOGGED tables**: Skip WAL for rate limit counters (data loss on crash is acceptable for counters)
- **Connection pooling**: PgBouncer in front of Postgres (essential)
- **Periodic cleanup**: pg_cron job to delete expired windows every minute
- **Local caching**: Each gateway node caches recent counters in-memory, syncs to Postgres periodically. Approximate rate limiting is acceptable (within 5-10% accuracy).

**Token-aware rate limiting for AI:**
Same pattern but with a `tokens` column instead of `count`. Increment by estimated tokens pre-request, reconcile post-request.

### 4.2 Postgres for Analytics (TimescaleDB)

**TimescaleDB** turns Postgres into a time-series database:
- Automatic time partitioning (hypertables)
- 90% compression on time-series data
- Continuous aggregates (materialized views that auto-update)
- Full SQL compatibility

**Schema for API analytics:**
```sql
CREATE TABLE api_requests (
    time TIMESTAMPTZ NOT NULL,
    org_id UUID NOT NULL,
    api_id UUID NOT NULL,
    endpoint TEXT NOT NULL,
    method TEXT NOT NULL,
    status_code SMALLINT NOT NULL,
    latency_ms INTEGER NOT NULL,
    request_bytes INTEGER,
    response_bytes INTEGER,
    -- AI-specific
    model TEXT,
    input_tokens INTEGER,
    output_tokens INTEGER,
    cost_cents NUMERIC(10,4),
    cache_hit BOOLEAN DEFAULT FALSE
);

SELECT create_hypertable('api_requests', 'time');

-- Continuous aggregate for dashboard
CREATE MATERIALIZED VIEW api_requests_hourly
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 hour', time) as bucket,
    org_id, api_id,
    COUNT(*) as request_count,
    AVG(latency_ms) as avg_latency,
    percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms) as p95_latency,
    SUM(input_tokens) as total_input_tokens,
    SUM(cost_cents) as total_cost
FROM api_requests
GROUP BY bucket, org_id, api_id;
```

**Write performance:** 100,000-200,000 rows/second with COPY command. For a gateway doing 10K requests/second, this is 10x headroom.

**When to add ClickHouse:** If you need sub-second queries across billions of rows with complex GROUP BY. For most installations, TimescaleDB is sufficient up to hundreds of millions of rows.

### 4.3 Postgres for Queue/Async (LISTEN/NOTIFY + pgmq)

**LISTEN/NOTIFY for config propagation:**
```sql
-- Control plane publishes
NOTIFY config_changed, '{"api_id": "abc123", "version": 42}';

-- Data plane subscribes
LISTEN config_changed;
-- Receives notification, fetches new config from Postgres
```

Advantage: Notifications are atomic with transactions. If you update config and NOTIFY in the same transaction, listeners only receive the notification after the config is committed.

**pgmq for job queues:**
- Webhook delivery queue
- SDK generation jobs
- Async analytics processing
- Plugin installation/update tasks

pgmq provides: exactly-once delivery, visibility timeout, dead letter queues, message archiving. All inside Postgres.

### 4.4 Postgres for Config Store (Replacing etcd/Consul)

**Schema design for gateway configuration:**
```sql
CREATE TABLE gateway_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_id UUID NOT NULL,
    version INTEGER NOT NULL,
    config JSONB NOT NULL,
    checksum TEXT NOT NULL, -- SHA-256 of config
    created_at TIMESTAMPTZ DEFAULT now(),
    activated_at TIMESTAMPTZ,
    UNIQUE(api_id, version)
);

CREATE TABLE config_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    snapshot JSONB NOT NULL, -- Full merged config for a gateway node
    checksum TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Trigger to NOTIFY on config change
CREATE OR REPLACE FUNCTION notify_config_change() RETURNS TRIGGER AS $$
BEGIN
    PERFORM pg_notify('config_changed', json_build_object(
        'api_id', NEW.api_id,
        'version', NEW.version,
        'checksum', NEW.checksum
    )::text);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER config_change_trigger
AFTER INSERT OR UPDATE ON gateway_configs
FOR EACH ROW EXECUTE FUNCTION notify_config_change();
```

**Config propagation flow:**
1. Admin updates config via dashboard/CLI/CRD
2. Control plane validates and writes to Postgres
3. Trigger fires NOTIFY
4. Each data plane node receives notification
5. Node fetches new config, compares checksum
6. If different, hot-reloads the affected routes

**vs etcd:** Postgres is slower for pure key-value operations but provides: ACID transactions, complex queries, joins with other data, proven backup/restore, familiar tooling. For config that changes infrequently (seconds, not milliseconds), Postgres is more than fast enough.

### 4.5 Postgres for Semantic Cache (pgvector)

See Section 3.2. pgvector + pgvectorscale provides vector similarity search inside Postgres. The DiskANN index delivers 28x lower p95 latency than Pinecone at 99% recall. For semantic caching at the gateway level, this eliminates the need for a separate vector database.

### 4.6 Tradeoffs vs Specialized Datastores

| Use Case | Postgres | Specialized | When to Switch |
|----------|----------|-------------|----------------|
| Rate limiting | UNLOGGED tables, 0.08ms | Redis, 0.05ms | >100K RPS per node |
| Time-series analytics | TimescaleDB, 200K writes/s | ClickHouse | >1B rows, complex analytics |
| Message queue | pgmq, SKIP LOCKED | NATS, Kafka | >100K messages/s sustained |
| Config store | JSONB + NOTIFY | etcd | Never (Postgres is better for this) |
| Vector search | pgvector + pgvectorscale | Pinecone, Qdrant | >100M vectors |
| Caching | UNLOGGED tables | Redis/Dragonfly | Sub-millisecond required |
| Service discovery | LISTEN/NOTIFY | Consul, etcd | Unlikely for gateway use case |

**The "Just Use Postgres" thesis:** For a startup/small team, the operational overhead of managing 5+ different datastores (Redis, etcd, Kafka, ClickHouse, Pinecone) far exceeds the performance gap. Start with Postgres for everything. Add specialized stores only when you hit proven scale limits.

---

## 5. Scalability Patterns

### 5.1 Horizontal Scaling of Gateway Nodes

- Data plane nodes are stateless (or near-stateless with local caches)
- Scale horizontally behind a load balancer (L4 for TCP, L7 for HTTP)
- Each node loads full config from Postgres at startup
- K8s HPA based on CPU/memory or custom metrics (requests/sec, latency)
- Node-local caches (rate limit counters, auth token validation, response cache) with TTL

### 5.2 Config Propagation

**Push via Postgres NOTIFY:**
- Sub-millisecond within a single Postgres instance
- Each data plane node maintains a persistent connection for LISTEN
- On notification: fetch changed config, validate, hot-reload affected routes
- Fallback: periodic poll every 30s as safety net (in case NOTIFY is missed)

**Scaling NOTIFY:**
- Postgres NOTIFY is connection-based. With PgBouncer, use session mode for LISTEN connections (not transaction mode)
- For >1000 gateway nodes: add a message broker (NATS) between Postgres and data plane. Control plane writes to Postgres and publishes to NATS. Data plane subscribes to NATS.

### 5.3 Distributed Rate Limiting Without Redis

**Approach 1: Centralized Postgres (recommended for <50 nodes)**
- All nodes write/read counters from Postgres
- UNLOGGED table for low latency
- PgBouncer for connection pooling
- Accuracy: exact (all nodes share state)

**Approach 2: Local + Periodic Sync (recommended for >50 nodes)**
- Each node maintains local counters in-memory
- Periodically (every 1-5 seconds) syncs to Postgres
- On sync: reads global total, adjusts local allowance
- Accuracy: approximate (within N * sync_interval of exact)
- No hot path dependency on Postgres

**Approach 3: NATS-based gossip (for multi-region)**
- Nodes broadcast counter increments via NATS
- Each node maintains approximate global count
- Postgres as source of truth for reconciliation

### 5.4 Multi-Region Deployment

```
Region A                          Region B
┌─────────────────┐              ┌─────────────────┐
│ Data Plane (N)  │              │ Data Plane (N)  │
│ Control Plane   │              │ Control Plane   │
│ Postgres Primary│──streaming──→│ Postgres Replica│
│ PgBouncer       │  replication │ PgBouncer       │
└─────────────────┘              └─────────────────┘
```

- Postgres streaming replication for read replicas in secondary regions
- Writes go to primary region; reads (config, rate limit checks) served locally
- For multi-region writes: Citus or native Postgres logical replication
- DNS-based routing (Route53, Cloudflare) to nearest region
- Rate limiting: per-region limits with global aggregation on a slower cadence

### 5.5 Edge Deployment Patterns

- Compile data plane as a single Go binary (no dependencies)
- Deploy to edge locations (Cloudflare Workers with Go via WASM, or fly.io)
- Edge nodes cache config locally, sync periodically
- Auth validation at edge (JWT verification, API key lookup from local cache)
- Forward to origin for complex processing

---

## 6. Internal Platform Architecture

### 6.1 Service Mesh Integration

FlexGateway should NOT try to be a service mesh. Instead, integrate with existing meshes:

**Istio compatibility:**
- Support Istio's `AuthorizationPolicy` for fine-grained access control
- Export telemetry in formats Istio understands (OpenTelemetry)
- Optional: implement as an Istio `WasmPlugin` for mesh-level AI gateway features

**Gateway API compatibility:**
- Implement K8s Gateway API spec (HTTPRoute, GRPCRoute, TCPRoute)
- This provides compatibility with any service mesh that supports Gateway API
- Kong Ingress Controller achieved 100% core conformance -- this is the bar

### 6.2 API Governance Engine

**OpenAPI linting:** Integrate Spectral (Stoplight, Apache 2.0) as a plugin. Run linting on API spec upload. Block deployment of non-compliant specs.

**Breaking change detection:** Compare OpenAPI spec versions. Flag removed endpoints, changed types, removed required fields. Use oasdiff (Go library, Apache 2.0) for programmatic diff.

**Contract testing:** Integrate Schemathesis or Pact as CI/CD plugins. Auto-generate test cases from OpenAPI specs. Run against staging before promotion.

### 6.3 Schema Registry

Store and version schemas in Postgres:
- OpenAPI specs (REST)
- Protobuf definitions (gRPC) -- integrate with Buf (Apache 2.0)
- AsyncAPI specs (event-driven)
- GraphQL schemas

```sql
CREATE TABLE schema_registry (
    id UUID PRIMARY KEY,
    api_id UUID NOT NULL,
    schema_type TEXT NOT NULL, -- 'openapi', 'protobuf', 'asyncapi', 'graphql'
    version TEXT NOT NULL,
    content TEXT NOT NULL,
    checksum TEXT NOT NULL,
    is_compatible BOOLEAN, -- backward compatibility check result
    created_at TIMESTAMPTZ DEFAULT now()
);
```

### 6.4 Traffic Management

**Canary/blue-green with Flagger or Argo Rollouts:**
- FlexGateway exposes traffic splitting via Gateway API HTTPRoute weights
- Flagger watches deployment metrics and auto-adjusts weights
- Custom metrics from FlexGateway analytics feed into the progressive delivery loop

---

## 7. External Platform Architecture

### 7.1 Multi-Tenant Developer Portal

**Multi-tenancy model in Postgres:**

Recommended: **Shared tables with Row-Level Security (RLS)**

```sql
-- Enable RLS
ALTER TABLE apis ENABLE ROW LEVEL SECURITY;

-- Policy: users can only see their org's APIs
CREATE POLICY org_isolation ON apis
    USING (org_id = current_setting('app.current_org_id')::uuid);

-- Set org context per request
SET app.current_org_id = 'org-uuid-here';
```

Why RLS over schema-per-tenant: simpler operations, easier migrations, works well up to thousands of tenants. Schema-per-tenant only needed for strict compliance requirements.

**For very large scale (>10K tenants):** Consider Citus extension for horizontal sharding by org_id.

### 7.2 API Key Lifecycle

```sql
CREATE TABLE api_keys (
    id UUID PRIMARY KEY,
    org_id UUID NOT NULL,
    key_hash TEXT NOT NULL, -- SHA-256 of the API key (never store plaintext)
    key_prefix TEXT NOT NULL, -- First 8 chars for identification (e.g., "fgw_live_")
    name TEXT,
    scopes TEXT[], -- allowed operations
    rate_limit_tier TEXT,
    expires_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_api_keys_hash ON api_keys(key_hash) WHERE revoked_at IS NULL;
```

Key operations: provision (generate + hash + store), rotate (create new + grace period on old), revoke (set revoked_at), validate (hash incoming key, lookup, check expiry/revocation).

### 7.3 Usage Metering and Billing Pipeline

```
Gateway Request
    → Emit usage event (async, non-blocking)
    → pgmq queue
    → Metering worker: aggregate events → OpenMeter
    → OpenMeter: compute usage per plan/tier
    → Stripe: generate invoice line items
```

**Integration with OpenMeter (Go, Apache 2.0):**
- Ingest usage events via OpenMeter's Go SDK
- Define meters (requests, tokens, data transfer)
- OpenMeter handles aggregation, entitlement enforcement, Stripe sync

**Can Postgres handle usage metering at scale?**
Yes, with TimescaleDB. At 10K events/second, that's ~864M events/day. TimescaleDB with compression handles this. For real-time balance queries, use continuous aggregates. The limiting factor is write throughput, which can be scaled with partitioning and connection pooling.

### 7.4 Webhook Delivery System

**Architecture:**
```
Event occurs → Write to webhook_queue (pgmq)
    → Webhook workers (pool of goroutines)
        → HTTP POST to subscriber URL
            → Success: mark delivered
            → Failure: requeue with exponential backoff + jitter
                → After N failures: move to DLQ
                → After 10 consecutive failures: disable webhook
```

**Key design decisions:**
- Decouple event creation from delivery (queue everything)
- Per-endpoint circuit breaker (not global)
- Exponential backoff with jitter: `delay = base * 2^attempt + random(0, base)`
- HMAC-SHA256 signatures on every payload
- Dead letter queue for manual review/replay
- Idempotency keys so subscribers can deduplicate

### 7.5 SDK Auto-Generation Pipeline

**Tooling options:**
- **openapi-generator** (Apache 2.0): 50+ language targets, community-maintained, quality varies
- **Speakeasy**: Commercial but free tier, high-quality SDKs, handles pagination/auth/retries
- **Stainless**: "Stripe-quality SDKs", used by Anthropic and Cloudflare
- **Fern**: Open-source spec format + SDK generation

**Pipeline:**
```
API spec uploaded → validate (Spectral) → store in schema registry
    → trigger SDK generation job (pgmq)
    → openapi-generator produces SDKs for configured languages
    → publish to package registries (npm, PyPI, Go modules)
    → update developer portal with download links
```

---

## 8. Backstage-Style Plugin Architecture

This is the critical architectural decision. FlexGateway's plugin system is its competitive moat.

### 8.1 Design Principles

1. **Core is minimal** -- the gateway kernel handles routing, config loading, and plugin lifecycle. Everything else is a plugin.
2. **Three plugin tiers:** compile-time Go (highest performance), gRPC (process isolation), WASM (language-agnostic, sandboxed)
3. **Plugin registry/marketplace** for discovery and installation
4. **Community plugins are first-class** -- same API as core plugins
5. **Enterprise plugins can be proprietary** -- loaded at runtime, not compiled in

### 8.2 Plugin Tiers

**Tier 1: Go Interface Plugins (compile-time)**
- Highest performance, zero overhead
- Implement Go interfaces defined by the Plugin SDK
- Compiled into the gateway binary
- Used for: core middleware (auth, rate limiting, routing), protocol handlers
- Similar to: Terraform providers, Traefik middleware

```go
// Plugin SDK interfaces
type RequestMiddleware interface {
    Name() string
    Priority() int
    ProcessRequest(ctx context.Context, req *Request) (*Request, error)
}

type ResponseMiddleware interface {
    Name() string
    Priority() int
    ProcessResponse(ctx context.Context, resp *Response) (*Response, error)
}

type ProviderPlugin interface {
    Name() string
    Configure(config map[string]interface{}) error
    Health() error
}
```

**Tier 2: gRPC Plugins (process-isolated)**
- Run as separate processes, communicate via gRPC (HashiCorp go-plugin pattern)
- Process isolation: crash in plugin doesn't crash gateway
- Used for: complex integrations, plugins that need their own dependencies
- Similar to: Terraform providers, Vault plugins, HashiCorp go-plugin

```go
// HashiCorp go-plugin pattern
// Plugin runs as subprocess, communicates via gRPC
// Gateway manages plugin lifecycle (start, health check, restart)
type GRPCPlugin struct {
    client *plugin.Client
    impl   PluginInterface
}
```

**Tier 3: WASM Plugins (sandboxed, polyglot)**
- Run inside wazero (pure Go WASM runtime, zero CGo)
- Plugins can be written in any language that compiles to WASM (Rust, Go/TinyGo, C, AssemblyScript)
- Sandboxed: no filesystem/network access except through host functions
- Used for: community plugins, untrusted third-party plugins, simple transformations
- Similar to: Envoy WASM filters, Traefik WASM plugins

**Performance comparison:**
| Tier | Latency Overhead | Isolation | Polyglot | Use Case |
|------|-----------------|-----------|----------|----------|
| Go interface | ~0ns | None | Go only | Core middleware |
| gRPC | ~0.1-1ms | Process | Any (with gRPC) | Complex integrations |
| WASM (wazero) | ~0.07ms (105ns/op) | Memory sandbox | Any→WASM | Community plugins |

**Note on WASM + Go:** The proxy-wasm Go SDK (TinyGo) has known memory issues. For Go WASM plugins, use standard Go's WASI support (available since Go 1.21) compiled with `GOOS=wasip1`. For non-Go plugins, Rust compiles to WASM cleanly. Wazero's AOT compiler delivers ~3x overhead vs native, which is acceptable for non-hot-path plugins.

### 8.3 Plugin Lifecycle

```
Discovery → Download → Validate → Install → Configure → Enable → Monitor → Update → Disable
```

1. **Discovery:** Browse plugin registry (hosted or self-hosted catalog)
2. **Download:** Pull plugin artifact (Go: source/binary, WASM: .wasm file, gRPC: container image)
3. **Validate:** Checksum verification, signature validation, compatibility check
4. **Install:** Place in plugin directory or register in Postgres
5. **Configure:** Set plugin-specific configuration via dashboard/CLI/CRD
6. **Enable:** Activate on specific APIs/routes or globally
7. **Monitor:** Health checks, resource usage, error rates
8. **Update:** Rolling update with fallback
9. **Disable:** Remove from middleware chain without uninstalling

### 8.4 Plugin SDK

The Plugin SDK provides:
- Interface definitions for all plugin types
- Testing utilities (mock gateway context, test requests/responses)
- Configuration helpers (typed config parsing)
- Logging, metrics, tracing integration
- Client libraries for accessing gateway services (config store, cache, auth)

```go
package flexgateway

// PluginDescriptor declares plugin metadata
type PluginDescriptor struct {
    Name        string
    Version     string
    Description string
    Author      string
    License     string
    Type        PluginType // Middleware, Provider, Analytics, Auth, etc.
    Tier        PluginTier // GoInterface, GRPC, WASM
    ConfigSchema json.RawMessage // JSON Schema for config validation
}

// PluginContext provides access to gateway services
type PluginContext interface {
    Logger() Logger
    Metrics() MetricsEmitter
    Config() ConfigStore
    Cache() CacheStore
    Auth() AuthChecker
}
```

### 8.5 Plugin Categories

| Category | Examples | Hot Path? |
|----------|----------|-----------|
| Auth providers | JWT, OAuth2, API key, mTLS, SAML | Yes |
| Rate limiters | Sliding window, token bucket, AI-token-aware | Yes |
| Transformers | Request/response modification, header injection | Yes |
| Protocol handlers | REST, gRPC, GraphQL, WebSocket, SSE | Yes |
| AI providers | OpenAI, Anthropic, Google, Mistral, local models | Yes |
| AI guardrails | PII detection, prompt injection, content filter | Yes |
| Analytics backends | Prometheus, OTel, ClickHouse, Datadog | No (async) |
| Log sinks | Loki, stdout, file, S3 | No (async) |
| Cache backends | Postgres, Redis, Dragonfly | Yes |
| Auth backends | Keycloak, Ory, Auth0, Okta | No (cached) |
| Authz engines | OpenFGA, OPA, Casbin, SpiceDB | Yes |
| Billing | OpenMeter, Stripe, Lago | No (async) |
| Portal themes | Custom UI themes for developer portal | No |
| Notifiers | Slack, PagerDuty, email, webhook | No (async) |

### 8.6 Plugin Registry

**Design:** A catalog service (like Backstage's software catalog) that tracks available plugins.

```sql
CREATE TABLE plugin_registry (
    id UUID PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    description TEXT,
    author TEXT NOT NULL,
    license TEXT NOT NULL,
    category TEXT NOT NULL,
    tier TEXT NOT NULL, -- 'go', 'grpc', 'wasm'
    latest_version TEXT NOT NULL,
    source_url TEXT,
    artifact_url TEXT,
    checksum TEXT NOT NULL,
    signature TEXT, -- cryptographic signature
    downloads INTEGER DEFAULT 0,
    verified BOOLEAN DEFAULT FALSE, -- FlexGateway team verified
    config_schema JSONB,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE plugin_versions (
    id UUID PRIMARY KEY,
    plugin_id UUID REFERENCES plugin_registry(id),
    version TEXT NOT NULL,
    min_gateway_version TEXT,
    artifact_url TEXT NOT NULL,
    checksum TEXT NOT NULL,
    changelog TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
```

### 8.7 Lessons from Existing Plugin Architectures

**Backstage:** Frontend+backend plugin separation. Backend plugins are microservices with their own DB access. Extension Points let plugins extend other plugins (modules are "plugins for plugins"). Key insight: services (logging, DB, config) are injected into plugins, not imported.

**Terraform (HashiCorp go-plugin):** Plugins run as subprocesses communicating via gRPC. Clean separation. Single binary distribution. Key insight: the gRPC protocol IS the plugin API. Version the protocol, not the implementation.

**Grafana:** React frontend plugins + Go backend plugins. Backend plugins use HashiCorp go-plugin. Key insight: separate data source plugins from panel plugins from app plugins.

**Envoy WASM:** proxy-wasm ABI defines host functions. Plugins are sandboxed. Key insight: define a minimal set of host functions that plugins can call, keep the ABI stable.

**Kong:** Lua plugins with a defined lifecycle (`:access()`, `:header_filter()`, `:body_filter()`, `:log()`). Key insight: lifecycle hooks at well-defined points in the request pipeline.

---

## 9. Authorization Architecture

### 9.1 Multi-Layer Auth Model

FlexGateway needs authorization at five levels:

| Level | What | Engine | Pattern |
|-------|------|--------|---------|
| Gateway auth | Who can call which API | JWT/OAuth2 validation + OPA | Middleware in data plane |
| Management auth | Who can manage which APIs | OpenFGA | Control plane API checks |
| Multi-tenant isolation | Org A can't see Org B | OpenFGA + Postgres RLS | Data + policy |
| Plugin auth | Which plugins can access what | OPA policies | Plugin SDK enforcement |
| AI-specific auth | Model access, token budgets | OpenFGA + custom rules | AI proxy middleware |

### 9.2 Recommended Stack

**Identity/Authentication:**
- **Primary:** Keycloak (Apache 2.0) or Ory Hydra + Kratos (Apache 2.0)
- Keycloak: full-featured IdP, OIDC/SAML, social login, user federation
- Ory: modular, headless, Go-native, better for API-first
- Wrapped as a swappable auth plugin

**Fine-Grained Authorization:**
- **Primary:** OpenFGA (Apache 2.0, CNCF sandbox, Go-native)
- Zanzibar-style relationship-based access control
- Handles RBAC, ABAC, and ReBAC in one model
- Go SDK available, gRPC API
- Relationship model:

```
// OpenFGA authorization model for FlexGateway
type organization
  relations
    define member: [user]
    define admin: [user]
    define billing_admin: [user]

type api
  relations
    define org: [organization]
    define owner: [user]
    define editor: [user, team#member]
    define viewer: [user, team#member, organization#member]
    define can_edit: owner or admin from org
    define can_view: viewer or editor or can_edit

type ai_model
  relations
    define org: [organization]
    define allowed_user: [user, team#member]
    define can_use: allowed_user or admin from org
```

**Policy Engine (Gateway-Level):**
- **Primary:** OPA / Rego (CNCF graduated, Go-native)
- Evaluate complex policies at request time
- Input: request metadata, user claims, API config
- Output: allow/deny + optional modifications
- Deploy as a sidecar or embed via Go library

### 9.3 Integration Pattern

```
Request arrives at gateway
    → Extract auth token (JWT, API key, mTLS cert)
    → Validate token (Keycloak/Ory via cached JWKS)
    → Extract claims (user_id, org_id, roles, scopes)
    → Check authorization:
        1. OPA: evaluate gateway policy (rate limit tier, IP allowlist, etc.)
        2. OpenFGA: check relationship (can user X access api Y?)
    → If authorized: proceed to backend
    → If denied: return 403 with reason
```

---

## 10. Kubernetes-Native Architecture

### 10.1 Gateway API Implementation

FlexGateway should implement the K8s Gateway API spec. This is the new standard replacing Ingress, and all major gateways are adopting it.

**Key resources to implement:**
- `GatewayClass` -- defines the FlexGateway controller
- `Gateway` -- defines a listener (port, protocol, TLS config)
- `HTTPRoute` -- HTTP routing rules (path, header matching, traffic splitting)
- `GRPCRoute` -- gRPC-specific routing
- `TCPRoute` / `TLSRoute` -- L4 routing

**Custom CRDs for FlexGateway-specific features:**
```yaml
# FlexGateway API definition CRD
apiVersion: flexgateway.io/v1alpha1
kind: APIDefinition
metadata:
  name: petstore-api
spec:
  name: Petstore API
  version: v1
  openAPISpec: |
    ... (inline or reference)
  auth:
    type: jwt
    issuer: https://auth.example.com
  rateLimit:
    requestsPerMinute: 1000
  ai:
    enabled: true
    models:
      - name: gpt-4
        budget:
          tokensPerDay: 100000
```

### 10.2 Operator Architecture

**Use Kubebuilder + controller-runtime** (the standard CNCF approach).

**What the operator manages:**
1. Gateway instance lifecycle (deploy, scale, upgrade, rollback)
2. Config sync: CRD changes → Postgres → data plane reload
3. Certificate rotation (delegate to cert-manager)
4. Database migrations (on operator upgrade)
5. Plugin installation (download artifacts, validate, register)
6. Health monitoring and self-healing

**Pattern: CRD → Operator → Postgres → Data Plane**
```
kubectl apply -f api-definition.yaml
    → K8s API server stores CRD in etcd
    → FlexGateway operator's reconcile loop fires
    → Operator validates CRD, transforms to internal config
    → Operator writes config to Postgres
    → Postgres NOTIFY fires
    → Data plane nodes reload config
```

This hybrid approach gives you:
- K8s-native UX for infra teams (kubectl, GitOps, Argo CD)
- Dashboard/CLI for API product teams
- Postgres as the single source of truth (not etcd)

### 10.3 Can Postgres Back CRDs Directly?

**Yes, via Kine.** Kine translates K8s etcd calls to SQL queries. K3s uses this in production. CRDs stored via Kine automatically persist in Postgres.

However, for FlexGateway this is unnecessary. The operator pattern (CRD → operator → Postgres) is simpler and more standard. Kine is for replacing etcd for the entire K8s cluster, which is a different concern.

### 10.4 CloudNativePG for Postgres Management

Use the CloudNativePG operator (CNCF sandbox) to manage the Postgres instance itself:
- Automated failover
- Backup to S3/GCS
- Point-in-time recovery
- Rolling upgrades
- Connection pooling (built-in PgBouncer)

This means FlexGateway's Helm chart can include CloudNativePG as a dependency, giving users a fully managed Postgres without external infrastructure.

### 10.5 Integrations

- **cert-manager:** Automatic TLS certificate provisioning and rotation
- **External Secrets Operator:** Sync secrets from Vault/AWS SM to K8s secrets
- **Flagger / Argo Rollouts:** Progressive delivery with FlexGateway metrics
- **Argo CD / Flux:** GitOps-driven configuration management
- **Prometheus Operator:** Auto-discover FlexGateway metrics endpoints

---

## 11. CNCF Strategy

### 11.1 Landscape Positioning

**Existing CNCF gateway/networking projects:**
- **Envoy** (graduated) -- proxy/data plane
- **APISIX** (? -- check current status)
- **Emissary-Ingress** (incubating) -- Envoy-based API gateway
- **Kgateway** (sandbox, accepted March 2025) -- K8s-native gateway
- **Contour** (incubating) -- Envoy-based ingress

**FlexGateway's differentiation:**
- NOT another Envoy wrapper -- Go-native, KrakenD/Lura-based
- AI gateway as first-class capability (none of the above have this)
- Plugin ecosystem as the primary value proposition
- Postgres-native (vs etcd dependency)
- Composition platform (integrates OSS tools vs building from scratch)

### 11.2 Graduation Path

**Sandbox requirements:**
- Apache 2.0 license
- Vendor-neutral governance
- 2 TOC sponsors
- Clear project scope that fits CNCF mission
- Presentation to TOC

**Incubating requirements (within ~2 years):**
- Healthy number of committers from multiple organizations
- Ongoing flow of commits and contributions
- Clear versioning scheme
- Documented security processes
- Core Infrastructure Initiative Best Practices Badge

**Graduated requirements:**
- Committers from at least 2 organizations
- CII Best Practices Badge maintained
- Independent third-party security audit published
- Public list of production adopters

### 11.3 Design for CNCF from Day 1

- Apache 2.0 license on all core code
- Vendor-neutral naming and branding
- GOVERNANCE.md, CONTRIBUTING.md, CODE_OF_CONDUCT.md
- CLA or DCO for contributions
- OpenTelemetry native (CNCF graduated project)
- Gateway API conformance (K8s standard)
- Plugin ecosystem drives community contribution (the Kubernetes model)

---

## 12. Technology Stack Recommendations

### 12.1 Language: Go (exclusively)

Go for everything. Rationale:
- KrakenD/Lura is Go -- the fork base
- Kubernetes ecosystem is Go (operator, controller-runtime, client-go)
- CNCF ecosystem is predominantly Go
- HashiCorp go-plugin for process-isolated plugins
- wazero for WASM runtime (pure Go, no CGo)
- Excellent concurrency model for proxy workloads
- Single binary deployment

### 12.2 Full Stack

| Layer | Technology | License |
|-------|-----------|---------|
| Gateway core | KrakenD CE fork (Lura framework) | Apache 2.0 |
| Control plane API | Go + chi or gin + gRPC | - |
| K8s operator | Kubebuilder + controller-runtime | Apache 2.0 |
| Default datastore | PostgreSQL (swappable: MySQL, CockroachDB) | PostgreSQL / Apache 2.0 |
| Graph store | Dgraph or CayleyGraph (swappable) | Apache 2.0 |
| DB operator (K8s) | CloudNativePG (default) | Apache 2.0 |
| Connection pooling | PgBouncer (default) | ISC |
| Dashboard | Next.js + TypeScript + Tailwind + shadcn/ui | MIT |
| Developer portal | Next.js + Scalar | MIT |
| API docs | Scalar | MIT |
| Identity | Keycloak or Ory (Hydra + Kratos) | Apache 2.0 |
| Authorization | OpenFGA | Apache 2.0 |
| Policy engine | Kyverno (K8s-native) + OPA (gateway-level) | Apache 2.0 |
| Observability | Grafana stack: Grafana + Prometheus + Loki + Tempo + Mimir | AGPL (Grafana) / Apache 2.0 |
| WAF | Coraza (Go-native, OWASP) | Apache 2.0 |
| Usage metering | OpenMeter | Apache 2.0 |
| Payments | Stripe API | N/A |
| Message queue | pgmq (Postgres-native) | Apache 2.0 |
| Job orchestration | Temporal (if needed) | MIT |
| Schema tools | Spectral (linting), Buf (protobuf) | Apache 2.0 |
| SDK generation | openapi-generator | Apache 2.0 |
| CI/CD | Argo CD / Flux | Apache 2.0 |
| Secrets | External Secrets Operator | Apache 2.0 |
| Certificates | cert-manager | Apache 2.0 |
| WASM runtime | wazero | Apache 2.0 |
| Plugin RPC | HashiCorp go-plugin | MPL 2.0 |
| Container | Docker, K8s, Helm | Various |

### 12.3 Build and Deployment

- **Binary:** Single Go binary for data plane, single binary for control plane
- **Container:** Multi-stage Docker build, distroless base image
- **Helm chart:** Includes FlexGateway + CloudNativePG + cert-manager dependencies
- **CLI:** `flexctl` -- Go CLI for config management, plugin management, debugging

### 12.4 Testing Strategy

| Layer | Tool | What |
|-------|------|------|
| Unit | Go testing + testify | Business logic, middleware chain |
| Integration | testcontainers-go | Postgres, plugin loading |
| E2E | Go test + httptest | Full request lifecycle |
| Load | k6 (Go-based) | Performance benchmarks |
| Contract | Schemathesis | API spec conformance |
| Conformance | Gateway API conformance suite | K8s Gateway API compliance |
| Security | gosec + trivy | Static analysis, CVE scanning |
| Plugin | Plugin SDK test harness | Plugin interface conformance |

---

## 13. Build vs Buy vs Fork Decision Matrix

| Component | Decision | Reasoning |
|-----------|----------|-----------|
| API Gateway core | **Fork** KrakenD CE | Mature Go gateway, Apache 2.0, Lura framework is modular |
| Control plane | **Build** | Custom, DB-agnostic, plugin-aware. No OSS matches the vision |
| K8s operator | **Build** (on Kubebuilder) | Standard tooling, custom reconciliation logic |
| Plugin SDK | **Build** | Core differentiator, must be custom |
| WASM runtime | **Use** wazero | Pure Go, Apache 2.0, well-maintained |
| Plugin RPC | **Use** HashiCorp go-plugin | Battle-tested, MPL 2.0 compatible |
| Developer portal | **Build** (Next.js) | Needs custom branding, API key management, analytics |
| API docs renderer | **Use** Scalar | MIT, best-in-class, embed in portal |
| Admin dashboard | **Build** (Next.js) | Custom UI for plugin management, AI gateway, analytics |
| Identity/Auth | **Integrate** Keycloak or Ory | Don't build an IdP. Wrap as swappable plugin |
| Authorization | **Integrate** OpenFGA | CNCF sandbox, Go-native, perfect fit |
| Policy engine | **Integrate** OPA | CNCF graduated, Go library available |
| Rate limiter | **Build** (DB-agnostic) | Core to the gateway, needs AI-token-awareness |
| Analytics | **Integrate** OTel + Prometheus + Grafana | Standard stack, don't reinvent |
| Usage metering | **Integrate** OpenMeter | Go, Apache 2.0, Stripe integration built-in |
| AI LLM proxy | **Build** (reference Portkey/llm-proxy) | Core differentiator, needs deep gateway integration |
| Semantic cache | **Build** (vector store block) | Abstract over pgvector, Qdrant, etc. |
| Ontology graph | **Build** (on Dgraph or CayleyGraph) | Core differentiator, abstract behind interface |
| WAF | **Integrate** Coraza | Go-native, Apache 2.0, OWASP CRS compatible |
| Governance/Policy | **Integrate** Kyverno + OPA | CNCF projects, K8s-native + gateway-level |
| Agent sandbox | **Use** wazero (WASM) | Sub-ms isolation for agent tool calls |
| AI guardrails | **Integrate** as plugins | Guardrails AI, NeMo -- wrap as WASM/gRPC plugins |
| AI observability | **Integrate** Langfuse | Self-hosted, captures traces/evals |
| Schema registry | **Build** (Postgres) | Simple CRUD + versioning + compatibility checks |
| Contract testing | **Integrate** Schemathesis/Pact | CI/CD plugin, not core |
| Webhook delivery | **Build** (pgmq-based) | Simple, needs tight integration with event system |
| SDK generation | **Integrate** openapi-generator | Standard tool, run as job |
| Search | **Integrate** Meilisearch or Typesense | For plugin/API search in portal |
| Postgres management | **Use** CloudNativePG operator | CNCF sandbox, handles HA/backup/failover |

---

## 14. OSS Component Integration Matrix

For each candidate OSS component:

### Gateway Core: KrakenD CE
- **License:** Apache 2.0 -- compatible
- **Go SDK:** IS Go
- **Integration:** Fork and extend
- **Maturity:** Mature, active development
- **Swappable:** No (this is the core)

### Identity: Keycloak
- **License:** Apache 2.0 -- compatible
- **Go SDK:** gocloak (community Go client)
- **Integration:** API call (external service), sidecar in K8s
- **Maturity:** Very mature, large community, CNCF incubating candidate
- **Swappable:** Yes, behind auth plugin interface

### Identity Alternative: Ory (Hydra + Kratos)
- **License:** Apache 2.0 -- compatible
- **Go SDK:** Native Go, official Go client
- **Integration:** API call or embed (Go libraries)
- **Maturity:** Mature, growing community
- **Swappable:** Yes, same auth plugin interface

### Authorization: OpenFGA
- **License:** Apache 2.0 -- compatible
- **Go SDK:** Official Go SDK
- **Integration:** API call (external service) or embed
- **Maturity:** CNCF sandbox (Nov 2025 incubating), active development
- **Swappable:** Yes, behind authz plugin interface (could swap for SpiceDB, Casbin)

### Policy Engine: OPA
- **License:** Apache 2.0 -- compatible
- **Go SDK:** Go library (embed Rego engine)
- **Integration:** Embed as Go library (fastest) or sidecar
- **Maturity:** CNCF graduated, very mature
- **Swappable:** Yes, behind policy plugin interface

### Observability: OpenTelemetry
- **License:** Apache 2.0 -- compatible
- **Go SDK:** Official Go SDK
- **Integration:** Embed (instrumentation) + OTel Collector sidecar
- **Maturity:** CNCF graduated (parts), very active
- **Swappable:** OTel is the standard, exporters are swappable

### Usage Metering: OpenMeter
- **License:** Apache 2.0 -- compatible
- **Go SDK:** Official Go SDK
- **Integration:** API call + event ingestion
- **Maturity:** Growing, well-funded startup backing
- **Swappable:** Yes, behind metering plugin interface

### WASM Runtime: wazero
- **License:** Apache 2.0 -- compatible
- **Go SDK:** IS Go
- **Integration:** Embed as Go library
- **Maturity:** Mature, backed by Tetrate
- **Swappable:** No (runtime infrastructure)

### Plugin RPC: HashiCorp go-plugin
- **License:** MPL 2.0 -- compatible with Apache 2.0 umbrella (can use but not relicense)
- **Go SDK:** IS Go
- **Integration:** Embed as Go library
- **Maturity:** Very mature, used by Terraform/Vault/Nomad
- **Swappable:** No (infrastructure)

### Postgres Operator: CloudNativePG
- **License:** Apache 2.0 -- compatible
- **Go SDK:** K8s CRDs
- **Integration:** Helm dependency
- **Maturity:** CNCF sandbox, very active, production-grade
- **Swappable:** Yes (could use Crunchy PGO or Zalando postgres-operator)

### AI Observability: Langfuse
- **License:** MIT -- compatible
- **Go SDK:** REST API (no official Go SDK, but API is simple)
- **Integration:** API call for trace ingestion
- **Maturity:** Growing rapidly, MIT, self-hostable
- **Swappable:** Yes, behind AI observability plugin interface

---

## 15. Architecture Summary

```
                    ┌─────────────────────────────────────────┐
                    │           FlexGateway Platform           │
                    ├─────────────────────────────────────────┤
                    │                                         │
 ┌──────────┐      │  ┌───────────────────────────────────┐  │
 │ Dashboard │──────┼──│        Control Plane (Go)         │  │
 │ (Next.js) │      │  │  ┌─────┐ ┌─────┐ ┌───────────┐  │  │
 └──────────┘      │  │  │ API │ │ CLI │ │ K8s Oper. │  │  │
 ┌──────────┐      │  │  └──┬──┘ └──┬──┘ └─────┬─────┘  │  │
 │ Dev Portal│──────┼──│     │       │           │        │  │
 │ (Next.js) │      │  │     └───────┴─────┬─────┘        │  │
 └──────────┘      │  │                    │              │  │
                    │  │              ┌─────▼──────┐       │  │
                    │  │              │ PostgreSQL  │       │  │
                    │  │              │ (Config,    │       │  │
                    │  │              │  Analytics, │       │  │
                    │  │              │  Cache,     │       │  │
                    │  │              │  Queue,     │       │  │
                    │  │              │  Auth)      │       │  │
                    │  │              └─────┬──────┘       │  │
                    │  │                    │ NOTIFY       │  │
                    │  └────────────────────┼──────────────┘  │
                    │                       │                 │
                    │  ┌────────────────────▼──────────────┐  │
                    │  │       Data Plane (Go/Lura)        │  │
                    │  │                                   │  │
                    │  │  ┌─────────────────────────────┐  │  │
                    │  │  │     Plugin Chain             │  │  │
                    │  │  │                             │  │  │
                    │  │  │  Auth → RateLimit → Guard   │  │  │
                    │  │  │  → Transform → Route →      │  │  │
                    │  │  │  → AI Proxy → Cache →       │  │  │
                    │  │  │  → Log → Meter              │  │  │
                    │  │  └─────────────────────────────┘  │  │
                    │  │                                   │  │
                    │  │  Plugin Tiers:                    │  │
                    │  │  [Go] [gRPC] [WASM/wazero]       │  │
                    │  └───────────────────────────────────┘  │
                    │                                         │
                    │  ┌───────────────────────────────────┐  │
                    │  │     Plugin Ecosystem               │  │
                    │  │  ┌────────┐ ┌────────┐ ┌────────┐│  │
                    │  │  │Keycloak│ │OpenFGA │ │  OPA   ││  │
                    │  │  └────────┘ └────────┘ └────────┘│  │
                    │  │  ┌────────┐ ┌────────┐ ┌────────┐│  │
                    │  │  │  OTel  │ │OpenMetr│ │Langfuse││  │
                    │  │  └────────┘ └────────┘ └────────┘│  │
                    │  │  ┌────────┐ ┌────────┐ ┌────────┐│  │
                    │  │  │ Scalar │ │Spectral│ │ pgmq   ││  │
                    │  │  └────────┘ └────────┘ └────────┘│  │
                    │  └───────────────────────────────────┘  │
                    └─────────────────────────────────────────┘
```

**Key architectural insight:** FlexGateway is an operating system for APIs and AI Agents. The core is a microkernel -- routing, plugin lifecycle, ontology graph. Every feature is a hot-swappable Lego block. The plugin/block ecosystem is the moat. The ontology graph is the brain. Graph RAG makes it AI-native. CNCF membership amplifies the ecosystem effect.

---

## 16. Ontology Graph -- The Platform Brain

### 16.1 Palantir Foundry Ontology Model (Reference Architecture)

Palantir's Ontology is an operational layer that maps real-world entities and their relationships:

**Semantic Layer (Nouns):**
- **Object Types** -- entities like APIs, Services, Teams, Consumers, Models
- **Properties** -- attributes of each object (name, version, status, created_at)
- **Link Types** -- relationships between objects (owns, subscribes-to, depends-on, applies-to)

**Kinetic Layer (Verbs):**
- **Action Types** -- operations that change state (Deploy API, Rotate Key, Apply Policy)
- **Functions** -- business logic with arbitrary complexity

**FlexGateway's Ontology objects:**
```
Organization
├── Teams → Members (roles: dev, pm, sre, admin)
├── APIs → Versions → Endpoints → Schemas
├── Services → Dependencies
├── Consumers → API Keys → Subscriptions → Usage
├── Partners → Integrations → Revenue Share
├── Plugins → Versions → Dependencies → Compatibility
├── AI Models → Provider, Cost, Performance, Policies, Usage
├── Policies → Applies-to targets, conditions, effects
├── Certificates → Bound-to services
├── Secrets → Used-by services/plugins
└── Infrastructure → Clusters → Gateways → Health
```

**Every entity is queryable:** "Show me all APIs owned by Team X that use Model Y and have no rate limit policy" is a graph traversal, not a complex SQL join.

### 16.2 Graph Database Selection

For a Go-native, CNCF-aligned platform:

| Database | Language | License | Pros | Cons |
|----------|----------|---------|------|------|
| **Dgraph** | Go | Apache 2.0 | Native GraphQL, distributed, ACID, Go-native | Complex operations, smaller community than Neo4j |
| **CayleyGraph** | Go | Apache 2.0 | Google-inspired, RDF support, embeddable, modular | Smaller community, less mature at scale |
| **Apache AGE** | C (Postgres ext) | Apache 2.0 | Graph ON Postgres, Cypher query language | Postgres-coupled (contradicts DB-agnostic) |
| **FalkorDB** | C | Server Side PL | Redis-based, very fast | Not Go-native, license concerns |
| **Neo4j** | Java | GPL (community) | Most mature, largest ecosystem | Java, GPL license incompatible |

**Recommendation:** Abstract the graph store behind an interface (like everything else). Default implementation: **Dgraph** (Go-native, Apache 2.0, GraphQL API, distributed, ACID). Alternative: CayleyGraph for simpler deployments (embeddable into the control plane binary).

```go
type OntologyStore interface {
    // Object CRUD
    CreateObject(ctx context.Context, obj Object) error
    GetObject(ctx context.Context, kind string, id string) (Object, error)
    UpdateObject(ctx context.Context, obj Object) error
    DeleteObject(ctx context.Context, kind string, id string) error

    // Relationship management
    CreateLink(ctx context.Context, link Link) error
    GetLinks(ctx context.Context, objectID string, linkType string) ([]Link, error)
    DeleteLink(ctx context.Context, link Link) error

    // Graph traversal
    Traverse(ctx context.Context, query GraphQuery) ([]Object, error)
    ShortestPath(ctx context.Context, from string, to string) ([]Object, error)
    ImpactAnalysis(ctx context.Context, objectID string) ([]Object, error)

    // Search
    Search(ctx context.Context, query string, filters map[string]string) ([]Object, error)
}
```

### 16.3 Ontology as Single Source of Truth

Every component reads from and writes to the ontology:
- Control plane writes API definitions, policies, team structures
- Data plane reads routing config, auth rules, rate limits (derived from ontology)
- Dashboard queries the ontology for personalized views
- K8s operator syncs CRDs to/from the ontology
- AI agent reasons over the ontology for Graph RAG

**Reconciliation loop (K8s controller pattern applied to everything):**
```
Desired state (ontology graph) vs Actual state (K8s, metrics, gateway config)
    → Detect drift
    → Auto-remediate (scale, reconfigure, alert)
    → Update ontology with actual state
```

---

## 17. Graph RAG -- AI-Native Intelligence

### 17.1 How Graph RAG Works

Traditional RAG: embed documents, vector search, feed to LLM. Gets similarity-matched chunks. Misses relationships and structure.

Graph RAG: structured knowledge graph, traverse relationships, assemble structured context, feed to LLM. Gets relationally-connected, hierarchical context.

Microsoft's GraphRAG (open source, Python) process:
1. Slice corpus into TextUnits
2. Extract entities, relationships, key claims
3. Build knowledge graph
4. Create community summaries at different hierarchy levels
5. At query time: traverse graph, pull relevant communities, assemble context

### 17.2 FlexGateway Graph RAG Architecture

The ontology graph IS the knowledge base. No separate document indexing needed -- the graph is the structure.

**Query: "Why is the payment API slow?"**
1. Traverse: payment-api → depends-on → auth-service → uses → gpt-4o-model
2. Pull live metrics from Grafana for each node in the path
3. Check recent incidents on connected services
4. Check recent config changes (ontology audit log)
5. Assemble structured context:
   ```
   payment-api: latency p95=450ms (normal: 120ms), error_rate=2.1%
   auth-service: latency p95=380ms (normal: 50ms) ← ANOMALY
   gpt-4o-model: latency=normal, token_usage=normal
   Recent: auth-service deployed new version 2h ago
   ```
6. Feed to LLM: precise diagnosis, not generic troubleshooting

**Query: "What breaks if I deprecate endpoint /v1/users?"**
1. Traverse: /v1/users → consumed-by → [list of consumers]
2. For each consumer: check last call timestamp, dependency criticality
3. Assemble impact report with specific affected teams and services

### 17.3 Real-Time Graph Updates

The ontology must stay current:
- **K8s watchers** → pod events, deployment changes → graph updates
- **Gateway request logs** → traffic patterns, new consumer discovery → graph enrichment
- **Grafana/Prometheus** → periodic metric snapshots → graph annotations
- **CI/CD events** → deployment tracking → graph updates
- **User actions** → audit trail → graph edges

### 17.4 Personalization via Graph

Each user/team has a context profile in the graph. The dashboard and AI responses are personalized:

| Persona | Their Graph View | What They See |
|---------|-----------------|---------------|
| Platform Eng | Infrastructure → Gateways → Health | Cluster status, scaling alerts |
| Developer | Teams → APIs → Endpoints | My APIs, my docs, my test results |
| SRE | Services → Dependencies → Metrics | Blast radius, runbooks, incidents |
| Product Manager | APIs → Consumers → Usage | Adoption, revenue, growth |
| External Developer | APIs (public) → Schemas → Sandbox | API catalog, docs, my keys |
| Customer | Consumer → Subscriptions → Metrics | Usage dashboard, billing, SLA |

---

## 18. Multi-Protocol Architecture

### 18.1 Protocol Support Matrix

FlexGateway must handle ALL protocols as first-class citizens:

| Protocol | Transport | Schema | Encoding |
|----------|-----------|--------|----------|
| REST | HTTP/1.1, HTTP/2, HTTP/3 | OpenAPI | JSON, XML |
| GraphQL | HTTP, WebSocket | GraphQL SDL | JSON |
| gRPC | HTTP/2 | Protobuf | Protocol Buffers |
| SOAP | HTTP | WSDL | XML |
| WebSocket | TCP (upgrade from HTTP) | Custom | JSON, Binary |
| SSE | HTTP | Custom | text/event-stream |
| AsyncAPI | MQTT, AMQP, NATS, Kafka | AsyncAPI | Various |
| JSON-RPC | HTTP, WebSocket | JSON Schema | JSON |
| **MCP** | HTTP (JSON-RPC 2.0), STDIO | MCP manifest | JSON |
| **A2A** | HTTP, SSE, gRPC | Agent Card (JSON) | JSON |

### 18.2 MCP as First-Class Protocol

**MCP (Model Context Protocol)** was created by Anthropic (Nov 2024), donated to the Linux Foundation's Agentic AI Foundation (Dec 2025). 97M+ monthly SDK downloads, 10,000+ production servers.

**Architecture:** JSON-RPC 2.0 over HTTP streaming or STDIO. Clients (AI agents) connect to servers (tools/data sources). Servers expose resources (data), tools (functions), and prompts.

**FlexGateway as MCP Gateway:**
- Proxy MCP traffic between AI agents and tool servers
- Apply auth, rate limiting, observability to MCP calls
- MCP tool discovery through the ontology graph
- Token budget enforcement for MCP tool calls
- Agent identity and authorization via OpenFGA

**FlexGateway as MCP Server:**
- Expose the entire platform as MCP tools
- AI agents can manage APIs, deploy changes, query analytics through MCP
- The ontology graph becomes queryable via MCP
- Example MCP tools: `list_apis`, `get_api_health`, `deploy_api`, `query_ontology`

### 18.3 A2A as First-Class Protocol

**A2A (Agent2Agent)** was created by Google (April 2025), donated to Linux Foundation. 150+ supporting organizations. Version 0.3 adds gRPC support.

**Architecture:** HTTP + SSE + JSON-RPC. Client agents send tasks to remote agents. Agent Cards (JSON) describe agent capabilities. Task lifecycle: submitted → working → input-required → completed/failed.

**FlexGateway as A2A Router:**
- Route messages between agents
- Agent discovery and registry (Agent Cards in ontology graph)
- Agent authentication and authorization (OpenFGA)
- Agent-to-agent traffic monitoring, rate limiting, observability
- Multi-agent workflow orchestration

**Agent Mesh concept:** Like a service mesh for AI agents. FlexGateway manages agent-to-agent communication the same way a service mesh manages service-to-service communication. mTLS between agents, circuit breaking, load balancing, observability -- all applied to agent traffic.

### 18.4 Protocol as a Block

Each protocol handler is a plugin block:

```go
type ProtocolBlock interface {
    // Protocol identification
    Name() string
    SupportedTransports() []Transport // HTTP, HTTP2, TCP, WebSocket, etc.

    // Request handling
    CanHandle(req *http.Request) bool
    ParseRequest(ctx context.Context, req *http.Request) (*GatewayRequest, error)
    WriteResponse(ctx context.Context, resp *GatewayResponse, w http.ResponseWriter) error

    // Schema
    SchemaType() string // "openapi", "graphql", "protobuf", "mcp", "a2a"
    ValidateSchema(schema []byte) error
}
```

---

## 19. Enterprise Architecture

### 19.1 Security

**WAF integration:** Coraza (Go-native, Apache 2.0, OWASP project). ModSecurity-compatible ruleset. Embeddable as a Go library. Supports OWASP Core Rule Set v4 for SQLi, XSS, code injection, shellshock, bot detection.

**DLP (Data Loss Prevention):**
- Microsoft Presidio (MIT, Python) -- PII detection, integrate via gRPC plugin
- Custom Go regex-based PII detection for hot path (SSN, credit cards, emails)
- AI-specific DLP: prevent sensitive data from reaching external LLMs
- Prompt injection detection (pattern matching + ML classifier)

**OWASP API Security Top 10 coverage:**
- Broken Object Level Authorization → OpenFGA
- Broken Authentication → Keycloak/Ory
- Broken Object Property Level Authorization → OpenFGA + OPA policies
- Unrestricted Resource Consumption → Rate limiting blocks
- Broken Function Level Authorization → OpenFGA
- Server Side Request Forgery → WAF + URL allowlisting
- Security Misconfiguration → Policy-as-code (Kyverno)
- Lack of Protection → mTLS + WAF
- Improper Inventory Management → Ontology graph tracks everything
- Unsafe Consumption of APIs → Schema validation

### 19.2 Governance

**API Lifecycle State Machine:**
```
Draft → Review → Published → Deprecated → Retired
  ↑       ↓                      ↓
  └── Rejected              Sunset (grace period)
```

Each transition is an Action in the ontology. Transitions can require approvals (via OpenFGA relationship checks). All transitions are audit-logged.

**Policy-as-Code:** Kyverno (CNCF incubating, Go-native, K8s-native). Define policies as K8s resources. Validate, mutate, and generate resources. Apply to API definitions, gateway configs, plugin installations.

**Breaking change detection:** oasdiff (Go, Apache 2.0) for programmatic OpenAPI diff. Integrated into CI/CD and the governance pipeline.

### 19.3 GDPR and Privacy

- Data residency enforcement: route traffic based on geo headers to region-specific backends
- Right to erasure: graph traversal to find all data associated with a user, cascade delete
- Consent tracking: ontology links between consumers and data processing agreements
- Anonymization at gateway level: PII redaction in request/response logging

### 19.4 Multi-Tenancy

**Isolation model:** Each tenant is a subgraph in the ontology with K8s namespace isolation.

- **Data isolation:** Database-per-tenant or schema-per-tenant (configurable)
- **Network isolation:** K8s NetworkPolicy per tenant namespace
- **Compute isolation:** Optional dedicated gateway instances per tenant
- **Config isolation:** Separate plugin configs, policies per tenant
- **Noisy neighbor prevention:** Per-tenant resource quotas (CPU, memory, request rate)
- **Cross-tenant features:** Public API marketplace, shared plugins (opt-in)

**K8s multi-tenancy tools:** vcluster (virtual clusters per tenant), Capsule (lightweight multi-tenancy), Hierarchical Namespaces.

---

## 20. Self-Healing Architecture (Netflix-Grade)

### 20.1 Self-Healing Patterns

| Pattern | Implementation |
|---------|---------------|
| Circuit breaker | Per-upstream circuit breaker with configurable thresholds (Go: sony/gobreaker) |
| Automatic failover | Health checks (HTTP, TCP, gRPC) → reroute in <1s |
| Auto-scaling | HPA + KEDA (event-driven: scale on queue depth, request rate) |
| Self-repairing state | K8s restarts crashed pods, config reloads from ontology |
| Automatic rollback | Canary analysis (Flagger) → auto-rollback on degradation |
| Bulkhead | Isolate per-API goroutine pools, per-tenant resource limits |
| Back-pressure | Return 429/503 cleanly when overloaded, never queue infinitely |
| Retry + backoff + jitter | Configurable per-route: `delay = base * 2^attempt + random(0, base)` |
| Feature flags | Kill-switch any plugin/block without restart |

### 20.2 Chaos Engineering

Integrate LitmusChaos (CNCF incubating) or Chaos Mesh for:
- Pod failure injection
- Network partition simulation
- Latency injection on upstream calls
- Resource stress testing
- Gateway node crash recovery testing

### 20.3 Reconciliation Loop

The ontology graph knows the DESIRED STATE. The reconciliation controller compares against ACTUAL STATE:

```
Ontology says: payment-api should have 3 replicas, rate limit 1000/min
Actual: 2 replicas running, no rate limit policy applied
Action: Scale to 3, apply rate limit policy
Result: Update ontology with reconciliation timestamp
```

This is the K8s controller pattern applied to the entire API platform, not just K8s resources.

### 20.4 Scale Requirements

- Design for millions of requests per second
- Sub-millisecond added gateway latency
- 99.99% uptime target (52 minutes downtime/year max)
- Multi-region active-active
- Zero-downtime deployments
- Graceful degradation (degrade features, never crash)

**Go-specific performance patterns:**
- Goroutine-per-request (Go handles millions of goroutines)
- Connection multiplexing with HTTP/2
- Zero-allocation hot paths (sync.Pool for buffer reuse)
- pprof for continuous profiling
- Request coalescing for identical concurrent requests

---

## 21. Lego Block Architecture (Hot-Swappable)

### 21.1 Configuration-Only Swaps

Changing a block is a config change, not a code change:

```yaml
# Before
auth:
  block: openfga
  config:
    store_id: "abc123"

# After (change YAML, gateway hot-reloads, zero downtime)
auth:
  block: auth0
  config:
    domain: "myapp.auth0.com"
    client_id: "xyz"
```

### 21.2 Block Interface Contracts

All blocks implementing the same capability satisfy the same interface:

```go
type AuthBlock interface {
    ValidateToken(ctx context.Context, token string) (*Identity, error)
    IssueToken(ctx context.Context, claims Claims) (string, error)
    RevokeToken(ctx context.Context, token string) error
    IntrospectToken(ctx context.Context, token string) (*Claims, error)
}

type RateLimitBlock interface {
    Check(ctx context.Context, key string, limit Limit) (*Decision, error)
    Configure(ctx context.Context, policy RateLimitPolicy) error
}

type AIProviderBlock interface {
    Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
    Stream(ctx context.Context, req CompletionRequest) (<-chan StreamChunk, error)
    Embed(ctx context.Context, text string, model string) ([]float32, error)
    ListModels(ctx context.Context) ([]Model, error)
}

type ObservabilityBlock interface {
    EmitMetric(ctx context.Context, metric Metric) error
    EmitLog(ctx context.Context, entry LogEntry) error
    EmitTrace(ctx context.Context, span Span) error
}

type CacheBlock interface {
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
}

type StorageBlock interface {
    // Database-agnostic storage interface
    Query(ctx context.Context, query Query) (*Result, error)
    Execute(ctx context.Context, stmt Statement) error
    Migrate(ctx context.Context, migrations []Migration) error
}
```

If a block doesn't satisfy the interface, it doesn't load.

### 21.3 Block Dependency Graph

The ontology tracks block compatibility:
- `auth-keycloak` requires `secret-vault` or `secret-k8s`
- `ratelimit-redis` requires a Redis connection
- `ai-semantic-cache` requires an embedding model block

When swapping blocks, the system validates the dependency graph automatically and warns about capability gaps.

### 21.4 Block Categories

```
Foundation Blocks (core, always present):
├── Gateway Kernel (routing, protocol handling)
├── Ontology Graph (all objects, relationships, state)
├── Plugin/Block Runtime (lifecycle, loading, health)
└── Config Manager (CRD, API, file-based config)

Protocol Blocks:
├── REST, GraphQL, gRPC, SOAP, WebSocket, SSE
├── MCP (Model Context Protocol)
├── A2A (Agent-to-Agent)
└── AsyncAPI (Kafka, NATS, MQTT, AMQP)

Security Blocks:
├── Auth (Keycloak / Ory / Zitadel / Dex / custom)
├── AuthZ (OpenFGA / OPA / Casbin / Cedar)
├── WAF (Coraza / custom)
├── DLP (Presidio / custom)
├── mTLS (cert-manager)
└── Secrets (Vault / ESO / K8s secrets)

Traffic Blocks:
├── Rate Limit (in-memory / Redis / DB-backed)
├── Circuit Breaker, Load Balancer, Retry, Timeout
├── Cache (in-memory / Redis / semantic)
└── Request Coalescing

AI Blocks:
├── LLM Router (cost, latency, capability routing)
├── Prompt Manager, Token Budget, Guardrails
├── Semantic Cache (pgvector / Qdrant / custom)
└── AI Observability (Langfuse / Helicone)

Observability Blocks:
├── Metrics (Prometheus), Logging (Loki), Tracing (Tempo)
├── Dashboard (Grafana), Alerting (Alertmanager)
└── AI Observability (Langfuse)

Business Blocks:
├── Metering (OpenMeter), Billing (Stripe / custom)
├── Developer Portal, API Docs (Scalar / Redoc)
├── SDK Generation, Marketplace
└── Webhook Delivery

Governance Blocks:
├── Policy (Kyverno / OPA), Audit Trail
├── API Lifecycle, Compliance (GDPR / HIPAA / SOC2)
├── Schema Registry, Breaking Change Detection
└── Contract Testing

Storage Blocks:
├── Postgres, MySQL, CockroachDB
├── Graph DB (Dgraph / Cayley)
└── Queue (pgmq / NATS / custom)
```

### 21.5 Block Manifest

```yaml
apiVersion: flexgateway.io/v1
kind: Block
metadata:
  name: auth-keycloak
  version: 1.2.0
  category: security
  author: flexgateway-community
spec:
  interface: AuthBlock
  runtime: native-go  # or wasm, grpc
  config:
    keycloak_url: { type: string, required: true }
    realm: { type: string, required: true }
  dependencies:
    - block: secret-vault
      optional: true
  compatibility:
    flexgateway: ">=1.0.0"
  resources:
    cpu: 50m
    memory: 64Mi
```

### 21.6 Precedents for Hot-Swap Architecture

| System | Swap Mechanism | What Swaps |
|--------|---------------|------------|
| Terraform providers | go-plugin (gRPC subprocess) | Cloud providers (AWS ↔ GCP) |
| K8s CSI | gRPC interface | Storage backends |
| K8s CNI | Binary + config | Networking (Calico ↔ Cilium) |
| JDBC | Driver + connection string | Databases |
| OTel exporters | Config change | Metrics/trace backends |
| FlexGateway blocks | Config change + hot-reload | Everything |

---

## 22. OS Metaphor Architecture

FlexGateway as a complete operating system for APIs and AI Agents:

| OS Concept | FlexGateway Equivalent |
|------------|----------------------|
| Kernel | Gateway core (routing, protocol handling) |
| Process management | API lifecycle (create, deploy, scale, retire) |
| File system | Ontology graph (all objects, relationships, state) |
| Permissions | OpenFGA + Kyverno |
| Device drivers | Plugin blocks (connect to anything) |
| Shell/CLI | `flexctl` CLI + natural language AI interface |
| GUI | Dashboard (personalized per persona) |
| Package manager | Block marketplace |
| Networking stack | Multi-protocol (REST, gRPC, GraphQL, MCP, A2A, etc.) |
| Scheduler | K8s integration (placement, scaling, healing) |
| System monitor | Grafana stack |
| Security subsystem | DLP, WAF, mTLS, GDPR, clean rooms |
| User management | Multi-tenant, multi-persona, federated identity |
| IPC | Agent mesh (MCP, A2A) |
| Memory/Cache | Semantic cache, response cache, config cache |
| Init system | Self-healing reconciliation loop |
| Virtual memory | Tenant isolation (each tenant sees the whole system) |
| Interrupt handling | Event-driven (webhooks, K8s events → ontology updates) |

**Business model parallel:**
- Linux kernel = FlexGateway core (free, open source, Apache 2.0, CNCF)
- Red Hat = Enterprise distribution (support, certifications, curated plugins)
- App Store = Block marketplace (community + commercial blocks)
- Ubuntu/Fedora = Opinionated distributions (FlexGateway for Fintech, Healthcare, etc.)

**Architecture principle:** Microkernel, not monolithic. The kernel handles routing and block lifecycle. Everything else runs as a block with defined interfaces. Like how a microkernel OS only handles message passing and memory management -- the kernel does the minimum, blocks do the rest.

---

## Sources

### Gateway Architecture
- [KrakenD Plugin Documentation](https://www.krakend.io/docs/extending/)
- [Lura Framework (GitHub)](https://github.com/luraproject/lura)
- [KrakenD Design Principles](https://www.krakend.io/docs/design/)
- [API Gateway Comparison: APISIX, Kong, Traefik, KrakenD, Tyk](https://api7.ai/learning-center/api-gateway-guide/api-gateway-comparison-apisix-kong-traefik-krakend-tyk)
- [Control Plane vs Data Plane](https://api7.ai/learning-center/api-gateway-guide/api-gateway-control-plane-vs-data-plane)

### Kubernetes & Gateway API
- [K8s Gateway API 2026 Guide](https://dev.to/mechcloud_academy/kubernetes-gateway-api-in-2026-the-definitive-guide-to-envoy-gateway-istio-cilium-and-kong-2bkl)
- [Gateway API Implementations](https://gateway-api.sigs.k8s.io/implementations/)
- [Kong Ingress Controller Gateway API](https://developer.konghq.com/kubernetes-ingress-controller/gateway-api/)
- [Goodbye etcd, Hello PostgreSQL](https://martinheinz.dev/blog/100)
- [Kong DB-less Mode](https://docs.konghq.com/gateway/latest/production/deployment-topologies/db-less-and-declarative-config/)

### Postgres-Native
- [I Replaced Redis with PostgreSQL](https://dev.to/polliog/i-replaced-redis-with-postgresql-and-its-faster-4942)
- [It's 2026, Just Use Postgres](https://www.tigerdata.com/blog/its-2026-just-use-postgres)
- [PostgreSQL Multi-Tenancy (Crunchy Data)](https://www.crunchydata.com/blog/designing-your-postgres-database-for-multi-tenancy)
- [Multi-tenant Data Isolation with RLS (AWS)](https://aws.amazon.com/blogs/database/multi-tenant-data-isolation-with-postgresql-row-level-security/)

### AI Gateway
- [Top AI Gateways 2026 Guide](https://dev.to/kuldeep_paul/top-ai-gateways-with-semantic-caching-and-dynamic-routing-2026-guide-4a0g)
- [Instawork LLM Proxy (Go)](https://github.com/Instawork/llm-proxy)
- [Portkey AI Gateway](https://github.com/Portkey-AI/gateway)
- [LiteLLM Documentation](https://docs.litellm.ai/)
- [API Gateways Proxying LLM Requests](https://api7.ai/learning-center/api-gateway-guide/api-gateway-proxy-llm-requests)

### Plugin Architecture
- [Backstage Backend Plugins](https://backstage.io/docs/backend-system/architecture/plugins/)
- [Backstage Frontend Plugins](https://backstage.io/docs/frontend-system/architecture/plugins/)
- [HashiCorp go-plugin](https://github.com/hashicorp/terraform-provider-template/blob/master/vendor/github.com/hashicorp/go-plugin/README.md)
- [Terraform Plugin Framework](https://deepwiki.com/hashicorp/terraform-plugin-framework/1-overview)
- [wazero WASM Runtime](https://wazero.io/)
- [Extism Plugin System](https://extism.org/docs/concepts/plug-in-system/)
- [Envoy WASM Filters](https://tetrate.io/blog/4-envoy-extensibility-mechanisms-how-to-boost-envoy-gateway-performance-and-functionality)

### Auth & Authorization
- [OpenFGA](https://openfga.dev/)
- [Ory Stack (Hydra, Kratos, Oathkeeper)](https://github.com/ory/hydra)
- [OPA (Open Policy Agent)](https://www.openpolicyagent.org/)

### CNCF
- [CNCF Graduation Criteria](https://github.com/cncf/toc/blob/main/process/graduation_criteria.md)
- [CNCF Sandbox Projects](https://www.cncf.io/sandbox-projects/)
- [Kgateway CNCF Entry](https://www.cncf.io/projects/kgateway/)

### Observability & Metering
- [OpenMeter](https://github.com/openmeterio/openmeter)
- [Langfuse](https://github.com/langfuse/langfuse)
- [Helicone](https://github.com/Helicone/helicone)

### Xds & Service Mesh
- [Istio xDS Protocol](https://jimmysong.io/blog/istio-delta-xds-for-envoy/)
- [Envoy xDS and Istio Config Distribution](https://oneuptime.com/blog/post/2026-02-24-how-to-understand-istios-xds-protocol/view)

### Ontology & Graph
- [Palantir Foundry Ontology Overview](https://www.palantir.com/docs/foundry/ontology/overview)
- [Palantir Ontology Architecture](https://www.palantir.com/docs/foundry/object-backend/overview)
- [Palantir Ontology Core Concepts](https://www.palantir.com/docs/foundry/ontology/core-concepts)
- [Microsoft GraphRAG](https://github.com/microsoft/graphrag)
- [Neo4j GraphRAG](https://neo4j.com/blog/genai/what-is-graphrag/)
- [Dgraph (Go Graph Database)](https://github.com/dgraph-io/dgraph)
- [CayleyGraph (Go Graph Database)](https://github.com/cayleygraph/cayley)

### Protocols
- [MCP Specification (2025-11-25)](https://modelcontextprotocol.io/specification/2025-11-25)
- [MCP - Agentic AI Foundation](https://www.anthropic.com/news/donating-the-model-context-protocol-and-establishing-of-the-agentic-ai-foundation)
- [A2A Protocol](https://a2a-protocol.org/latest/)
- [A2A GitHub](https://github.com/a2aproject/A2A)
- [Google A2A Announcement](https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/)

### Security & Enterprise
- [Coraza WAF (OWASP, Go)](https://github.com/corazawaf/coraza)
- [OpenFGA](https://openfga.dev/)
- [Kyverno](https://kyverno.io/)
- [Microsoft Presidio (PII Detection)](https://github.com/microsoft/presidio)
- [CNCF Confidential Containers](https://github.com/confidential-containers)

### Database Agnostic
- [Postgres Multi-Tenancy Patterns](https://www.crunchydata.com/blog/designing-your-postgres-database-for-multi-tenancy)
- [CockroachDB](https://github.com/cockroachdb/cockroach)
- [Goodbye etcd, Hello PostgreSQL (Kine)](https://martinheinz.dev/blog/100)

---

## 23. Agent Execution Sandbox

### 23.1 Isolation Options for Sub-Second Agent Calls

| Technology | Startup Time | Isolation Level | Go-Native | Practical for Per-Call? |
|-----------|-------------|----------------|-----------|----------------------|
| **WASM (wazero)** | <1ms | Memory sandbox | Yes (pure Go) | Yes -- best option |
| **gVisor** | ~100ms | Kernel-level | No (but Go-managed) | Yes for longer tasks |
| **Firecracker microVMs** | ~125ms | Hardware-level | No (API-driven) | No for per-call, yes for per-session |
| **Kata Containers** | ~500ms | Hardware-level | No | No for per-call |
| **K8s ephemeral containers** | seconds | Container-level | No | No for per-call |

**Recommendation:** WASM (wazero) for sub-second agent tool execution. gVisor for longer-running agent tasks that need filesystem/network access. Firecracker for per-tenant persistent sandbox environments.

**Per-call isolation pattern:**
```
Agent MCP/A2A call arrives
    → Validate auth (OpenFGA: can this agent use this tool?)
    → Load tool's WASM module (cached in memory)
    → Execute in wazero sandbox:
        - No filesystem access
        - No network access (host functions only)
        - CPU/memory limits
        - Timeout enforcement
    → Return result
    → No state leaks between calls
```

### 23.2 RAG as Composable Blocks

```
RAG Pipeline = [Embedding Block] → [Retrieval Block] → [Context Assembly Block] → [LLM Block]

Embedding Blocks: OpenAI, Cohere, local (all-MiniLM), HuggingFace
Retrieval Blocks: pgvector, Qdrant, Weaviate, Pinecone, Graph RAG
Context Assembly: simple concatenation, hierarchical summarization, graph traversal
LLM Blocks: OpenAI, Anthropic, Gemini, Bedrock, Ollama (local)
```

All swappable via config. Zero code changes.

---

## 24. Cryptographic Tenant Separation

### 24.1 Envelope Encryption Per Tenant

Each tenant has a unique Data Encryption Key (DEK). DEKs are encrypted by a Key Encryption Key (KEK) stored in a KMS.

```
Tenant A data → encrypt with DEK-A → store encrypted
DEK-A → encrypt with KEK → store encrypted DEK
KEK → stored in KMS (AWS KMS / Vault / GCP KMS)
```

Even with full database access, an attacker cannot read Tenant A's data without their DEK, which requires the KEK from KMS.

### 24.2 KMS as a Swappable Block

```go
type KMSBlock interface {
    Encrypt(ctx context.Context, tenantID string, plaintext []byte) ([]byte, error)
    Decrypt(ctx context.Context, tenantID string, ciphertext []byte) ([]byte, error)
    RotateKey(ctx context.Context, tenantID string) error
    GenerateDataKey(ctx context.Context, tenantID string) (*DataKey, error)
}
```

Implementations: AWS KMS, GCP Cloud KMS, Azure Key Vault, HashiCorp Vault, local (for dev/test).

### 24.3 Customer-Managed Keys (BYOK)

Enterprise tenants bring their own encryption keys. Snowflake's "Tri-Secret Secure" model:
- Customer key (managed by customer in their KMS)
- Platform key (managed by FlexGateway)
- Composite key = hash(customer_key + platform_key)

Neither party alone can decrypt. Both must cooperate.

### 24.4 Cryptographic Enforcement Layers

| Layer | Mechanism |
|-------|-----------|
| Data at rest | Per-tenant DEK, field-level encryption for sensitive data |
| Data in transit | Per-tenant mTLS certificates |
| Config/secrets | Encrypted in ontology graph, decrypted only at point of use |
| API keys | Hashed with tenant-specific salt |
| Logs/traces | Tenant-scoped encryption, never mixed in storage |
| Backups | Encrypted with tenant KEK |

### 24.5 Confidential Computing (Future)

CNCF Confidential Containers (CoCo) project enables encrypted container execution. Data is encrypted even in memory during processing. AWS Nitro Enclaves, Intel SGX, AMD SEV provide hardware-level guarantees. This is the "zero-knowledge" tier -- even the platform operator cannot read tenant data.

---

## 25. Full API Lifecycle (Design-to-Retire)

### 25.1 The Inner Loop

```
DESIGN → BUILD → TEST → HOST → MONITOR → MODIFY → repeat
All within FlexGateway. Never leave the platform.
```

Each lifecycle phase is implemented as composable blocks:

| Phase | Blocks | What Happens |
|-------|--------|-------------|
| Design | API Designer, Linter (Spectral), Mock Server (Prism), AI Assistant | Write spec, lint, mock, iterate |
| Build | Code Gen (openapi-generator), SDK Gen (Speakeasy), Pipeline Builder | Generate code, build pipeline |
| Test | Contract (Schemathesis/Pact), Load (k6), Security (ZAP), AI Test Gen | Validate against spec, load test, security scan |
| Host | Deploy, Blue-Green/Canary (Flagger), Auto-Scale (KEDA), Edge | One-click deploy, progressive delivery |
| Monitor | Metrics (Prometheus), Logs (Loki), Traces (Tempo), Dashboard (Grafana) | Real-time observability |
| Modify | Live Config, Version Management, Rollback, A/B Testing | Change without redeploy |

### 25.2 Competitive Positioning

| Capability | Postman | Apigee | Kong | FlexGateway |
|-----------|---------|--------|------|-------------|
| API Design | Yes | Partial | No | Yes (block) |
| Testing | Yes | Partial | No | Yes (block) |
| Documentation | Yes | Yes | Yes | Yes (block) |
| Hosting/Gateway | No | Yes | Yes | Yes (core) |
| Monitoring | No | Yes | Partial | Yes (block) |
| Governance | No | Yes | Enterprise | Yes (block) |
| AI Gateway | No | No | Plugin | Yes (core) |
| Agent Mesh (MCP/A2A) | No | No | No | Yes (core) |
| Plugin Ecosystem | No | No | Yes | Yes (core) |
| Full Lifecycle | Partial | Partial | No | Yes |

Nobody does all of this in one composable, plugin-based, open-source platform.
