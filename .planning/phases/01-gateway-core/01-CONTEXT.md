# Phase 1: Gateway Core - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 1 delivers a working HTTP reverse proxy built on the Lura framework with PostgreSQL-backed configuration, hot-reload via LISTEN/NOTIFY, health check endpoints, and deployment via Helm chart and Docker Compose. This is the foundational layer that all subsequent phases build on.

**What ships:** A single Go binary (`flexgateway`) that proxies HTTP traffic to upstream services with configurable routing, persists config in Postgres, reloads config without restart, exposes health endpoints for K8s, and deploys via `helm install` in under 15 minutes.

**What does NOT ship in this phase:** Auth, rate limiting, AI proxy, observability, control plane API, plugin SDK, dashboard, CLI, K8s operator/CRDs. These are Phase 2+.
</domain>

<decisions>
## Implementation Decisions

### Gateway Core Architecture
- Build on Lura framework (KrakenD CE fork, Apache 2.0) — NOT from scratch, NOT wrapping Envoy
- Data plane pipeline: Router -> Block Chain -> Proxy -> Backend
- Single Go binary for data plane
- Block interface as the extension model for all middleware
- Lura's Proxy func(ctx, *Request) (*Response, error) pattern — NOT http.Handler

### Routing (REQ-1.1)
- Path-based routing with wildcard support (/api/v1/*)
- Header-based routing (Host, custom headers)
- Method-based routing (GET, POST, etc.)
- Upstream load balancing: round-robin, weighted
- Request/response header manipulation (add, remove, rewrite)
- HTTP/1.1 and HTTP/2 support
- WebSocket upgrade support

### Config Store (REQ-1.2)
- PostgreSQL as single config store (no etcd, no Redis)
- Schema migrations via golang-migrate, applied automatically on startup
- Config validated before persistence (reject invalid configs)
- Connection pooling via pgx/v5 pool (min 5, max 20)
- Works with managed Postgres (RDS, Cloud SQL, Supabase)

### Hot-Reload (REQ-1.3)
- Postgres LISTEN/NOTIFY triggers config reload on data plane nodes
- Config reload completes in < 1 second
- Zero dropped requests during reload (atomic pointer swap)
- Graceful handling of invalid config (reject and continue with previous)
- Reload events logged with before/after diff
- LISTEN/NOTIFY on DEDICATED pgx.Conn (NOT from pool)

### Health Checks (REQ-1.4)
- /healthz — liveness (process is running, never check dependencies)
- /readyz — readiness (config loaded, Postgres connected, ready for traffic)
- /healthz/deep — deep health (Postgres latency, memory, goroutine counts)
- All endpoints return structured JSON
- /healthz MUST NOT check Postgres (prevent cascading restarts)

### Deployment (REQ-1.5)
- Helm chart: `helm install flexgateway flexgateway/flexgateway`
- Configurable: replicas, resource limits, Postgres connection, TLS, ingress
- Includes: data plane Deployment, Service, ServiceAccount, RBAC
- Postgres StatefulSet optional (can use external)
- Docker Compose alternative for non-K8s users
- First proxied request in < 15 minutes from helm install
- PodDisruptionBudget, anti-affinity, topology spread
- securityContext: runAsNonRoot, readOnlyRootFilesystem, drop ALL capabilities
- Init container for Postgres readiness (pg_isready)
- NOTES.txt with post-install instructions

### Claude's Discretion
- HTTP router choice within Lura (gin is default, chi is alternative)
- Exact Postgres schema design for config tables
- Config validation library choice
- Structured logging library (slog vs zerolog vs zap)
- Exact health check response JSON schema
- Helm chart values.yaml structure
- Graceful shutdown implementation details (SIGTERM delay, drain timeout)
</decisions>

<specifics>
## Specific Ideas

### Performance Targets
- 10,000 RPS sustained, p99 < 50ms (with empty block chain)
- < 5ms latency overhead per request
- < 100MB memory idle, < 500MB under load
- < 5 second cold start
- < 1 second config reload
- < 50MB container image (distroless)

### Config Schema Design (prepare for ontology)
- Every entity gets a UUID and metadata JSONB column
- relationships table (source_type, source_id, relationship_type, target_type, target_id)
- This ensures smooth migration to Apache AGE graph in Phase 2

### Docker Compose Dev Environment
- Postgres on port 15432 (non-default to avoid conflicts)
- Gateway on port 18080/18443
- Health checks with depends_on condition: service_healthy
- Named volume for Postgres data
- Memory limits on all services
- Log rotation (10m, 3 files)
</specifics>

<deferred>
## Deferred Ideas

- Gateway API CRDs (REQ-1.6) — P1, can be added after core routing works
- CLI tool fgctl (REQ-1.7) — P1, depends on control plane API (Phase 6)
- K8s operator — Phase 2+ (requires CRD definitions)
- Dashboard — Phase 2+ (Next.js)
- Control plane REST API — Phase 6
- All auth, rate limiting, AI proxy — Phases 2-4
</deferred>

---

*Phase: 01-gateway-core*
*Context gathered: 2026-03-21 via PRD Express Path*
