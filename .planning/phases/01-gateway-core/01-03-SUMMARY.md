---
phase: 01-gateway-core
plan: 03
subsystem: gateway
tags: [lura, chi, reverse-proxy, routing, health-check, middleware, block-interface]

# Dependency graph
requires:
  - phase: 01-gateway-core/01
    provides: GatewayConfig, RouteConfig domain types and ConfigStore
provides:
  - Block interface for middleware extension (auth, rate-limit, AI proxy)
  - BlockChain composing ordered Blocks into Lura proxy.Middleware
  - Gateway HTTP server with chi router and Lura proxy pipeline
  - buildServiceConfig converting domain RouteConfig JSON to Lura EndpointConfig
  - Health check endpoints (/healthz, /readyz, /healthz/deep) on separate ServeMux
  - ConfigProvider interface for config access
  - PingChecker interface for Postgres health checks
affects: [02-auth, 03-ratelimit, 04-ai-proxy, 05-observability, 06-control-plane]

# Tech tracking
tech-stack:
  added: [luraproject/lura/v2, go-chi/chi/v5]
  patterns: [Block interface for all middleware, BlockChain middleware composition, round-robin backend selection, health endpoints separate from proxy pipeline, ConfigProvider interface for testable config access]

key-files:
  created:
    - internal/gateway/block.go
    - internal/gateway/block_chain.go
    - internal/gateway/server.go
    - internal/gateway/server_test.go
    - internal/gateway/health.go
    - internal/gateway/health_test.go
    - internal/gateway/health_integration_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Block interface has 2 methods (Name, Middleware) not 5 -- simpler than research doc, follows max 3 rule strictly"
  - "Used chi router directly instead of Lura's full router factory -- lighter integration, stdlib-compatible, same routing semantics"
  - "Health endpoints on separate http.ServeMux not in Lura pipeline -- isolation prevents buggy config from killing health probes"
  - "Round-robin implemented with simple counter -- sufficient for Phase 1, weighted balancing deferred to later"

patterns-established:
  - "Block interface: Name() string + Middleware() proxy.Middleware -- THE extension point for all features"
  - "ConfigProvider interface: Get() *domain.GatewayConfig -- testable config access"
  - "PingChecker interface: Ping(ctx) error -- testable dependency health checks"
  - "RouteConfigDetail JSON schema: path, method, backend_urls, timeout, headers_to_pass"
  - "BuildHandler(provider, chain) for test-friendly handler construction without listener"

requirements-completed: [REQ-1.1, REQ-1.4]

# Metrics
duration: 8min
completed: 2026-03-21
---

# Phase 1 Plan 3: Gateway Server & Health Checks Summary

**Lura-based HTTP reverse proxy with chi router, Block middleware interface, round-robin load balancing, and K8s health endpoints (/healthz, /readyz, /healthz/deep)**

## Performance

- **Duration:** 8 min
- **Started:** 2026-03-21T08:52:38Z
- **Completed:** 2026-03-21T09:00:55Z
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments
- Block interface (2 methods: Name, Middleware) as the extension point for all future middleware (auth, rate limit, AI proxy)
- BlockChain composing ordered Blocks into a single Lura proxy.Middleware with onion-layer wrapping
- Gateway server converting domain RouteConfig JSON into Lura EndpointConfig with path, wildcard, method-based routing
- Round-robin load balancing across multiple backends per route
- Health endpoints on separate http.ServeMux: /healthz (liveness, no Postgres check), /readyz (config + Postgres), /healthz/deep (latency, goroutines, memory)
- 20+ tests passing with race detector covering all routing and health behaviors

## Task Commits

Each task was committed atomically:

1. **Task 1: Block interface, BlockChain, and gateway server with Lura routing** - `2c87714` (feat)
2. **Task 2: Health check endpoints separate from Lura pipeline** - `a369fe4` (feat)

## Files Created/Modified
- `internal/gateway/block.go` - Block interface definition (Name + Middleware)
- `internal/gateway/block_chain.go` - BlockChain composing Blocks into Lura Middleware
- `internal/gateway/server.go` - Server, BuildHandler, buildServiceConfig, round-robin proxy
- `internal/gateway/server_test.go` - Tests for routing, wildcards, methods, round-robin, empty config
- `internal/gateway/health.go` - HealthHandler with /healthz, /readyz, /healthz/deep
- `internal/gateway/health_test.go` - Unit tests for all health endpoints
- `internal/gateway/health_integration_test.go` - Integration tests with real Postgres
- `go.mod` / `go.sum` - Added lura/v2 and chi/v5 dependencies

## Decisions Made
- Block interface has 2 methods (Name, Middleware) rather than the 5 from the research document. This follows CLAUDE.md rule 4 strictly and keeps the interface minimal. Optional capabilities (metrics, health check, shutdown) can be added via composition interfaces later.
- Used chi router directly with custom proxy handler rather than Lura's full RouterFactory. This gives us stdlib-compatible http.Handler, simpler testing via httptest, and the same routing semantics with less indirection.
- Health endpoints register on a separate http.ServeMux, not in the Lura/chi routing pipeline. This ensures health probes work even if config is invalid or the proxy pipeline is misconfigured.
- Round-robin uses a simple uint64 counter. Weighted balancing is deferred to a later phase.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Block interface ready for auth, rate-limit, and AI proxy implementations in Phases 2-4
- ConfigProvider interface ready for config.Loader integration (Plan 01-02 provides Loader)
- Health endpoints ready for Kubernetes liveness/readiness probes in Helm chart (Plan 01-04)
- Server ready to be wired into cmd/gateway/main.go with graceful shutdown

---
*Phase: 01-gateway-core*
*Completed: 2026-03-21*
