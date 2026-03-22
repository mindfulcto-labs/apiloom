---
phase: 01-gateway-core
verified: 2026-03-21T10:00:00Z
status: gaps_found
score: 10/11 must-haves verified
re_verification: false
gaps:
  - truth: "LISTEN/NOTIFY on Postgres triggers config reload in the gateway"
    status: failed
    reason: "Channel name mismatch: watcher LISTENs on 'config_changed' but SQL trigger fires pg_notify('config_changes'). These are different strings — NOTIFY events are silently dropped and hot-reload never fires."
    artifacts:
      - path: "internal/config/watcher.go"
        issue: "listenChannel constant is 'config_changed' (line 18)"
      - path: "internal/config/migrations/001_create_config_tables.up.sql"
        issue: "pg_notify fires on 'config_changes' (line 71) — note trailing 's'"
    missing:
      - "Fix the channel name mismatch: either change watcher.go listenChannel to 'config_changes' OR change the SQL trigger to pg_notify('config_changed', ...). Both usages must match."
human_verification:
  - test: "Docker Compose stack — end-to-end proxy"
    expected: "docker compose up -d starts both services healthy; curl localhost:18080/healthz returns {\"status\":\"ok\",...}; curl localhost:18080/readyz returns {\"status\":\"ok\",...}"
    why_human: "Requires Docker to be running; verifies network wiring and actual HTTP responses cannot be checked with grep"
  - test: "Hot-reload end-to-end (after channel fix)"
    expected: "Insert a route via Postgres, observe gateway logs show 'config reloaded', new route becomes routable within 1 second"
    why_human: "Requires running stack; real-time behavior; NOTIFY timing cannot be verified statically"
---

# Phase 1: Gateway Core Verification Report

**Phase Goal:** Working HTTP reverse proxy with Postgres config store, hot-reload, health checks, and deployable via Helm and Docker Compose.
**Verified:** 2026-03-21T10:00:00Z
**Status:** gaps_found — 1 blocker (NOTIFY channel name mismatch breaks hot-reload)
**Re-verification:** No — initial verification

---

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Config tables exist in Postgres after migration runs | VERIFIED | `001_create_config_tables.up.sql` creates routes, backends, relationships tables with UUID PKs, JSONB columns, indexes |
| 2 | Route and backend configs can be saved and retrieved from Postgres | VERIFIED | `store.go` implements SaveRoute, LoadRoute, LoadRoutes, LoadGatewayConfig with parameterized queries and RETURNING clause |
| 3 | Invalid configs are rejected before persistence | VERIFIED | `validator.go` ValidateRouteConfig/ValidateBackendConfig called before INSERT in SaveRoute/SaveBackend; returns wrapped domain.ErrInvalidConfig |
| 4 | Config checksum is computed and stored for change detection | VERIFIED | `domain.ComputeChecksum()` uses sha256; called in SaveRoute before INSERT; stored in DB column |
| 5 | LISTEN/NOTIFY on Postgres triggers config reload in the gateway | FAILED | Channel name mismatch: watcher.go listens on `config_changed`, trigger fires on `config_changes` — events are silently dropped |
| 6 | Config reload completes without dropping in-flight requests | VERIFIED | `loader.go` uses `atomic.Pointer[domain.GatewayConfig]` for lock-free swap; Reload atomically stores new config |
| 7 | Invalid new config is rejected and previous config is preserved | VERIFIED | `loader.go` Reload() returns error without storing if LoadGatewayConfig fails; previous atomic pointer value unchanged |
| 8 | HTTP requests are proxied to the correct upstream based on routing rules | VERIFIED | `server.go` buildServiceConfig converts RouteConfig JSON to Lura endpoints; chi router dispatches by path and method |
| 9 | /healthz returns 200 always; /readyz returns 503 when config not loaded | VERIFIED | `health.go` HandleLiveness has no Postgres check; HandleReadiness checks configLoader.Get() == nil and returns 503 |
| 10 | /healthz/deep returns goroutine count, memory stats, and Postgres latency | VERIFIED | `health.go` HandleDeep calls runtime.NumGoroutine(), runtime.ReadMemStats(), measures pool.Ping latency |
| 11 | flexgateway binary starts, connects to Postgres, runs migrations, loads config, starts proxying | VERIFIED | `cmd/gateway/main.go` wires pgxpool, config.RunMigrations, NewConfigStore, NewLoader, NewWatcher, BuildHandler, errgroup lifecycle |

**Score:** 10/11 truths verified

---

## Required Artifacts

### Plan 01-01 (REQ-1.2: Postgres config store)

