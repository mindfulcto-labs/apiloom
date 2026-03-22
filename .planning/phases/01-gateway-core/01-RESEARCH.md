# Phase 1: Gateway Core - Research

**Researched:** 2026-03-21
**Domain:** Go reverse proxy, Lura framework, pgx/v5, golang-migrate, Helm, Docker Compose
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Gateway Core Architecture**
- Build on Lura framework (KrakenD CE fork, Apache 2.0) — NOT from scratch, NOT wrapping Envoy
- Data plane pipeline: Router -> Block Chain -> Proxy -> Backend
- Single Go binary for data plane
- Block interface as the extension model for all middleware
- Lura's Proxy func(ctx, *Request) (*Response, error) pattern — NOT http.Handler

**Routing (REQ-1.1)**
- Path-based routing with wildcard support (/api/v1/*)
- Header-based routing (Host, custom headers)
- Method-based routing (GET, POST, etc.)
- Upstream load balancing: round-robin, weighted
- Request/response header manipulation (add, remove, rewrite)
- HTTP/1.1 and HTTP/2 support
- WebSocket upgrade support

**Config Store (REQ-1.2)**
- PostgreSQL as single config store (no etcd, no Redis)
- Schema migrations via golang-migrate, applied automatically on startup
- Config validated before persistence (reject invalid configs)
- Connection pooling via pgx/v5 pool (min 5, max 20)
- Works with managed Postgres (RDS, Cloud SQL, Supabase)

**Hot-Reload (REQ-1.3)**
- Postgres LISTEN/NOTIFY triggers config reload on data plane nodes
- Config reload completes in < 1 second
- Zero dropped requests during reload (atomic pointer swap)
- Graceful handling of invalid config (reject and continue with previous)
- Reload events logged with before/after diff
- LISTEN/NOTIFY on DEDICATED pgx.Conn (NOT from pool)

**Health Checks (REQ-1.4)**
- /healthz — liveness (process is running, never check dependencies)
- /readyz — readiness (config loaded, Postgres connected, ready for traffic)
- /healthz/deep — deep health (Postgres latency, memory, goroutine counts)
- All endpoints return structured JSON
- /healthz MUST NOT check Postgres (prevent cascading restarts)

**Deployment (REQ-1.5)**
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

### Deferred Ideas (OUT OF SCOPE)
- Gateway API CRDs (REQ-1.6) — P1, can be added after core routing works
- CLI tool fgctl (REQ-1.7) — P1, depends on control plane API (Phase 6)
- K8s operator — Phase 2+ (requires CRD definitions)
- Dashboard — Phase 2+ (Next.js)
- Control plane REST API — Phase 6
- All auth, rate limiting, AI proxy — Phases 2-4
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|-----------------|
| REQ-1.1 | HTTP reverse proxy with configurable routing (path, header, method, wildcards, load balancing) | Lura Proxy/Middleware interfaces, chi/gin router adapters, Lura's BackendFactory for upstream selection |
| REQ-1.2 | Postgres-backed configuration store with auto migrations | pgx/v5 pool (min 5, max 20), golang-migrate v4.19.1 with go:embed iofs source, JSONB config schema with NOTIFY trigger |
| REQ-1.3 | Hot-reload configuration via LISTEN/NOTIFY, zero dropped requests | pgx v5 WaitForNotification on dedicated Conn, atomic.Pointer[T] swap pattern, Go 1.19+ |
| REQ-1.4 | Health check endpoints (/healthz, /readyz, /healthz/deep) | Standard net/http handlers separate from Lura pipeline, runtime.NumGoroutine(), structured JSON response |
| REQ-1.5 | Helm chart for K8s deployment | Helm 3.12+, distroless/static-debian12:nonroot base, PodDisruptionBudget, init container pg_isready |
</phase_requirements>

---

## Summary

Phase 1 builds the foundational data plane: a production-quality HTTP reverse proxy using the Lura framework (v2.13.0), Postgres-backed config store with hot-reload via LISTEN/NOTIFY, Kubernetes health endpoints, and Helm + Docker Compose deployment. Everything is settled by CONTEXT.md decisions — the research task is to confirm versions, validate patterns, and surface implementation pitfalls.

The project scaffold already exists: `go.mod` declares `go 1.24`, `cmd/gateway/main.go` is a stub, the Makefile has `migrate-up`/`migrate-create` targets pointing to `internal/config/migrations/`, and `docker-compose.yml` is fully wired with Postgres on port 15432 and gateway on 18080/18443. The Helm chart directory exists at `charts/flexgateway/templates/` but contains no manifests yet. No Go source exists beyond `internal/domain/errors.go`.

**Primary recommendation:** Follow the Lura Proxy/Middleware/Factory pattern strictly, implement config hot-reload with a dedicated `pgx.Conn` for LISTEN and `atomic.Pointer[Config]` for zero-drop swap, and scaffold the Helm chart from `helm create` + strip down to the required resources.

---

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/luraproject/lura/v2 | v2.13.0 | API gateway framework: router, proxy, middleware chain | Linux Foundation project, Apache 2.0, KrakenD's engine — locked in by ADR-001 |
| github.com/jackc/pgx/v5 | v5.8.0 | Postgres driver + pool + LISTEN/NOTIFY | Best-in-class Go Postgres driver; only way to get LISTEN/NOTIFY without database/sql |
| github.com/golang-migrate/migrate/v4 | v4.19.1 | DB schema migrations, auto-applied at startup | Used in Makefile already; iofs source supports go:embed for single-binary deployment |
| golang.org/x/sync/errgroup | stdlib adjacent | Goroutine lifecycle management | Mandatory per CLAUDE.md rule 5 — no bare `go func()` |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| github.com/go-chi/chi/v5 | v5.x | HTTP router adapter (alternative to gin) | Claude's discretion — use chi for idiomatic net/http compatibility and lighter dependency tree |
| github.com/gin-gonic/gin | v1.x | HTTP router adapter (default in Lura) | Use gin only if Lura's chi adapter proves incomplete for wildcard/WebSocket routing |
| log/slog (stdlib) | Go 1.21+ | Structured JSON logging | No external dependency; Go 1.24 is in use; for gateway-core phase slog is sufficient; zerolog preferred if benchmarks show > 5% CPU on logging |
| github.com/testcontainers/testcontainers-go/modules/postgres | latest | Integration test Postgres container | CLAUDE.md: "NEVER mock what you can test with testcontainers" |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| chi router | gin router | gin has faster routing benchmarks but heavier dependency; chi is stdlib-compatible, composable; both ship in Lura v2 |
| slog | zerolog | zerolog is faster (zero-allocation); for Phase 1 the logging volume doesn't justify the extra dependency; add zerolog in Phase 5 (Observability) if needed |
| golang-migrate | goose | golang-migrate is already in the Makefile; goose has a nicer API but switching costs are not justified |

**Installation:**
```bash
go get github.com/luraproject/lura/v2@v2.13.0
go get github.com/jackc/pgx/v5@v5.8.0
go get github.com/golang-migrate/migrate/v4@v4.19.1
go get github.com/golang-migrate/migrate/v4/source/iofs
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/go-chi/chi/v5
go get github.com/testcontainers/testcontainers-go/modules/postgres
```

---

## Architecture Patterns

### Recommended Project Structure

This extends the structure declared in `CLAUDE.md` and `docs/ARCHITECTURE.md` for Phase 1 scope only:

```
cmd/gateway/
  main.go               — wire everything: config store, reload watcher, router factory, graceful shutdown

internal/gateway/
  server.go             — RouterFactory composition (chi + ProxyFactory)
  block_chain.go        — BlockChain builder: ordered slice of Block, wraps Proxy
  block.go              — Block interface definition

internal/config/
  store.go              — ConfigStore: pgx pool, Load(), Save(), Watch()
  watcher.go            — LISTEN/NOTIFY loop on dedicated pgx.Conn
  loader.go             — atomic.Pointer[GatewayConfig] + hot-swap logic
  validator.go          — config validation before persistence
  migrations/           — SQL migration files (001_create_config.up.sql etc.)
    001_create_config_tables.up.sql
    001_create_config_tables.down.sql

internal/domain/
  config.go             — GatewayConfig, RouteConfig, BackendConfig structs
  errors.go             — (exists) sentinel errors

internal/testutil/
  postgres.go           — shared Postgres testcontainer via TestMain

charts/flexgateway/
  Chart.yaml
  values.yaml
  templates/
    deployment.yaml
    service.yaml
    serviceaccount.yaml
    rbac.yaml
    configmap.yaml
    secret.yaml          — DSN secret (optional)
    pdb.yaml
    NOTES.txt
```

### Pattern 1: Lura Proxy/Middleware Chain

**What:** All request processing is composed from `Proxy` functions wrapped by `Middleware`. The `BlockChain` wraps a backend Proxy in an ordered list of Block middlewares.

**When to use:** Every feature beyond routing (auth, rate limiting, transforms) must enter as a Block middleware — never modify the core routing logic.

**Example:**
```go
// Source: https://pkg.go.dev/github.com/luraproject/lura/v2@v2.13.0/proxy

// Core types from Lura v2
type Proxy func(ctx context.Context, request *Request) (*Response, error)
type Middleware func(next ...Proxy) Proxy
type BackendFactory func(remote *config.Backend) Proxy

// Factory interface
type Factory interface {
    New(cfg *config.EndpointConfig) (Proxy, error)
}

// Composition (router wires everything together)
routerFactory := chi.DefaultFactory(proxy.DefaultFactory(logger), logger)
routerFactory.New().Run(serviceConfig)
```

### Pattern 2: Atomic Pointer Swap for Hot-Reload

**What:** Gateway config is stored behind an `atomic.Pointer[GatewayConfig]`. The LISTEN/NOTIFY goroutine loads new config, validates it, then atomically swaps the pointer. In-flight requests complete against the old config.

**When to use:** Any time config changes must not drop requests. The swap is lock-free.

**Example:**
```go
// internal/config/loader.go
type Loader struct {
    current atomic.Pointer[GatewayConfig]
}

func (l *Loader) Swap(newCfg *GatewayConfig) {
    l.current.Store(newCfg)
}

func (l *Loader) Get() *GatewayConfig {
    return l.current.Load()
}
```

### Pattern 3: LISTEN/NOTIFY on Dedicated Connection

**What:** A single long-lived `pgx.Conn` (NOT from the pool) runs `LISTEN config_changed`. The pool is used for all other queries. This prevents deadlocks and follows pgx v5 conventions.

**When to use:** All Postgres-based pub/sub signaling. PgBouncer users: LISTEN connections must use session mode, not transaction mode.

**Example:**
```go
// internal/config/watcher.go
// Source: https://pkg.go.dev/github.com/jackc/pgx/v5#Conn.WaitForNotification

func (w *Watcher) run(ctx context.Context) error {
    conn, err := pgx.Connect(ctx, w.dsn)
    if err != nil {
        return fmt.Errorf("opening listen conn: %w", err)
    }
    defer conn.Close(ctx)

    if _, err := conn.Exec(ctx, "LISTEN config_changed"); err != nil {
        return fmt.Errorf("LISTEN: %w", err)
    }

    for {
        n, err := conn.WaitForNotification(ctx)
        if err != nil {
            if ctx.Err() != nil {
                return nil // context cancelled, clean shutdown
            }
            return fmt.Errorf("waiting for notification: %w", err)
        }
        w.onNotify(n.Payload)
    }
}
```

### Pattern 4: golang-migrate with go:embed

**What:** Migration SQL files are embedded in the binary at compile time. On startup, `m.Up()` applies any pending migrations. Safe to call on every restart — golang-migrate tracks applied versions in `schema_migrations` table.

**Example:**
```go
// internal/config/store.go
//go:embed migrations/*.sql
var migrationFS embed.FS

func RunMigrations(ctx context.Context, dsn string) error {
    src, err := iofs.New(migrationFS, "migrations")
    if err != nil {
        return fmt.Errorf("creating iofs source: %w", err)
    }
    m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
    if err != nil {
        return fmt.Errorf("creating migrate instance: %w", err)
    }
    defer m.Close()

    if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
        return fmt.Errorf("running migrations: %w", err)
    }
    return nil
}
```

### Pattern 5: Health Endpoints (Separate from Lura Router)

**What:** Health endpoints run on a separate `net/http.ServeMux` bound to the same port but on reserved paths. They are NOT Lura endpoints — they bypass the full proxy pipeline.

**When to use:** /healthz must remain alive even if the config store is degraded. Separating health from the Lura router prevents a buggy config from killing the health endpoint.

**Example:**
```go
// /healthz: liveness — always 200, no external checks
// /readyz: readiness — checks config loaded + pool ping
// /healthz/deep: deep — includes goroutine count, memory stats, pg latency

type HealthResponse struct {
    Status    string            `json:"status"`              // "ok" | "degraded" | "failing"
    Checks    map[string]Check  `json:"checks,omitempty"`
    Timestamp time.Time         `json:"timestamp"`
}

type Check struct {
    Status  string        `json:"status"`
    Latency time.Duration `json:"latency_ms,omitempty"`
    Error   string        `json:"error,omitempty"`
}
```

### Pattern 6: Postgres Config Schema

**What:** Config is stored as versioned JSONB rows. A trigger fires `pg_notify('config_changed', ...)` on any insert/update. The schema prepares for Phase 2+ by including a `metadata` JSONB column and a `relationships` table for graph traversal (Apache AGE migration path).

```sql
-- 001_create_config_tables.up.sql
CREATE TABLE routes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL UNIQUE,
    version     INTEGER NOT NULL DEFAULT 1,
    config      JSONB NOT NULL,
    metadata    JSONB NOT NULL DEFAULT '{}',
    checksum    TEXT NOT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE backends (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL UNIQUE,
    config      JSONB NOT NULL,
    metadata    JSONB NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Relationships table (prepares for graph in Phase 2)
CREATE TABLE relationships (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_type     TEXT NOT NULL,
    source_id       UUID NOT NULL,
    relationship    TEXT NOT NULL,
    target_type     TEXT NOT NULL,
    target_id       UUID NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    UNIQUE(source_type, source_id, relationship, target_type, target_id)
);

-- NOTIFY trigger
CREATE OR REPLACE FUNCTION notify_config_change() RETURNS TRIGGER AS $$
BEGIN
    PERFORM pg_notify('config_changed', json_build_object(
        'table', TG_TABLE_NAME,
        'id', NEW.id,
        'checksum', NEW.checksum
    )::text);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER routes_changed
AFTER INSERT OR UPDATE ON routes
FOR EACH ROW EXECUTE FUNCTION notify_config_change();
```

### Pattern 7: Graceful Shutdown

**What:** On SIGTERM, stop accepting new requests, drain in-flight requests with a timeout, close Postgres connections, then exit.

```go
// cmd/gateway/main.go
g, ctx := errgroup.WithContext(context.Background())

g.Go(func() error {
    return server.ListenAndServe()
})

g.Go(func() error {
    <-sigCh
    shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    return server.Shutdown(shutdownCtx)
})

return g.Wait()
```

### Anti-Patterns to Avoid

- **Wrapping Lura config in a parallel struct:** Extend via `ExtraConfig` map with a namespace key — never create parallel config structs that diverge from Lura's `config.ServiceConfig`.
- **Using pool connection for LISTEN:** pgx pool connections return to the pool between uses; LISTEN state is per-connection and will be lost silently. Use a dedicated `pgx.Connect()` call.
- **Accessing config without atomic load:** Reading the config pointer directly in hot-path handlers (without `.Load()`) is a data race.
- **Checking Postgres in /healthz:** Kubernetes calls /healthz to decide whether to restart the pod. Postgres check in liveness = cascading restarts during any Postgres maintenance window.
- **Calling m.Up() from multiple goroutines without mutex:** golang-migrate is thread-safe internally, but the startup sequence should call migrations once from `main()` before starting the HTTP server.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| HTTP routing with wildcards, groups, middleware | Custom trie-based router | Lura's chi or gin adapter | Wildcard routing, parameter extraction, and middleware ordering have dozens of edge cases |
| Load balancing across backends | Custom round-robin/weighted selector | Lura's `sd` + balancing middleware | Lura's balancing middleware handles health checks, weighted selection, and retry semantics |
| DB schema migrations | Manual SQL scripts or custom versioning table | golang-migrate with iofs | Concurrent startup safety, version tracking, rollback, and checksum verification |
| Connection pooling | Manual `sync.Pool` of `*pgx.Conn` | pgxpool with min/max config | pgxpool handles health checks, max conn lifetimes, connection acquisition timeouts |
| Graceful shutdown sequencing | `time.Sleep` + `os.Exit` | `net/http.Server.Shutdown` + `errgroup` | Proper drain of in-flight requests; `time.Sleep` drops requests |
| Config diff logging | Manual JSON comparison | Standard marshaling + `%v` diff on structs | Structure diff logging for before/after is a utility function, not a library need |

**Key insight:** Lura already solves the hard problems in HTTP gateway routing and proxying. Custom implementations in this space almost always miss edge cases in chunked encoding, WebSocket upgrades, or hop-by-hop header stripping.

---

## Common Pitfalls

### Pitfall 1: LISTEN/NOTIFY Silently Stops on Pool Connection Recycle
**What goes wrong:** LISTEN issued on a pooled connection. When pgxpool recycles that connection, the LISTEN registration is lost. The gateway stops receiving config updates silently.
**Why it happens:** pgxpool treats connections as interchangeable; LISTEN is session-scoped state on a specific TCP connection.
**How to avoid:** Always open the LISTEN connection via `pgx.Connect(ctx, dsn)` outside the pool. Track it as `w.listenConn *pgx.Conn` and reconnect with exponential backoff on error.
**Warning signs:** Config updates in Postgres are not reflected in the running gateway after some hours/days.

### Pitfall 2: Hot-Reload Replaces Router During Request
**What goes wrong:** Config reload rebuilds the entire router and swaps it mid-request. In-flight requests referencing the old router get a nil pointer or use a partially-constructed route table.
**Why it happens:** Pointer swap is atomic, but if the new router object construction panics or takes > 1 second, there's a window.
**How to avoid:** Build the new config and router fully in a goroutine, validate it completely, then swap the `atomic.Pointer`. Never swap a partially-constructed config.
**Warning signs:** Intermittent 500s or panics during config updates under load.

### Pitfall 3: Lura ExtraConfig Namespace Collision
**What goes wrong:** Two features both write to `ExtraConfig["github.com/flexgateway/flexgateway"]`. One overwrites the other.
**Why it happens:** Lura uses string keys for ExtraConfig namespacing.
**How to avoid:** Use distinct namespace keys per feature: `"github.com/flexgateway/flexgateway/block/auth"`, `"github.com/flexgateway/flexgateway/block/ratelimit"`.
**Warning signs:** Features silently disable themselves when another feature's config is present.

### Pitfall 4: golang-migrate on Multi-Instance Startup Race
**What goes wrong:** Two gateway pods start simultaneously, both call `m.Up()`, both see the same pending migration, both try to apply it — one succeeds, one fails or corrupts.
**Why it happens:** golang-migrate acquires a Postgres advisory lock during `Up()`, so this is actually safe — but only if the caller handles the "lock timeout" error gracefully.
**How to avoid:** Wrap `m.Up()` to retry on `ErrLocked`. Set a Postgres statement timeout higher than typical migration duration.
**Warning signs:** "pq: lock is not available" errors in pod logs during rolling deployments.

### Pitfall 5: /healthz Returns Non-200 During Config Reload
**What goes wrong:** Health handler checks whether "config is valid" as a liveness signal. During a 500ms config reload, liveness returns 503. Kubernetes kills the pod.
**Why it happens:** Mixing readiness concerns (config valid) into liveness.
**How to avoid:** /healthz checks only "is the process running" — never check external state. /readyz checks config loaded + pool ping. These are separate endpoints with separate Kubernetes probe configs.
**Warning signs:** Pods restarting during config changes even when the gateway is healthy.

### Pitfall 6: WebSocket Upgrade with Lura Response Buffering
**What goes wrong:** Lura's default backend reads the full response body before returning. For WebSocket upgrades or SSE streams, this hangs indefinitely.
**Why it happens:** Lura's proxy is designed for request-response, not bidirectional streaming.
**How to avoid:** WebSocket routes must bypass Lura's response body reading and use `http.Hijacker` to take over the connection. Implement as a special-case handler in the router before the Lura pipeline.
**Warning signs:** WebSocket connections time out immediately or hang at the header exchange stage.

### Pitfall 7: Distroless Image Missing CA Certificates
**What goes wrong:** Gateway binary cannot verify TLS certificates for HTTPS upstreams because the distroless image has no CA bundle.
**Why it happens:** `gcr.io/distroless/static-debian12` does NOT include CA certificates. `gcr.io/distroless/base-debian12` does.
**How to avoid:** Use `gcr.io/distroless/base-debian12:nonroot` (not `static`) if the gateway proxies HTTPS upstreams. The Dockerfile already uses `static` — this works only for HTTP upstreams or when CA certs are embedded in the build stage.
**Warning signs:** `x509: certificate signed by unknown authority` in gateway logs for HTTPS backends.

---

## Code Examples

Verified patterns from official sources:

### Lura Proxy and Middleware Types
```go
// Source: https://pkg.go.dev/github.com/luraproject/lura/v2@v2.13.0/proxy

// Proxy is the core function type. All middleware wraps this.
type Proxy func(ctx context.Context, request *Request) (*Response, error)

// Middleware wraps one or more Proxies. Stack middleware for the block chain.
type Middleware func(next ...Proxy) Proxy

// Factory builds a complete proxy stack for an endpoint.
type Factory interface {
    New(cfg *config.EndpointConfig) (Proxy, error)
}

// BackendFactory builds a proxy for a single backend.
type BackendFactory func(remote *config.Backend) Proxy
```

### pgx v5 WaitForNotification
```go
// Source: https://pkg.go.dev/github.com/jackc/pgx/v5#Conn.WaitForNotification

// Issue LISTEN via Exec (no dedicated Listen method in v5)
_, err := conn.Exec(ctx, "LISTEN config_changed")

// Block until notification arrives or ctx is cancelled
notification, err := conn.WaitForNotification(ctx)
// notification.Channel — channel name
// notification.Payload — JSON payload string
```

### golang-migrate Embedded Migration
```go
// Source: https://pkg.go.dev/github.com/golang-migrate/migrate/v4

import (
    "embed"
    migrate "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres"
    "github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func applyMigrations(dsn string) error {
    src, _ := iofs.New(migrationsFS, "migrations")
    m, _ := migrate.NewWithSourceInstance("iofs", src, dsn)
    defer m.Close()
    err := m.Up()
    if errors.Is(err, migrate.ErrNoChange) {
        return nil
    }
    return err
}
```

### pgxpool Config (min 5, max 20)
```go
// Source: https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool

poolCfg, _ := pgxpool.ParseConfig(dsn)
poolCfg.MinConns = 5
poolCfg.MaxConns = 20
poolCfg.MaxConnLifetime = 30 * time.Minute
poolCfg.MaxConnIdleTime = 5 * time.Minute
pool, _ := pgxpool.NewWithConfig(ctx, poolCfg)
```

### atomic.Pointer Hot-Swap
```go
// Source: Go standard library sync/atomic (Go 1.19+)

var currentConfig atomic.Pointer[GatewayConfig]

// On startup:
currentConfig.Store(initialConfig)

// On NOTIFY received (in watcher goroutine):
newConfig, err := loadConfigFromPostgres(ctx, pool)
if err != nil {
    slog.Error("failed to load new config, keeping current", "err", err)
    return
}
if err := validateConfig(newConfig); err != nil {
    slog.Error("new config invalid, keeping current", "err", err)
    return
}
currentConfig.Store(newConfig)
slog.Info("config reloaded", "version", newConfig.Version)

// In request handler (hot path):
cfg := currentConfig.Load() // always safe, atomic read
```

### testcontainers TestMain Pattern
```go
// Source: https://golang.testcontainers.org/modules/postgres/
// internal/testutil/postgres.go

//go:build integration

var TestPool *pgxpool.Pool

func TestMain(m *testing.M) {
    ctx := context.Background()
    container, _ := postgres.Run(ctx, "postgres:16-alpine",
        postgres.WithDatabase("flexgateway_test"),
        postgres.WithUsername("flexgw"),
        postgres.WithPassword("test"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections"),
        ),
    )
    dsn, _ := container.ConnectionString(ctx, "sslmode=disable")
    TestPool, _ = pgxpool.New(ctx, dsn)
    applyMigrations(dsn)

    code := m.Run()

    TestPool.Close()
    container.Terminate(ctx)
    os.Exit(code)
}
```

### Helm securityContext (Restricted Pod Security Standard)
```yaml
# charts/flexgateway/templates/deployment.yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 65532        # distroless nonroot UID
  runAsGroup: 65532
  fsGroup: 65532

containers:
  - name: gateway
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop:
          - ALL
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| KrakenD framework (private) | Lura v2 (Linux Foundation, Apache 2.0) | 2021 | Safe to fork/extend |
| pgx v4 (database/sql-based) | pgx v5 (native interface, pgxpool) | 2022 | Breaking API; v5 is current |
| golang-migrate file:// source | iofs source with go:embed | golang-migrate v4.15+ | Single binary deploys with embedded migrations |
| `atomic.Value` for config swap | `atomic.Pointer[T]` (generic) | Go 1.19 | Type-safe, no interface{} boxing |
| testcontainers RunContainer() | testcontainers postgres.Run() | 2024 | RunContainer deprecated; use module-specific Run() |
| distroless/static (no CA certs) | distroless/base for HTTPS upstreams | Ongoing | static = no CA bundle; base includes CA certs |

**Deprecated/outdated:**
- `pgx v4`: All new code must use `github.com/jackc/pgx/v5`. The v4 pgxpool API is different.
- `testcontainers RunContainer`: Deprecated; use `postgres.Run()` from `testcontainers-go/modules/postgres`.
- `atomic.Value`: Use `atomic.Pointer[T]` for config swapping in Go 1.19+.

---

## Open Questions

1. **Router choice: chi vs gin for Phase 1**
   - What we know: Both have Lura v2 adapters (`router/chi/router.go`, `router/gin/router.go`). chi is closer to `net/http` semantics; gin uses its own `Context` type.
   - What's unclear: Whether Lura's chi adapter in v2.13.0 fully supports WebSocket upgrade routing.
   - Recommendation: Start with chi (lighter, stdlib-compatible). If WebSocket upgrade requires gin-specific behavior, fall back to gin. This is Claude's discretion — document the decision in DECISIONS.md after implementation.

2. **Config validation library**
   - What we know: CONTEXT.md lists this as Claude's discretion. Options: hand-rolled struct validation, `github.com/go-playground/validator`, or cel-go (Common Expression Language).
   - What's unclear: Whether the config schema complexity in Phase 1 justifies a validation library vs simple nil/empty checks.
   - Recommendation: Use `go-playground/validator` v10 with struct tags for Phase 1. It handles all standard cases (required, min, max, url, oneof) without CEL overhead. CEL is deferred to Phase 7 (Plugin SDK) for user-defined rules.

3. **Helm chart init container for Postgres**
   - What we know: CONTEXT.md specifies an init container running pg_isready.
   - What's unclear: Whether to also run migrations in the init container or in the main container on startup.
   - Recommendation: Run migrations in the main binary on startup (embedded via go:embed). The init container only checks Postgres availability via pg_isready. This avoids requiring a separate migration image and keeps the binary self-contained.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing + testify/require (standard for Go projects) |
| Config file | none — standard `go test` flags via Makefile |
| Quick run command | `make test-short` (no Postgres, no integration tag) |
| Full suite command | `make test-integration` (starts Postgres via testcontainers) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-1.1 | Path/header/method routing matches correct upstream | unit | `go test -short ./internal/gateway/...` | Wave 0 |
| REQ-1.1 | Wildcard path (/api/v1/*) routes correctly | unit | `go test -short ./internal/gateway/...` | Wave 0 |
| REQ-1.1 | Round-robin load balancing distributes requests | unit | `go test -short ./internal/gateway/...` | Wave 0 |
| REQ-1.2 | Migration runs at startup, schema_migrations updated | integration | `go test -tags=integration ./internal/config/...` | Wave 0 |
| REQ-1.2 | Config saved to Postgres is retrievable | integration | `go test -tags=integration ./internal/config/...` | Wave 0 |
| REQ-1.2 | Invalid config rejected before persistence | unit | `go test -short ./internal/config/...` | Wave 0 |
| REQ-1.3 | LISTEN/NOTIFY triggers config reload | integration | `go test -tags=integration ./internal/config/...` | Wave 0 |
| REQ-1.3 | Zero requests dropped during reload (race test) | integration | `go test -race -tags=integration ./internal/config/...` | Wave 0 |
| REQ-1.3 | Invalid new config rejected, old config preserved | unit | `go test -short ./internal/config/...` | Wave 0 |
| REQ-1.4 | /healthz returns 200 when Postgres is down | integration | `go test -tags=integration ./internal/gateway/...` | Wave 0 |
| REQ-1.4 | /readyz returns 503 before config loaded | unit | `go test -short ./internal/gateway/...` | Wave 0 |
| REQ-1.4 | /healthz/deep returns goroutine count and pg latency | integration | `go test -tags=integration ./internal/gateway/...` | Wave 0 |
| REQ-1.5 | Helm chart lints and templates without error | make | `make helm-lint` | Wave 0 |
| REQ-1.5 | Docker Compose brings up gateway and postgres healthy | manual/smoke | `docker compose up -d && curl localhost:18080/healthz` | Wave 0 |

### Sampling Rate
- **Per task commit:** `make test-short` (unit tests only, < 30 seconds)
- **Per wave merge:** `make test-integration` (full suite including Postgres testcontainers)
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/gateway/server_test.go` — routing tests REQ-1.1
- [ ] `internal/config/store_test.go` — config store tests REQ-1.2 (unit)
- [ ] `internal/config/store_integration_test.go` — Postgres integration REQ-1.2
- [ ] `internal/config/watcher_test.go` — LISTEN/NOTIFY integration REQ-1.3
- [ ] `internal/config/loader_test.go` — atomic swap + race tests REQ-1.3
- [ ] `internal/testutil/postgres.go` — shared testcontainer via TestMain
- [ ] `internal/config/migrations/001_create_config_tables.up.sql` — schema REQ-1.2
- [ ] `internal/config/migrations/001_create_config_tables.down.sql`
- [ ] `charts/flexgateway/Chart.yaml` — Helm chart bootstrap REQ-1.5
- [ ] `charts/flexgateway/values.yaml`
- [ ] `charts/flexgateway/templates/deployment.yaml`
- [ ] Framework install: `go get github.com/stretchr/testify` — if not in go.mod

---

## Sources

### Primary (HIGH confidence)
- `pkg.go.dev/github.com/luraproject/lura/v2@v2.13.0/proxy` — Proxy, Middleware, Factory type definitions
- `pkg.go.dev/github.com/jackc/pgx/v5` — WaitForNotification API, v5.8.0 version confirmed
- `pkg.go.dev/github.com/golang-migrate/migrate/v4` — New, NewWithSourceInstance, Up API, v4.19.1 confirmed
- `github.com/luraproject/lura` — v2.13.0 release confirmed October 2025
- `research/architecture-research.md` — FlexGateway architecture research (project-internal)
- `CLAUDE.md` — Project rules: TDD, CGO_ENABLED=0, errgroup, parameterized queries

### Secondary (MEDIUM confidence)
- [brandur.org/notifier](https://brandur.org/notifier) — Notifier pattern for LISTEN/NOTIFY with dedicated connection
- [golang.testcontainers.org/modules/postgres](https://golang.testcontainers.org/modules/postgres/) — postgres.Run() (replaces deprecated RunContainer)
- [betterstack.com slog benchmarks](https://betterstack.com/community/guides/logging/logging-in-go/) — slog vs zerolog performance

### Tertiary (LOW confidence)
- WebSearch finding on `atomic.Pointer` for config swap — confirmed by Go 1.19+ stdlib docs

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — versions verified against pkg.go.dev
- Architecture: HIGH — Lura types confirmed from official docs; patterns from architecture-research.md
- Pitfalls: HIGH — distroless CA cert issue and LISTEN/NOTIFY pool pitfall are documented behaviors; WebSocket streaming confirmed from CLAUDE.md pitfalls list
- Test patterns: HIGH — testcontainers API confirmed from official module docs

**Research date:** 2026-03-21
**Valid until:** 2026-06-21 (stable libraries; Lura and pgx have slow release cadence)
