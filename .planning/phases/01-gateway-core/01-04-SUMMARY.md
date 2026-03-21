---
phase: 01-gateway-core
plan: 04
subsystem: infra
tags: [docker, helm, kubernetes, distroless, errgroup, graceful-shutdown, docker-compose]

# Dependency graph
requires:
  - phase: 01-gateway-core/01
    provides: ConfigStore, RunMigrations, domain types
  - phase: 01-gateway-core/02
    provides: Loader with InitialLoad, Watcher with LISTEN/NOTIFY
  - phase: 01-gateway-core/03
    provides: Gateway Server, HealthHandler, Block interface
provides:
  - Gateway binary entry point wiring all components with errgroup lifecycle
  - Multi-stage Dockerfile with distroless base (< 50MB)
  - Helm chart with health probes, PDB, security context, init container, topology spread
  - Docker Compose stack for local development (gateway + Postgres)
  - Graceful shutdown on SIGTERM with request draining
affects: [02-auth, 03-ratelimit, 04-ai-proxy, 05-observability, 06-control-plane]

# Tech tracking
tech-stack:
  added: [golang.org/x/sync/errgroup]
  patterns: [errgroup for goroutine lifecycle, env var config with FLEXGW_ prefix, multi-stage Docker build, distroless nonroot base, Helm chart with init container for Postgres readiness]

key-files:
  created:
    - cmd/gateway/main.go
    - Dockerfile
    - charts/flexgateway/Chart.yaml
    - charts/flexgateway/values.yaml
    - charts/flexgateway/templates/deployment.yaml
    - charts/flexgateway/templates/service.yaml
    - charts/flexgateway/templates/serviceaccount.yaml
    - charts/flexgateway/templates/configmap.yaml
    - charts/flexgateway/templates/secret.yaml
    - charts/flexgateway/templates/pdb.yaml
    - charts/flexgateway/templates/NOTES.txt
    - charts/flexgateway/templates/_helpers.tpl
  modified:
    - docker-compose.yml
    - go.mod
    - go.sum
    - internal/gateway/health.go

key-decisions:
  - "errgroup.WithContext for all goroutine lifecycle -- no bare go func() per CLAUDE.md rule"
  - "distroless base-debian12:nonroot (not static) to include CA certs for HTTPS upstreams"
  - "Helm init container uses pg_isready loop to wait for Postgres before gateway starts"
  - "Health endpoints /healthz and /readyz mapped to Helm liveness and readiness probes"
  - "Environment variable config with FLEXGW_ prefix and sensible defaults"

patterns-established:
  - "FLEXGW_ env var prefix for all gateway configuration"
  - "errgroup pattern: server.Start + watcher.Run + signal handler as concurrent goroutines"
  - "Graceful shutdown: cancel context -> server.Shutdown with timeout -> pool.Close"
  - "Helm values structure: postgresql.enabled/external, gateway.*, podDisruptionBudget.*"

requirements-completed: [REQ-1.5]

# Metrics
duration: 15min
completed: 2026-03-21
---

# Phase 1 Plan 4: Main Binary Wiring, Dockerfile, and Helm Chart Summary

**Gateway binary wiring all components via errgroup, distroless Docker image, and production Helm chart with health probes, PDB, and topology spread**

## Performance

- **Duration:** 15 min
- **Started:** 2026-03-21T09:05:00Z
- **Completed:** 2026-03-21T09:20:00Z
- **Tasks:** 3
- **Files modified:** 16

## Accomplishments
- Wired ConfigStore, Loader, Watcher, and Server into single binary with errgroup lifecycle and graceful SIGTERM shutdown
- Multi-stage Dockerfile producing distroless image under 50MB with nonroot user
- Complete Helm chart with init container, health probes, PDB, security context, and topology spread constraints
- Docker Compose stack verified healthy with all health endpoints responding

## Task Commits

Each task was committed atomically:

1. **Task 1: Wire main.go and create Dockerfile** - `e538f8c` (feat)
2. **Task 2: Helm chart for Kubernetes deployment** - `54093d6` (feat)
3. **Task 3: Verify full Phase 1 deployment** - checkpoint, user-approved (no code changes)

Additional fix commit: `67cdbcb` (fix) - Updated Dockerfile golang version to match go.mod

## Files Created/Modified
- `cmd/gateway/main.go` - Gateway binary entry point: env config, pgxpool, migrations, errgroup lifecycle, graceful shutdown
- `Dockerfile` - Multi-stage build: golang:1.25-alpine builder, distroless nonroot runtime
- `docker-compose.yml` - Updated gateway service to use production Dockerfile
- `charts/flexgateway/Chart.yaml` - Helm chart metadata (v0.1.0)
- `charts/flexgateway/values.yaml` - Default values: replicas, resources, Postgres, timeouts
- `charts/flexgateway/templates/deployment.yaml` - K8s Deployment with init container, probes, security context
- `charts/flexgateway/templates/service.yaml` - ClusterIP service on port 8080
- `charts/flexgateway/templates/serviceaccount.yaml` - ServiceAccount with annotation support
- `charts/flexgateway/templates/configmap.yaml` - Gateway config (log level, timeouts)
- `charts/flexgateway/templates/secret.yaml` - Database DSN secret
- `charts/flexgateway/templates/pdb.yaml` - PodDisruptionBudget with minAvailable
- `charts/flexgateway/templates/NOTES.txt` - Post-install instructions
- `charts/flexgateway/templates/_helpers.tpl` - Standard Helm helpers
- `internal/gateway/health.go` - Added DeepHealthHandler for /healthz/deep endpoint
- `go.mod` - Added errgroup dependency
- `go.sum` - Updated checksums

## Decisions Made
- Used errgroup.WithContext for all goroutine lifecycle (server, watcher, signal handler) per project rules
- Chose distroless base-debian12:nonroot over static to retain CA certificates for HTTPS upstream connections
- Helm init container polls pg_isready rather than depending on external readiness -- self-contained deployment
- Environment variables use FLEXGW_ prefix with sensible defaults (listen :8080, shutdown 30s, etc.)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Fixed Dockerfile Go version mismatch**
- **Found during:** Task 1 (after initial commit)
- **Issue:** Dockerfile used golang:1.24-alpine but go.mod requires Go 1.25
- **Fix:** Updated Dockerfile to golang:1.25-alpine
- **Files modified:** Dockerfile
- **Verification:** Docker build succeeds
- **Committed in:** 67cdbcb

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary for Docker build to succeed. No scope creep.

## Issues Encountered
None beyond the Go version mismatch documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Phase 1 Gateway Core is complete: config store, hot-reload, gateway server, health checks, binary wiring, Docker, and Helm chart all working
- Ready for Phase 2 (Authentication & Security) which will add JWT and API key blocks to the Block interface established in Plan 03
- Ready for Phase 3 (Rate Limiting) which will add rate limit blocks similarly
- Docker Compose stack provides local dev environment for all future phases

## Self-Check: PASSED
- All key files exist on disk
- All commits (e538f8c, 54093d6, 67cdbcb) verified in git log

---
*Phase: 01-gateway-core*
*Completed: 2026-03-21*