| Artifact | Status | Details |
|----------|--------|---------|
| `internal/domain/config.go` | VERIFIED | GatewayConfig, RouteConfig, BackendConfig, Relationship types + ComputeChecksum — 64 lines, substantive |
| `internal/config/store.go` | VERIFIED | ConfigStore with all CRUD; RunMigrations; parameterized queries throughout — 301 lines |
| `internal/config/validator.go` | VERIFIED | ValidateRouteConfig, ValidateBackendConfig with domain.ErrInvalidConfig wrapping |
| `internal/config/migrations/001_create_config_tables.up.sql` | VERIFIED | Creates routes, backends, relationships; updated_at trigger; NOTIFY trigger; indexes |
| `internal/testutil/postgres.go` | VERIFIED | SetupTestDB accepts fs.FS parameter; testcontainers-go Postgres 16-alpine |

### Plan 01-02 (REQ-1.3: Hot-reload)

| Artifact | Status | Details |
|----------|--------|---------|
| `internal/config/loader.go` | VERIFIED | atomic.Pointer[domain.GatewayConfig]; InitialLoad; Reload with change detection; WithOnReload option |
| `internal/config/watcher.go` | STUB (wiring gap) | Watcher exists and is substantive, but listenChannel = "config_changed" does NOT match trigger channel "config_changes" — hot-reload never fires |

### Plan 01-03 (REQ-1.1 + REQ-1.4: Gateway server + health checks)

| Artifact | Status | Details |
|----------|--------|---------|
| `internal/gateway/server.go` | VERIFIED | Server, BuildHandler, buildServiceConfig, round-robin counter, chi router, wildcard path conversion |
| `internal/gateway/block.go` | VERIFIED | Block interface: Name() + Middleware() — exactly 2 methods, within 3-method limit |
| `internal/gateway/block_chain.go` | VERIFIED | BlockChain composes Blocks into single proxy.Middleware |
| `internal/gateway/health.go` | VERIFIED | /healthz (no Postgres), /readyz (config + Postgres), /healthz/deep (latency + goroutines + memory) on separate ServeMux |

### Plan 01-04 (REQ-1.5: Deployment)

| Artifact | Status | Details |
|----------|--------|---------|
| `cmd/gateway/main.go` | VERIFIED | errgroup lifecycle; SIGTERM handler; pgxpool min5/max20; all components wired; graceful shutdown with 3s drain delay |
| `Dockerfile` | VERIFIED | Multi-stage: golang:1.25-alpine builder, gcr.io/distroless/base-debian12:nonroot runtime; separate targets for gateway/controlplane/fgctl |
| `charts/flexgateway/Chart.yaml` | VERIFIED | apiVersion v2, version 0.1.0, type application |
| `charts/flexgateway/values.yaml` | VERIFIED | replicaCount, resources, postgresql, PDB, topology spread, security context |
| `charts/flexgateway/templates/deployment.yaml` | VERIFIED | Init container (pg_isready), liveness /healthz, readiness /readyz, security context, topology spread, pod anti-affinity |

---

## Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/config/store.go` | `internal/domain/config.go` | import domain types | WIRED | `domain.GatewayConfig`, `domain.RouteConfig` used in all signatures |
| `internal/config/store.go` | `internal/config/migrations/` | `//go:embed migrations` | WIRED | `migrations.go` has `//go:embed migrations/*.sql var Migrations embed.FS`; RunMigrations uses it |
| `internal/config/watcher.go` | `internal/config/loader.go` | watcher calls loader.Reload on NOTIFY | WIRED (logic only) | watcher.go calls `w.loader.Reload(reloadCtx)` — but dead wiring because channel name mismatch prevents NOTIFY from ever reaching this code path |
| `internal/config/loader.go` | `internal/config/store.go` | loader calls store.LoadGatewayConfig | WIRED | `l.source.LoadGatewayConfig(ctx)` called in InitialLoad and Reload |
| `internal/config/loader.go` | `atomic.Pointer` | lock-free swap | WIRED | `atomic.Pointer[domain.GatewayConfig]` declared and used |
| `internal/gateway/server.go` | `internal/config/loader.go` | server reads config from loader.Get() | WIRED | ConfigProvider interface; `s.config.Get()` called in Start and BuildHandler |
| `internal/gateway/server.go` | `luraproject/lura/v2` | Lura proxy types | WIRED | `proxy.Middleware`, `proxy.Request`, `proxy.Response`, `luraconfig.ServiceConfig` used throughout |
| `internal/gateway/health.go` | `net/http` | separate ServeMux | WIRED | `Register(mux *http.ServeMux)` adds handleFuncs; in main.go health routes dispatched before gateway handler |
| `cmd/gateway/main.go` | `internal/config/store.go` | main creates ConfigStore, runs migrations | WIRED | `config.RunMigrations(ctx, cfg.databaseURL)` and `config.NewConfigStore(pool)` both called |
| `cmd/gateway/main.go` | `internal/config/loader.go` | main creates Loader, calls InitialLoad | WIRED | `config.NewLoader(store)` and `loader.InitialLoad(ctx)` both called |
| `cmd/gateway/main.go` | `internal/config/watcher.go` | main creates Watcher, runs in errgroup | WIRED | `config.NewWatcher(...)` and `watcher.Run(gCtx)` in errgroup goroutine |
| `cmd/gateway/main.go` | `internal/gateway/server.go` | main uses BuildHandler | WIRED | `gateway.BuildHandler(loader, chain)` called; httpServer uses returned handler |
| `charts/flexgateway/templates/deployment.yaml` | `/healthz` `/readyz` | Helm probe paths | WIRED | livenessProbe.httpGet.path=/healthz, readinessProbe.httpGet.path=/readyz both present |

