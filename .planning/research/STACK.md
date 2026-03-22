# Stack Research

**Domain:** API Intelligence Platform — Real-Time Analytics, Workflow Automation, API Testing Suite
**Researched:** 2026-03-22
**Confidence:** HIGH (existing stack verified against go.mod and package.json; new additions verified via official releases and docs)

---

## Context: What Already Exists

The project runs Go 1.25 + pgx/v5 + PostgreSQL + Next.js 15 + shadcn/ui + Recharts + TanStack Query (devDep) + Playwright. Research focuses only on net-new additions for the three capability areas.

---

## Recommended Stack — Net-New Additions

### Real-Time Analytics

#### Backend (Go)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| TimescaleDB | 2.24.0 (extension) | Time-series storage, continuous aggregates | Already on PostgreSQL/pgx. No new driver needed — TimescaleDB is a Postgres extension; pgx/v5 queries it natively. Continuous aggregates give pre-computed 1m/1h/1d rollups without application code. 2000x–2500x speedup vs plain Postgres on time-bucketed queries (per 2.20 release notes). Apache 2.0. |
| `timescale_analytics` SQL functions | bundled with 2.24 | `time_bucket()`, `locf()`, `interpolate()`, delta/rate functions | These are SQL-level helpers for gap-filling and rate calculation; no Go lib required. |

**Integration note:** TimescaleDB requires no Go-side library change. Add it as a Postgres extension (`CREATE EXTENSION IF NOT EXISTS timescaledb`) and migrate request_logs/metrics tables to hypertables. pgx/v5 continues as the driver. The existing LISTEN/NOTIFY connection pattern is unaffected.

**SSE streaming for dashboards (Go side):** Already implemented in the AI proxy (SSE block). Reuse the same `http.Flusher` pattern. The control plane adds a `/api/v1/analytics/stream` endpoint that emits time-bucket rows as SSE events. No new library needed.

