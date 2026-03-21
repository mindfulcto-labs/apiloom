# Requirements — FlexGateway v0.1.0 MVP

Source: PRD.md (March 20, 2026)

## Epic 1: Gateway Core (Weeks 1-2)
- [x] REQ-1.1: HTTP reverse proxy with configurable routing (path, header, method, wildcards, load balancing) [P0]
- [x] REQ-1.2: Postgres-backed configuration store with auto migrations [P0]
- [x] REQ-1.3: Hot-reload configuration via LISTEN/NOTIFY, zero dropped requests [P0]
- [x] REQ-1.4: Health check endpoints (/healthz, /readyz, /healthz/deep) [P0]
- [x] REQ-1.5: Helm chart for K8s deployment [P0]
- REQ-1.6: Gateway API CRD support (GatewayClass, Gateway, HTTPRoute) [P1]
- REQ-1.7: CLI tool (fgctl) with CRUD for APIs, routes, consumers, plugins [P1]

## Epic 2: Authentication & Security (Weeks 3-4)
- REQ-2.1: JWT validation middleware (RS256, ES256, HS256, JWKS rotation) [P0]
- REQ-2.2: API key authentication (bcrypt hashed, cached lookup) [P0]
- REQ-2.3: API key lifecycle management (create, rotate, revoke) [P0]
- REQ-2.4: mTLS support to upstream services [P1]
- REQ-2.5: CORS configuration per-route [P1]
- REQ-2.6: Request size limits [P1]

## Epic 3: Rate Limiting & Traffic Management (Weeks 3-4)
- REQ-3.1: Local rate limiting (token bucket, per-consumer/route) [P0]
- REQ-3.2: Distributed rate limiting (Postgres sliding window, 12K+ checks/sec) [P0]
- REQ-3.3: Per-consumer rate limits with tiers [P1]
- REQ-3.4: Circuit breaker (configurable threshold, 3 states) [P1]
- REQ-3.5: Retry with exponential backoff and jitter [P1]
- REQ-3.6: Request timeout configuration per route [P0]

## Epic 4: AI Gateway (Weeks 5-6) — THE DIFFERENTIATOR
- REQ-4.1: LLM proxy with OpenAI-compatible API (/v1/chat/completions) [P0]
- REQ-4.2: Multi-provider support (OpenAI, Anthropic, Google) [P0]
- REQ-4.3: Model routing (round-robin, cost-optimized, latency-optimized, capability-based) [P0]
- REQ-4.4: Model fallback chains with circuit breaker per provider [P0]
- REQ-4.5: SSE streaming for LLM responses [P0]
- REQ-4.6: Token counting (pre-estimate + post-reconciliation) [P0]
- REQ-4.7: Per-key/per-team token budget enforcement [P0]
- REQ-4.8: Token cost tracking and attribution [P0]
- REQ-4.9: Prompt/response logging (configurable verbosity) [P1]
- REQ-4.10: Simple semantic cache (exact + pgvector similarity) [P2]

## Epic 5: Observability (Weeks 7-8)
- REQ-5.1: OpenTelemetry spans on every request [P0]
- REQ-5.2: Prometheus metrics endpoint [P0]
- REQ-5.3: Structured JSON logging [P0]
- REQ-5.4: Pre-built Grafana dashboard templates [P1]
- REQ-5.5: Request/response logging (configurable verbosity) [P2]
- REQ-5.6: AI-specific metrics (tokens/sec, cost/request, model latency) [P0]

## Epic 6: Control Plane & Dashboard (Weeks 7-8)
- REQ-6.1: REST API for managing APIs, routes, consumers, plugins [P0]
- REQ-6.2: Basic web dashboard [P1]
- REQ-6.3: Consumer self-service API key management [P2]
- REQ-6.4: Configuration import from Kong declarative config [P2]

## Epic 7: Plugin System (Weeks 9-10)
- REQ-7.1: Plugin SDK for Go (compile-time, BlockInterface) [P0]
- REQ-7.2: External plugin interface via gRPC [P0]
- REQ-7.3: Plugin lifecycle management (register, enable, disable, configure) [P0]
- REQ-7.4: Three example plugins (custom auth, response transform, webhook) [P1]
- REQ-7.5: Plugin documentation and tutorial [P1]
- REQ-7.6: Plugin testing framework (flex.TestContext) [P1]

## Epic 8: Documentation & Launch (Weeks 11-12)
- REQ-8.1: Comprehensive docs site [P0]
- REQ-8.2: Getting started tutorial (5-minute hello world) [P0]
- REQ-8.3: Benchmark results (reproducible harness) [P0]
- REQ-8.4: Governance and community documents [P0]
- REQ-8.5: GitHub repository setup (CI/CD, templates, discussions) [P0]
- REQ-8.6: Launch blog post [P1]

## Non-Functional Requirements
- NFR-1: 10,000 RPS sustained, p99 < 50ms
- NFR-2: < 5ms latency overhead per request
- NFR-3: < 100MB memory idle, < 500MB under load
- NFR-4: < 5 second cold start
- NFR-5: < 1 second config reload, zero dropped requests
- NFR-6: < 50MB container image (distroless)
- NFR-7: Works with Kubernetes 1.27+, PostgreSQL 14+, Docker 24+, Helm 3.12+
- NFR-8: HTTP/1.1, HTTP/2, WebSocket, SSE support