---

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| REQ-1.1 | 01-03 | HTTP reverse proxy with configurable routing (path, header, method, wildcards, load balancing) | SATISFIED | server.go buildServiceConfig converts domain JSON to Lura endpoints; chi router; round-robin counter; wildcard convertWildcardPath(); method dispatch via registerEndpoint() |
| REQ-1.2 | 01-01 | Postgres-backed configuration store with auto migrations | SATISFIED | store.go CRUD; RunMigrations with go:embed; migration creates tables; parameterized queries throughout |
| REQ-1.3 | 01-02 | Hot-reload configuration via LISTEN/NOTIFY, zero dropped requests | PARTIALLY SATISFIED | atomic.Pointer swap is correct for zero-drop; but NOTIFY channel mismatch means reload is never triggered from DB changes |
| REQ-1.4 | 01-03 | Health check endpoints (/healthz, /readyz, /healthz/deep) | SATISFIED | health.go implements all three; /healthz has no DB check; /readyz checks config+pool; /healthz/deep measures latency+goroutines+memory |
| REQ-1.5 | 01-04 | Helm chart for K8s deployment | SATISFIED | Complete Helm chart with init container, health probes, PDB, security context, topology spread; helm lint passes (0 failures) |

**Orphaned requirements check:** REQ-1.6 (Gateway API CRD) and REQ-1.7 (fgctl CLI) are listed in REQUIREMENTS.md under Epic 1 but are not claimed by any Phase 1 plan. ROADMAP.md Phase 1 only lists REQ-1.1 through REQ-1.5, so these are correctly deferred — not orphaned.

---

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/config/watcher.go` | 18 | `listenChannel = "config_changed"` vs SQL `pg_notify('config_changes', ...)` | Blocker | Hot-reload silently never fires; watcher runs but receives no notifications |

No placeholder components, empty implementations, or unguarded console.log patterns found. All implementation files are substantive.

---

## Human Verification Required

### 1. Docker Compose stack health endpoints

**Test:** Run `docker compose up -d` from project root; wait 30s for gateway to start; run `curl -s http://localhost:18080/healthz | jq .` and `curl -s http://localhost:18080/readyz | jq .`
**Expected:** Both return JSON with `"status": "ok"` and HTTP 200
**Why human:** Requires Docker daemon running; actual container build and network wiring cannot be verified statically

### 2. Hot-reload end-to-end (after channel name fix is applied)

**Test:** With stack running, insert a route via psql or the config store; observe gateway container logs for "config reloaded"; attempt to proxy a request through the new route path
**Expected:** Log line appears within 1 second; route becomes routable
**Why human:** Requires real-time observation of LISTEN/NOTIFY behavior and proxy response; cannot be verified without a running stack

---

## Gaps Summary

**1 blocker gap** prevents full goal achievement.

**NOTIFY channel name mismatch (REQ-1.3 blocker):** The watcher subscribes to Postgres LISTEN channel `config_changed` (constant in `internal/config/watcher.go:18`), but the SQL trigger function calls `pg_notify('config_changes', ...)` (line 71 of `001_create_config_tables.up.sql`). These are different strings — `config_changed` vs `config_changes`. Every INSERT or UPDATE to routes/backends fires a notification on `config_changes`, which no client is LISTENing to, so the notification is silently discarded. The watcher will never trigger a reload from database changes.

The fix is a one-line change: either update the `listenChannel` constant in `watcher.go` to `"config_changes"`, or update the `pg_notify` call in the migration SQL to `'config_changed'`. If the migration SQL is changed, a new migration file (002_fix_notify_channel.sql) must be created rather than editing the existing 001 file, since migrations are append-only.

The atomic pointer swap logic in `loader.go` is correct and race-safe. Once the channel name is aligned, REQ-1.3 will be fully satisfied.

All other phase deliverables (config store, validation, domain types, gateway routing, health checks, binary wiring, Dockerfile, Helm chart, Docker Compose) are verified and substantive.

---

_Verified: 2026-03-21_
_Verifier: Claude (gsd-verifier)_
