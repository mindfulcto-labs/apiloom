# Roadmap — FlexGateway v0.1.0 MVP

## Milestone: v0.1.0 (90-Day MVP)

### Phase 1: Gateway Core
**Goal:** Working HTTP reverse proxy with Postgres config store, hot-reload, health checks, and deployable via Helm and Docker Compose.
**Requirements:** REQ-1.1, REQ-1.2, REQ-1.3, REQ-1.4, REQ-1.5
**Weeks:** 1-2
**Plans:** 4 plans

Plans:
- [x] 01-01-PLAN.md — Domain types, Postgres config store with migrations and validation
- [x] 01-02-PLAN.md — Hot-reload via LISTEN/NOTIFY with atomic pointer swap
- [x] 01-03-PLAN.md — Gateway server with Lura routing and health check endpoints
- [x] 01-04-PLAN.md — Main binary wiring, Dockerfile, and Helm chart deployment

### Phase 2: Authentication & Security
**Goal:** JWT validation, API key auth with lifecycle management, mTLS, CORS, and request size limits.
**Requirements:** REQ-2.1, REQ-2.2, REQ-2.3, REQ-2.4, REQ-2.5, REQ-2.6
**Weeks:** 3-4
**Plans:** 4 plans

Plans:
- [ ] 02-01-PLAN.md — Foundation: domain types, migrations, ProblemError, ConsumerStore
- [ ] 02-02-PLAN.md — JWT validation block with JWKS cache and claim extraction
- [ ] 02-03-PLAN.md — API key auth block with bcrypt, TTL cache, and lifecycle management
- [ ] 02-04-PLAN.md — CORS, request size limit, and mTLS blocks

### Phase 3: Rate Limiting & Traffic Management
**Goal:** Local and distributed rate limiting, circuit breaker, retry with backoff, and per-route timeouts.
**Requirements:** REQ-3.1, REQ-3.2, REQ-3.3, REQ-3.4, REQ-3.5, REQ-3.6
**Weeks:** 3-4
**Plans:** 3/4 plans executed

Plans:
- [x] 03-01-PLAN.md — Timeout block and rate limit foundation (config types, migration)
- [ ] 03-02-PLAN.md — Circuit breaker and retry blocks (upstream resilience)
- [ ] 03-03-PLAN.md — Local rate limiter with token bucket, consumer keying, and tiers
- [ ] 03-04-PLAN.md — Distributed rate limiting with Postgres sliding window sync

### Phase 4: AI Gateway
**Goal:** LLM proxy with OpenAI-compatible API, multi-provider routing, fallback chains, SSE streaming, token counting, and budget enforcement.
**Requirements:** REQ-4.1, REQ-4.2, REQ-4.3, REQ-4.4, REQ-4.5, REQ-4.6, REQ-4.7, REQ-4.8, REQ-4.9
**Weeks:** 5-6
**Plans:** 4/5 plans executed

Plans:
- [ ] 04-01-PLAN.md — AI domain types, Provider interface, token counter, DB migrations (005-007)
- [ ] 04-02-PLAN.md — Provider adapters: OpenAI, Anthropic, Gemini format translation
- [ ] 04-03-PLAN.md — Model routing strategies and token budget enforcement
- [ ] 04-04-PLAN.md — AI proxy handler with SSE streaming and fallback chains
- [ ] 04-05-PLAN.md — Prompt/response logging, usage tracking, server.go wiring

### Phase 5: Observability
**Goal:** OpenTelemetry tracing, Prometheus metrics, structured logging, Grafana dashboards, and AI-specific metrics.
**Requirements:** REQ-5.1, REQ-5.2, REQ-5.3, REQ-5.4, REQ-5.6
**Weeks:** 7-8
**Plans:** 2/3 plans executed

Plans:
- [ ] 05-01-PLAN.md — OTel tracing, Prometheus metrics registry, structured logging middleware
- [ ] 05-02-PLAN.md — AI-specific metrics and full observability wiring into main.go
- [ ] 05-03-PLAN.md — Grafana dashboard templates (Gateway Overview, AI Gateway, Upstream Health)

### Phase 6: Control Plane API
**Goal:** REST API for managing all gateway resources with OpenAPI spec, input validation, and cursor-based pagination.
**Requirements:** REQ-6.1
**Weeks:** 7-8
**Plans:** 3/4 plans executed

Plans:
- [ ] 06-01-PLAN.md — Control plane foundation: store extensions, DTOs, error helpers
- [ ] 06-02-PLAN.md — Route, backend, consumer, and API key HTTP handlers
- [ ] 06-03-PLAN.md — AI model, token budget, and status HTTP handlers
- [ ] 06-04-PLAN.md — Control plane binary wiring and OpenAPI 3.0 spec

### Phase 7: Plugin System
**Goal:** Go plugin SDK with BlockInterface, gRPC external plugin interface, lifecycle management, example plugins, testing framework, and documentation.
**Requirements:** REQ-7.1, REQ-7.2, REQ-7.3, REQ-7.4, REQ-7.5, REQ-7.6
**Weeks:** 9-10
**Plans:** 3/4 plans executed

Plans:
- [ ] 07-01-PLAN.md — Public SDK (pkg/flex/): Block interface, BaseBlock, Config types, TestContext
- [ ] 07-02-PLAN.md — gRPC external plugin interface: protobuf definitions, GRPCBlock adapter
- [ ] 07-03-PLAN.md — Plugin lifecycle: Postgres store, registry, control plane API handlers
- [ ] 07-04-PLAN.md — Example plugins (custom auth, response transform, webhook) and tutorial

### Phase 8: Documentation & Launch
**Goal:** Comprehensive docs site, quickstart tutorial, published benchmarks, governance docs, CI/CD setup, and launch blog post.
**Requirements:** REQ-8.1, REQ-8.2, REQ-8.3, REQ-8.4, REQ-8.5, REQ-8.6
**Weeks:** 11-12
**Plans:** 3/4 plans executed

Plans:
- [ ] 08-01-PLAN.md — Docusaurus site scaffold with homepage and quickstart tutorial
- [ ] 08-02-PLAN.md — Governance documents and GitHub repository setup
- [ ] 08-03-PLAN.md — Benchmark harness and published results
- [ ] 08-04-PLAN.md — Documentation content pages and launch blog post