#### Frontend (Next.js)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| Recharts | 2.15.4 (already installed) | Time-series line/area charts | Already in package.json. shadcn chart components wrap it. Do NOT replace. For the data volumes expected (<10k points per viewport), SVG performance is fine. |
| `EventSource` (native browser API) | — | Consume SSE streams on the client | No library needed. Native EventSource feeds data into TanStack Query cache via `queryClient.setQueryData`. This is the established pattern (verified via TanStack Query discussions #418, #7581). |
| TanStack Query | 5.94.5 (already in devDeps) | Cache management for streaming data | Move from devDependency to dependency. Use `queryClient.setQueryData` in EventSource `onmessage` to push live updates into existing query cache — no structural change to existing data fetching. |

**What NOT to use for real-time charts:**
- WebSockets: overkill for one-way metric streams; SSE is HTTP/2 compatible, simpler
- Apache ECharts: superior for 100k+ data points but breaks the existing shadcn/Recharts design system integration
- React Query subscriptions (experimental): not stable as of v5; manual EventSource hook is the proven approach

---

### Workflow Automation

#### Backend (Go)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| `go-co-op/gocron/v2` | v2.19.1 | Scheduled task execution | Purpose-built Go scheduler with context cancellation, distributed locking, and elector support. Integrates with errgroup (required by project concurrency rules). Locker interface can be backed by PostgreSQL via a small adapter — no Redis dependency added. Latest release Jan 2026. |
| Custom event bus (in-process) | — | Event-driven rule evaluation | Do not add an external message broker (Kafka/NATS) for MVP. Publish gateway events (request completed, budget exceeded, anomaly detected) via a typed Go channel bus within the control plane process. Rules engine subscribes per-tenant. |
| Rules stored in PostgreSQL | — | Persistent rule definitions | Rules are JSON rows in a `workflow_rules` table: `{trigger: "budget_exceeded", conditions: [...], actions: [...]}`. Evaluated in Go at event time. No external rules engine library needed at this scope. |

**Distributed lock for gocron (no Redis):** Use a PostgreSQL advisory lock adapter. pgx/v5 supports `pg_try_advisory_lock` natively. Implement the `gocron.Locker` interface wrapping a pgx advisory lock — this satisfies the project constraint of no new infrastructure dependencies.

**Why NOT ZEN/GoRules (gorules/zen):** ZEN Engine is Rust with Go bindings via CGO. Project CLAUDE.md mandates `CGO_ENABLED=0`. Ruled out.

**Why NOT Temporal:** Temporal requires its own server deployment. For the current scope (alert chains, auto-block, budget enforcement), an in-process event bus + gocron covers all cases without operational overhead.

**Why NOT luno/workflow:** Excellent library but designed for multi-step durable workflows with external state persistence. The trigger-condition-action model here is simpler; a rules table + event bus is sufficient and avoids a framework dependency.

#### Frontend (Next.js)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| `@xyflow/react` | 12.10.1 (already installed) | Visual workflow rule builder | Already in package.json (used for API canvas). Reuse for drag-and-drop rule chain visualization. Nodes represent triggers, conditions, actions. No new dependency. |
| `react-hook-form` + `zod` | already installed | Rule creation forms | Already installed. Use for trigger/condition/action configuration panels. |

---

### API Testing Suite

#### Backend (Go)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| `getkin/kin-openapi` | v0.134.0 (already installed) | OpenAPI contract validation | Already in go.mod. Used by control plane for spec validation. Extend it: for each synthetic check run, validate actual HTTP response against the stored OpenAPI spec. This gives contract testing without a new dependency. |
| Custom HTTP check runner (Go) | — | Synthetic monitoring, uptime checks | Implement as a new Block-adjacent Go service: reads `synthetic_checks` table, executes HTTP/gRPC checks on schedule via gocron, stores results in TimescaleDB hypertable. ~300 lines of Go. No external library needed. |
| `testcontainers-go` | v0.41.0 (already installed) | Integration test infrastructure for the testing suite itself | Already in go.mod. |

**Why NOT k6 embedded:** k6 is a JavaScript runtime (Sobek/Go) designed as a CLI tool. Embedding it as a library is unsupported and fragile. The use case here is lightweight HTTP uptime checks (ping an endpoint, assert status/latency/body), not load testing. A 300-line Go HTTP runner is more maintainable.

**Why NOT Schemathesis as runtime dependency:** Schemathesis is a Python CLI tool. Good for CI-time contract testing (add to CI pipeline as a separate step: `schemathesis run openapi.yaml --url http://gateway`), not for in-process runtime monitoring. Use it in CI only — it does not become a Go dependency.

**Why NOT Playwright for synthetic monitoring:** Playwright is E2E browser automation. API synthetic checks need HTTP-level assertions, not browser rendering. Playwright stays in its current role (E2E tests in `web/playwright.config.ts`).

#### Frontend (Next.js)

| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| `@tanstack/react-table` | 8.21.3 (already installed) | Test results table, check history | Already installed. Use for check run history display. |
| Recharts | already installed | Uptime/latency sparklines | Line charts for p50/p95 latency over time and uptime percentage. Already in stack. |

---

## New Go Dependencies (Net Additions to go.mod)

```bash
go get github.com/go-co-op/gocron/v2@v2.19.1
```

That is the only new Go dependency. TimescaleDB adds no Go lib (Postgres extension only).

---

## New Frontend Dependencies (Net Additions to package.json)

```bash
# Move TanStack Query from devDependency to dependency
pnpm remove --save-dev @tanstack/react-query
pnpm add @tanstack/react-query@^5.94.5
```

No new npm packages are needed. All required frontend capabilities are covered by already-installed libraries.

---

## Database Changes

| Change | Type | Rationale |
|--------|------|-----------|
| `CREATE EXTENSION timescaledb` | Postgres extension | Enables hypertables and continuous aggregates |
| Convert `request_logs` to hypertable on `created_at` | Migration | Enables time-bucket queries, automatic partitioning |
| Create `metrics_1m` continuous aggregate | DDL | Pre-aggregated 1-minute buckets for dashboard |
| Create `metrics_1h` continuous aggregate | DDL | Pre-aggregated hourly buckets |
| `synthetic_checks` table | New table | Stores check definitions (URL, interval, assertions) |
| `synthetic_results` hypertable | New hypertable | Stores check run results with latency/status |
| `workflow_rules` table | New table | Event trigger → condition → action definitions |
| `workflow_executions` table | New table | Audit log of rule firings |

---

## Alternatives Considered

| Recommended | Alternative | Why Not |
|-------------|-------------|---------|
| TimescaleDB (Postgres extension) | ClickHouse | ClickHouse requires a separate server, new driver, and breaks the single-Postgres architecture. Only justified at >1B rows/day. |
| TimescaleDB | InfluxDB | Different query language (Flux/InfluxQL), separate server, no SQL. Breaks pgx/sqlc toolchain. |
| gocron v2 with pg advisory lock | Redis + go-redis | Adds Redis as new infrastructure dependency. Project currently has no Redis. PostgreSQL advisory locks satisfy distributed scheduling needs. |
| gocron v2 with pg advisory lock | Temporal | Temporal server is a heavy dependency. Overkill for trigger-condition-action rules. |
| Custom HTTP check runner | k6 embedded | k6 CLI is not embeddable as a library. Adds a JS runtime to the binary. |
| Custom HTTP check runner | Checkly SaaS | External SaaS, not self-hostable, violates open-source model. |
| SSE + EventSource | WebSockets | SSE is unidirectional (sufficient for metric push), HTTP/2 multiplexed, no special proxy config, simpler to implement. |
| Recharts (already installed) | Apache ECharts | ECharts is better for >100k point rendering but breaks shadcn chart integration. Recharts handles dashboard-scale time-series fine. |
| kin-openapi (already installed) | Dredd | Dredd is Node.js, requires a separate process. kin-openapi is already vendored and covers the same contract validation. |

---

## What NOT to Add

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| Redis | No current dependency; adding for gocron alone is unjustified | PostgreSQL advisory locks via pgx |
| Kafka / NATS / RabbitMQ | Message broker for event routing is over-engineered at this scale | In-process typed channel event bus |
| ZEN/GoRules (gorules/zen) | CGO bindings; `CGO_ENABLED=0` is a hard project constraint | Custom Go rules evaluator backed by workflow_rules table |
| Temporal workflow server | Separate deployment, complex ops | gocron + in-process event bus |
| k6 embedded as Go library | Not supported as a library, adds JS runtime | Custom ~300-line Go HTTP check runner |
| InfluxDB / ClickHouse | Separate server, new query language, breaks single-DB architecture | TimescaleDB extension on existing Postgres |
| Schemathesis as runtime Go dep | Python tool, not embeddable in Go | Use in CI pipeline as CLI; use kin-openapi for runtime contract validation |

---

## Version Compatibility

| Package | Compatible With | Notes |
|---------|-----------------|-------|
| TimescaleDB 2.24.0 | PostgreSQL 15, 16, 17 | PostgreSQL 14 dropped in 2.20.0. Verify project's Postgres version. |
| gocron v2.19.1 | Go 1.21+ | Tested with Go generics. Compatible with Go 1.25. |
| pgx/v5 5.8.0 (existing) | TimescaleDB 2.24 | No changes needed; TimescaleDB is transparent at the driver level. |
| TanStack Query 5.94.5 | React 19 (existing) | Confirmed compatible; React 19 is already in package.json. |

---

## Integration Points

**TimescaleDB → existing pgx queries:** Zero friction. Add `time_bucket()` calls in sqlc `.sql` files. Run `make generate` to regenerate typed Go code.

**gocron → errgroup:** Wrap scheduler start inside `g.Go(func() error { return sched.Start(); })` to satisfy project concurrency rules. Pass context for graceful shutdown (gocron v2 supports `sched.Shutdown()` during drain).

**SSE analytics endpoint → existing SSE pattern:** The AI proxy block already uses `http.Flusher` for streaming. The analytics stream endpoint reuses the same pattern in the control plane router (`internal/controlplane/handler/analytics.go`).

**Synthetic check runner → gocron:** Each `synthetic_checks` row maps to a gocron job. On check table changes, the runner reloads jobs via LISTEN/NOTIFY (same mechanism as config hot reload).

---

## Sources

- [TimescaleDB GitHub Releases](https://github.com/timescale/timescaledb/releases) — version 2.24.0 confirmed, PostgreSQL 14 end of support in 2.20 (HIGH confidence)
- [TimescaleDB Continuous Aggregates docs](https://www.tigerdata.com/docs/use-timescale/latest/continuous-aggregates) — continuous aggregate query patterns (HIGH confidence)
- [gocron v2 pkg.go.dev](https://pkg.go.dev/github.com/go-co-op/gocron/v2) — v2.19.1, distributed locker interface (HIGH confidence)
- [TanStack Query SSE discussion #418](https://github.com/TanStack/query/discussions/418) — EventSource + setQueryData pattern (MEDIUM confidence — community pattern, not official API)
- [LogRocket: Best React Chart Libraries 2025](https://blog.logrocket.com/best-react-chart-libraries-2025/) — Recharts vs ECharts tradeoffs (MEDIUM confidence)
- [Schemathesis official docs](https://schemathesis.io/) — language-agnostic CLI, Go apps testable via OpenAPI spec (HIGH confidence)
- [k6 OSS](https://k6.io/open-source/) — CLI tool only, not embeddable as library (HIGH confidence)
- [gorules/zen GitHub](https://github.com/gorules/zen) — CGO requirement confirmed (HIGH confidence)
- go.mod and web/package.json — existing dependency versions (HIGH confidence, read directly from repo)

---

*Stack research for: Apiloom v0.6.1 — Real-Time Analytics, Workflow Automation, API Testing Suite*
*Researched: 2026-03-22*
